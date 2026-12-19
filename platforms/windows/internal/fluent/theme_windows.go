// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

// Package fluent shares Win32 popup appearance and drawing between the tray and volume overlay.
package fluent

import (
	"image"
	"image/color"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	dwmapi           = windows.NewLazySystemDLL("dwmapi.dll")
	setAttribute     = dwmapi.NewProc("DwmSetWindowAttribute")
	extendFrame      = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
	parameters       = user32.NewProc("SystemParametersInfoW")
	getSystemMetrics = user32.NewProc("GetSystemMetrics")
	getSysColor      = user32.NewProc("GetSysColor")
	monitorFromRect  = user32.NewProc("MonitorFromRect")
	getMonitorInfo   = user32.NewProc("GetMonitorInfoW")
	getMonitorDPI    = windows.NewLazySystemDLL("shcore.dll").NewProc("GetDpiForMonitor")
	setAwareness     = user32.NewProc("SetProcessDpiAwarenessContext")
	build            = windows.RtlGetVersion().BuildNumber
)

const personalize = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`

type Theme struct {
	Light, Transparent, HighContrast                bool
	Background, Border, Separator, Hover, HoverText color.NRGBA
	Text, Secondary, Disabled, Accent, Rail, Thumb  color.NRGBA
}

func rgb(hex uint32) color.NRGBA {
	return color.NRGBA{R: byte(hex >> 16), G: byte(hex >> 8), B: byte(hex), A: 255}
}

func LightTaskbar() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, personalize, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, _ := k.GetIntegerValue("SystemUsesLightTheme")
	return v != 0
}

func Palette(light bool) Theme {
	t := Theme{
		Light: light, Transparent: true,
		Background: rgb(0x2c2c2c), Border: rgb(0x505050), Separator: rgb(0x454545),
		Hover: color.NRGBA{255, 255, 255, 19}, Text: rgb(0xffffff), Secondary: rgb(0xc7c7c7),
		Disabled: rgb(0x979797), Accent: rgb(0x60cdff), Rail: rgb(0x929292), Thumb: rgb(0x454545),
	}
	if light {
		t.Background, t.Border, t.Separator = rgb(0xf9f9f9), rgb(0xd3d3d3), rgb(0xe0e0e0)
		t.Hover = color.NRGBA{0, 0, 0, 11}
		t.Text, t.Secondary, t.Disabled = rgb(0x191919), rgb(0x595959), rgb(0x818181)
		t.Accent, t.Rail, t.Thumb = rgb(0x0067c0), rgb(0x838383), rgb(0xffffff)
	}
	t.HoverText = t.Text
	return t
}

func SystemTheme() Theme {
	t := Palette(LightTaskbar())
	var hc struct {
		size, flags uint32
		scheme      *uint16
	}
	hc.size = uint32(unsafe.Sizeof(hc))
	parameters.Call(0x0042, uintptr(hc.size), uintptr(unsafe.Pointer(&hc)), 0) // SPI_GETHIGHCONTRAST
	if hc.flags&1 != 0 {
		sys := func(id uintptr) color.NRGBA {
			c, _, _ := getSysColor.Call(id)
			return color.NRGBA{byte(c), byte(c >> 8), byte(c >> 16), 255}
		}
		t.HighContrast, t.Transparent = true, false
		t.Background, t.Text, t.Disabled = sys(4), sys(7), sys(17) // MENU, MENUTEXT, GRAYTEXT
		t.Hover, t.HoverText = sys(13), sys(14)
		t.Border, t.Separator, t.Secondary = t.Text, t.Text, t.Text
		t.Thumb, t.Accent, t.Rail = t.Background, t.Text, t.Disabled
		return t
	}
	if k, err := registry.OpenKey(registry.CURRENT_USER, personalize, registry.QUERY_VALUE); err == nil {
		if v, _, err := k.GetIntegerValue("EnableTransparency"); err == nil {
			t.Transparent = v != 0
		}
		k.Close()
	}
	// Explorer's palette stores light-to-dark RGBX tones. Keep the standard
	// blue if the palette is missing or its format changes.
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Explorer\Accent`, registry.QUERY_VALUE); err == nil {
		if p, _, err := k.GetBinaryValue("AccentPalette"); err == nil && len(p) == 32 {
			i := 4
			if t.Light {
				i = 16
			}
			accent := color.NRGBA{p[i], p[i+1], p[i+2], 255}
			luma := (299*int(accent.R) + 587*int(accent.G) + 114*int(accent.B)) / 1000
			if (t.Light && luma < 150) || (!t.Light && luma > 145) {
				t.Accent = accent
			}
		}
		k.Close()
	}
	return t
}

