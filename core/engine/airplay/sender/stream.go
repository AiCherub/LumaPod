package sender

import (
	"encoding/binary"
	"time"

	"lumapod/core/engine/airplay/alac"
	"lumapod/core/engine/airplay/crypto"
	raopio "lumapod/core/engine/airplay/io"
	"lumapod/core/engine/audio/resample"
)

func (s *Sender) now() time.Time { return s.clock() }

// rtpTime32 is the RTP timestamp of the next packet. The huge NTP-derived
// base cancels, so it starts at the fixed latency and advances one per frame.
func (s *Sender) rtpTime32() uint32 {
	return uint32(uint64(s.latency) + s.framesSent)
}

// onPacerTick keeps frames on the wire tracking the media clock at 44100
// frames per second of that clock. The media clock is the receiver's PTP clock
// when the session has one, so a host crystal that differs from the receiver's
// does not slowly fill or drain the receiver's jitter buffer. A late tick is
// repaid in a capped burst so a scheduler stall does not flood the receiver.
// Ticks that still end behind the target after the burst are counted; a streak
// of them is the only signal that this host cannot encode and send at realtime.
func (s *Sender) onPacerTick() {
	now := s.now()
	if now.Before(s.clockStart) {
		return
	}
	target := s.elapsedFrames(now)
	sent := 0
	for s.framesSent+framesPerPacket <= target && sent < maxPacketsPerTick {
		s.sendAudioPacket()
		sent++
	}
	// The receiver-synchronized timeline can step backward when the PTP
	// offset estimate jumps on a congested network (the prefill's first
	// packets run ahead of a fresh epoch the same way). The pacer waits for
	// the target instead of rewinding the stream; that pause is not the host
	// falling behind and must not read as late ticks.
	if target < s.framesSent {
		s.pacerLagFrames, s.pacerLagStreak = 0, 0
		return
	}
	// A healthy tick ends less than one packet behind the target; only a
	// residual at least a full packet wide means the burst cap bound the
	// send and this host is genuinely falling behind.
	if gap := target - s.framesSent; gap >= framesPerPacket {
		s.pacerLagFrames = gap
		s.pacerLagStreak++
		s.lateTicks++
		if s.pacerLagStreak == pacerLagWarnStreak {
			s.warn("sender cannot keep up: %d frames behind after %d late pacer ticks", s.pacerLagFrames, s.pacerLagStreak)
		}
		return
	}
	s.pacerLagFrames = 0
	s.pacerLagStreak = 0
}

// PacerLag reports how far the last pacer tick left the stream behind the
// wall-clock target, and whether late ticks have accumulated to a warning.
func (s *Sender) PacerLag() (frames uint64, lagging bool) {
	return s.pacerLagFrames, s.pacerLagStreak >= pacerLagWarnStreak
}

// SetPaused suspends or resumes the audio pacer. While suspended the sender
// sends no RTP: the receiver drains its buffer and stays silent, while the
// sync, feedback, volume, and event timers keep the session and its clock
// alive. Resume re-anchors the RTP time to the wall clock and starts from the
// newest capture cushion, so the receiver schedules the first packet at its
// configured latency instead of at the stale pre-pause timestamp.
//
// Pausing before streaming records the request; beginPlayback applies it.
// AirPlay 1 receivers keep the continuous silence stream: suspend and resume
// are verified only on HAP AP2.
func (s *Sender) SetPaused(paused bool) bool {
	if !s.PauseSupported() {
		return false
	}
	s.pauseWanted = paused
	if s.state == StateStreaming {
		s.applyPause(paused)
	}
	return true
}

// PauseSupported reports whether this sender can suspend and resume the
// realtime stream. Only HAP AP2 receivers verify it; an AirPlay 1 receiver
// keeps streaming silence.
func (s *Sender) PauseSupported() bool { return s.airplay2 }

// PauseRequested reports whether a pause is recorded for this sender, either
// applied now or waiting for the stream to begin. A caller that must not
// pause part of a cohort checks it before any member is touched.
func (s *Sender) PauseRequested() bool { return s.pauseWanted }

// Pushing reports whether the realtime stream is currently sending RTP. A
// suspended pacer is not pushing, which is the state the idle standby counts.
func (s *Sender) Pushing() bool {
	return s.state == StateStreaming && !s.paused
}

