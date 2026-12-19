// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package tray

import (
	"testing"

	"lumapod/core/api"
)

func TestWaveformIconCreation(t *testing.T) {
	palettes := [][3]string{
		{"#9A75FF", "#E98BDD", "#6FBBFF"},
		{"#F47C60", "#FFC26E", "#D65085"},
		{"#050505", "#FFFFFF", "#31C9B2"},
	}
	for _, size := range []int{16, 20, 24, 28, 32} {
		for _, st := range []iconState{iconIdle, iconConnecting, iconConnected} {
			for _, light := range []bool{false, true} {
				for _, p := range palettes {
					for _, off := range []bool{false, true} {
						hIcon := createWaveformIcon(st, size, light, p, off)
						if hIcon == 0 {
							t.Fatalf("createWaveformIcon(state=%d, size=%d, light=%v, off=%v) returned 0", st, size, light, off)
						}
						procDestroyIcon.Call(hIcon)
					}
				}
			}
		}
	}

}

func TestActiveLampAppearance(t *testing.T) {
	base := [3]string{"#9A75FF", "#E98BDD", "#6FBBFF"}
	album := [3]string{"#FF5500", "#FFAA00", "#0088FF"}
	imgCols := [3]string{"#11AA44", "#22CC88", "#005533"}

	cols, off := activeLampAppearance(api.Snapshot{LightMode: api.LightModeOff, Colors: base})
	if !off {
		t.Fatalf("expected off=true for LightModeOff")
	}
	_ = cols

	cols, off = activeLampAppearance(api.Snapshot{
		LightMode: api.LightModeAlbum,
		Colors:    base,
		Track:     &api.TrackInfo{HasArtwork: true, Colors: album},
	})
	if off || cols != album {
		t.Fatalf("album mode = (%v, %v), want (%v, false)", cols, off, album)
	}

	fallback := api.Snapshot{LightMode: api.LightModeAlbum, Colors: base, ScreenColors: &imgCols}
	if cols, off = activeLampAppearance(fallback); off || cols != imgCols {
		t.Fatal("album preview did not follow desktop colors")
	}
	fallback.Track = &api.TrackInfo{HasArtwork: true, Colors: album}
	if cols, off = activeLampAppearance(fallback); off || cols != album {
		t.Fatal("album preview did not reclaim priority")
	}

	cols, off = activeLampAppearance(api.Snapshot{
		LightMode:    api.LightModeScreen,
		Colors:       base,
		ScreenColors: &imgCols,
	})
	if off || cols != imgCols {
		t.Fatalf("screen mode = (%v, %v), want (%v, false)", cols, off, imgCols)
	}
	cols, off = activeLampAppearance(api.Snapshot{
		LightMode: api.LightModeScreen,
		Colors:    base,
	})
	if off || cols != base {
		t.Fatalf("screen mode without sample = (%v, %v), want (%v, false)", cols, off, base)
	}

	cols, off = activeLampAppearance(api.Snapshot{
		LightMode:         api.LightModeCustomImage,
		Colors:            base,
		HasCustomImage:    true,
		CustomImageColors: imgCols,
	})
	if off || cols != imgCols {
		t.Fatalf("custom image mode = (%v, %v), want (%v, false)", cols, off, imgCols)
	}
}
