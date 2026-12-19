// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package osd

import (
	"image/color"
	"runtime"
	"testing"

	"lumapod/windows/internal/fluent"
)

func TestBuildOSDBitmap(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for _, light := range []bool{false, true} {
		for _, scale := range []float64{1, 1.25, 1.5, 2} {
			for _, tc := range []struct {
				pct                int
				muted, transparent bool
			}{{0, false, true}, {64, false, true}, {100, false, false}, {75, true, false}} {
				theme := fluent.Palette(light)
				theme.Transparent = tc.transparent
				img, card := buildOSDBitmap(osdPayload{percent: tc.pct, muted: tc.muted}, scale, theme)
				if img == nil || card.Empty() || !card.In(img.Bounds()) {
					t.Fatal("empty volume bitmap")
				}
				if a := img.RGBAAt(card.Min.X+img.Px(10), card.Min.Y+img.Px(6)).A; a == 0 || (a < 255) != tc.transparent {
					t.Fatalf("panel alpha %d with transparency %v", a, tc.transparent)
				}
				if img.RGBAAt(0, 0).A != 0 {
					t.Fatal("shadow clipped at bitmap corner")
				}
				for _, x := range []int{80, 165} {
					want := theme.Rail
					if !tc.muted && (tc.pct == 100 || (tc.pct == 64 && x == 80)) {
						want = theme.Accent
					}
					got := img.RGBAAt(card.Min.X+img.Px(float64(x)), (card.Min.Y+card.Max.Y)/2)
					if got != color.RGBAModel.Convert(want) {
						t.Fatalf("track at %d for %+v: %v, want %v", x, tc, got, want)
					}
				}
				img.Close()
			}
		}
	}
}
