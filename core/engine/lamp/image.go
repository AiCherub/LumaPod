// SPDX-License-Identifier: GPL-3.0-only
package lamp

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// NormalizeImage decodes a JPEG, PNG, GIF, BMP, or WebP image, downscales it
// if larger than Size (600px) on either side, encodes it as JPEG for HomePod
// Sound Glow, and extracts the three representative preview hex colors.
func NormalizeImage(raw []byte) (jpegBytes []byte, hexColors [3]string, err error) {
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, hexColors, fmt.Errorf("lamp: decode image: %w", err)
	}
	b := src.Bounds()
	if b.Empty() {
		return nil, hexColors, fmt.Errorf("lamp: empty image")
	}

	target := src
	w, h := b.Dx(), b.Dy()
	if w > Size || h > Size {
		var nw, nh int
		if w >= h {
			nw = Size
			nh = max(1, h*Size/w)
		} else {
			nh = Size
			nw = max(1, w*Size/h)
		}
		dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
		draw.BiLinear.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)
		target = dst
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, target, &jpeg.Options{Quality: Quality}); err != nil {
		return nil, hexColors, fmt.Errorf("lamp: encode jpeg: %w", err)
	}

	if preset, ok := CoverPreset(target); ok {
		for i, c := range preset.Colors {
			hexColors[i] = FormatHex(c)
		}
	} else if def, ok := ByID(DefaultID); ok {
		for i, c := range def.Colors {
			hexColors[i] = FormatHex(c)
		}
	}
	return buf.Bytes(), hexColors, nil
}

// ExtractHexColors extracts the 3 Sound Glow preview hex colors from any supported image bytes.
func ExtractHexColors(raw []byte) ([3]string, bool) {
	var out [3]string
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return out, false
	}
	preset, ok := CoverPreset(img)
	if !ok {
		return out, false
	}
	for i, c := range preset.Colors {
		out[i] = FormatHex(c)
	}
	return out, true
}

// FormatHex formats an RGBA color as uppercase #RRGGBB.
func FormatHex(c color.RGBA) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}
