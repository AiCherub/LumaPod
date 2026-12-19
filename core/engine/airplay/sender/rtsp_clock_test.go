package sender

import (
	"testing"
	"time"

	"lumapod/core/engine/airplay/crypto"
	"lumapod/core/engine/airplay/device"
)

type spyRTSPClock struct {
	localID     uint64
	remoteID    uint64
	activated   bool
	lastRemote  int64
	lastProc    int64
	lastSent    time.Time
	lastRecv    time.Time
	sampleCount int
}

func (c *spyRTSPClock) ClockID() uint64 { return c.localID }
func (c *spyRTSPClock) Ready() bool     { return c.remoteID != 0 && c.sampleCount > 0 }
func (c *spyRTSPClock) Activate()       { c.activated = true }
func (c *spyRTSPClock) Timeline(localUnixNs uint64) (uint64, uint64, bool) {
	if !c.Ready() {
		return 0, 0, false
	}
	return c.remoteID, uint64(c.lastRemote) * 1_000_000, true
}
func (c *spyRTSPClock) ObserveRemoteClockID(clockID uint64) { c.remoteID = clockID }
func (c *spyRTSPClock) ObserveRTSPTimestamp(sentAt, recvAt time.Time, remoteMS, processingMS int64) {
	c.lastSent = sentAt
	c.lastRecv = recvAt
	c.lastRemote = remoteMS
	c.lastProc = processingMS
	c.sampleCount++
}

func TestSenderFeedsRTSPClockObserver(t *testing.T) {
	r := newRig(t, modeTransient, device.AuthHAPTransient, true, nil)
	now := time.Unix(1_797_350_000, 0)
	r.sender.clock = func() time.Time { return now }

	clk := &spyRTSPClock{localID: 0x1122334455667788}
	r.sender.SetPTPClock(clk)
	r.sender.state = StateHandshake
	r.sender.ap2 = &ap2State{sessionUUID: "11111111-2222-3333-4444-555555555555"}
	r.sender.pairStage = pairAP2Session

	const wantRemoteID uint64 = 7558588588159533064
	replyPlist, err := crypto.Encode(map[string]any{
		"eventPort": int64(49800),
		"timingPeerInfo": map[string]any{
			"ClockID": int64(wantRemoteID),
		},
	})
	if err != nil {
		t.Fatalf("encode plist: %v", err)
	}

	sentAt := now
	r.sender.pending = append(r.sender.pending, pendingReq{
		method: "SETUP",
		uri:    "rtsp://127.0.0.1/1",
		cseq:   1,
		http:   true,
		sentAt: sentAt,
	})
	now = sentAt.Add(6 * time.Millisecond)

	raw := "RTSP/1.0 200 OK\r\n" +
		"CSeq: 1\r\n" +
		"X-Apple-RequestReceivedTimestamp: 302500123\r\n" +
		"X-Apple-ProcessingTime: 2\r\n" +
		"Content-Length: " + itoa(len(replyPlist)) + "\r\n\r\n" +
		string(replyPlist)
	r.sender.onRTSPData([]byte(raw))

	if clk.remoteID != wantRemoteID {
		t.Fatalf("ObserveRemoteClockID = %d, want %d", clk.remoteID, wantRemoteID)
	}
	if clk.sampleCount != 1 {
		t.Fatalf("ObserveRTSPTimestamp calls = %d, want 1", clk.sampleCount)
	}
	if clk.lastRemote != 302500123 || clk.lastProc != 2 {
		t.Fatalf("observed remote=%d proc=%d, want 302500123, 2", clk.lastRemote, clk.lastProc)
	}
	if !clk.lastSent.Equal(sentAt) || !clk.lastRecv.Equal(now) {
		t.Fatalf("observed times sent=%v recv=%v, want %v, %v", clk.lastSent, clk.lastRecv, sentAt, now)
	}
	if !clk.Ready() {
		t.Fatal("observer clock not ready after SETUP reply")
	}
}
