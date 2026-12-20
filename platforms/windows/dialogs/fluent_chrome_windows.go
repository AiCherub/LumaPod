// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package dialogs

import (
	"image"
	"image/color"
	"math"
	"unsafe"

	"lumapod/windows/internal/fluent"
)

var (
	procCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	procSetTextColorGDI  = gdi32.NewProc("SetTextColor")
	procSetBkColorGDI    = gdi32.NewProc("SetBkColor")
	procSetWindowPos     = user32.NewProc("SetWindowPos")
	procMoveWindow       = user32.NewProc("MoveWindow")
	procGetKeyState      = user32.NewProc("GetKeyState")
	procGetFocus         = user32.NewProc("GetFocus")
)

const (
	idcIBeam = 32513

	wsClipChildren = 0x02000000

	wmCtlColorEdit = 0x0133

	enSetFocus  = 0x0100
	enKillFocus = 0x0200
	enChange    = 0x0300

	emSetSel = 0x00B1

	vkTab     = 0x09
	vkReturn  = 0x0D
	vkShift   = 0x10
	vkControl = 0x11
	vkEscape  = 0x1B
	vkSpace   = 0x20

	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpNoCopyBits   = 0x0100
	swpNoOwnerZOrdr = 0x0200

	dwmwaWindowCornerPreference = 33
	dwmwaCaptionColor           = 35
	dwmwcpRound                 = 2
)

// fluentDialogStyle defines the unified Windows 11 Fluent palette shared across
// LumaPod's modal dialogs (message alerts and form prompts), derived directly
// from fluent.Theme to match the tray menu and About window 1-to-1.
type fluentDialogStyle struct {
	windowBg     color.NRGBA
	cardBg       color.NRGBA
	cardBorder   color.NRGBA
	footerBg     color.NRGBA
	divider      color.NRGBA
	title        color.NRGBA
	text         color.NRGBA
	secondary    color.NRGBA
	accent       color.NRGBA
	focusRing    color.NRGBA
	badgeBg      color.NRGBA
	badgeBorder  color.NRGBA
	badgeFg      color.NRGBA
	errorBg      color.NRGBA
	errorBorder  color.NRGBA
	errorFg      color.NRGBA
	btnBg        color.NRGBA
	btnHoverBg   color.NRGBA
	btnPressBg   color.NRGBA
	btnBorder    color.NRGBA
	btnText      color.NRGBA
	primBg       color.NRGBA
	primHoverBg  color.NRGBA
	primPressBg  color.NRGBA
	primBorder   color.NRGBA
	primText     color.NRGBA
	inputBg      color.NRGBA
	inputHoverBg color.NRGBA
	inputFocusBg color.NRGBA
	inputBorder  color.NRGBA
	inputBottom  color.NRGBA
	inputText    color.NRGBA
}

func blendNRGBA(base, over color.NRGBA, t float64) color.NRGBA {
	lerp := func(a, b byte) byte {
		return byte(math.Round(float64(a)*(1-t) + float64(b)*t))
	}
	return color.NRGBA{
		R: lerp(base.R, over.R),
		G: lerp(base.G, over.G),
		B: lerp(base.B, over.B),
		A: 255,
	}
}

func accentForeground(accent color.NRGBA) color.NRGBA {
	luma := (299*int(accent.R) + 587*int(accent.G) + 114*int(accent.B)) / 1000
	if luma >= 140 {
		return color.NRGBA{0x12, 0x12, 0x12, 0xFF}
	}
	return color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}
}

func colorRef(c color.NRGBA) uint32 {
	return uint32(c.R) | (uint32(c.G) << 8) | (uint32(c.B) << 16)
}