func (s *Sender) applyPause(paused bool) {
	if s.paused == paused {
		return
	}
	s.paused = paused
	s.pendingUnderruns = 0
	if paused {
		s.pacer.disarm()
		s.info("audio idle: stream suspended")
		return
	}
	now := s.now()
	s.framesSent = s.elapsedFrames(now)
	s.resampler = resample.NewLinear(s.inputRate)
	if s.ring != nil {
		frames := int(float64(s.inputRate) * DefaultStartCushion.Seconds())
		s.ring.KeepNewest(frames * channels)
	}
	s.ringFed, s.lastFedFrames = false, s.framesSent
	// The trim above restores the start cushion; the next sample re-learns it
	// as the cushion target, so the content-rate correction carries over.
	s.media.holdCushion()
	// A resume re-anchors the RTP time. Without a flush the receiver sees a
	// timestamp jump with a continuous sequence and can leave its jitter
	// buffer or PLC in a bad state (2026-11-25); the flush tells it to discard
	// buffered audio before the next packet. Clear the backlog index too so
	// neither 0x55 retransmits nor delayed redundancy replay pre-pause frames.
	for i := range s.backlogSeq {
		s.backlogSeq[i] = -1
		s.backlogRetransmits[i] = 0
	}
	s.sendFlush()
	s.pacer.arm(now)
	s.info("audio resumed at frame %d", s.framesSent)
}

// sendFlush tells the receiver to discard buffered audio before the next
// packet. A resume after a suspension re-anchors the RTP time; the flush
// marks the same point on the receiver's side so the timestamp jump is not
// read as loss. A non-2xx reply is non-fatal on an AP2 realtime stream.
func (s *Sender) sendFlush() {
	if !s.airplay2 || s.state != StateStreaming {
		return
	}
	rtpInfo := "seq=" + utoa(uint64(s.seq)) + ";rtptime=" + utoa(uint64(s.rtpTime32()))
	extra := []header{{"RTP-Info", rtpInfo}}
	if s.rtspSession != "" {
		extra = append(extra, header{"Session", s.rtspSession})
	}
	s.sendRequest("FLUSH", s.rtspURI(), "", "", extra)
	s.info("flush: seq=%d rtptime=%d", s.seq, s.rtpTime32())
}

