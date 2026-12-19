// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package tray

import (
	"image"
	"image/color"
	"math"
	"unsafe"

	"lumapod/core/api"
)

type iconState int

const (
	iconIdle iconState = iota
	iconConnecting
	iconConnected
)

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type bitmapV5Header struct {
	bV5Size          uint32
	bV5Width         int32
	bV5Height        int32
	bV5Planes        uint16
	bV5BitCount      uint16
	bV5Compression   uint32
	bV5SizeImage     uint32
	bV5XPelsPerMeter int32
	bV5YPelsPerMeter int32
	bV5ClrUsed       uint32
	bV5ClrImportant  uint32
	bV5RedMask       uint32
	bV5GreenMask     uint32
	bV5BlueMask      uint32
	bV5AlphaMask     uint32
	bV5CSType        uint32
	bV5Endpoints     [9]int32
	bV5GammaRed      uint32
	bV5GammaGreen    uint32
	bV5GammaBlue     uint32
	bV5Intent        uint32
	bV5ProfileData   uint32
	bV5ProfileSize   uint32
	bV5Reserved      uint32
}

type iconInfo struct {
	fIcon    uint32
	xHotspot uint32
	yHotspot uint32
	hbmMask  uintptr
	hbmColor uintptr
}

const (
	biRGB       = 0
	biBitfields = 3
	dibRGBCols  = 0
)

// createWaveformIcon renders a crisp, pixel-grid-aligned 4-bar waveform tray
// icon at the exact native taskbar pixel size (16, 20, 24, 28, 32px) so
// Windows never downscales or blurs vertical strokes.
// When state == iconConnected, lampColors reflects the active ambient-light
// palette (or dimmed neutral when lampOff is true).
func createWaveformIcon(state iconState, size int, lightTaskbar bool, lampColors [3]string, lampOff bool) uintptr {
	if size < 16 {
		size = 16
	}
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	// Choose integer pixel widths and gaps per native DPI icon size so every
	// bar's vertical edges land on exact pixel boundaries, matching Windows 11
	// Fluent system tray icon stroke weights and optical padding (~72-75% height).
	var barW, gap int
	switch {
	case size <= 18: // 100% DPI (16px) -> crisp 1px Fluent stroke
		barW, gap = 1, 2
	case size <= 22: // 125% DPI (20px)
		barW, gap = 2, 2
	case size <= 26: // 150% DPI (24px)
		barW, gap = 2, 3
	case size <= 30: // 175% DPI (28px)
		barW, gap = 2, 4
	default: // 200%+ DPI (32px+)
		barW = max(3, int(math.Round(float64(size)*0.095)))
		gap = max(4, int(math.Round(float64(size)*0.125)))
	}

	const numBars = 4
	heightRatios := [numBars]float64{0.38, 0.75, 0.52, 0.28}

	var barColors [numBars]color.NRGBA
	switch state {
	case iconConnected:
		if lampOff {
			c := color.NRGBA{R: 0x96, G: 0x9C, B: 0xAA, A: 0xFF}
			if lightTaskbar {
				c = color.NRGBA{R: 0x6B, G: 0x72, B: 0x80, A: 0xFF}
			}
			barColors = [numBars]color.NRGBA{c, c, c, c}
		} else {
			barColors = connectedBarColors(lampColors, lightTaskbar)
		}
	case iconConnecting:
		c := color.NRGBA{R: 0xFF, G: 0xB0, B: 0x20, A: 0xFF}
		if lightTaskbar {
			c = color.NRGBA{R: 0xD9, G: 0x77, B: 0x06, A: 0xFF}
		}
		barColors = [numBars]color.NRGBA{c, c, c, c}
	default:
		var c color.NRGBA
		if lightTaskbar {
			c = color.NRGBA{R: 0x1A, G: 0x1A, B: 0x1A, A: 0xFF}
		} else {
			// Pure crisp white matching Windows 11 Fluent network & speaker icons.
			c = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
		}
		barColors = [numBars]color.NRGBA{c, c, c, c}
	}

	totalW := numBars*barW + (numBars-1)*gap
	startX := (size - totalW) / 2

	for i := 0; i < numBars; i++ {
		x0 := startX + i*(barW+gap)
		h := int(math.Round(float64(size) * heightRatios[i]))
		if h < 4 {
			h = 4
		}
		// Match parity with canvas size so bars center symmetrically with zero 0.5px drift.
		if h%2 != size%2 {
			if h+1 <= size-2 {
				h++
			} else if h-1 >= 4 {
				h--
			}
		}
		y0 := (size - h) / 2
		drawCrispBar(img, x0, y0, barW, h, barColors[i])
	}

	return nrgbaToHICON(img)
}

