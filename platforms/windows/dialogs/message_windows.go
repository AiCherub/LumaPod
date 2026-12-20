// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package dialogs

import (
	"image"
	"math"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"lumapod/windows/i18n"
	"lumapod/windows/internal/fluent"
)

const (
	messageClientWidth = 440
	messageMaxHeight   = 560
	messageFooterH     = 60
)

type messageKind uint8

const (
	messageInfo messageKind = iota
	messageError
)

type messageHover uint8

const (
	msgHoverNone messageHover = iota
	msgHoverOK
)

type messageLayout struct {
	scale         float64
	width         int
	height        int
	viewportH     int
	contentHeight int
	scroll        int

	cardRect  image.Rectangle
	badgeRect image.Rectangle
	titleRect image.Rectangle
	bodyRect  image.Rectangle
	paras     []messagePara

	footerRect image.Rectangle
	okRect     image.Rectangle
}

type messagePara struct {
	text string
	rect image.Rectangle
}

func (l *messageLayout) px(v int) int { return int(math.Round(float64(v) * l.scale)) }

func buildMessageLayout(scale float64, title, body string) messageLayout {
	if scale <= 0 {
		scale = 1
	}
	l := messageLayout{scale: scale}
	px := l.px
	l.width = px(messageClientWidth)

	margin := px(16)
	padX := px(18)
	padY := px(18)
	badgeSz := px(36)
	badgeGap := px(14)

	cardW := l.width - 2*margin
	cardLeft := margin
	cardTop := px(14)

	l.badgeRect = image.Rect(
		cardLeft+padX,
		cardTop+padY,
		cardLeft+padX+badgeSz,
		cardTop+padY+badgeSz,
	)

	textLeft := l.badgeRect.Max.X + badgeGap
	textRight := cardLeft + cardW - padX
	textW := max(px(120), textRight-textLeft)

	titleH := fluent.MeasureWrapHeight(textW, scale, title, fluent.Font{Size: 16, Bold: true})
	titleH = max(px(24), titleH+px(4))
	l.titleRect = image.Rect(textLeft, cardTop+padY-px(1), textRight, cardTop+padY-px(1)+titleH)

	bodyTop := l.titleRect.Max.Y + px(8)
	normalized := strings.ReplaceAll(body, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	curY := bodyTop
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			curY += px(10)
			continue
		}
		h := fluent.MeasureWrapHeight(textW, scale, line, fluent.Font{Size: 13})
		h = max(px(20), h+px(4))
		r := image.Rect(textLeft, curY, textRight, curY+h)
		l.paras = append(l.paras, messagePara{text: line, rect: r})
		curY = r.Max.Y + px(2)
	}
	if curY == bodyTop {
		curY = bodyTop + px(20)
	}
	l.bodyRect = image.Rect(textLeft, bodyTop, textRight, curY)

	cardBottom := max(l.badgeRect.Max.Y, l.bodyRect.Max.Y) + padY
	l.cardRect = image.Rect(cardLeft, cardTop, cardLeft+cardW, cardBottom)
	l.contentHeight = l.cardRect.Max.Y + px(14)

	footerH := px(messageFooterH)
	maxViewH := px(messageMaxHeight) - footerH
	l.viewportH = min(l.contentHeight, maxViewH)
	l.height = l.viewportH + footerH
	l.updateFooter()
	return l
}

func (l *messageLayout) updateFooter() {
	px := l.px
	footerH := px(messageFooterH)
	l.viewportH = max(px(80), l.height-footerH)
	l.footerRect = image.Rect(0, l.viewportH, l.width, l.height)
	btnW := px(96)
	btnH := px(32)
	btnX := l.width - px(16) - btnW
	btnY := l.footerRect.Min.Y + (footerH-btnH)/2
	l.okRect = image.Rect(btnX, btnY, btnX+btnW, btnY+btnH)
}

func (l *messageLayout) maxScroll() int {
	return max(0, l.contentHeight-l.viewportH)
}

func (l *messageLayout) hitTest(p image.Point) messageHover {
	if p.In(l.okRect) {
		return msgHoverOK
	}
	return msgHoverNone
}