func (s *Sender) sendAudioPacket() {
	if s.tornDown {
		// A failure inside a pacer burst or the prefill loop tears the session
		// down, and the rest of that burst would hit the same dead key or
		// socket. With nothing in flight there is nothing to send.
		return
	}
	var frames [framesPerPacket * channels]int16
	available := s.fillFrames(frames[:])
	if available < framesPerPacket {
		// A short fill is padded with silence. Whether that is a defect
		// depends on what follows: a source that comes back within the window
		// lost audio, while one that stays away is a pause and the padding is
		// the correct output. Hold the count until a full packet commits it or
		// the window closes. framesSent counts output frames, so the window is
		// 100 ms at 44.1 kHz whatever the capture rate.
		if s.ringFed && s.framesSent-s.lastFedFrames <= underrunWindowFrames {
			s.pendingUnderruns++
		} else {
			s.pendingUnderruns = 0
		}
	} else {
		if s.framesSent-s.lastFedFrames <= underrunWindowFrames {
			s.underruns += s.pendingUnderruns
			// The counter alone cannot say whether the ring ran dry from the
			// capture device, the source, or the media clock, so the first
			// commits and every fiftieth land in the log with their gap.
			if s.pendingUnderruns > 0 && (s.underruns <= 3 || s.underruns%50 == 0) {
				gap := time.Duration(float64(s.framesSent-s.lastFedFrames) / raopRate * float64(time.Second)).Round(time.Millisecond)
				stock := 0
				if s.resampler != nil {
					stock = s.resampler.StagedFrames()
				}
				if s.ring != nil {
					stock += s.ring.Available() / channels
				}
				s.warn("audio starved: %d packets padded, last full packet ~%s ago, cushion %d frames",
					s.pendingUnderruns, gap, stock)
			}
		}
		s.pendingUnderruns = 0
		s.ringFed = true
		s.lastFedFrames = s.framesSent
	}

	var header [12]byte
	header[0] = 0x80
	if s.firstAudio {
		header[1] = 0xE0
	} else {
		header[1] = 0x60
	}
	binary.BigEndian.PutUint16(header[2:4], s.seq)
	binary.BigEndian.PutUint32(header[4:8], s.rtpTime32())
	binary.BigEndian.PutUint32(header[8:12], s.sessionID)

	var payload []byte
	if s.ap2 != nil && s.ap2.encryptAudio {
		if available == 0 {
			// A fully starved packet is a silent fill. The compressed silence
			// frame keeps the receiver's realtime timeline fed at a fraction
			// of the uncompressed frame's bandwidth, so an idle source never
			// starves the receiver's renderer.
			payload = alac.EncodeCompactSilence()
		} else if frame, err := alac.EncodeUncompressed(frames[:]); err == nil {
			payload = frame
		} else {
			payload = alac.EncodeSilence()
		}
	} else {
		payload = make([]byte, len(frames)*2)
		for i, sample := range frames {
			binary.BigEndian.PutUint16(payload[i*2:], uint16(sample))
		}
	}
	wire, err := s.encryptAudioPayload(header[:], payload)
	if err != nil {
		s.encryptErrors++
		s.encryptFailStreak++
		if s.encryptFailStreak >= maxConsecutiveEncryptFailures {
			// The key or the cipher state is broken on this session. A
			// retransmit cannot fill the gap because the packet never entered
			// the backlog, so end the session and let the engine rebuild it.
			s.fail("The audio stream could not be encrypted for the receiver.")
			return
		}
		if s.encryptErrors == 1 {
			s.warn("audio encrypt failed, dropping packet: %v", err)
		}
		s.firstAudio = false
		s.seq++
		s.framesSent += framesPerPacket
		return
	}
	s.encryptFailStreak = 0

	pkt := make([]byte, 0, len(header)+len(wire))
	pkt = append(pkt, header[:]...)
	pkt = append(pkt, wire...)
	delivered := false
	for i := 0; i <= s.duplicates; i++ {
		if err := s.io.UDPSend(raopio.UDPAudio, raopio.Endpoint{IP: s.hostIP, Port: s.serverPort}, pkt); err != nil {
			s.sendErrors++
			if s.sendErrors == 1 {
				s.warn("audio send failed: %v", err)
			}
			continue
		}
		delivered = true
	}
	if delivered {
		s.sendFailStreak = 0
		s.sentBlocks++
	} else {
		s.sendFailStreak++
		if s.sendFailStreak >= maxConsecutiveSendFailures {
			// Every copy of every packet for 400 ms failed. The session is
			// connected but the receiver is not getting audio; fail it and
			// let the engine retry instead of streaming into a dead socket.
			s.fail("The audio stream could not be sent to the receiver.")
			return
		}
	}

	slot := int(s.seq) & (backlogSize - 1)
	s.backlog[slot] = append(s.backlog[slot][:0], pkt...)
	s.backlogSeq[slot] = int32(s.seq)
	s.backlogRetransmits[slot] = 0

	// During an AWDL off-channel scan or a retransmit burst, replay a packet
	// from ~96-112 ms earlier out of the backlog. Separating the two copies in
	// time bridges 50-104 ms wireless blackouts without re-encoding or adding
	// overhead on clean links.
	if s.delayedRedundancyActive(s.now()) {
		if lag := s.delayedRedundancyLag(); lag > 0 {
			prevSeq := s.seq - uint16(lag)
			prevSlot := int(prevSeq) & (backlogSize - 1)
			if s.backlogSeq[prevSlot] == int32(prevSeq) && len(s.backlog[prevSlot]) > 0 {
				_ = s.io.UDPSend(raopio.UDPAudio, raopio.Endpoint{IP: s.hostIP, Port: s.serverPort}, s.backlog[prevSlot])
			}
		}
	}

	s.firstAudio = false
	s.seq++
	s.framesSent += framesPerPacket
}

func (s *Sender) delayedRedundancyActive(now time.Time) bool {
	if s.awdlActive {
		return true
	}
	if !s.awdlTailUntil.IsZero() && now.Before(s.awdlTailUntil) {
		return true
	}
	if !s.burstRedundancyUntil.IsZero() && now.Before(s.burstRedundancyUntil) {
		return true
	}
	return false
}

// delayedRedundancyLag returns how many packets back to replay during an AWDL
// or burst-loss window. The lag stays wide enough to clear 50-104 ms wireless
// off-channel dwells when latency permits, while leaving headroom before the
// receiver's playout deadline so delayed copies still arrive on time.
func (s *Sender) delayedRedundancyLag() int {
	renderMS := s.receiverLatencyMS
	if renderMS <= 0 {
		renderMS = defaultRenderMarginMS
	}
	budgetMS := s.latencyMS - renderMS
	availMS := budgetMS - delayedCopyHeadroomMS
	minMS := minDelayedRedundancyLag * framesPerPacket * 1000 / raopRate
	if availMS < minMS {
		return 0
	}
	lag := availMS * raopRate / (framesPerPacket * 1000)
	if lag > maxDelayedRedundancyLag {
		lag = maxDelayedRedundancyLag
	}
	if lag < minDelayedRedundancyLag {
		lag = minDelayedRedundancyLag
	}
	return lag
}