// connectedBarColors maps the active 3-color ambient-light palette onto the 4
// waveform bars ([c0, c1, c2, c0]) while preserving contrast on dark/light taskbars.
func connectedBarColors(hexPalette [3]string, lightTaskbar bool) [4]color.NRGBA {
	fallback := [3]color.NRGBA{
		{R: 0x9A, G: 0x75, B: 0xFF, A: 0xFF},
		{R: 0xE9, G: 0x8B, B: 0xDD, A: 0xFF},
		{R: 0x6F, G: 0xBB, B: 0xFF, A: 0xFF},
	}
	var cols [3]color.NRGBA
	for i := 0; i < 3; i++ {
		if parsed, err := api.ParseHexColor(hexPalette[i]); err == nil {
			cols[i] = ensureTrayContrast(color.NRGBA{R: parsed.R, G: parsed.G, B: parsed.B, A: 0xFF}, lightTaskbar)
		} else {
			cols[i] = ensureTrayContrast(fallback[i], lightTaskbar)
		}
	}
	return [4]color.NRGBA{cols[0], cols[1], cols[2], cols[0]}
}

// ensureTrayContrast keeps extreme near-black colors readable on dark taskbars
// and extreme near-white colors readable on light taskbars without distorting hue.
func ensureTrayContrast(c color.NRGBA, lightTaskbar bool) color.NRGBA {
	lum := 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	if !lightTaskbar && lum < 64 {
		// Lift very dark colors toward a readable floor while preserving hue.
		boost := 64 - lum
		return color.NRGBA{
			R: clampByte(float64(c.R) + boost),
			G: clampByte(float64(c.G) + boost),
			B: clampByte(float64(c.B) + boost),
			A: 0xFF,
		}
	}
	if lightTaskbar && lum > 205 {
		// Slightly deepen near-white colors so they stay crisp on light taskbars.
		scale := 185.0 / lum
		return color.NRGBA{
			R: clampByte(float64(c.R) * scale),
			G: clampByte(float64(c.G) * scale),
			B: clampByte(float64(c.B) * scale),
			A: 0xFF,
		}
	}
	return c
}

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(math.Round(v))
}

// drawCrispBar paints a pixel-aligned vertical bar with razor-sharp vertical
// sides and subtle rounded caps on wider bars (barW >= 2).
func drawCrispBar(img *image.NRGBA, x0, y0, w, h int, c color.NRGBA) {
	b := img.Bounds()
	for dy := 0; dy < h; dy++ {
		py := y0 + dy
		if py < b.Min.Y || py >= b.Max.Y {
			continue
		}
		for dx := 0; dx < w; dx++ {
			px := x0 + dx
			if px < b.Min.X || px >= b.Max.X {
				continue
			}
			pc := c
			// Soften only the 4 extreme tip corners on wider bars (>=2px) to give
			// clean pill caps without blurring any vertical edge.
			if w >= 2 && h >= 4 && (dy == 0 || dy == h-1) && (dx == 0 || dx == w-1) {
				if w == 2 {
					pc.A = uint8(uint32(c.A) * 72 / 100)
				} else {
					pc.A = uint8(uint32(c.A) * 42 / 100)
				}
			}
			img.SetNRGBA(px, py, pc)
		}
	}
}

// nrgbaToHBITMAP creates a top-down 32-bit premultiplied BGRA DIB section for the tray icon.
func nrgbaToHBITMAP(img *image.NRGBA) uintptr {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	hdr := bitmapV5Header{
		bV5Size:        uint32(unsafe.Sizeof(bitmapV5Header{})),
		bV5Width:       int32(w),
		bV5Height:      -int32(h), // top-down
		bV5Planes:      1,
		bV5BitCount:    32,
		bV5Compression: biBitfields,
		bV5RedMask:     0x00FF0000,
		bV5GreenMask:   0x0000FF00,
		bV5BlueMask:    0x000000FF,
		bV5AlphaMask:   0xFF000000,
	}
	var bits unsafe.Pointer
	hdc, _, _ := procGetDC.Call(0)
	if hdc != 0 {
		defer procReleaseDC.Call(0, hdc)
	}
	hbmp, _, _ := procCreateDIBSection.Call(
		hdc,
		uintptr(unsafe.Pointer(&hdr)),
		dibRGBCols,
		uintptr(unsafe.Pointer(&bits)),
		0, 0,
	)
	if hbmp == 0 || bits == nil {
		return 0
	}
	buf := unsafe.Slice((*byte)(bits), w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(x, y)
			a := uint32(c.A)
			off := (y*w + x) * 4
			buf[off+0] = byte((uint32(c.B)*a + 127) / 255)
			buf[off+1] = byte((uint32(c.G)*a + 127) / 255)
			buf[off+2] = byte((uint32(c.R)*a + 127) / 255)
			buf[off+3] = c.A
		}
	}
	return hbmp
}

func nrgbaToHICON(img *image.NRGBA) uintptr {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	hColor := nrgbaToHBITMAP(img)
	if hColor == 0 {
		return 0
	}
	defer procDeleteObject.Call(hColor)

	hMask, _, _ := procCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	if hMask == 0 {
		return 0
	}
	defer procDeleteObject.Call(hMask)

	ii := iconInfo{
		fIcon:    1,
		hbmMask:  hMask,
		hbmColor: hColor,
	}
	hIcon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return hIcon
}
