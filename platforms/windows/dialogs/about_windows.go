// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package dialogs

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"lumapod/windows/i18n"
	"lumapod/windows/internal/fluent"
)

// AppVersion and BuildTime are injected at build time via -ldflags -X.
var (
	AppVersion = "1.0.0"
	BuildTime  = ""
)

const (
	aboutAppName    = "LumaPod"
	aboutAuthor     = "Cherub"
	aboutProjectURL = "https://github.com/AiCherub/LumaPod"
	aboutLicense    = "GPL-3.0-only"

	aboutClientWidth   = 540
	aboutProjectHeight = 80
)

var (
	shell32 = syscall.NewLazyDLL("shell32.dll")
	dwmapi  = syscall.NewLazyDLL("dwmapi.dll")

	procShellExecuteW         = shell32.NewProc("ShellExecuteW")
	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	procDwmExtendFrame        = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
	procAdjustWindowRectEx    = user32.NewProc("AdjustWindowRectEx")
	procAdjustWindowRectExDPI = user32.NewProc("AdjustWindowRectExForDpi")
	procSetCapture            = user32.NewProc("SetCapture")
	procReleaseCapture        = user32.NewProc("ReleaseCapture")
	procGetCursorPos          = user32.NewProc("GetCursorPos")
	procBeginPaint            = user32.NewProc("BeginPaint")
	procEndPaint              = user32.NewProc("EndPaint")
	procInvalidateRect        = user32.NewProc("InvalidateRect")
	procTrackMouseEvent       = user32.NewProc("TrackMouseEvent")
	procSetCursor             = user32.NewProc("SetCursor")
	procSetTimer              = user32.NewProc("SetTimer")
	procKillTimer             = user32.NewProc("KillTimer")
	procPostMessageW          = user32.NewProc("PostMessageW")
	procSetWindowTextW        = user32.NewProc("SetWindowTextW")
	procLoadImageW            = user32.NewProc("LoadImageW")
	procOpenClipboard         = user32.NewProc("OpenClipboard")
	procCloseClipboard        = user32.NewProc("CloseClipboard")
	procEmptyClipboard        = user32.NewProc("EmptyClipboard")
	procSetClipboardData      = user32.NewProc("SetClipboardData")
	procGlobalAlloc           = kernel32.NewProc("GlobalAlloc")
	procGlobalFree            = kernel32.NewProc("GlobalFree")
	procGlobalLock            = kernel32.NewProc("GlobalLock")
	procGlobalUnlock          = kernel32.NewProc("GlobalUnlock")
	procRtlMoveMemory         = kernel32.NewProc("RtlMoveMemory")
)

const (
	wmPaint                 = 0x000F
	wmEraseBkgnd            = 0x0014
	wmSettingChange         = 0x001A
	wmCancelMode            = 0x001F
	wmSetCursor             = 0x0020
	wmKeyDown               = 0x0100
	wmTimer                 = 0x0113
	wmVScroll               = 0x0115
	wmMouseMove             = 0x0200
	wmLButtonDown           = 0x0201
	wmLButtonUp             = 0x0202
	wmMouseWheel            = 0x020A
	wmCaptureChanged        = 0x0215
	wmMouseLeave            = 0x02A3
	wmThemeChanged          = 0x031A
	wmDwmCompositionChanged = 0x031E
	wmAboutLanguageChanged  = 0x8000 + 20

	swRestore = 9
	idcHand   = 32649
	htClient  = 1

	cfUnicodeText = 13
	gmemMoveable  = 0x0002

	aboutCopyTimerID = 1
	aboutCopyResetMS = 1800
)

type winRect struct{ left, top, right, bottom int32 }

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     winRect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type trackMouseEventStruct struct {
	cbSize      uint32
	dwFlags     uint32
	hwndTrack   uintptr
	dwHoverTime uint32
}

type aboutHover uint8

const (
	hoverNone aboutHover = iota
	hoverLink
	hoverCopy
	hoverOpen
	hoverScroll
	hoverProject // Each project has its own target, starting here.
)

type aboutLayout struct {
	scale         float64
	width         int
	height        int
	contentHeight int
	scroll        int

	card1         image.Rectangle
	card2         image.Rectangle
	projectsTitle image.Rectangle
	projectsCard  image.Rectangle
	projectRects  [len(openSourceProjects)]image.Rectangle

	iconRect  image.Rectangle
	titleRect image.Rectangle
	badgeRect image.Rectangle
	descRect  image.Rectangle

	rowRects [4]image.Rectangle
	linkRect image.Rectangle
	copyRect image.Rectangle
	openRect image.Rectangle
}

func (l *aboutLayout) px(v int) int { return int(math.Round(float64(v) * l.scale)) }