func (s *Sender) armBurstRedundancy(now time.Time) {
	wasActive := s.delayedRedundancyActive(now)
	s.burstRedundancyUntil = now.Add(burstRedundancyHold)
	if !wasActive {
		s.info("retransmit burst detected; enabling delayed redundancy for %s", burstRedundancyHold)
	}
}

func (s *Sender) fillFrames(dst []int16) int {
	if s.ring == nil {
		clear(dst)
		return 0
	}
	if s.resampler == nil {
		s.resampler = resample.NewLinear(s.inputRate)
	}
	s.resampler.SetRate(s.media.contentRate(float64(s.inputRate)))
	frames := s.resampler.Resample(dst, s.ring.Pop)
	// The cushion is the real content headroom: what the resampler holds plus
	// what is still in the ring. The loop steers the content rate to hold it
	// at the start cushion.
	cushion := s.resampler.StagedFrames() + s.ring.Available()/channels
	target := int(float64(s.inputRate) * DefaultStartCushion.Seconds())
	s.media.steerCushion(s.now(), cushion, target)
	applyChannel(dst, frames, s.channel)
	return frames
}

// encryptAudioPayload applies the AP2 audio cipher. AAD is RTP header bytes 4
// through 11; the 8-byte nonce is appended after ciphertext and tag. A cipher
// error returns no payload, so the caller drops the packet instead of sending
// plaintext. The nonce stays unadvanced because the receiver never saw it.
func (s *Sender) encryptAudioPayload(header, payload []byte) ([]byte, error) {
	if s.ap2 == nil || !s.ap2.encryptAudio {
		return payload, nil
	}
	nonce := crypto.CounterNonce8(s.ap2.audioNonce)
	ct, err := crypto.ChaCha20Poly1305Encrypt(s.ap2.audioKey, nonce, payload, header[4:12])
	if err != nil {
		return nil, err
	}
	s.ap2.audioNonce++
	return append(ct, nonce...), nil
}

func (s *Sender) sendSyncPacket(first bool) {
	if s.serverPort == 0 || s.controlPort == 0 {
		return
	}
	if s.ptpClock != nil {
		now := s.mediaRTP(s.now())
		id, network, ok := s.ptpClock.Timeline(uint64(s.now().UnixNano()))
		if !ok {
			s.ptpSyncSkips++
			if s.ptpSyncSkips == 1 || s.ptpSyncSkips%1000 == 0 {
				s.warn("PTP timeline unavailable, sync packet skipped (%d)", s.ptpSyncSkips)
			}
			return
		}
		pkt := make([]byte, 28)
		if first {
			pkt[0] = 0x90
		} else {
			pkt[0] = 0x80
		}
		pkt[1] = 0xD7 // PTP-timed sync
		binary.BigEndian.PutUint16(pkt[2:4], 6)
		// Match native AirPlay 2 (and NTP 0xD4): bytes 4..7 carry the RTP
		// timestamp currently rendering at network time (now - latency), and
		// bytes 16..19 carry the RTP timestamp currently being queued (now).
		binary.BigEndian.PutUint32(pkt[4:8], now-s.latency)
		binary.BigEndian.PutUint64(pkt[8:16], network)
		binary.BigEndian.PutUint32(pkt[16:20], now)
		binary.BigEndian.PutUint64(pkt[20:28], id)
		if err := s.io.UDPSend(raopio.UDPControl, raopio.Endpoint{IP: s.hostIP, Port: s.controlPort}, pkt); err == nil {
			s.lastSync = s.now()
		}
		return
	}
	elapsed := s.elapsedFrames(s.now())
	now := uint32(uint64(s.latency) + elapsed)
	// curNTP uses the unwrapped frame count: deriving it from the 32-bit RTP
	// value would wrap after about 27 hours.
	curNTP := ts2ntp(s.startTs+elapsed, raopRate)
	pkt := make([]byte, 20)
	if first {
		pkt[0] = 0x90
	} else {
		pkt[0] = 0x80
	}
	pkt[1] = 0xD4
	binary.BigEndian.PutUint16(pkt[2:4], 7)
	binary.BigEndian.PutUint32(pkt[4:8], now-s.latency)
	binary.BigEndian.PutUint32(pkt[8:12], uint32(curNTP>>32))
	binary.BigEndian.PutUint32(pkt[12:16], uint32(curNTP))
	binary.BigEndian.PutUint32(pkt[16:20], now)
	if err := s.io.UDPSend(raopio.UDPControl, raopio.Endpoint{IP: s.hostIP, Port: s.controlPort}, pkt); err == nil {
		s.lastSync = s.now()
	}
}

