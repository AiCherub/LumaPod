package sender

import (
	"encoding/binary"
	"testing"
	"time"

	"lumapod/core/engine/airplay/crypto"
	raopio "lumapod/core/engine/airplay/io"
)

func retransmitRequest(seq, count uint16) []byte {
	dg := make([]byte, 8)
	dg[1] = 0x55
	binary.BigEndian.PutUint16(dg[4:6], seq)
	binary.BigEndian.PutUint16(dg[6:8], count)
	return dg
}

// TestRetransmitRejectsForeignSourceAndBoundsBurst pins the reflection bound:
// only the receiver's address may request a retransmit, one request is capped,
// and one window has a fixed total budget.
func TestRetransmitRejectsForeignSourceAndBoundsBurst(t *testing.T) {
	io := &audioRecordIO{}
	s := New(io, Events{}, nil)
	s.state = StateStreaming
	s.hostIP = "192.168.1.20"
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
	s.clock = func() time.Time { return now }
	for i := 0; i < backlogSize; i++ {
		s.backlog[i] = []byte{byte(i)}
		s.backlogSeq[i] = int32(i)
	}

	receiver := raopio.Endpoint{IP: "192.168.1.20", Port: 6000}
	s.onControlDatagram(retransmitRequest(0, backlogSize), raopio.Endpoint{IP: "10.0.0.9", Port: 6000})
	if len(io.control) != 0 {
		t.Fatalf("a foreign source produced %d retransmits, want 0", len(io.control))
	}

	s.onControlDatagram(retransmitRequest(0, backlogSize), receiver)
	if len(io.control) != maxRetransmitBurst {
		t.Fatalf("one request produced %d retransmits, want %d", len(io.control), maxRetransmitBurst)
	}

	for i := 0; i < 10; i++ {
		s.onControlDatagram(retransmitRequest(0, maxRetransmitBurst), receiver)
	}
	if len(io.control) != retransmitWindowBudget {
		t.Fatalf("one window produced %d retransmits, want %d", len(io.control), retransmitWindowBudget)
	}
	if !s.allowRetransmit(now.Add(retransmitWindowPeriod)) {
		t.Fatal("the budget did not reset in the next window")
	}
}

func TestLateRetransmitDetection(t *testing.T) {
	io := &audioRecordIO{}
	s := New(io, Events{}, nil)
	s.state = StateStreaming
	s.hostIP = "192.168.1.20"
	s.latencyMS = 200
	s.receiverLatencyMS = 68 // effective budget 132 ms, late threshold 72 ms (~9 pkts)
	s.sentBlocks = 50
	s.seq = 50
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
	s.clock = func() time.Time { return now }
	for i := 0; i < 50; i++ {
		slot := i & (backlogSize - 1)
		s.backlog[slot] = []byte{byte(i)}
		s.backlogSeq[slot] = int32(i)
		s.backlogRetransmits[slot] = 0
	}
	receiver := raopio.Endpoint{IP: "192.168.1.20", Port: 6000}

	// Single fresh packet (behind=2 -> ~16 ms) should not count as late.
	s.onControlDatagram(retransmitRequest(48, 1), receiver)
	if st := s.Stats(); st.Retransmits != 1 || st.LateRetransmits != 0 {
		t.Fatalf("fresh retransmit stats = %+v, want retransmits=1 late=0", st)
	}

	// Repeat request for the exact same packet counts as late.
	s.onControlDatagram(retransmitRequest(48, 1), receiver)
	if st := s.Stats(); st.Retransmits != 2 || st.LateRetransmits != 1 {
		t.Fatalf("repeat retransmit stats = %+v, want retransmits=2 late=1", st)
	}

	// Near-deadline packet (behind=10 -> ~79 ms >= 72 ms) counts as late.
	s.onControlDatagram(retransmitRequest(40, 1), receiver)
	if st := s.Stats(); st.Retransmits != 3 || st.LateRetransmits != 2 {
		t.Fatalf("near-deadline retransmit stats = %+v, want retransmits=3 late=2", st)
	}

	// Backlog miss for an older packet also counts as late.
	s.backlogSeq[10] = -1
	s.onControlDatagram(retransmitRequest(10, 1), receiver)
	if st := s.Stats(); st.LateRetransmits != 3 {
		t.Fatalf("backlog miss late retransmits = %d, want 3", st.LateRetransmits)
	}
}