func buildAboutLayout(scale float64) aboutLayout {
	if scale <= 0 {
		scale = 1
	}
	l := aboutLayout{scale: scale}
	px := l.px
	l.width = px(aboutClientWidth)

	margin := px(16)
	cardW := l.width - 2*margin

	// Card 1: Fluent app identity surface
	c1Top := px(12)

	iconSz := px(56)
	iconX := (l.width - iconSz) / 2
	iconY := c1Top + px(20)
	l.iconRect = image.Rect(iconX, iconY, iconX+iconSz, iconY+iconSz)

	titleY := iconY + iconSz + px(10)
	l.titleRect = image.Rect(margin+px(16), titleY, margin+cardW-px(16), titleY+px(28))

	badgeW := max(px(72), px(24+len(aboutVersionBadge())*7))
	badgeH := px(22)
	badgeX := (l.width - badgeW) / 2
	badgeY := titleY + px(32)
	l.badgeRect = image.Rect(badgeX, badgeY, badgeX+badgeW, badgeY+badgeH)

	descPadX := px(24)
	descW := cardW - 2*descPadX
	descY := badgeY + badgeH + px(14)
	measuredH := fluent.MeasureWrapHeight(descW, scale, i18n.T().AboutDescription, fluent.Font{Size: 13})
	descH := max(px(44), measuredH+px(6))
	l.descRect = image.Rect(margin+descPadX, descY, margin+descPadX+descW, descY+descH)

	c1H := (l.descRect.Max.Y - c1Top) + px(18)
	l.card1 = image.Rect(margin, c1Top, margin+cardW, c1Top+c1H)

	// Card 2: Fluent Settings-style metadata list (4 rows)
	c2Top := c1Top + c1H + px(10)
	rowH := px(60)
	c2H := rowH * 4
	l.card2 = image.Rect(margin, c2Top, margin+cardW, c2Top+c2H)

	for i := range 4 {
		ry := c2Top + i*rowH
		l.rowRects[i] = image.Rect(margin, ry, margin+cardW, ry+rowH)
	}

	// Row 1 (index 1) interactive Fluent controls: Link area, Copy button, Open-in-browser icon button
	r1 := l.rowRects[1]
	btnH := px(30)
	btnY := r1.Min.Y + (r1.Dy()-btnH)/2
	openW := px(32)
	openX := r1.Max.X - px(14) - openW
	l.openRect = image.Rect(openX, btnY, openX+openW, btnY+btnH)

	copyW := px(102)
	copyX := openX - px(6) - copyW
	l.copyRect = image.Rect(copyX, btnY, copyX+copyW, btnY+btnH)

	l.linkRect = image.Rect(r1.Min.X+px(4), r1.Min.Y+px(4), copyX-px(8), r1.Max.Y-px(4))

	// Keep all hit targets in document coordinates, independent of the viewport.
	l.projectsTitle = image.Rect(margin+px(4), l.card2.Max.Y+px(6), l.card2.Max.X, l.card2.Max.Y+px(42))
	top, projectH := l.projectsTitle.Max.Y, px(aboutProjectHeight)
	l.projectsCard = image.Rect(margin, top, margin+cardW, top+projectH*len(l.projectRects))
	for i := range l.projectRects {
		y := top + i*projectH
		l.projectRects[i] = image.Rect(margin, y, margin+cardW, y+projectH)
	}
	l.contentHeight = l.projectsCard.Max.Y + px(16)
	l.height = min(l.contentHeight, px(736))
	return l
}

func (l *aboutLayout) hitTest(p image.Point) aboutHover {
	if !p.In(image.Rect(0, 0, l.width, l.height)) {
		return hoverNone
	}
	if p.In(l.scrollbar().track) {
		return hoverScroll
	}
	p.Y += l.scroll
	switch {
	case p.In(l.copyRect):
		return hoverCopy
	case p.In(l.openRect):
		return hoverOpen
	case p.In(l.linkRect):
		return hoverLink
	}
	for i, r := range l.projectRects {
		if p.In(r) {
			return hoverProject + aboutHover(i)
		}
	}
	return hoverNone
}

func aboutVersionBadge() string {
	v := strings.TrimSpace(AppVersion)
	if v == "" {
		v = "1.0.0"
	}
	if strings.HasPrefix(v, "v") || strings.HasPrefix(v, "V") {
		v = "v" + v[1:]
	} else {
		v = "v" + v
	}
	if !strings.HasSuffix(v, "-Windows") {
		v += "-Windows"
	}
	return v
}

