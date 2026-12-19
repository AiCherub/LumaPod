// SPDX-License-Identifier: GPL-3.0-only
package lamp

import (
	"image"
	"image/color"
)

const ScreenWidth, ScreenHeight = 64, 36

// ScreenPalette samples the entire 64x36 RGB24 frame, including its edges
// and dark areas, on the Lab color extractor's square grid.
func ScreenPalette(rgb []byte) ([3]string, bool) {
	var colors [3]string
	const width, height = ScreenWidth, ScreenHeight
	if len(rgb) != width*height*3 {
		return colors, false
	}
	const side = 24
	samples := image.NewRGBA(image.Rect(0, 0, side, side))
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			sx, sy := (2*x+1)*width/(side*2), (2*y+1)*height/(side*2)
			i := (sy*width + sx) * 3
			r, g, b := rgb[i], rgb[i+1], rgb[i+2]
			// Keep near-black/limited-range video black as true #000000 so
			// CoverPreset's dark-cluster lift does not brighten black frames to gray.
			if max(r, g, b) < 16 {
				r, g, b = 0, 0, 0
			}
			samples.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	palette, ok := CoverPreset(samples)
	if !ok {
		return colors, false
	}
	// CoverPreset pads missing clusters with generic cover colors. A single
	// color scene should stay that color. Give the dominant hue the first slot.
	weights := palette.Weights
	for i := range colors {
		strongest := 0
		for j := range weights {
			if weights[j] > weights[strongest] {
				strongest = j
			}
		}
		if weights[strongest] < 0.035 {
			colors[i] = colors[0]
			continue
		}
		colors[i] = FormatHex(palette.Colors[strongest])
		weights[strongest] = 0
	}
	return colors, true
}