// onControlDatagram answers type 0x55 retransmit requests from the backlog,
// replying to the source address with the original packet. Only the receiver
// that owns this session may ask: the reply goes to the datagram's UDP source,
// so an unvalidated request turns the sender into a reflector. The port is not
// checked because a receiver's retransmit source port can differ from its
// control port; its address cannot.
func (s *Sender) onControlDatagram(dg []byte, from raopio.Endpoint) {
	if len(dg) < 8 {
		return
	}
	if dg[1]&0x7F != 0x55 {
		return
	}
	if s.hostIP == "" || from.IP != s.hostIP {
		return
	}
	lostSeq := binary.BigEndian.Uint16(dg[4:6])
	lostCount := int(binary.BigEndian.Uint16(dg[6:8]))
	if lostCount > maxRetransmitBurst {
		lostCount = maxRetransmitBurst
	}
	now := s.now()
	if s.retxBurstStart.IsZero() || now.Sub(s.retxBurstStart) > retxBurstWindow {
		s.retxBurstStart = now
		s.retxBurstCount = 0
	}
	s.retxBurstCount += lostCount
	if s.retxBurstCount >= retxBurstThreshold {
		s.armBurstRedundancy(now)
	}
	budgetMS := s.latencyMS - s.receiverLatencyMS
	if budgetMS < 40 {
		budgetMS = 40
	}
	lateThresholdMS := budgetMS - 60
	if lateThresholdMS < 40 {
		lateThresholdMS = 40
	}
	for i := 0; i < lostCount; i++ {
		seq := lostSeq + uint16(i)
		behind := uint16(s.seq - seq)
		slot := int(seq) & (backlogSize - 1)
		if s.backlogSeq[slot] != int32(seq) || len(s.backlog[slot]) == 0 {
			if s.sentBlocks > 0 && behind > 0 && behind < 32768 {
				s.lateRetransmits++
			}
			continue
		}
		if !s.allowRetransmit(now) {
			s.lateRetransmits++
			return
		}
		ageMS := int(behind) * framesPerPacket * 1000 / raopRate
		nearDeadline := behind > 0 && behind <= backlogSize && ageMS >= lateThresholdMS
		if s.backlogRetransmits[slot] > 0 {
			s.armBurstRedundancy(now)
		}
		if s.backlogRetransmits[slot] > 0 || nearDeadline {
			s.lateRetransmits++
		}
		if s.backlogRetransmits[slot] < 255 {
			s.backlogRetransmits[slot]++
		}
		resp := make([]byte, 4, 4+len(s.backlog[slot]))
		resp[0], resp[1] = 0x80, 0xD6
		// Standard RTCP word length (32-bit words following the 4-byte header),
		// matching macOS AirPlay 2 0xD6 packets; the original RTP sequence is
		// carried inside the embedded RTP header at resp[6:8].
		binary.BigEndian.PutUint16(resp[2:4], uint16(len(s.backlog[slot])/4))
		resp = append(resp, s.backlog[slot]...)
		if err := s.io.UDPSend(raopio.UDPControl, from, resp); err == nil {
			s.retransmits++
		}
	}
}

// allowRetransmit consumes one packet from the session's per-window budget.
// The receiver is the only accepted source, so one budget covers the peer.
func (s *Sender) allowRetransmit(now time.Time) bool {
	if s.retransmitWindowStart.IsZero() || now.Sub(s.retransmitWindowStart) >= retransmitWindowPeriod {
		s.retransmitWindowStart = now
		s.retransmitBudget = retransmitWindowBudget
	}
	if s.retransmitBudget <= 0 {
		return false
	}
	s.retransmitBudget--
	return true
}

// onTimingDatagram answers the receiver's NTP request with its send time
// echoed as the reference time.
func (s *Sender) onTimingDatagram(dg []byte, from raopio.Endpoint) {
	if len(dg) < 32 {
		return
	}
	now := s.ntpNow()
	resp := make([]byte, 32)
	resp[0] = dg[0]
	resp[1] = 0xD3
	binary.BigEndian.PutUint16(resp[2:4], 7)
	// bytes 4..8 are zero padding. The reference time echoes the request's
	// transmit time; receive and send time are the same wall-clock read.
	copy(resp[8:16], dg[24:32])
	binary.BigEndian.PutUint32(resp[16:20], uint32(now>>32))
	binary.BigEndian.PutUint32(resp[20:24], uint32(now))
	binary.BigEndian.PutUint32(resp[24:28], uint32(now>>32))
	binary.BigEndian.PutUint32(resp[28:32], uint32(now))
	_ = s.io.UDPSend(raopio.UDPTiming, from, resp)
}