func aboutBuildTimeText() string {
	t := strings.TrimSpace(BuildTime)
	if t == "" {
		return i18n.T().AboutDevBuild
	}
	return t
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

type aboutStyle struct {
	windowBg     color.NRGBA
	cardBg       color.NRGBA
	cardBorder   color.NRGBA
	divider      color.NRGBA
	title        color.NRGBA
	text         color.NRGBA
	secondary    color.NRGBA
	link         color.NRGBA
	badgeBg      color.NRGBA
	badgeBorder  color.NRGBA
	badgeText    color.NRGBA
	btnBg        color.NRGBA
	btnHoverBg   color.NRGBA
	btnPressBg   color.NRGBA
	btnBorder    color.NRGBA
	btnText      color.NRGBA
	copiedBg     color.NRGBA
	copiedBorder color.NRGBA
	copiedText   color.NRGBA
	rowHover     color.NRGBA
	rowHoverText color.NRGBA
	iconBtnHover color.NRGBA
	iconBtnPress color.NRGBA
	appIconRim   color.NRGBA
}

// aboutFluentStyle derives every surface, border, and accent token directly from
// fluent.Theme so the About dialog matches the Windows tray menu 1-to-1.
func aboutFluentStyle(t fluent.Theme, acrylic bool) aboutStyle {
	if t.HighContrast {
		return aboutStyle{
			windowBg: t.Background, cardBg: t.Background, cardBorder: t.Border,
			divider: t.Separator, title: t.Text, text: t.Text, secondary: t.Secondary,
			link: t.Accent, badgeBg: t.Background, badgeBorder: t.Border, badgeText: t.Text,
			btnBg: t.Background, btnHoverBg: t.Hover, btnPressBg: t.Hover, btnBorder: t.Border, btnText: t.Text,
			copiedBg: t.Hover, copiedBorder: t.Border, copiedText: t.HoverText,
			rowHover: t.Hover, rowHoverText: t.HoverText,
			iconBtnHover: t.Hover, iconBtnPress: t.Hover,
			appIconRim: t.Border,
		}
	}

	windowBg := t.Background
	if acrylic {
		// Same Acrylic tint strength as the tray menu (paint_windows.go).
		windowBg.A = 28
	}

	if t.Light {
		cardBg := color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}
		if acrylic {
			cardBg = color.NRGBA{0xFF, 0xFF, 0xFF, 0xB8}
		}
		return aboutStyle{
			windowBg:     windowBg,
			cardBg:       cardBg,
			cardBorder:   color.NRGBA{0x00, 0x00, 0x00, 0x16},
			divider:      color.NRGBA{0x00, 0x00, 0x00, 0x12},
			title:        t.Text,
			text:         t.Text,
			secondary:    t.Secondary,
			link:         t.Accent,
			badgeBg:      withAlpha(t.Accent, 0x1C),
			badgeBorder:  withAlpha(t.Accent, 0x48),
			badgeText:    t.Accent,
			btnBg:        color.NRGBA{0xFF, 0xFF, 0xFF, 0xCC},
			btnHoverBg:   color.NRGBA{0xF5, 0xF5, 0xF5, 0xE8},
			btnPressBg:   color.NRGBA{0xEA, 0xEA, 0xEA, 0xE0},
			btnBorder:    color.NRGBA{0x00, 0x00, 0x00, 0x1C},
			btnText:      t.Text,
			copiedBg:     withAlpha(t.Accent, 0x20),
			copiedBorder: withAlpha(t.Accent, 0x66),
			copiedText:   t.Accent,
			rowHover:     t.Hover,
			rowHoverText: t.HoverText,
			iconBtnHover: color.NRGBA{0x00, 0x00, 0x00, 0x0C},
			iconBtnPress: color.NRGBA{0x00, 0x00, 0x00, 0x14},
			appIconRim:   color.NRGBA{0x00, 0x00, 0x00, 0x18},
		}
	}

	// Windows 11 Dark Fluent surfaces matching the tray menu's neutral palette.
	cardBg := color.NRGBA{0xFF, 0xFF, 0xFF, 0x0E}
	if !acrylic {
		cardBg = color.NRGBA{0x34, 0x34, 0x34, 0xFF}
	}
	return aboutStyle{
		windowBg:     windowBg,
		cardBg:       cardBg,
		cardBorder:   color.NRGBA{0xFF, 0xFF, 0xFF, 0x17},
		divider:      color.NRGBA{0xFF, 0xFF, 0xFF, 0x14},
		title:        t.Text,
		text:         t.Text,
		secondary:    t.Secondary,
		link:         t.Accent,
		badgeBg:      withAlpha(t.Accent, 0x26),
		badgeBorder:  withAlpha(t.Accent, 0x58),
		badgeText:    t.Accent,
		btnBg:        color.NRGBA{0xFF, 0xFF, 0xFF, 0x10},
		btnHoverBg:   color.NRGBA{0xFF, 0xFF, 0xFF, 0x1A},
		btnPressBg:   color.NRGBA{0xFF, 0xFF, 0xFF, 0x0A},
		btnBorder:    color.NRGBA{0xFF, 0xFF, 0xFF, 0x1C},
		btnText:      t.Text,
		copiedBg:     withAlpha(t.Accent, 0x2C),
		copiedBorder: withAlpha(t.Accent, 0x70),
		copiedText:   t.Accent,
		rowHover:     t.Hover,
		rowHoverText: t.HoverText,
		iconBtnHover: color.NRGBA{0xFF, 0xFF, 0xFF, 0x14},
		iconBtnPress: color.NRGBA{0xFF, 0xFF, 0xFF, 0x0A},
		appIconRim:   color.NRGBA{0xFF, 0xFF, 0xFF, 0x22},
	}
}

