// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package volume

import (
	"runtime"
	"testing"
)

func TestReadDefaultEndpointVolume(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	balance, err := comInit()
	if err != nil {
		t.Fatalf("comInit: %v", err)
	}
	defer balance()

	scalar, muted, err := readDefaultEndpointState()
	if err != nil {
		t.Logf("no default audio endpoint in this session (%v); skipping live check", err)
		return
	}
	step, count, err := readDefaultVolumeSteps()
	if err != nil {
		t.Fatalf("readDefaultVolumeSteps: %v", err)
	}
	t.Logf("live endpoint volume: scalar=%.2f muted=%v step=%d/%d", scalar, muted, step, count)
}

func TestVolumeKeysAndMuteOSD(t *testing.T) {
	var levels []int
	var displayed []int
	m := NewManager(Callbacks{
		SetHomePodVolume: func(p float64) { levels = append(levels, int(p)) },
		ShowOSD: func(name string, p int, muted bool) {
			if name != "HomePod" || muted != (p == 0) {
				t.Fatal("unexpected OSD state")
			}
			displayed = append(displayed, p)
		},
	})
	// Do not start the hardware hook or the Windows endpoint poller.
	m.UpdateSession(true, "HomePod", 4, true)
	m.handleVolumeKey(vkVolumeDown)
	m.handleVolumeKey(vkVolumeMute)
	m.handleVolumeKey(vkVolumeMute)
	m.UpdateSession(false, "", 0, false)
	m.NotifyAppVolumeChange(70, true)
	for _, events := range [][]int{levels, displayed} {
		if len(events) != 3 || events[0] != 2 || events[1] != 0 || events[2] != 2 {
			t.Fatalf("events %v", events)
		}
	}
}