func makeFluentDialogStyle(t fluent.Theme, acrylic bool) fluentDialogStyle {
	if t.HighContrast {
		return fluentDialogStyle{
			windowBg:     t.Background,
			cardBg:       t.Background,
			cardBorder:   t.Border,
			footerBg:     t.Background,
			divider:      t.Separator,
			title:        t.Text,
			text:         t.Text,
			secondary:    t.Secondary,
			accent:       t.Accent,
			focusRing:    t.Text,
			badgeBg:      t.Background,
			badgeBorder:  t.Border,
			badgeFg:      t.Text,
			errorBg:      t.Background,
			errorBorder:  t.Border,
			errorFg:      t.Text,
			btnBg:        t.Background,
			btnHoverBg:   t.Hover,
			btnPressBg:   t.Hover,
			btnBorder:    t.Border,
			btnText:      t.Text,
			primBg:       t.Hover,
			primHoverBg:  t.Background,
			primPressBg:  t.Hover,
			primBorder:   t.Border,
			primText:     t.HoverText,
			inputBg:      t.Background,
			inputHoverBg: t.Background,
			inputFocusBg: t.Background,
			inputBorder:  t.Border,
			inputBottom:  t.Border,
			inputText:    t.Text,
		}
	}

	windowBg := t.Background
	if acrylic {
		windowBg.A = 28
	}

	primBg := t.Accent
	primText := accentForeground(primBg)

	if t.Light {
		cardBg := color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}
		footerBg := color.NRGBA{0xF3, 0xF3, 0xF3, 0xFF}
		if acrylic {
			cardBg = color.NRGBA{0xFF, 0xFF, 0xFF, 0xC4}
			footerBg = color.NRGBA{0xF3, 0xF3, 0xF3, 0xA8}
		}
		errFg := color.NRGBA{0xC4, 0x2B, 0x1C, 0xFF}
		return fluentDialogStyle{
			windowBg:     windowBg,
			cardBg:       cardBg,
			cardBorder:   color.NRGBA{0x00, 0x00, 0x00, 0x16},
			footerBg:     footerBg,
			divider:      color.NRGBA{0x00, 0x00, 0x00, 0x14},
			title:        t.Text,
			text:         t.Text,
			secondary:    t.Secondary,
			accent:       t.Accent,
			focusRing:    color.NRGBA{0x19, 0x19, 0x19, 0xD0},
			badgeBg:      withAlpha(t.Accent, 0x1C),
			badgeBorder:  withAlpha(t.Accent, 0x44),
			badgeFg:      t.Accent,
			errorBg:      color.NRGBA{0xFD, 0xE7, 0xE9, 0xFF},
			errorBorder:  withAlpha(errFg, 0x48),
			errorFg:      errFg,
			btnBg:        color.NRGBA{0xFF, 0xFF, 0xFF, 0xDC},
			btnHoverBg:   color.NRGBA{0xF5, 0xF5, 0xF5, 0xF0},
			btnPressBg:   color.NRGBA{0xEA, 0xEA, 0xEA, 0xE8},
			btnBorder:    color.NRGBA{0x00, 0x00, 0x00, 0x1E},
			btnText:      t.Text,
			primBg:       primBg,
			primHoverBg:  blendNRGBA(primBg, color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}, 0.10),
			primPressBg:  blendNRGBA(primBg, color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}, 0.22),
			primBorder:   color.NRGBA{0x00, 0x00, 0x00, 0x24},
			primText:     primText,
			inputBg:      color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF},
			inputHoverBg: color.NRGBA{0xFB, 0xFB, 0xFB, 0xFF},
			inputFocusBg: color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF},
			inputBorder:  color.NRGBA{0x00, 0x00, 0x00, 0x18},
			inputBottom:  color.NRGBA{0x00, 0x00, 0x00, 0x6E},
			inputText:    t.Text,
		}
	}

	// Windows 11 Dark Fluent palette matching the tray menu and About window.
	cardBg := color.NRGBA{0x34, 0x34, 0x34, 0xFF}
	footerBg := color.NRGBA{0x24, 0x24, 0x24, 0xFF}
	if acrylic {
		cardBg = color.NRGBA{0xFF, 0xFF, 0xFF, 0x0E}
		footerBg = color.NRGBA{0x00, 0x00, 0x00, 0x28}
	}
	errFg := color.NRGBA{0xFF, 0x99, 0xA4, 0xFF}
	return fluentDialogStyle{
		windowBg:     windowBg,
		cardBg:       cardBg,
		cardBorder:   color.NRGBA{0xFF, 0xFF, 0xFF, 0x17},
		footerBg:     footerBg,
		divider:      color.NRGBA{0xFF, 0xFF, 0xFF, 0x14},
		title:        t.Text,
		text:         t.Text,
		secondary:    t.Secondary,
		accent:       t.Accent,
		focusRing:    color.NRGBA{0xFF, 0xFF, 0xFF, 0xD8},
		badgeBg:      withAlpha(t.Accent, 0x26),
		badgeBorder:  withAlpha(t.Accent, 0x58),
		badgeFg:      t.Accent,
		errorBg:      color.NRGBA{0x44, 0x27, 0x26, 0xFF},
		errorBorder:  withAlpha(errFg, 0x48),
		errorFg:      errFg,
		btnBg:        color.NRGBA{0xFF, 0xFF, 0xFF, 0x10},
		btnHoverBg:   color.NRGBA{0xFF, 0xFF, 0xFF, 0x1A},
		btnPressBg:   color.NRGBA{0xFF, 0xFF, 0xFF, 0x0A},
		btnBorder:    color.NRGBA{0xFF, 0xFF, 0xFF, 0x1E},
		btnText:      t.Text,
		primBg:       primBg,
		primHoverBg:  blendNRGBA(primBg, color.NRGBA{0x00, 0x00, 0x00, 0xFF}, 0.09),
		primPressBg:  blendNRGBA(primBg, color.NRGBA{0x00, 0x00, 0x00, 0xFF}, 0.18),
		primBorder:   color.NRGBA{0xFF, 0xFF, 0xFF, 0x18},
		primText:     primText,
		inputBg:      color.NRGBA{0x3C, 0x3C, 0x3C, 0xFF},
		inputHoverBg: color.NRGBA{0x43, 0x43, 0x43, 0xFF},
		inputFocusBg: color.NRGBA{0x24, 0x24, 0x24, 0xFF},
		inputBorder:  color.NRGBA{0xFF, 0xFF, 0xFF, 0x1A},
		inputBottom:  color.NRGBA{0xFF, 0xFF, 0xFF, 0x88},
		inputText:    t.Text,
	}
}