func renderAbout(c *fluent.Canvas, l aboutLayout, t fluent.Theme, acrylic bool, hover, pressed aboutHover, copied bool) {
	// Clear prior frame so translucent Acrylic / card layers never accumulate across repaints.
	clear(c.Pix)
	// Move the viewport over the document without allocating a full-height bitmap.
	bounds := c.Rect
	c.Rect = bounds.Add(image.Pt(0, l.scroll))

	s := aboutFluentStyle(t, acrylic)
	px := l.px

	c.Fill(c.Rect, s.windowBg)

	drawFluentCard := func(r image.Rectangle) {
		rad := px(8)
		c.Round(r.Inset(1), max(rad-1, 1), s.cardBg)
		c.StrokeRound(r, rad, s.cardBorder)
	}

	// Card 1: App identity & introduction
	drawFluentCard(l.card1)
	drawLumaPodAppIcon(c, l.iconRect, s.appIconRim)
	c.Text(l.titleRect, aboutAppName, fluent.Font{Size: 20, Bold: true}, s.title, fluent.Center)

	badgeRad := px(4)
	c.Round(l.badgeRect.Inset(1), max(badgeRad-1, 1), s.badgeBg)
	c.StrokeRound(l.badgeRect, badgeRad, s.badgeBorder)
	c.Text(l.badgeRect, aboutVersionBadge(), fluent.Font{Size: 12, Bold: true}, s.badgeText, fluent.Center)

	cat := i18n.T()
	c.TextWrap(l.descRect, cat.AboutDescription, fluent.Font{Size: 13}, s.secondary, fluent.Center)

	// Card 2: Fluent Settings-style metadata rows
	drawFluentCard(l.card2)
	type metaRow struct {
		icon  string
		label string
		value string
		link  bool
	}
	rows := [4]metaRow{
		{icon: "\uE77B", label: cat.AboutAuthorLabel, value: aboutAuthor},
		{icon: "\uE71B", label: cat.AboutRepoLabel, value: aboutProjectURL, link: true},
		{icon: "\uE823", label: cat.AboutBuildTimeLabel, value: aboutBuildTimeText()},
		{icon: "\uE8A5", label: cat.AboutLicenseLabel, value: aboutLicense},
	}

	ctrlRad := px(4)
	for i, row := range rows {
		r := l.rowRects[i]
		if i > 0 {
			c.Fill(image.Rect(r.Min.X+px(14), r.Min.Y, r.Max.X-px(14), r.Min.Y+1), s.divider)
		}
		if row.link && hover == hoverLink {
			c.Round(l.linkRect, ctrlRad, s.rowHover)
		}

		iconRect := image.Rect(r.Min.X+px(14), r.Min.Y, r.Min.X+px(42), r.Max.Y)
		iconTint := s.secondary
		if row.link && hover == hoverLink {
			iconTint = s.link
		}
		c.Text(iconRect, row.icon, fluent.Font{Size: 16, Icon: true}, iconTint, fluent.Center)

		textLeft := r.Min.X + px(48)
		textRight := r.Max.X - px(16)
		valColor := s.text
		if row.link {
			textRight = l.linkRect.Max.X - px(6)
			valColor = s.link
		}
		labelRect := image.Rect(textLeft, r.Min.Y+px(10), textRight, r.Min.Y+px(26))
		valueRect := image.Rect(textLeft, r.Min.Y+px(28), textRight, r.Min.Y+px(50))
		c.Text(labelRect, row.label, fluent.Font{Size: 12}, s.secondary, fluent.Left)
		c.Text(valueRect, row.value, fluent.Font{Size: 14}, valColor, fluent.Left)

		if row.link {
			// Fluent standard button: [Copy icon] Copy / [✓] Copied
			btnBg, btnBorder, btnTxt := s.btnBg, s.btnBorder, s.btnText
			btnIcon, btnLabel := "\uE8C8", cat.AboutCopy
			if copied {
				btnBg, btnBorder, btnTxt = s.copiedBg, s.copiedBorder, s.copiedText
				btnIcon, btnLabel = "\uE73E", cat.AboutCopied
			} else if pressed == hoverCopy && hover == hoverCopy {
				btnBg = s.btnPressBg
			} else if hover == hoverCopy {
				btnBg = s.btnHoverBg
			}
			c.Round(l.copyRect.Inset(1), max(ctrlRad-1, 1), btnBg)
			c.StrokeRound(l.copyRect, ctrlRad, btnBorder)
			if copied {
				c.Text(image.Rect(l.copyRect.Min.X+px(7), l.copyRect.Min.Y, l.copyRect.Min.X+px(23), l.copyRect.Max.Y), btnIcon, fluent.Font{Size: 12, Icon: true}, btnTxt, fluent.Center)
				c.Text(image.Rect(l.copyRect.Min.X+px(25), l.copyRect.Min.Y, l.copyRect.Max.X-px(6), l.copyRect.Max.Y), btnLabel, fluent.Font{Size: 13}, btnTxt, fluent.Center)
			} else {
				c.Text(image.Rect(l.copyRect.Min.X+px(11), l.copyRect.Min.Y, l.copyRect.Min.X+px(27), l.copyRect.Max.Y), btnIcon, fluent.Font{Size: 13, Icon: true}, btnTxt, fluent.Center)
				c.Text(image.Rect(l.copyRect.Min.X+px(30), l.copyRect.Min.Y, l.copyRect.Max.X-px(8), l.copyRect.Max.Y), btnLabel, fluent.Font{Size: 13}, btnTxt, fluent.Center)
			}

			// Fluent subtle icon button: open in browser
			openTint := s.secondary
			if pressed == hoverOpen && hover == hoverOpen {
				c.Round(l.openRect, ctrlRad, s.iconBtnPress)
				openTint = s.text
			} else if hover == hoverOpen {
				c.Round(l.openRect, ctrlRad, s.iconBtnHover)
				openTint = s.text
			}
			c.Text(l.openRect, "\uE8A7", fluent.Font{Size: 14, Icon: true}, openTint, fluent.Center)
		}
	}
	c.Text(l.projectsTitle, cat.AboutOpenSource, fluent.Font{Size: 14, Bold: true}, s.title, fluent.Left)
	drawFluentCard(l.projectsCard)
	drawAboutProjects(c, l, s, hover, pressed, t.HighContrast)
	c.Rect = bounds
	l.scrollbar().draw(c, t, hover == hoverScroll, pressed == hoverScroll)
	c.Commit()
}

