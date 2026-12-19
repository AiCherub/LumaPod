// SPDX-License-Identifier: GPL-3.0-only
package api

import (
	"path/filepath"
	"testing"

	"lumapod/core/engine/airplay/creds"
	"lumapod/core/engine/airplay/sender"
	"lumapod/core/engine/engine"
	"lumapod/core/engine/lamp"
	"lumapod/core/engine/receivers"
	"lumapod/core/engine/settings"
)

func TestAlbumScreenFallback(t *testing.T) {
	dir := t.TempDir()
	c, err := NewController(Options{DataDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	// Use an unstarted engine's command queue; no discovery or receiver needed.
	c.eng = engine.NewWithReceivers(settings.NewStoreAt(filepath.Join(dir, "settings.json")),
		creds.NewStoreAt(filepath.Join(dir, "credentials.dat")),
		receivers.NewStoreAt(filepath.Join(dir, "receivers.json")), nil, nil)
	defer c.eng.Stop()
	// Snapshot() would replace the simulated connection with the engine's idle state.
	snapshot := func() Snapshot {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.buildSnapshotLocked()
	}
	saved := snapshot().Colors
	screen := [3]string{"#FF0000", "#00FF00", "#0000FF"}
	check := func(active bool) {
		t.Helper()
		snap := snapshot()
		if (snap.ScreenColors != nil) != active || (active && *snap.ScreenColors != screen) || snap.Colors != saved {
			t.Fatalf("screen active=%t, snapshot=%+v", active, snap)
		}
	}
	c.UpdateAlbumFallback(screen)
	check(false)
	stream := engine.Snapshot{State: sender.StateStreaming}
	c.onEngineSnapshot(stream)
	c.UpdateAlbumFallback(screen)
	check(true)
	c.UpdateMediaTrack("Song", "Artist", "", "QQ 音乐", []byte("broken"), "")
	check(true)
	c.UpdateAlbumFallback([3]string{})
	check(false)
	c.UpdateAlbumFallback(screen)
	check(true)
	art, err := lamp.JPEG(lamp.DefaultID)
	if err != nil {
		t.Fatal(err)
	}
	c.UpdateMediaTrack("Song", "Artist", "", "QQ 音乐", art, "image/jpeg")
	c.UpdateAlbumFallback(screen) // late sample
	check(false)
	if !snapshot().Track.HasArtwork {
		t.Fatal("screen overrode album cover")
	}
	c.ClearMediaTrack()
	check(false)
	c.UpdateAlbumFallback(screen)
	check(true)
	for _, s := range []engine.Snapshot{
		{State: sender.StateStreaming, TakenOver: true},
		{State: sender.StateStreaming, Reconnecting: true},
		{State: sender.StateIdle},
	} {
		c.onEngineSnapshot(s)
		c.UpdateAlbumFallback(screen)
		check(false)
	}
	c.onEngineSnapshot(stream)
	for _, mode := range []LightMode{LightModeOff, LightModePreset, LightModeCustomColor, LightModeScreen} {
		if err := c.SetLightMode(mode); err != nil {
			t.Fatal(err)
		}
		c.UpdateAlbumFallback(screen)
		check(false)
	}
}

func TestScreenModeLifecycle(t *testing.T) {
	dir := t.TempDir()
	c, err := NewController(Options{DataDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	c.eng = engine.NewWithReceivers(settings.NewStoreAt(filepath.Join(dir, "settings.json")),
		creds.NewStoreAt(filepath.Join(dir, "credentials.dat")),
		receivers.NewStoreAt(filepath.Join(dir, "receivers.json")), nil, nil)
	defer c.eng.Stop()
	snapshot := func() Snapshot {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.buildSnapshotLocked()
	}
	if err := c.SetLightMode(LightModeScreen); err != nil {
		t.Fatal(err)
	}
	saved := snapshot().Colors
	screen := [3]string{"#112233", "#445566", "#778899"}
	check := func(active bool) {
		t.Helper()
		snap := snapshot()
		if (snap.ScreenColors != nil) != active || (active && *snap.ScreenColors != screen) || snap.Colors != saved {
			t.Fatalf("screen active=%t, snapshot=%+v", active, snap)
		}
	}
	// Disconnected samples must be ignored.
	c.UpdateScreenColors(screen)
	check(false)

	stream := engine.Snapshot{State: sender.StateStreaming}
	c.onEngineSnapshot(stream)
	c.UpdateScreenColors(screen)
	check(true)

	// Invalid/empty samples retain the current screen palette.
	c.UpdateScreenColors([3]string{})
	check(true)

	// Disconnecting, reconnecting, or takeover clears transient screen colors.
	for _, s := range []engine.Snapshot{
		{State: sender.StateStreaming, TakenOver: true},
		{State: sender.StateStreaming, Reconnecting: true},
		{State: sender.StateIdle},
	} {
		c.onEngineSnapshot(stream)
		c.UpdateScreenColors(screen)
		check(true)
		c.onEngineSnapshot(s)
		check(false)
		c.UpdateScreenColors(screen)
		check(false)
	}
}
