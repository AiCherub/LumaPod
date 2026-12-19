// SPDX-License-Identifier: GPL-3.0-only
package ptp

import (
	"math"
	"testing"
	"time"
)

func TestRTSPClockReadinessAndTimeline(t *testing.T) {
	c := NewRTSPClock()
	if c.ClockID() == 0 {
		t.Fatal("local ClockID is zero")
	}
	if c.Ready() {
		t.Fatal("ready before clockID and timestamp")
	}
	if _, _, ok := c.Timeline(uint64(time.Now().UnixNano())); ok {
		t.Fatal("Timeline succeeded before ready")
	}

	const remClockID uint64 = 7558588588159533064
	c.ObserveRemoteClockID(remClockID)
	if c.Ready() {
		t.Fatal("ready before timestamp sample")
	}

	// Simulate HomePod uptime 302_000_000 ms while local wall clock is t0.
	t0 := time.Unix(1_797_350_000, 0)
	// RTT = 6 ms, processing = 2 ms -> netRTT = 4 ms -> recv happened 4 ms before t1.
	t1 := t0.Add(6 * time.Millisecond)
	c.ObserveRTSPTimestamp(t0, t1, 302_000_000, 2)

	if !c.Ready() {
		t.Fatal("not ready after ClockID and timestamp")
	}

	// At t0 + 2ms (when HomePod received the request), timeline should be ~302_000_000.5 ms.
	gotID, gotNet, ok := c.Timeline(uint64(t0.Add(2 * time.Millisecond).UnixNano()))
	if !ok {
		t.Fatal("Timeline failed after ready")
	}
	if gotID != remClockID {
		t.Fatalf("Timeline id = %d, want %d", gotID, remClockID)
	}
	wantNet := uint64(302_000_000_500_000)
	diff := math.Abs(float64(int64(gotNet) - int64(wantNet)))
	if diff > 10_000 {
		t.Fatalf("Timeline networkNs = %d, want %d (diff %.0f ns)", gotNet, wantNet, diff)
	}
}

func TestRTSPClockTracksDriftAndRejectsSpike(t *testing.T) {
	c := NewRTSPClock()
	c.ObserveRemoteClockID(0x123456789abcdef0)
	c.Activate()

	base := time.Unix(1_797_350_000, 0)
	// Seed 4 good samples with RTT 4ms, proc 0ms.
	for i := 0; i < 4; i++ {
		s := base.Add(time.Duration(i) * time.Second)
		c.ObserveRTSPTimestamp(s, s.Add(4*time.Millisecond), 100_000+int64(i)*1000, 0)
	}
	before := c.Stats().OffsetNS

	// High-RTT spike (120 ms) with 25 ms skewed timestamp must be ignored.
	sSpike := base.Add(5 * time.Second)
	c.ObserveRTSPTimestamp(sSpike, sSpike.Add(120*time.Millisecond), 105_025, 0)
	if after := c.Stats().OffsetNS; after != before {
		t.Fatalf("high-RTT spike moved offset from %.0f to %.0f", before, after)
	}

	// Wall-clock step > 50 ms snaps immediately.
	sStep := base.Add(10 * time.Second)
	c.ObserveRTSPTimestamp(sStep, sStep.Add(4*time.Millisecond), 110_200, 0)
	afterStep := c.Stats().OffsetNS
	if math.Abs((afterStep-before)-200_000_000) > 2_000_000 {
		t.Fatalf("wall-clock jump did not snap: delta=%.0f ns, want ~200ms", afterStep-before)
	}
}