func drawAboutProjects(c *fluent.Canvas, l aboutLayout, s aboutStyle, hover, pressed aboutHover, highContrast bool) {
	px := l.px
	for i, project := range openSourceProjects {
		r := l.projectRects[i]
		if !r.Overlaps(c.Rect) {
			continue
		}
		if i > 0 {
			c.Fill(image.Rect(r.Min.X+px(14), r.Min.Y, r.Max.X-px(14), r.Min.Y+1), s.divider)
		}
		target := hoverProject + aboutHover(i)
		text, secondary, link := s.text, s.secondary, s.link
		if hover == target {
			bg := s.rowHover
			if pressed == target {
				bg = s.iconBtnPress
			}
			c.Round(r.Inset(px(4)), px(4), bg)
			if highContrast {
				text, secondary, link = s.rowHoverText, s.rowHoverText, s.rowHoverText
			}
		}
		credit := openSourceProjectCredit(project.name)
		x, y, right := r.Min.X+px(16), r.Min.Y, r.Max.X-px(46)
		mid := (x + right) / 2
		c.Text(image.Rect(x, y+px(8), mid, y+px(30)), project.name, fluent.Font{Size: 14, Bold: true}, text, fluent.Left)
		c.Text(image.Rect(mid, y+px(8), right, y+px(30)), credit.Author, fluent.Font{Size: 12}, secondary, fluent.Right)
		c.Text(image.Rect(x, y+px(30), right, y+px(50)), credit.Usage, fluent.Font{Size: 13}, secondary, fluent.Left)
		c.Text(image.Rect(x, y+px(50), right, y+px(71)), project.url, fluent.Font{Size: 12}, link, fluent.Left)
		c.Text(image.Rect(right+px(6), y, r.Max.X-px(10), r.Max.Y), "\uE8A7", fluent.Font{Size: 14, Icon: true}, secondary, fluent.Center)
	}
}