func loadAppIcon(hInst uintptr) uintptr {
	icon, _, _ := procLoadImageW.Call(hInst, 1, 1, 0, 0, 0x0040|0x8000) // IMAGE_ICON, LR_DEFAULTSIZE|LR_SHARED
	return icon
}

// applySolidFluentChrome themes an opaque Fluent dialog (used when hosting native
// child EDIT controls so GDI ClearType text never suffers DWM glass alpha artifacts).
func applySolidFluentChrome(hwnd uintptr, theme fluent.Theme) {
	applyWindowTitleTheme(hwnd, !theme.Light && !theme.HighContrast)
	if procDwmSetWindowAttribute.Find() != nil {
		return
	}
	round := uint32(dwmwcpRound)
	procDwmSetWindowAttribute.Call(hwnd, dwmwaWindowCornerPreference, uintptr(unsafe.Pointer(&round)), unsafe.Sizeof(round))
	if !theme.HighContrast {
		caption := colorRef(theme.Background)
		procDwmSetWindowAttribute.Call(hwnd, dwmwaCaptionColor, uintptr(unsafe.Pointer(&caption)), unsafe.Sizeof(caption))
	}
}

func adjustDialogWindowSize(clientW, clientH int, scale float64, style, exStyle uint32) (int, int) {
	rc := winRect{0, 0, int32(clientW), int32(clientH)}
	dpi := uint32(math.Round(scale * 96))
	if procAdjustWindowRectExDPI.Find() == nil && dpi >= 96 {
		procAdjustWindowRectExDPI.Call(uintptr(unsafe.Pointer(&rc)), uintptr(style), 0, uintptr(exStyle), uintptr(dpi))
	} else {
		procAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&rc)), uintptr(style), 0, uintptr(exStyle))
	}
	return int(rc.right - rc.left), int(rc.bottom - rc.top)
}

func cursorWorkArea() (image.Rectangle, float64) {
	var curPt struct{ x, y int32 }
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&curPt)))
	return fluent.WorkArea(image.Pt(int(curPt.x), int(curPt.y)))
}

func centerInWorkArea(work image.Rectangle, winW, winH int) image.Point {
	x := work.Min.X + (work.Dx()-winW)/2
	y := work.Min.Y + (work.Dy()-winH)/2
	x = max(work.Min.X, min(x, work.Max.X-winW))
	y = max(work.Min.Y, min(y, work.Max.Y-winH))
	return image.Pt(x, y)
}

