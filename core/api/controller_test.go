// SPDX-License-Identifier: GPL-3.0-only
package api

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"lumapod/core/engine/airplay/sender"
	"lumapod/core/engine/discovery"
	"lumapod/core/engine/engine"
)

func TestPresetsAndHex(t *testing.T) {
	presets := Presets()
	if len(presets) != 16 {
		t.Fatalf("expected 16 presets, got %d", len(presets))
	}
	for _, p := range presets {
		if _, err := ParsePalette(p.Colors); err != nil {
			t.Fatalf("preset %s has invalid colors: %v", p.ID, err)
		}
	}
	got, err := NormalizeHex(" #a1b2c3 ")
	if err != nil || got != "#A1B2C3" {
		t.Fatalf("NormalizeHex = (%q, %v), want (#A1B2C3, nil)", got, err)
	}
}

func TestControllerManualDeviceAndLightModes(t *testing.T) {
	dir := t.TempDir()
	ctrl, err := NewController(Options{DataDir: dir, SenderName: "Test LumaPod"})
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	if err := ctrl.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer ctrl.Stop()

	// Reject invalid IP/host.
	if err := ctrl.AddManualDevice("http://192.168.1.50", "Bad", 0, ""); err == nil {
		t.Fatalf("expected validation error for URL with scheme")
	}

	// Add manual HomePod (default port 7000).
	if err := ctrl.AddManualDevice("192.168.1.88", "书房 HomePod", 0, ""); err != nil {
		t.Fatalf("AddManualDevice: %v", err)
	}

	var manualID string
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		snap := ctrl.Snapshot()
		for _, d := range snap.Devices {
			if d.Manual && d.Host == "192.168.1.88" {
				manualID = d.ID
				if d.Port != 7000 || d.Name != "书房 HomePod" || !d.Online {
					t.Fatalf("unexpected manual device view: %+v", d)
				}
				break
			}
		}
		if manualID != "" {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if manualID == "" {
		t.Fatalf("manual device never appeared in snapshot")
	}

	// Switch preset and custom color.
	if err := ctrl.SelectPreset("sunset"); err != nil {
		t.Fatalf("SelectPreset: %v", err)
	}
	if snap := ctrl.Snapshot(); snap.LightMode != LightModePreset || snap.PresetID != "sunset" {
		t.Fatalf("unexpected preset state: %+v", snap)
	}
	if err := ctrl.SetCustomColorAt(1, "#112233"); err != nil {
		t.Fatalf("SetCustomColorAt: %v", err)
	}
	if snap := ctrl.Snapshot(); snap.LightMode != LightModeCustomColor || snap.Colors[1] != "#112233" {
		t.Fatalf("unexpected custom color state: %+v", snap)
	}

	// Import custom PNG image.
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 4), G: uint8(y * 4), B: 180, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	if err := ctrl.ImportCustomImageBytes("test.png", buf.Bytes()); err != nil {
		t.Fatalf("ImportCustomImageBytes: %v", err)
	}
	snap := ctrl.Snapshot()
	if snap.LightMode != LightModeCustomImage || !snap.HasCustomImage || snap.CustomImageName != "test.png" {
		t.Fatalf("unexpected custom image state: %+v", snap)
	}

	// Remove manual device.
	if err := ctrl.RemoveManualDevice(manualID); err != nil {
		t.Fatalf("RemoveManualDevice: %v", err)
	}
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		found := false
		for _, d := range ctrl.Snapshot().Devices {
			if d.ID == manualID {
				found = true
			}
		}
		if !found {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	for _, d := range ctrl.Snapshot().Devices {
		if d.ID == manualID {
			t.Fatalf("manual device was not removed")
		}
	}
}

func TestControllerManualAndDiscoveredSameIPDeduplicateAndAutoName(t *testing.T) {
	dir := t.TempDir()
	ctrl, err := NewController(Options{DataDir: dir, SenderName: "Test LumaPod"})
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	if err := ctrl.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer ctrl.Stop()

	// 1. Add manual IP without entering a device name.
	if err := ctrl.AddManualDevice("192.0.2.88", "", 7000, ""); err != nil {
		t.Fatalf("AddManualDevice: %v", err)
	}

	// 2. Feed an auto-discovered HomePod advertisement for the exact same IP.
	ctrl.ObserveExternalDevices([]discovery.BonjourRecord{
		{
			Name:    "卧室 HomePod",
			Service: "_airplay._tcp",
			Host:    "192.0.2.88",
			Port:    7000,
			TXT: []string{
				"deviceid=AA:BB:CC:DD:EE:88",
				"model=AudioAccessory5,1",
				"osvers=27.3",
				"features=0x4A7FCA00,0x3C354BD0",
			},
		},
	})

	deadline := time.Now().Add(3 * time.Second)
	var matched []DeviceView
	for time.Now().Before(deadline) {
		snap := ctrl.Snapshot()
		matched = matched[:0]
		for _, d := range snap.Devices {
			if d.Host == "192.0.2.88" {
				matched = append(matched, d)
			}
		}
		if len(matched) == 1 && matched[0].Name == "卧室 HomePod" && matched[0].Model == "HomePod mini" {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if len(matched) != 1 {
		t.Fatalf("expected 1 device at 192.0.2.88, got %d: %+v", len(matched), matched)
	}
	if matched[0].Name != "卧室 HomePod" || !matched[0].Manual || matched[0].Model != "HomePod mini" || matched[0].Firmware != "27.3" {
		t.Fatalf("unexpected merged DeviceView: %+v", matched[0])
	}

	// 3. Re-adding the same IP with an explicit custom name keeps the custom name and still shows only 1 device.
	if err := ctrl.AddManualDevice("192.0.2.88", "自定义音箱", 7000, ""); err != nil {
		t.Fatalf("AddManualDevice custom: %v", err)
	}
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		snap := ctrl.Snapshot()
		matched = matched[:0]
		for _, d := range snap.Devices {
			if d.Host == "192.0.2.88" {
				matched = append(matched, d)
			}
		}
		if len(matched) == 1 && matched[0].Name == "自定义音箱" {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if len(matched) != 1 || matched[0].Name != "自定义音箱" {
		t.Fatalf("expected 1 device named 自定义音箱, got %+v", matched)
	}
}

func TestControllerLatencyPersistenceAndStutterAlerts(t *testing.T) {
	dir := t.TempDir()
	ctrl, err := NewController(Options{DataDir: dir, SenderName: "Test LumaPod"})
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	ctrl.nowFn = func() time.Time { return now }

	if snap := ctrl.Snapshot(); snap.LatencyMode != LatencyLow || snap.LatencyMS != LatencyLowMS {
		t.Fatalf("default latency = %q/%d, want low/200", snap.LatencyMode, snap.LatencyMS)
	}

	if err := ctrl.SetLatency(LatencyBalanced, 0); err != nil {
		t.Fatalf("SetLatency balanced: %v", err)
	}
	if snap := ctrl.Snapshot(); snap.LatencyMode != LatencyBalanced || snap.LatencyMS != LatencyBalancedMS {
		t.Fatalf("balanced latency = %q/%d, want balanced/500", snap.LatencyMode, snap.LatencyMS)
	}

	if err := ctrl.ExecuteJSON(`{"action":"setLatency","latencyMode":"custom","latencyMs":850}`); err != nil {
		t.Fatalf("ExecuteJSON setLatency custom: %v", err)
	}
	if snap := ctrl.Snapshot(); snap.LatencyMode != LatencyCustom || snap.LatencyMS != 850 || snap.LatencyCustomMS != 850 {
		t.Fatalf("custom latency = %+v", snap)
	}
	if err := ctrl.SetLatency(LatencyCustom, 5); err == nil {
		t.Fatal("expected error for latency below 20 ms")
	}
	if err := ctrl.SetLatency("bogus", 0); err == nil {
		t.Fatal("expected error for unknown latency mode")
	}

	// Verify persistence across restarts.
	reloaded, err := NewController(Options{DataDir: dir})
	if err != nil {
		t.Fatalf("reload NewController: %v", err)
	}
	if snap := reloaded.Snapshot(); snap.LatencyMode != LatencyCustom || snap.LatencyMS != 850 || snap.LatencyCustomMS != 850 {
		t.Fatalf("persisted latency = %+v", snap)
	}

	// Stutter alert triggers when streaming with late retransmits and latency < 2000 ms.
	if !ctrl.Snapshot().StutterNotify {
		t.Fatal("StutterNotify should default to true")
	}
	streamingSnap := engine.Snapshot{
		State: sender.StateStreaming,
		Diagnostics: engine.Diagnostics{
			SessionUptime:         10 * time.Second,
			RecentLateRetransmits: 2,
		},
	}
	ctrl.onEngineSnapshot(streamingSnap)
	if got := ctrl.Snapshot().StutterAlertSeq; got != 1 {
		t.Fatalf("StutterAlertSeq = %d, want 1", got)
	}

	// Disabling StutterNotify suppresses alerts and persists.
	if err := ctrl.ExecuteJSON(`{"action":"stutterNotify","enabled":false}`); err != nil {
		t.Fatalf("ExecuteJSON stutterNotify false: %v", err)
	}
	now = now.Add(stutterAlertCooldown)
	ctrl.onEngineSnapshot(streamingSnap)
	if got := ctrl.Snapshot(); got.StutterNotify || got.StutterAlertSeq != 1 {
		t.Fatalf("disabled StutterNotify still alerted: %+v", got)
	}
	if err := ctrl.SetStutterNotify(true); err != nil {
		t.Fatalf("SetStutterNotify true: %v", err)
	}

	// After re-enabling, alert triggers again immediately.
	ctrl.onEngineSnapshot(streamingSnap)
	if got := ctrl.Snapshot().StutterAlertSeq; got != 2 {
		t.Fatalf("re-enabled StutterAlertSeq = %d, want 2", got)
	}

	// Cooldown suppresses immediate repeat.
	now = now.Add(time.Minute)
	ctrl.onEngineSnapshot(streamingSnap)
	if got := ctrl.Snapshot().StutterAlertSeq; got != 2 {
		t.Fatalf("cooldown failed, StutterAlertSeq = %d, want 2", got)
	}

	// After cooldown elapses, alert triggers again.
	now = now.Add(stutterAlertCooldown)
	ctrl.onEngineSnapshot(streamingSnap)
	if got := ctrl.Snapshot().StutterAlertSeq; got != 3 {
		t.Fatalf("post-cooldown StutterAlertSeq = %d, want 3", got)
	}

	// At max latency (stable / 2000 ms), stutter alert is suppressed because no higher latency exists.
	if err := ctrl.SetLatency(LatencyStable, 0); err != nil {
		t.Fatalf("SetLatency stable: %v", err)
	}
	now = now.Add(stutterAlertCooldown)
	ctrl.onEngineSnapshot(streamingSnap)
	if got := ctrl.Snapshot().StutterAlertSeq; got != 3 {
		t.Fatalf("max latency should suppress alert, StutterAlertSeq = %d, want 3", got)
	}
}