// drawLumaPodAppIcon draws the exact 5-bar waveform icon from icon.xml onto c.
func drawLumaPodAppIcon(c *fluent.Canvas, r image.Rectangle, rim color.NRGBA) {
	if r.Empty() {
		return
	}
	rad := int(math.Round(float64(r.Dx()) * 24.0 / 96.0))
	c.Round(r, rad, color.NRGBA{0x19, 0x17, 0x22, 0xFF})
	c.StrokeRound(r, rad, rim)

	// Coordinates from platforms/android-app/app/src/main/res/drawable/icon.xml
	// (viewport 96x96, origin 48,48, strokeWidth 8 with round caps).
	type barSpec struct {
		cx, halfH float64
		col       color.NRGBA
	}
	bars := [5]barSpec{
		{-24, 10, color.NRGBA{0xAA, 0x83, 0xFF, 0xFF}},
		{-12, 21, color.NRGBA{0xAA, 0x83, 0xFF, 0xFF}},
		{0, 30, color.NRGBA{0xF2, 0x9A, 0xDC, 0xFF}},
		{12, 19, color.NRGBA{0x7A, 0xBE, 0xFF, 0xFF}},
		{24, 9, color.NRGBA{0x7A, 0xBE, 0xFF, 0xFF}},
	}
	sx := float64(r.Dx()) / 96.0
	sy := float64(r.Dy()) / 96.0
	barW := max(2, int(math.Round(8.0*sx)))
	centerX := float64(r.Min.X) + float64(r.Dx())/2.0
	centerY := float64(r.Min.Y) + float64(r.Dy())/2.0
	for _, b := range bars {
		x0 := int(math.Round(centerX + b.cx*sx - float64(barW)/2.0))
		h := max(barW, int(math.Round(2.0*b.halfH*sy)))
		y0 := int(math.Round(centerY - float64(h)/2.0))
		c.Round(image.Rect(x0, y0, x0+barW, y0+h), barW/2, b.col)
	}
}

type aboutState struct {
	hwnd          uintptr
	layout        aboutLayout
	theme         fluent.Theme
	acrylic       bool
	frame         *fluent.Canvas
	hover         aboutHover
	pressed       aboutHover
	trackingMouse bool
	mouse         image.Point
	wheelDelta    int
	dragOffset    int
	copied        bool
	done          bool
}

func (st *aboutState) scrollTo(y int) {
	l := &st.layout
	y = max(0, min(y, l.contentHeight-l.height))
	if y == l.scroll {
		return
	}
	l.scroll = y
	if st.pressed != hoverScroll {
		st.pressed = hoverNone
		st.hover = hoverNone
		if st.trackingMouse {
			st.hover = l.hitTest(st.mouse)
		}
	}
	procInvalidateRect.Call(st.hwnd, 0, 0)
}

func (st *aboutState) scrollCommand(cmd uint16, pos int) {
	l := &st.layout
	step := l.px(aboutProjectHeight / 2)
	switch cmd {
	case 0: // SB_LINEUP
		st.scrollTo(l.scroll - step)
	case 1: // SB_LINEDOWN
		st.scrollTo(l.scroll + step)
	case 2: // SB_PAGEUP
		st.scrollTo(l.scroll - l.height + step)
	case 3: // SB_PAGEDOWN
		st.scrollTo(l.scroll + l.height - step)
	case 4, 5: // SB_THUMBPOSITION, SB_THUMBTRACK
		st.scrollTo(pos)
	case 6: // SB_TOP
		st.scrollTo(0)
	case 7: // SB_BOTTOM
		st.scrollTo(l.contentHeight)
	}
}

// Map virtual keys to the same commands as WM_VSCROLL.
var aboutScrollKeys = map[uintptr]uint16{
	0x26: 0, 0x28: 1, // Up, Down
	0x21: 2, 0x22: 3, // Page Up, Page Down
	0x24: 6, 0x23: 7, // Home, End
}

var (
	aboutRegOnce sync.Once
	aboutClass   *uint16
	aboutMu      sync.Mutex
	activeAbouts = map[uintptr]*aboutState{}
	aboutHwnd    atomic.Uintptr
)

