// SPDX-License-Identifier: GPL-3.0-only
package ptp

import (
	"math"
	"sync"
	"time"
)

const (
	rtspMaxRTT        = 500 * time.Millisecond
	rtspSteadyMaxRTT  = 40 * time.Millisecond
	rtspLowRTT        = 15 * time.Millisecond
	rtspJumpThreshold = 50_000_000.0 // 50 ms step snaps immediately (e.g. NTP adjustment)
)

// RTSPClock tracks an AirPlay 2 receiver's PTP grandmaster clock without
// binding privileged UDP ports 319/320. It is used as a fallback on unprivileged
// platforms (such as non-root Android) where the OS denies binding ports < 1024.
//
// HomePod's PTP grandmaster runs on mach_continuous_time, and every RTSP reply
// carries the receiver's mach_continuous_time in milliseconds in the
// X-Apple-RequestReceivedTimestamp header (plus X-Apple-ProcessingTime in ms).
// Combining that timestamp with the receiver's timingPeerInfo.ClockID from
// session SETUP lets the sender emit accurate 0xD7 sync packets and track
// crystal drift continuously on every /feedback and /info round-trip.
type RTSPClock struct {
	localClockID uint64

	mu            sync.Mutex
	remoteClockID uint64
	activated     bool
	hasOffset     bool
	offsetNS      float64
	bestNetRTT    time.Duration
	samples       uint64
}

// NewRTSPClock returns a zero-socket receiver clock tracker.
func NewRTSPClock() *RTSPClock {
	return &RTSPClock{
		localClockID: randomClockID(),
	}
}

var _ interface {
	ClockID() uint64
	Ready() bool
	Timeline(localUnixNs uint64) (id uint64, networkNs uint64, ok bool)
	Activate()
	ObserveRemoteClockID(clockID uint64)
	ObserveRTSPTimestamp(sentAt, recvAt time.Time, remoteMS, processingMS int64)
} = (*RTSPClock)(nil)

// ClockID is this sender's advertised local PTP clock identity for session SETUP.
func (c *RTSPClock) ClockID() uint64 { return c.localClockID }

// Activate marks the handshake timing exchange active.
func (c *RTSPClock) Activate() {
	c.mu.Lock()
	c.activated = true
	c.mu.Unlock()
}

// ObserveRemoteClockID records the receiver's PTP grandmaster ClockID from its
// session SETUP reply (timingPeerInfo.ClockID).
func (c *RTSPClock) ObserveRemoteClockID(clockID uint64) {
	if clockID == 0 {
		return
	}
	c.mu.Lock()
	c.remoteClockID = clockID
	c.mu.Unlock()
}

// ObserveRTSPTimestamp updates the receiver-minus-local clock offset from an
// RTSP request/response pair carrying X-Apple-RequestReceivedTimestamp (ms) and
// optional X-Apple-ProcessingTime (ms).
func (c *RTSPClock) ObserveRTSPTimestamp(sentAt, recvAt time.Time, remoteMS, processingMS int64) {
	if remoteMS <= 0 || sentAt.IsZero() || recvAt.IsZero() {
		return
	}
	rtt := recvAt.Sub(sentAt)
	if rtt < 0 || rtt > rtspMaxRTT {
		return
	}
	proc := time.Duration(processingMS) * time.Millisecond
	if proc < 0 {
		proc = 0
	}
	if proc > rtt {
		proc = rtt
	}
	netRTT := rtt - proc

	// Anchor to recvAt's wall-clock reading minus server processing time and
	// half the network round-trip. Add 0.5 ms to remoteMS to center the integer
	// millisecond truncation window.
	localAtRecvNs := recvAt.UnixNano() - int64(proc) - int64(netRTT/2)
	remoteNs := remoteMS*1_000_000 + 500_000
	sampleOffset := float64(remoteNs - localAtRecvNs)

	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.hasOffset {
		c.offsetNS = sampleOffset
		c.bestNetRTT = netRTT
		c.hasOffset = true
		c.samples = 1
		return
	}

	c.samples++

	// During initial handshake calibration, prefer the lowest-RTT observation.
	if !c.activated && c.samples <= 4 {
		if netRTT <= c.bestNetRTT {
			c.bestNetRTT = netRTT
			c.offsetNS = sampleOffset
		} else if netRTT <= c.bestNetRTT+2*time.Millisecond {
			c.offsetNS = 0.5*c.offsetNS + 0.5*sampleOffset
		}
		return
	}

	// Snap immediately if the local wall clock jumped (e.g. phone NTP step).
	if math.Abs(sampleOffset-c.offsetNS) > rtspJumpThreshold {
		c.offsetNS = sampleOffset
		c.bestNetRTT = netRTT
		return
	}

	if netRTT > rtspSteadyMaxRTT {
		return
	}
	alpha := 0.04
	if netRTT <= rtspLowRTT {
		alpha = 0.10
	}
	c.offsetNS += alpha * (sampleOffset - c.offsetNS)
}

// Ready reports whether both the receiver's ClockID and clock offset are known.
func (c *RTSPClock) Ready() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.remoteClockID != 0 && c.hasOffset
}

// Timeline maps a local Unix-nanosecond timestamp onto the receiver's PTP clock.
func (c *RTSPClock) Timeline(localUnixNs uint64) (id uint64, networkNs uint64, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.remoteClockID == 0 || !c.hasOffset {
		return 0, 0, false
	}
	mapped := float64(localUnixNs) + c.offsetNS
	if mapped < 0 || mapped > math.MaxUint64 {
		return 0, 0, false
	}
	return c.remoteClockID, uint64(math.Round(mapped)), true
}

// Stats returns a diagnostic snapshot matching Follower.Stats.
func (c *RTSPClock) Stats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return Stats{
		Ready:       c.remoteClockID != 0 && c.hasOffset,
		ClockID:     c.remoteClockID,
		OffsetNS:    c.offsetNS,
		Exchanges:   c.samples,
		RoundTripNS: float64(c.bestNetRTT),
	}
}