func renderMessageDialog(c *fluent.Canvas, l messageLayout, t fluent.Theme, acrylic bool, kind messageKind, title, body, okLabel string, hover, pressed messageHover, okFocused bool) {
	clear(c.Pix)
	s := makeFluentDialogStyle(t, acrylic)
	px := l.px

	// Fill full background (Acrylic tint or solid Fluent base).
	c.Fill(c.Rect, s.windowBg)

	// Draw scrollable card area clipped to the viewport above the footer.
	full := c.RGBA
	viewBounds := image.Rect(0, 0, l.width, l.viewportH)
	c.RGBA = full.SubImage(viewBounds).(*image.RGBA)
	c.Rect = viewBounds.Add(image.Pt(0, l.scroll))

	drawDialogCard(c, l.cardRect, px(8), s)

	glyph := "\uE946"
	badgeBg, badgeBorder, badgeFg := s.badgeBg, s.badgeBorder, s.badgeFg
	if kind == messageError {
		glyph = "\uEA39"
		badgeBg, badgeBorder, badgeFg = s.errorBg, s.errorBorder, s.errorFg
	}
	drawDialogBadge(c, l.badgeRect, glyph, badgeBg, badgeBorder, badgeFg)

	c.TextWrap(l.titleRect, title, fluent.Font{Size: 16, Bold: true}, s.title, fluent.Left)
	for _, p := range l.paras {
		if p.rect.Overlaps(c.Rect) {
			c.TextWrap(p.rect, p.text, fluent.Font{Size: 13}, s.text, fluent.Left)
		}
	}

	// Restore full canvas for scrollbar and pinned footer.
	c.RGBA = full
	c.Rect = full.Rect

	if limit := l.maxScroll(); limit > 0 {
		pad := px(10)
		trackH := l.viewportH - 2*pad
		if trackH > px(20) {
			thumbH := max(px(24), trackH*l.viewportH/l.contentHeight)
			top := pad + ((trackH-thumbH)*l.scroll+limit/2)/limit
			w := px(4)
			left := l.width - px(8)
			c.Round(image.Rect(left, top, left+w, top+thumbH), w/2, t.Rail)
		}
	}

	// Footer action bar.
	c.Fill(l.footerRect, s.footerBg)
	c.Fill(image.Rect(0, l.footerRect.Min.Y, l.width, l.footerRect.Min.Y+1), s.divider)
	drawDialogButton(c, l.okRect, okLabel, s, true, hover == msgHoverOK, pressed == msgHoverOK, okFocused, t.HighContrast)

	c.Commit()
}

type messageState struct {
	hwnd          uintptr
	kind          messageKind
	title         string
	body          string
	okLabel       string
	layout        messageLayout
	theme         fluent.Theme
	acrylic       bool
	frame         *fluent.Canvas
	hover         messageHover
	pressed       messageHover
	okFocused     bool
	trackingMouse bool
	wheelDelta    int
	done          bool
}

func (st *messageState) scrollTo(y int) {
	y = max(0, min(y, st.layout.maxScroll()))
	if y == st.layout.scroll {
		return
	}
	st.layout.scroll = y
	procInvalidateRect.Call(st.hwnd, 0, 0)
}

var (
	msgRegOnce     sync.Once
	msgClass       *uint16
	msgMu          sync.Mutex
	activeMessages = map[uintptr]*messageState{}
)