func drawDialogCard(c *fluent.Canvas, r image.Rectangle, rad int, s fluentDialogStyle) {
	c.Round(r.Inset(1), max(rad-1, 1), s.cardBg)
	c.StrokeRound(r, rad, s.cardBorder)
}

func drawDialogBadge(c *fluent.Canvas, r image.Rectangle, glyph string, bg, border, fg color.NRGBA) {
	rad := c.Px(8)
	c.Round(r.Inset(1), max(rad-1, 1), bg)
	c.StrokeRound(r, rad, border)
	c.Text(r, glyph, fluent.Font{Size: 18, Icon: true}, fg, fluent.Center)
}

func drawDialogButton(c *fluent.Canvas, r image.Rectangle, label string, s fluentDialogStyle, primary, hover, pressed, focused, highContrast bool) {
	rad := c.Px(4)
	var bg, border, txt color.NRGBA
	if primary {
		bg, border, txt = s.primBg, s.primBorder, s.primText
		if pressed && hover {
			bg = s.primPressBg
		} else if hover {
			bg = s.primHoverBg
		}
		if highContrast && hover && !pressed {
			txt = s.text
		}
	} else {
		bg, border, txt = s.btnBg, s.btnBorder, s.btnText
		if pressed && hover {
			bg = s.btnPressBg
		} else if hover {
			bg = s.btnHoverBg
		}
		if highContrast && hover {
			txt = s.primText
		}
	}
	c.Round(r.Inset(1), max(rad-1, 1), bg)
	c.StrokeRound(r, rad, border)
	if focused {
		// Standard Win11 Fluent keyboard focus outline around the button.
		c.StrokeRound(r.Inset(-c.Px(2)), rad+c.Px(2), s.focusRing)
	}
	c.Text(r, label, fluent.Font{Size: 13, Bold: primary}, txt, fluent.Center)
}

func drawDialogInputFrame(c *fluent.Canvas, r image.Rectangle, s fluentDialogStyle, hover, focused, hasError, highContrast bool) {
	rad := c.Px(4)
	bg := s.inputBg
	if focused {
		bg = s.inputFocusBg
	} else if hover {
		bg = s.inputHoverBg
	}
	c.Round(r.Inset(1), max(rad-1, 1), bg)
	c.StrokeRound(r, rad, s.inputBorder)

	// Fluent bottom elevation/focus indicator bar.
	barH := max(1, c.Px(1))
	barCol := s.inputBottom
	if hasError {
		barH = max(2, c.Px(2))
		barCol = s.errorFg
	} else if focused {
		barH = max(2, c.Px(2))
		barCol = s.accent
	}
	if highContrast && (focused || hasError) {
		c.StrokeRound(r.Inset(1), max(rad-1, 1), s.accent)
	}
	insetX := max(1, rad/2)
	barRect := image.Rect(r.Min.X+insetX, r.Max.Y-barH, r.Max.X-insetX, r.Max.Y)
	c.Fill(barRect, barCol)
}

func drawDialogErrorBar(c *fluent.Canvas, r image.Rectangle, msg string, s fluentDialogStyle) {
	if r.Empty() || msg == "" {
		return
	}
	rad := c.Px(6)
	c.Round(r.Inset(1), max(rad-1, 1), s.errorBg)
	c.StrokeRound(r, rad, s.errorBorder)
	iconRect := image.Rect(r.Min.X+c.Px(10), r.Min.Y, r.Min.X+c.Px(30), r.Max.Y)
	c.Text(iconRect, "\uEA39", fluent.Font{Size: 14, Icon: true}, s.errorFg, fluent.Center)
	textRect := image.Rect(r.Min.X+c.Px(34), r.Min.Y+c.Px(8), r.Max.X-c.Px(12), r.Max.Y-c.Px(6))
	c.TextWrap(textRect, msg, fluent.Font{Size: 12}, s.errorFg, fluent.Left)
}

func keyDownNow(vk int) bool {
	state, _, _ := procGetKeyState.Call(uintptr(vk))
	return int16(state) < 0
}