func ensureAboutClass() (*uint16, uintptr) {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	aboutRegOnce.Do(func() {
		aboutClass, _ = syscall.UTF16PtrFromString("LumaPodAboutDialog")
		cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
		icon, _, _ := procLoadImageW.Call(hInst, 1, 1, 0, 0, 0x0040|0x8000) // IMAGE_ICON, LR_DEFAULTSIZE|LR_SHARED
		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   syscall.NewCallback(aboutWndProc),
			hInstance:     hInst,
			hIcon:         icon,
			hIconSm:       icon,
			hCursor:       cursor,
			lpszClassName: aboutClass,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
	return aboutClass, hInst
}

func applyWindowTitleTheme(hwnd uintptr, dark bool) {
	if procDwmSetWindowAttribute.Find() != nil {
		return
	}
	var v uint32
	if dark {
		v = 1
	}
	hr, _, _ := procDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
	if int32(hr) < 0 {
		procDwmSetWindowAttribute.Call(hwnd, 19, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
	}
}

func applyAboutBackdrop(hwnd uintptr, theme fluent.Theme) bool {
	applyWindowTitleTheme(hwnd, !theme.Light && !theme.HighContrast)
	if theme.TryAcrylic(hwnd) {
		return true
	}
	if procDwmSetWindowAttribute.Find() == nil {
		none := uint32(1) // DWMSBT_NONE
		procDwmSetWindowAttribute.Call(hwnd, 38, uintptr(unsafe.Pointer(&none)), unsafe.Sizeof(none))
	}
	if procDwmExtendFrame.Find() == nil {
		margins := [4]int32{0, 0, 0, 0}
		procDwmExtendFrame.Call(hwnd, uintptr(unsafe.Pointer(&margins)))
	}
	return false
}

func aboutWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	aboutMu.Lock()
	st := activeAbouts[hwnd]
	aboutMu.Unlock()
	if st == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}

	pt := image.Pt(int(int16(lParam)), int(int16(lParam>>16)))
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintStruct
		dc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if dc != 0 {
			if st.frame != nil {
				renderAbout(st.frame, st.layout, st.theme, st.acrylic, st.hover, st.pressed, st.copied)
				st.frame.Paint(dc)
			}
			procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		}
		return 0
	case wmSetCursor:
		if uint16(lParam&0xFFFF) == htClient {
			id := uintptr(idcArrow)
			if st.hover != hoverNone && st.hover != hoverScroll {
				id = idcHand
			}
			cur, _, _ := procLoadCursorW.Call(0, id)
			if cur != 0 {
				procSetCursor.Call(cur)
				return 1
			}
		}
	case wmMouseMove:
		st.mouse = pt
		if !st.trackingMouse && pt.In(image.Rect(0, 0, st.layout.width, st.layout.height)) {
			tme := trackMouseEventStruct{cbSize: uint32(unsafe.Sizeof(trackMouseEventStruct{})), dwFlags: 2, hwndTrack: hwnd}
			procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			st.trackingMouse = true
		}
		if st.pressed == hoverScroll {
			st.scrollTo(st.layout.scrollbar().scrollAt(pt.Y - st.dragOffset))
			return 0
		}
		if next := st.layout.hitTest(pt); next != st.hover {
			st.hover = next
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmMouseWheel:
		st.wheelDelta += int(int16(wParam>>16)) * st.layout.px(aboutProjectHeight)
		st.scrollTo(st.layout.scroll - st.wheelDelta/120)
		st.wheelDelta %= 120
		return 0
	case wmVScroll:
		st.scrollCommand(uint16(wParam), int(uint16(wParam>>16)))
		return 0
	case wmMouseLeave:
		st.trackingMouse = false
		if st.pressed == hoverScroll {
			return 0
		}
		if st.hover != hoverNone || st.pressed != hoverNone {
			st.hover = hoverNone
			st.pressed = hoverNone
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmCancelMode, wmCaptureChanged:
		if st.pressed == hoverScroll {
			st.pressed, st.hover = hoverNone, hoverNone
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		// DefWindowProc releases capture on WM_CANCELMODE.
	case wmLButtonDown:
		bar := st.layout.scrollbar()
		if pt.In(bar.track) {
			st.mouse, st.hover = pt, hoverScroll
			st.pressed = hoverNone
			switch {
			case pt.In(bar.thumb):
				st.pressed = hoverScroll
				st.dragOffset = pt.Y - bar.thumb.Min.Y
				procSetCapture.Call(hwnd)
			case pt.Y < bar.thumb.Min.Y:
				st.scrollCommand(2, 0) // SB_PAGEUP
			default:
				st.scrollCommand(3, 0) // SB_PAGEDOWN
			}
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
		if next := st.layout.hitTest(pt); next != st.pressed {
			st.pressed = next
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmLButtonUp:
		hit := st.layout.hitTest(pt)
		pressed := st.pressed
		st.pressed = hoverNone
		if pressed == hoverScroll {
			st.mouse, st.hover = pt, hit
			procReleaseCapture.Call()
		} else if hit != hoverNone && hit == pressed {
			switch hit {
			case hoverCopy:
				if copyTextToClipboard(hwnd, aboutProjectURL) {
					st.copied = true
					procSetTimer.Call(hwnd, aboutCopyTimerID, aboutCopyResetMS, 0)
				}
			case hoverLink, hoverOpen:
				openProjectURL(aboutProjectURL)
			default:
				if hit >= hoverProject {
					openProjectURL(openSourceProjects[hit-hoverProject].url)
				}
			}
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmTimer:
		if wParam == aboutCopyTimerID {
			procKillTimer.Call(hwnd, aboutCopyTimerID)
			if st.copied {
				st.copied = false
				procInvalidateRect.Call(hwnd, 0, 0)
			}
		}
		return 0
	case wmSettingChange, wmThemeChanged, wmDwmCompositionChanged:
		st.theme = fluent.SystemTheme()
		st.acrylic = applyAboutBackdrop(hwnd, st.theme)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmAboutLanguageChanged:
		if title, err := syscall.UTF16PtrFromString(i18n.T().AboutTitle); err == nil {
			procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(title)))
		}
		next := buildAboutLayout(st.layout.scale)
		next.height = st.layout.height
		next.scroll = max(0, min(st.layout.scroll, max(0, next.contentHeight-next.height)))
		st.layout = next
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmKeyDown:
		if wParam == 0x1B || wParam == 0x0D { // Escape / Enter
			st.done = true
			return 0
		}
		if cmd, ok := aboutScrollKeys[wParam]; ok {
			st.scrollCommand(cmd, 0)
			return 0
		}
	case wmClose:
		st.done = true
		return 0
	case wmDestroy:
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func copyTextToClipboard(hwnd uintptr, text string) bool {
	u16, err := syscall.UTF16FromString(text)
	if err != nil || len(u16) == 0 {
		return false
	}
	ok, _, _ := procOpenClipboard.Call(hwnd)
	if ok == 0 {
		return false
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()

	nBytes := uintptr(len(u16) * 2)
	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, nBytes)
	if hMem == 0 {
		return false
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return false
	}
	procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&u16[0])), nBytes)
	procGlobalUnlock.Call(hMem)

	res, _, _ := procSetClipboardData.Call(cfUnicodeText, hMem)
	if res == 0 {
		procGlobalFree.Call(hMem)
		return false
	}
	return true
}

func openProjectURL(url string) {
	verb, _ := syscall.UTF16PtrFromString("open")
	target, _ := syscall.UTF16PtrFromString(url)
	procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), 0, 0, 1)
}

// RefreshAboutLanguage updates the open About dialog (if any) after an active language change.
func RefreshAboutLanguage() {
	if h := aboutHwnd.Load(); h != 0 {
		procPostMessageW.Call(h, wmAboutLanguageChanged, 0, 0)
	}
}

// ShowAboutDialog displays the Fluent About dialog matching the tray menu's
// Windows 11 Acrylic material and system accent theme. If already open, it brings
// the existing window to the foreground.
func ShowAboutDialog(_ uintptr) {
	if existing := aboutHwnd.Load(); existing != 0 {
		procShowWindow.Call(existing, swRestore)
		procSetForegroundWindow.Call(existing)
		return
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		cls, hInst := ensureAboutClass()
		var curPt struct{ x, y int32 }
		procGetCursorPos.Call(uintptr(unsafe.Pointer(&curPt)))
		work, scale := fluent.WorkArea(image.Pt(int(curPt.x), int(curPt.y)))
		layout := buildAboutLayout(scale)

		const (
			style   = wsOverlapped | wsCaption | wsSysMenu
			exStyle = 0
		)
		rc := winRect{0, 0, int32(layout.width), int32(layout.height)}
		dpi := uint32(math.Round(scale * 96))
		if procAdjustWindowRectExDPI.Find() == nil && dpi >= 96 {
			procAdjustWindowRectExDPI.Call(uintptr(unsafe.Pointer(&rc)), style, 0, exStyle, uintptr(dpi))
		} else {
			procAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&rc)), style, 0, exStyle)
		}
		winW := int(rc.right - rc.left)
		winH := int(rc.bottom - rc.top)
		if excess := winH - work.Dy() + layout.px(24); excess > 0 {
			layout.height -= excess
			winH -= excess
		}
		posX := work.Min.X + (work.Dx()-winW)/2
		posY := work.Min.Y + (work.Dy()-winH)/2
		posX = max(work.Min.X, min(posX, work.Max.X-winW))
		posY = max(work.Min.Y, min(posY, work.Max.Y-winH))

		title, _ := syscall.UTF16PtrFromString(i18n.T().AboutTitle)
		hwnd, _, _ := procCreateWindowExW.Call(
			exStyle,
			uintptr(unsafe.Pointer(cls)),
			uintptr(unsafe.Pointer(title)),
			style,
			uintptr(posX), uintptr(posY), uintptr(winW), uintptr(winH),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			return
		}
		if !aboutHwnd.CompareAndSwap(0, hwnd) {
			procDestroyWindow.Call(hwnd)
			if existing := aboutHwnd.Load(); existing != 0 {
				procShowWindow.Call(existing, swRestore)
				procSetForegroundWindow.Call(existing)
			}
			return
		}
		defer aboutHwnd.CompareAndSwap(hwnd, 0)

		theme := fluent.SystemTheme()
		acrylic := applyAboutBackdrop(hwnd, theme)

		frame := fluent.NewCanvas(layout.width, layout.height, scale)
		if frame == nil {
			procDestroyWindow.Call(hwnd)
			return
		}
		defer frame.Close()

		st := &aboutState{
			hwnd:    hwnd,
			layout:  layout,
			theme:   theme,
			acrylic: acrylic,
			frame:   frame,
		}
		aboutMu.Lock()
		activeAbouts[hwnd] = st
		aboutMu.Unlock()
		defer func() {
			procKillTimer.Call(hwnd, aboutCopyTimerID)
			aboutMu.Lock()
			delete(activeAbouts, hwnd)
			aboutMu.Unlock()
			procDestroyWindow.Call(hwnd)
		}()

		procShowWindow.Call(hwnd, swShow)
		procUpdateWindow.Call(hwnd)
		procSetForegroundWindow.Call(hwnd)

		var m msgStruct
		for !st.done {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	<-done
}