func ensureMessageClass() (*uint16, uintptr) {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	msgRegOnce.Do(func() {
		msgClass, _ = syscall.UTF16PtrFromString("LumaPodFluentMessageDialog")
		cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
		icon := loadAppIcon(hInst)
		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   syscall.NewCallback(messageWndProc),
			hInstance:     hInst,
			hIcon:         icon,
			hIconSm:       icon,
			hCursor:       cursor,
			lpszClassName: msgClass,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
	return msgClass, hInst
}

func messageWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	msgMu.Lock()
	st := activeMessages[hwnd]
	msgMu.Unlock()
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
				renderMessageDialog(st.frame, st.layout, st.theme, st.acrylic, st.kind, st.title, st.body, st.okLabel, st.hover, st.pressed, st.okFocused)
				st.frame.Paint(dc)
			}
			procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		}
		return 0
	case wmSetCursor:
		if uint16(lParam&0xFFFF) == htClient {
			id := uintptr(idcArrow)
			if st.hover == msgHoverOK {
				id = idcHand
			}
			cur, _, _ := procLoadCursorW.Call(0, id)
			if cur != 0 {
				procSetCursor.Call(cur)
				return 1
			}
		}
	case wmMouseMove:
		if !st.trackingMouse {
			tme := trackMouseEventStruct{cbSize: uint32(unsafe.Sizeof(trackMouseEventStruct{})), dwFlags: 2, hwndTrack: hwnd}
			procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			st.trackingMouse = true
		}
		if next := st.layout.hitTest(pt); next != st.hover {
			st.hover = next
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmMouseLeave:
		st.trackingMouse = false
		if st.hover != msgHoverNone || st.pressed != msgHoverNone {
			st.hover = msgHoverNone
			st.pressed = msgHoverNone
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmLButtonDown:
		if next := st.layout.hitTest(pt); next != st.pressed {
			st.pressed = next
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmLButtonUp:
		hit := st.layout.hitTest(pt)
		pressed := st.pressed
		st.pressed = msgHoverNone
		if hit == msgHoverOK && pressed == msgHoverOK {
			st.done = true
			return 0
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmMouseWheel:
		if st.layout.maxScroll() > 0 {
			st.wheelDelta += int(int16(wParam>>16)) * st.layout.px(48)
			st.scrollTo(st.layout.scroll - st.wheelDelta/120)
			st.wheelDelta %= 120
		}
		return 0
	case wmKeyDown:
		switch wParam {
		case vkEscape, vkReturn, vkSpace:
			st.done = true
			return 0
		case vkTab:
			st.okFocused = !st.okFocused
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		case 0x26: // Up
			st.scrollTo(st.layout.scroll - st.layout.px(32))
			return 0
		case 0x28: // Down
			st.scrollTo(st.layout.scroll + st.layout.px(32))
			return 0
		case 0x21: // Page Up
			st.scrollTo(st.layout.scroll - st.layout.viewportH + st.layout.px(32))
			return 0
		case 0x22: // Page Down
			st.scrollTo(st.layout.scroll + st.layout.viewportH - st.layout.px(32))
			return 0
		}
	case wmSettingChange, wmThemeChanged, wmDwmCompositionChanged:
		st.theme = fluent.SystemTheme()
		st.acrylic = applyAboutBackdrop(hwnd, st.theme)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmClose:
		st.done = true
		return 0
	case wmDestroy:
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func showMessageBoxFallback(owner uintptr, title, message string, kind messageKind) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(message)
	icon := uintptr(mbIconInformation)
	if kind == messageError {
		icon = mbIconError
	}
	procMessageBoxW.Call(owner, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)),
		mbOK|icon|mbSetForeground|mbTopmost)
}

func showFluentMessage(owner uintptr, title, message string, kind messageKind) {
	if strings.TrimSpace(title) == "" {
		title = aboutAppName
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		cls, hInst := ensureMessageClass()
		work, scale := cursorWorkArea()
		layout := buildMessageLayout(scale, title, message)

		const (
			style   = wsOverlapped | wsCaption | wsSysMenu
			exStyle = wsExTopmost
		)
		winW, winH := adjustDialogWindowSize(layout.width, layout.height, scale, style, exStyle)
		if excess := winH - work.Dy() + layout.px(24); excess > 0 {
			layout.height = max(layout.px(180), layout.height-excess)
			layout.updateFooter()
			winW, winH = adjustDialogWindowSize(layout.width, layout.height, scale, style, exStyle)
		}
		pos := centerInWorkArea(work, winW, winH)

		caption, _ := syscall.UTF16PtrFromString(title)
		hwnd, _, _ := procCreateWindowExW.Call(
			exStyle,
			uintptr(unsafe.Pointer(cls)),
			uintptr(unsafe.Pointer(caption)),
			style,
			uintptr(pos.X), uintptr(pos.Y), uintptr(winW), uintptr(winH),
			owner, 0, hInst, 0,
		)
		if hwnd == 0 {
			showMessageBoxFallback(owner, title, message, kind)
			return
		}

		frame := fluent.NewCanvas(layout.width, layout.height, scale)
		if frame == nil {
			procDestroyWindow.Call(hwnd)
			showMessageBoxFallback(owner, title, message, kind)
			return
		}
		defer frame.Close()

		theme := fluent.SystemTheme()
		acrylic := applyAboutBackdrop(hwnd, theme)
		okLabel := i18n.T().BtnOK
		if strings.TrimSpace(okLabel) == "" {
			okLabel = "OK"
		}

		st := &messageState{
			hwnd:      hwnd,
			kind:      kind,
			title:     title,
			body:      message,
			okLabel:   okLabel,
			layout:    layout,
			theme:     theme,
			acrylic:   acrylic,
			frame:     frame,
			okFocused: true,
		}
		msgMu.Lock()
		activeMessages[hwnd] = st
		msgMu.Unlock()
		defer func() {
			msgMu.Lock()
			delete(activeMessages, hwnd)
			msgMu.Unlock()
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

// ShowInfo displays a Fluent Design informational dialog.
func ShowInfo(owner uintptr, title, message string) {
	showFluentMessage(owner, title, message, messageInfo)
}

// ShowError displays a Fluent Design error dialog.
func ShowError(owner uintptr, title, message string) {
	showFluentMessage(owner, title, message, messageError)
}