// TryAcrylic must run on a non-layered popup before showing it. On older
// builds, or if DWM refuses an attribute, the caller uses a layered surface.
func (t Theme) TryAcrylic(hwnd uintptr) bool {
	const (
		smRemoteSession             = 0x1000
		dwmwaUseImmersiveDarkMode   = 20
		dwmwaWindowCornerPreference = 33
		dwmwaSystemBackdropType     = 38
		dwmwcpRound                 = 2
		dwmsbtNone                  = 1
		dwmsbtTransientWindow       = 3
	)
	if !t.Transparent || build < 22621 || setAttribute.Find() != nil || extendFrame.Find() != nil {
		return false
	}
	// Remote Desktop can accept the attribute but paint a flat gray panel.
	if remote, _, _ := getSystemMetrics.Call(smRemoteSession); remote != 0 {
		return false
	}
	set := func(attr uintptr, v uint32) bool {
		hr, _, _ := setAttribute.Call(hwnd, attr, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
		return int32(hr) >= 0
	}
	if !t.Light && !set(dwmwaUseImmersiveDarkMode, 1) {
		return false
	}
	if !set(dwmwaWindowCornerPreference, dwmwcpRound) || !set(dwmwaSystemBackdropType, dwmsbtTransientWindow) {
		return false
	}
	margins := [4]int32{-1, -1, -1, -1}
	hr, _, _ := extendFrame.Call(hwnd, uintptr(unsafe.Pointer(&margins)))
	if int32(hr) < 0 {
		set(dwmwaSystemBackdropType, dwmsbtNone)
		return false
	}
	return true
}

// EnableDPIAwareness must precede creation of the first HWND, including the OSD.
func EnableDPIAwareness() {
	if setAwareness.Find() == nil {
		if ok, _, _ := setAwareness.Call(^uintptr(3)); ok != 0 {
			return
		} // per-monitor V2
		setAwareness.Call(^uintptr(2)) // per-monitor V1
	} else {
		user32.NewProc("SetProcessDPIAware").Call()
	}
}

// WorkArea returns physical pixels and the effective scale for the monitor
// containing p. The primary monitor contains the desktop origin.
func WorkArea(p image.Point) (image.Rectangle, float64) {
	type rect struct{ left, top, right, bottom int32 }
	type monitorInfo struct {
		size          uint32
		monitor, work rect
		flags         uint32
	}
	r := rect{int32(p.X), int32(p.Y), int32(p.X + 1), int32(p.Y + 1)}
	monitor, _, _ := monitorFromRect.Call(uintptr(unsafe.Pointer(&r)), 2)
	var info monitorInfo
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		parameters.Call(0x0030, 0, uintptr(unsafe.Pointer(&info.work)), 0)
	}
	scale := 1.0
	if getMonitorDPI.Find() == nil {
		var x, y uint32
		if hr, _, _ := getMonitorDPI.Call(monitor, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y))); int32(hr) >= 0 && x >= 96 {
			scale = float64(x) / 96
		}
	}
	w := info.work
	return image.Rect(int(w.left), int(w.top), int(w.right), int(w.bottom)), scale
}