// TestPTPSyncPacketFieldOrder pins the AirPlay 2 0xD7 wire layout verified
// against macOS native captures: bytes 4..7 carry the currently-playing RTP
// timestamp (now - latency) and bytes 16..19 carry the currently-sent RTP
// timestamp (now), so r2 - r1 == +latency.
func TestPTPSyncPacketFieldOrder(t *testing.T) {
	io := &audioRecordIO{}
	s := New(io, Events{}, nil)
	base := time.Date(2026, 12, 20, 11, 6, 42, 0, time.UTC)
	now := base.Add(2 * time.Second)
	s.clock = func() time.Time { return now }
	s.clockStart = base
	s.state = StateStreaming
	s.hostIP = "192.168.1.20"
	s.serverPort = 6000
	s.controlPort = 6001
	s.latency = 22050 // 500 ms at 44.1 kHz
	s.SetPTPClock(readyClock{})

	s.sendSyncPacket(false)
	if len(io.control) != 1 {
		t.Fatalf("sync packets = %d, want 1", len(io.control))
	}
	pkt := io.control[0]
	if len(pkt) != 28 || pkt[0] != 0x80 || pkt[1] != 0xD7 {
		t.Fatalf("bad 0xD7 header: len=%d hdr=%x", len(pkt), pkt[:4])
	}
	if wlen := binary.BigEndian.Uint16(pkt[2:4]); wlen != 6 {
		t.Fatalf("0xD7 RTCP word length = %d, want 6", wlen)
	}
	r1 := binary.BigEndian.Uint32(pkt[4:8])
	r2 := binary.BigEndian.Uint32(pkt[16:20])
	wantNow := s.mediaRTP(now)
	if r1 != wantNow-s.latency {
		t.Fatalf("0xD7 r1[4:8] = %d, want %d (now - latency)", r1, wantNow-s.latency)
	}
	if r2 != wantNow {
		t.Fatalf("0xD7 r2[16:20] = %d, want %d (now)", r2, wantNow)
	}
	if r2-r1 != s.latency {
		t.Fatalf("0xD7 r2 - r1 = %d, want +%d", r2-r1, s.latency)
	}
}

// TestRetransmitHeaderCarriesRTCPWordLength pins the 0xD6 RTCP header format
// matching macOS native AirPlay 2: bytes 2..3 carry len(innerRTP)/4 while the
// embedded RTP packet starts at byte 4.
func TestRetransmitHeaderCarriesRTCPWordLength(t *testing.T) {
	io := &audioRecordIO{}
	s := New(io, Events{}, nil)
	s.state = StateStreaming
	s.hostIP = "192.168.1.20"
	s.seq = 50
	now := time.Date(2026, 12, 20, 11, 6, 42, 0, time.UTC)
	s.clock = func() time.Time { return now }

	inner := make([]byte, 1448)
	inner[0], inner[1] = 0x80, 0x60
	binary.BigEndian.PutUint16(inner[2:4], 42)
	slot := 42 & (backlogSize - 1)
	s.backlog[slot] = inner
	s.backlogSeq[slot] = 42

	s.onControlDatagram(retransmitRequest(42, 1), raopio.Endpoint{IP: "192.168.1.20", Port: 6001})
	if len(io.control) != 1 {
		t.Fatalf("retransmit responses = %d, want 1", len(io.control))
	}
	resp := io.control[0]
	if len(resp) != 4+len(inner) {
		t.Fatalf("0xD6 len = %d, want %d", len(resp), 4+len(inner))
	}
	if got := binary.BigEndian.Uint16(resp[2:4]); got != uint16(len(inner)/4) {
		t.Fatalf("0xD6 RTCP word length = %d, want %d", got, len(inner)/4)
	}
	if got := binary.BigEndian.Uint16(resp[6:8]); got != 42 {
		t.Fatalf("0xD6 inner RTP seq = %d, want 42", got)
	}
}

func TestDelayedRedundancyLagFitsLatencyBudget(t *testing.T) {
	cases := []struct {
		latencyMS, receiverMS int
		wantLag               int
	}{
		{100, 68, 0},
		{150, 68, 6},
		{200, 68, 12},
		{500, 68, 14},
		{2000, 68, 14},
	}
	for _, c := range cases {
		s := New(&audioRecordIO{}, Events{}, nil)
		s.latencyMS = c.latencyMS
		s.receiverLatencyMS = c.receiverMS
		if got := s.delayedRedundancyLag(); got != c.wantLag {
			t.Fatalf("delayedRedundancyLag(latency=%d, receiver=%d) = %d, want %d",
				c.latencyMS, c.receiverMS, got, c.wantLag)
		}
	}
}

func encodeTXTRecords(entries ...string) []byte {
	var out []byte
	for _, e := range entries {
		out = append(out, byte(len(e)))
		out = append(out, e...)
	}
	return out
}

