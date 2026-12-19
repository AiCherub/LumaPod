// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package fluent

import (
	"runtime"

	"lumapod/core/engine/lamp"
)

var (
	getDC          = user32.NewProc("GetDC")
	releaseDC      = user32.NewProc("ReleaseDC")
	stretchBlt     = gdi32.NewProc("StretchBlt")
	setStretchMode = gdi32.NewProc("SetStretchBltMode")
	setBrushOrg    = gdi32.NewProc("SetBrushOrgEx")
)

// DesktopColors shrinks the whole virtual desktop directly into a small DIB.
// Only its three representative colors leave this function.
func DesktopColors() [3]string {
	runtime.LockOSThread() // GetDC and ReleaseDC must use the same thread.
	defer runtime.UnlockOSThread()
	const w, h = lamp.ScreenWidth, lamp.ScreenHeight
	var empty [3]string
	x, _, _ := getSystemMetrics.Call(76) // SM_XVIRTUALSCREEN (may be negative)
	y, _, _ := getSystemMetrics.Call(77)
	width, _, _ := getSystemMetrics.Call(78)
	height, _, _ := getSystemMetrics.Call(79)
	if int32(width) <= 0 || int32(height) <= 0 {
		return empty
	}
	screen, _, _ := getDC.Call(0)
	if screen == 0 {
		return empty
	}
	defer releaseDC.Call(0, screen)
	frame := NewCanvas(w, h, 1)
	if frame == nil {
		return empty
	}
	defer frame.Close()
	setStretchMode.Call(frame.dc, 4) // HALFTONE
	setBrushOrg.Call(frame.dc, 0, 0, 0)
	const copyLayers = 0x00CC0020 | 0x40000000 // SRCCOPY | CAPTUREBLT
	ok, _, _ := stretchBlt.Call(frame.dc, 0, 0, w, h, screen, x, y, width, height, copyLayers)
	if ok == 0 {
		return empty
	}
	flush.Call()
	var rgb [w * h * 3]byte
	for i := range w * h {
		p := frame.bits[i*4:]
		rgb[i*3], rgb[i*3+1], rgb[i*3+2] = p[2], p[1], p[0]
	}
	colors, _ := lamp.ScreenPalette(rgb[:])
	clear(rgb[:])
	return colors
}
