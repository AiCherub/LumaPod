// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"lumapod/core/api"
	"lumapod/core/engine/lamp"
)

func TestDecodePCMLE(t *testing.T) {
	// 2 stereo frames = 4 int16 samples: [100, -100, 0, 2] + 2 trailing unaligned bytes
	raw := []byte{
		0x64, 0x00, // 100
		0x9c, 0xff, // -100
		0x00, 0x00, // 0
		0x02, 0x00, // 2
		0xaa, 0xbb, // partial frame ignored
	}
	samples, sig := decodePCMLE(raw, nil)
	if len(samples) != 4 {
		t.Fatalf("expected 4 samples, got %d", len(samples))
	}
	if !sig {
		t.Fatal("expected signal detected")
	}
	if samples[0] != 100 || samples[1] != -100 || samples[2] != 0 || samples[3] != 2 {
		t.Fatalf("unexpected samples: %v", samples)
	}

	silent := make([]byte, 16)
	_, sig = decodePCMLE(silent, nil)
	if sig {
		t.Fatal("silent buffer reported signal")
	}
}

func TestTailLogFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "connection.log")
	content := strings.Join([]string{"line1", "line2", "line3", "line4", "line5"}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := tailLogFile(path, 3)
	if err != nil {
		t.Fatal(err)
	}
	if got != "line3\nline4\nline5" {
		t.Fatalf("unexpected tail: %q", got)
	}
}

func TestDispatchLightAndScreenCommands(t *testing.T) {
	dir := t.TempDir()
	ctrl, err := api.NewController(api.Options{DataDir: dir, SenderName: "Test Android"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := dispatchCommand(ctrl, inboundMsg{Action: "preset", PresetID: "sunset"}, nil); err != nil {
		t.Fatal(err)
	}
	if snap := ctrl.Snapshot(); snap.PresetID != "sunset" || snap.LightMode != api.LightModePreset {
		t.Fatalf("unexpected preset snapshot: %+v", snap)
	}

	if _, err := dispatchCommand(ctrl, inboundMsg{Action: "customColors", Colors: [3]string{"#112233", "#445566", "#778899"}}, nil); err != nil {
		t.Fatal(err)
	}
	if snap := ctrl.Snapshot(); snap.LightMode != api.LightModeCustomColor || snap.Colors[0] != "#112233" {
		t.Fatalf("unexpected custom colors snapshot: %+v", snap)
	}

	var samples atomic.Uint64
	rgb := make([]byte, lamp.ScreenWidth*lamp.ScreenHeight*3)
	for i := 0; i < len(rgb); i += 3 {
		rgb[i] = 220
		rgb[i+1] = 80
		rgb[i+2] = 160
	}
	if _, err := dispatchCommand(ctrl, inboundMsg{Action: "screenFrame", ScreenRGB: rgb}, &samples); err != nil {
		t.Fatal(err)
	}
	if samples.Load() != 1 {
		t.Fatalf("expected screenSamples=1, got %d", samples.Load())
	}

	if _, err := dispatchCommand(ctrl, inboundMsg{Action: "setLatency", LatencyMode: api.LatencyBalanced}, nil); err != nil {
		t.Fatalf("setLatency balanced: %v", err)
	}
	if snap := ctrl.Snapshot(); snap.LatencyMode != api.LatencyBalanced || snap.LatencyMS != api.LatencyBalancedMS {
		t.Fatalf("unexpected balanced latency snapshot: %+v", snap)
	}
	if _, err := dispatchCommand(ctrl, inboundMsg{Action: "setLatency", LatencyMode: api.LatencyCustom, LatencyMS: 900}, nil); err != nil {
		t.Fatalf("setLatency custom: %v", err)
	}
	if snap := ctrl.Snapshot(); snap.LatencyMode != api.LatencyCustom || snap.LatencyMS != 900 || snap.LatencyCustomMS != 900 {
		t.Fatalf("unexpected custom latency snapshot: %+v", snap)
	}
	if _, err := dispatchCommand(ctrl, inboundMsg{Action: "setLatency", LatencyMode: api.LatencyCustom, LatencyMS: 5}, nil); err == nil {
		t.Fatal("expected error for invalid latency")
	}
	if _, err := dispatchCommand(ctrl, inboundMsg{Action: "stutterNotify", Enabled: false}, nil); err != nil {
		t.Fatalf("stutterNotify false: %v", err)
	}
	if ctrl.Snapshot().StutterNotify {
		t.Fatal("expected StutterNotify=false")
	}
}