func TestAWDLUpdateInfoTogglesDelayedRedundancy(t *testing.T) {
	io := &audioRecordIO{}
	s := New(io, Events{}, nil)
	now := time.Date(2026, 12, 20, 11, 6, 45, 0, time.UTC)
	s.clock = func() time.Time { return now }
	s.state = StateStreaming
	s.hostIP = "192.168.1.20"
	s.serverPort = 6000
	s.latencyMS = 200
	s.receiverLatencyMS = 68 // lag = 12 packets (~96 ms)
	s.seq = 100

	withCID, err := crypto.Encode(map[string]any{
		"type": "updateInfo",
		"value": map[string]any{
			"txtAirPlay": encodeTXTRecords("acl=0", "cid=7E:29:2C:64:92:F0", "c=3"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.handleEventRequest("POST /command RTSP/1.0", "application/x-apple-binary-plist", withCID)
	if !s.delayedRedundancyActive(now) {
		t.Fatal("cid= in updateInfo did not enable delayed redundancy")
	}

	// First 12 packets fill the backlog; packets 112..115 also replay 100..103.
	for i := 0; i < 16; i++ {
		s.sendAudioPacket()
	}
	if got := len(io.audio); got != 20 {
		t.Fatalf("wire audio packets = %d, want 20 (16 primary + 4 delayed copies)", got)
	}
	lastWire := io.audio[len(io.audio)-1]
	if got := binary.BigEndian.Uint16(lastWire[2:4]); got != 103 {
		t.Fatalf("last delayed copy seq = %d, want 103", got)
	}

	// Clearing cid= keeps delayed redundancy active through awdlTailGrace, then stops.
	withoutCID, err := crypto.Encode(map[string]any{
		"type": "updateInfo",
		"value": map[string]any{
			"txtAirPlay": encodeTXTRecords("acl=0", "c=3"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.handleEventRequest("POST /command RTSP/1.0", "application/x-apple-binary-plist", withoutCID)
	if !s.delayedRedundancyActive(now.Add(time.Second)) {
		t.Fatal("delayed redundancy turned off before awdlTailGrace elapsed")
	}
	now = now.Add(awdlTailGrace + time.Second)
	if s.delayedRedundancyActive(now) {
		t.Fatal("delayed redundancy stayed active past awdlTailGrace")
	}
	before := len(io.audio)
	s.sendAudioPacket()
	if got := len(io.audio) - before; got != 1 {
		t.Fatalf("packets sent after AWDL cleared = %d, want 1", got)
	}
}

func TestRetransmitBurstTriggersDelayedRedundancy(t *testing.T) {
	io := &audioRecordIO{}
	s := New(io, Events{}, nil)
	now := time.Date(2026, 12, 20, 11, 6, 46, 0, time.UTC)
	s.clock = func() time.Time { return now }
	s.state = StateStreaming
	s.hostIP = "192.168.1.20"
	s.serverPort = 6000
	s.latencyMS = 500
	s.receiverLatencyMS = 68 // lag = 14 packets (~112 ms)
	for seq := uint16(200); seq <= 220; seq++ {
		pkt := make([]byte, 32)
		pkt[0], pkt[1] = 0x80, 0x60
		binary.BigEndian.PutUint16(pkt[2:4], seq)
		slot := int(seq) & (backlogSize - 1)
		s.backlog[slot] = pkt
		s.backlogSeq[slot] = int32(seq)
	}
	s.seq = 221

	receiver := raopio.Endpoint{IP: "192.168.1.20", Port: 6001}
	for seq := uint16(215); seq <= 217; seq++ {
		s.onControlDatagram(retransmitRequest(seq, 1), receiver)
	}
	if !s.delayedRedundancyActive(now) {
		t.Fatal("3-packet 0x55 burst did not arm delayed redundancy")
	}

	s.sendAudioPacket()
	if got := len(io.audio); got != 2 {
		t.Fatalf("wire audio packets during burst hold = %d, want 2", got)
	}
	if got := binary.BigEndian.Uint16(io.audio[0][2:4]); got != 221 {
		t.Fatalf("primary seq = %d, want 221", got)
	}
	if got := binary.BigEndian.Uint16(io.audio[1][2:4]); got != 207 {
		t.Fatalf("delayed copy seq = %d, want 207 (221 - 14)", got)
	}

	now = now.Add(burstRedundancyHold + time.Second)
	before := len(io.audio)
	s.sendAudioPacket()
	if got := len(io.audio) - before; got != 1 {
		t.Fatalf("wire audio packets after burst hold expired = %d, want 1", got)
	}
}
