// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package main

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"lumapod/windows/volume"
)

func TestMenuVolumeChangesWithoutOSD(t *testing.T) {
	var levels []int
	m := volume.NewManager(volume.Callbacks{
		SetHomePodVolume: func(p float64) { levels = append(levels, int(p)) },
		ShowOSD: func(_ string, p int, _ bool) {
			t.Errorf("menu unexpectedly displayed volume overlay at %d", p)
		},
	})
	m.UpdateSession(true, "HomePod", 60, true)
	menu := menuVolumeHooks(m)
	menu.SetVolume(42)
	m.UpdateSession(true, "HomePod", 42, true)
	if menu.ToggleMute() != 0 || menu.ToggleMute() != 42 {
		t.Fatal("menu did not restore the previous volume")
	}
	if !slices.Equal(levels, []int{42, 0, 42}) {
		t.Fatalf("unexpected HomePod volume updates %v", levels)
	}
}

func TestScreenSamplerIntervalAndLifecycle(t *testing.T) {
	if screenSampleInterval != 5*time.Second {
		t.Fatalf("screenSampleInterval = %v, want 5s", screenSampleInterval)
	}

	palettes := [][3]string{
		{"#FF0000", "#00FF00", "#0000FF"},
		{}, // transient capture failure must be skipped
		{"#112233", "#445566", "#778899"},
	}
	var calls atomic.Int32
	applied := make(chan [3]string, 8)

	s := newScreenSampler(35*time.Millisecond, func() [3]string {
		idx := int(calls.Add(1) - 1)
		if idx < len(palettes) {
			return palettes[idx]
		}
		return palettes[len(palettes)-1]
	}, func(c [3]string) {
		applied <- c
	})
	s.Start()
	defer s.Stop()

	// Inactive sampler must not capture.
	time.Sleep(60 * time.Millisecond)
	if calls.Load() != 0 {
		t.Fatalf("inactive sampler sampled %d times", calls.Load())
	}

	// Activating triggers an immediate sample, then periodic samples.
	s.SetActive(true)
	// Repeated SetActive(true) (as emitted by OnChange) must not reset the cadence.
	s.SetActive(true)
	select {
	case got := <-applied:
		if got != palettes[0] {
			t.Fatalf("first sample = %v, want %v", got, palettes[0])
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("timed out waiting for immediate screen sample")
	}
	select {
	case got := <-applied:
		if got != palettes[2] {
			t.Fatalf("subsequent sample = %v, want %v", got, palettes[2])
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("timed out waiting for periodic screen sample")
	}

	// Deactivating stops sampling.
	s.SetActive(false)
	time.Sleep(30 * time.Millisecond)
	before := calls.Load()
	time.Sleep(100 * time.Millisecond)
	if calls.Load() != before {
		t.Fatalf("sampler continued after deactivation: %d -> %d", before, calls.Load())
	}
}
