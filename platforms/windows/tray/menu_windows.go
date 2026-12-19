// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package tray

import (
	"image"
	"math"
	"slices"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"lumapod/core/api"
	"lumapod/windows/internal/fluent"
)

var (
	procShowWindow      = user32.NewProc("ShowWindow")
	procInvalidateRect  = user32.NewProc("InvalidateRect")
	procBeginPaint      = user32.NewProc("BeginPaint")
	procEndPaint        = user32.NewProc("EndPaint")
	procSetCapture      = user32.NewProc("SetCapture")
	procReleaseCapture  = user32.NewProc("ReleaseCapture")
	procTrackMouseEvent = user32.NewProc("TrackMouseEvent")
	procLoadCursorW     = user32.NewProc("LoadCursorW")
	procSetWindowLongW  = user32.NewProc("SetWindowLongW")
	procSetTimer        = user32.NewProc("SetTimer")
	procKillTimer       = user32.NewProc("KillTimer")
)

const (
	wsPopup        = 0x80000000
	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	wsExLayered    = 0x00080000
	wsExNoActivate = 0x08000000
	idcArrow       = 32512

	wmActivate              = 0x0006
	wmPaint                 = 0x000F
	wmEraseBkgnd            = 0x0014
	wmMouseActivate         = 0x0021
	wmNCHitTest             = 0x0084
	wmKeyDown               = 0x0100
	wmTimer                 = 0x0113
	wmMouseMove             = 0x0200
	wmLButtonDown           = 0x0201
	wmMouseWheel            = 0x020A
	wmMouseLeave            = 0x02A3
	wmCaptureChg            = 0x0215
	wmDwmCompositionChanged = 0x031E
	submenuTimer            = 1
	previewTimer            = 2
	previewIntervalMS       = 5000
)

type rect struct{ left, top, right, bottom int32 }

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     rect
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

// All windows in a menu tree live on the tray thread. Only the root takes
// focus. Children receive pointer events directly and share its keyboard input.
type fluentMenu struct {
	rows                             menuRows
	theme                            fluent.Theme
	scale                            float64
	work                             image.Rectangle
	pos                              image.Point
	width, height, maxScroll, scroll int
	parent, child                    *fluentMenu
	onClose                          func()
	onPreviewTick                    func()
	hwnd                             uintptr
	frame                            *fluent.Canvas
	panel                            []byte
	acrylic                          bool
	connected                        bool
	deviceID                         string

	hoverIdx, pressedIdx, draggingIdx, childIdx    int
	trackingMouse, hoverMute, hoverThumb, keyboard bool
	wheelDelta                                     int
	lastVolSent                                    time.Time
	lastPct, restorePct                            int
}

var (
	fluentMenuRegOnce sync.Once
	fluentMenuClass   *uint16
	activeFluentMenus = map[uintptr]*fluentMenu{}
)

func ensureFluentMenuClass() (*uint16, uintptr) {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	fluentMenuRegOnce.Do(func() {
		fluentMenuClass, _ = syscall.UTF16PtrFromString("LumaPodFluentTrayMenu")
		cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   syscall.NewCallback(fluentMenuWndProc),
			hInstance:     hInst,
			hCursor:       cursor,
			lpszClassName: fluentMenuClass,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
	return fluentMenuClass, hInst
}

func (m *fluentMenu) px(v int) int { return int(math.Round(float64(v) * m.scale)) }

func (m *fluentMenu) layout(width int) {
	px := m.px
	m.width = min(px(width), m.work.Dx()-px(12))
	if p := m.parent; p != nil {
		// A few pixels of ellipsis are preferable to obscuring the parent
		// on a narrow display. Leave room for the icon and color preview.
		room := max(p.pos.X-m.work.Min.X, m.work.Max.X-p.pos.X-p.width)
		m.width = min(m.width, max(px(144), room-px(6)-px(2)))
	}
	m.hoverIdx, m.pressedIdx, m.draggingIdx, m.childIdx = -1, -1, -1, -1
	y := px(5)
	for i := range m.rows {
		r := &m.rows[i]
		r.y0 = y
		switch r.kind {
		case rowHeading:
			y += px(32)
		case rowSeparator:
			y += px(9)
		case rowDetail:
			y += px(21)
		case rowVolumeSlider:
			h := px(38)
			r.muteRect = image.Rect(px(7), y+px(3), px(39), y+h-px(3))
			r.trackRect = image.Rect(px(52), y+px(5), m.width-px(56), y+h-px(5))
			m.lastPct = r.sliderPct
			y += h
		default:
			y += px(30)
		}
		r.y1 = y
	}
	full := y + px(5)
	m.height = min(full, m.work.Dy()-px(12))
	m.maxScroll = full - m.height
}

func (m *fluentMenu) anchor(cursor image.Point) image.Point {
	gap := m.px(6)
	p := image.Pt(cursor.X-m.width/2, cursor.Y-m.height-gap)
	if p.Y < m.work.Min.Y+gap {
		p.Y = cursor.Y + gap
	}
	return m.fit(p)
}

func (m *fluentMenu) fit(p image.Point) image.Point {
	bounds := m.work.Inset(m.px(6))
	return image.Pt(max(bounds.Min.X, min(p.X, bounds.Max.X-m.width)), max(bounds.Min.Y, min(p.Y, bounds.Max.Y-m.height)))
}

func (m *fluentMenu) show(owner uintptr, pos image.Point) bool {
	cls, inst := ensureFluentMenuClass()
	title, _ := syscall.UTF16PtrFromString("LumaPod Menu")
	ex := uintptr(wsExTopmost | wsExToolWindow)
	if m.parent != nil {
		ex |= wsExNoActivate
	}
	hwnd, _, _ := procCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), wsPopup,
		uintptr(pos.X), uintptr(pos.Y), uintptr(m.width), uintptr(m.height), owner, 0, inst, 0)
	if hwnd == 0 {
		return false
	}
	m.pos, m.hwnd = pos, hwnd
	activeFluentMenus[hwnd] = m
	m.acrylic = m.theme.TryAcrylic(hwnd)
	pad := 0
	if !m.acrylic && !m.theme.HighContrast {
		pad = m.px(14)
	}
	m.frame = fluent.NewCanvas(m.width+2*pad, m.height+2*pad, m.scale)
	if m.frame == nil {
		m.close()
		return false
	}
	if !m.acrylic {
		// Keep the shadow outside the content coordinate space.
		m.frame.Rect = m.frame.Rect.Sub(image.Pt(pad, pad))
		procSetWindowLongW.Call(hwnd, ^uintptr(19), ex|wsExLayered) // GWL_EXSTYLE
		m.render()
		if !m.frame.Present(hwnd, pos.Add(m.frame.Rect.Min), 255) {
			m.close()
			return false
		}
	}
	if m.parent == nil {
		if m.onPreviewTick != nil {
			procSetTimer.Call(hwnd, previewTimer, previewIntervalMS, 0)
		}
		procShowWindow.Call(hwnd, 5) // SW_SHOW
		procSetForegroundWindow.Call(hwnd)
	} else {
		procShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
	}
	return true
}

func (m *fluentMenu) root() *fluentMenu {
	for m.parent != nil {
		m = m.parent
	}
	return m
}

func (m *fluentMenu) close() {
	if m == nil || m.hwnd == 0 {
		return
	}
	m.child.close()
	hwnd := m.hwnd
	m.hwnd = 0
	procKillTimer.Call(hwnd, submenuTimer)
	procKillTimer.Call(hwnd, previewTimer)
	delete(activeFluentMenus, hwnd)
	if m.parent != nil {
		m.parent.child = nil
		m.parent.childIdx = -1
	}
	if m.onClose != nil {
		m.onClose()
	}
	procDestroyWindow.Call(hwnd)
	m.frame.Close()
}

func (m *fluentMenu) redraw() {
	if m.hwnd != 0 {
		procInvalidateRect.Call(m.hwnd, 0, 0)
	}
}

func (m *fluentMenu) submenuPosition(sub *fluentMenu, top int) image.Point {
	gap := m.px(2)
	right := m.work.Max.X - m.pos.X - m.width
	left := m.pos.X - m.work.Min.X
	x := m.pos.X + m.width + gap
	// Continue along the cascade when possible. On narrow screens choose
	// the side with more room instead of covering the parent unnecessarily.
	need := sub.width + gap + m.px(6)
	preferLeft := m.parent != nil && m.pos.X < m.parent.pos.X
	if (preferLeft && left >= need) || (right < need && left > right) {
		x = m.pos.X - sub.width - gap
	}
	return sub.fit(image.Pt(x, m.pos.Y+top-m.scroll-m.px(5)))
}

func (m *fluentMenu) openSubmenu(idx int, keyboard bool) {
	if idx < 0 || idx >= len(m.rows) {
		return
	}
	r := m.rows[idx]
	if r.sub == nil || r.disabled {
		return
	}
	procKillTimer.Call(m.hwnd, submenuTimer)
	if m.childIdx != idx {
		m.child.close()
		sub := &fluentMenu{rows: r.sub(), scale: m.scale, work: m.work, theme: m.theme, parent: m}
		if len(sub.rows) == 0 || m.hwnd == 0 {
			return
		}
		sub.layout(r.subWidth)
		if !sub.show(m.hwnd, m.submenuPosition(sub, r.y0)) {
			return
		}
		m.child, m.childIdx = sub, idx
		m.redraw()
	}
	if keyboard {
		m.child.moveSelection(1)
	}
}

func (m *fluentMenu) hitRow(y int) int {
	if y < m.px(4) || y >= m.height-m.px(4) {
		return -1
	}
	y += m.scroll
	for i, r := range m.rows {
		if y >= r.y0 && y < r.y1 {
			return i
		}
	}
	return -1
}

func (m *fluentMenu) activate(idx int, keyboard bool) {
	if idx < 0 || idx >= len(m.rows) {
		return
	}
	r := m.rows[idx]
	if r.disabled {
		return
	}
	switch r.kind {
	case rowAction:
		if r.action != nil {
			m.root().close()
			r.action()
		}
	case rowSubmenu:
		m.openSubmenu(idx, keyboard)
	case rowVolumeSlider:
		m.toggleMute(&m.rows[idx])
	}
}

func (m *fluentMenu) moveSelection(direction int) {
	m.child.close()
	i := m.hoverIdx
	if i < 0 && direction < 0 {
		i = len(m.rows)
	}
	for range m.rows {
		i = (i + direction + len(m.rows)) % len(m.rows)
		r := m.rows[i]
		if r.kind < rowAction || r.disabled {
			continue
		}
		m.hoverIdx, m.keyboard = i, true
		m.hoverMute, m.hoverThumb = false, false
		if r.y0-m.scroll < m.px(5) {
			m.scroll = r.y0 - m.px(5)
		}
		if r.y1-m.scroll > m.height-m.px(5) {
			m.scroll = r.y1 + m.px(5) - m.height
		}
		m.redraw()
		return
	}
}

func (m *fluentMenu) keyDown(key uintptr) {
	for m.child != nil {
		m = m.child
	}
	if m.hwnd != 0 {
		procKillTimer.Call(m.hwnd, submenuTimer)
	}
	if key == 0x1b || (key == 0x25 && m.parent != nil) { // Escape / Left
		parent := m.parent
		m.close()
		if parent != nil {
			parent.redraw()
		}
		return
	}
	if m.draggingIdx >= 0 {
		return
	}
	switch key {
	case 0x26:
		m.moveSelection(-1)
	case 0x28:
		m.moveSelection(1)
	case 0x0d, 0x20:
		m.activate(m.hoverIdx, true)
	case 0x25, 0x27:
		if m.hoverIdx < 0 {
			return
		}
		r := &m.rows[m.hoverIdx]
		if r.kind == rowVolumeSlider {
			step := 2
			if key == 0x25 {
				step = -step
			}
			m.setVolume(r, r.sliderPct+step, true)
		} else if key == 0x27 {
			m.openSubmenu(m.hoverIdx, true)
		}
	}
}

func clampPct(v int) int { return min(100, max(0, v)) }

func sliderPctFromX(r *menuRow, x int) int {
	w := r.trackRect.Dx()
	if w <= 0 {
		return 0
	}
	return clampPct(int(math.Round(float64(x-r.trackRect.Min.X) * 100 / float64(w))))
}

func (m *fluentMenu) setVolume(r *menuRow, pct int, final bool) {
	pct = clampPct(pct)
	if pct != r.sliderPct {
		r.sliderPct = pct
		m.redraw()
	}
	// Always commit the last drag position, including capture loss. Avoid a
	// duplicate send on mouse-up after a simple click.
	if pct != m.lastPct && (final || time.Since(m.lastVolSent) >= 35*time.Millisecond) {
		m.lastVolSent, m.lastPct = time.Now(), pct
		if r.onVolume != nil {
			r.onVolume(float64(pct))
		}
	}
}

func (m *fluentMenu) toggleMute(r *menuRow) {
	if r.onMute != nil {
		r.sliderPct = clampPct(r.onMute())
		m.lastPct = r.sliderPct
		m.redraw()
		return
	}
	if r.sliderPct > 0 {
		m.restorePct = r.sliderPct
		m.setVolume(r, 0, true)
	} else {
		if m.restorePct <= 0 {
			m.restorePct = 40
		}
		m.setVolume(r, m.restorePct, true)
	}
}

func (m *fluentMenu) syncVolume(pct int) {
	if m.draggingIdx >= 0 {
		return
	}
	for i := range m.rows {
		r := &m.rows[i]
		if r.kind == rowVolumeSlider && r.sliderPct != clampPct(pct) {
			r.sliderPct = clampPct(pct)
			m.lastPct = r.sliderPct
			m.redraw()
		}
	}
}

func (m *fluentMenu) syncDetail(s api.Snapshot) {
	for i := range m.rows {
		r := &m.rows[i]
		var next menuRow
		switch r.liveDetail {
		case liveDetailAlbum:
			if s.LightMode != api.LightModeAlbum {
				continue
			}
			next = albumDetailRow(s)
		case liveDetailScreen:
			if s.LightMode != api.LightModeScreen {
				continue
			}
			next = screenDetailRow(s)
		default:
			continue
		}
		if r.text == next.text && slices.Equal(r.swatch, next.swatch) {
			continue
		}
		r.text = next.text
		r.swatch = next.swatch
		m.redraw()
	}
}

func (m *fluentMenu) wheel(p image.Point, delta int) {
	if m.draggingIdx >= 0 {
		return
	}
	for sub := m.child; sub != nil; sub = sub.child {
		if p.Sub(sub.pos).In(image.Rect(0, 0, sub.width, sub.height)) {
			sub.wheel(p, delta)
			return
		}
	}
	p = p.Sub(m.pos)
	if !p.In(image.Rect(0, 0, m.width, m.height)) {
		return
	}
	m.wheelDelta += delta
	n := m.wheelDelta / 120
	m.wheelDelta %= 120
	if n == 0 {
		return
	}
	for i := range m.rows {
		r := &m.rows[i]
		if r.kind == rowVolumeSlider && (m.maxScroll == 0 || m.hitRow(p.Y) == i) {
			m.setVolume(r, r.sliderPct+n*2, true)
			return
		}
	}
	if m.maxScroll > 0 {
		m.child.close()
		m.scroll = max(0, min(m.maxScroll, m.scroll-n*m.px(60)))
		m.hoverIdx = -1
		m.redraw()
	}
}

func (m *fluentMenu) mouseMove(p image.Point) {
	if !m.trackingMouse {
		tme := trackMouseEventStruct{cbSize: uint32(unsafe.Sizeof(trackMouseEventStruct{})), dwFlags: 2, hwndTrack: m.hwnd}
		procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
		m.trackingMouse = true
	}
	if m.draggingIdx >= 0 {
		r := &m.rows[m.draggingIdx]
		m.setVolume(r, sliderPctFromX(r, p.X), false)
		return
	}
	idx := m.hitRow(p.Y)
	p.Y += m.scroll
	mute, thumb := false, false
	if idx >= 0 && m.rows[idx].kind == rowVolumeSlider {
		r := &m.rows[idx]
		mute = p.In(r.muteRect)
		thumb = p.In(r.trackRect.Inset(-m.px(10)))
	}
	if idx == m.hoverIdx && mute == m.hoverMute && thumb == m.hoverThumb && !m.keyboard {
		return
	}
	m.hoverIdx, m.hoverMute, m.hoverThumb, m.keyboard = idx, mute, thumb, false
	if m.parent != nil {
		procKillTimer.Call(m.parent.hwnd, submenuTimer)
	}
	procKillTimer.Call(m.hwnd, submenuTimer)
	if idx != m.childIdx && (m.child != nil || (idx >= 0 && m.rows[idx].sub != nil)) {
		procSetTimer.Call(m.hwnd, submenuTimer, 220, 0)
	}
	m.redraw()
}

func (m *fluentMenu) mouseButton(p image.Point, down bool) {
	if !down && m.draggingIdx >= 0 {
		r := &m.rows[m.draggingIdx]
		m.draggingIdx, m.pressedIdx = -1, -1
		m.hoverThumb = p.Add(image.Pt(0, m.scroll)).In(r.trackRect.Inset(-m.px(10)))
		procReleaseCapture.Call()
		m.setVolume(r, sliderPctFromX(r, p.X), true)
		m.redraw()
		return
	}
	idx := m.hitRow(p.Y)
	p.Y += m.scroll
	if down {
		m.pressedIdx = idx
		if m.childIdx != idx {
			m.child.close()
		}
	} else {
		pressed := m.pressedIdx
		m.pressedIdx = -1
		if idx != pressed {
			return
		}
	}
	if idx < 0 {
		return
	}
	r := &m.rows[idx]
	if r.kind == rowVolumeSlider {
		if down && p.In(r.trackRect.Inset(-m.px(10))) {
			m.draggingIdx = idx
			procSetCapture.Call(m.hwnd)
			m.setVolume(r, sliderPctFromX(r, p.X), true)
			m.redraw()
		} else if !down && p.In(r.muteRect) {
			m.toggleMute(r)
		}
	} else if !down {
		m.activate(idx, false)
	}
}

func fluentMenuWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	m := activeFluentMenus[hwnd]
	if m == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}
	p := image.Pt(int(int16(lParam)), int(int16(lParam>>16)))
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintStruct
		dc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if dc != 0 {
			m.render()
			if m.acrylic {
				m.frame.Paint(dc)
			} else {
				m.frame.Present(hwnd, m.pos.Add(m.frame.Rect.Min), 255)
			}
			procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		}
	case wmNCHitTest:
		if !p.Sub(m.pos).In(image.Rect(0, 0, m.width, m.height)) {
			return ^uintptr(0) // HTTRANSPARENT
		}
		return 1 // HTCLIENT
	case wmMouseActivate:
		if m.parent != nil {
			return 3 // MA_NOACTIVATE
		}
		return 1
	case wmClose, wmDwmCompositionChanged:
		m.root().close()
	case wmActivate:
		if uint16(wParam) == 0 && m.parent == nil {
			procPostMessageW.Call(hwnd, wmClose, 0, 0)
		}
	case wmTimer:
		switch wParam {
		case submenuTimer:
			procKillTimer.Call(hwnd, submenuTimer)
			if m.childIdx != m.hoverIdx {
				m.child.close()
				m.openSubmenu(m.hoverIdx, false)
				m.redraw()
			}
		case previewTimer:
			if m.onPreviewTick != nil {
				m.onPreviewTick()
			}
		}
	case wmKeyDown:
		m.keyDown(wParam)
	case wmMouseMove:
		m.mouseMove(p.Add(m.frame.Rect.Min))
	case wmMouseLeave:
		m.trackingMouse = false
		if m.draggingIdx < 0 {
			procKillTimer.Call(hwnd, submenuTimer)
			m.hoverIdx, m.hoverThumb, m.hoverMute = m.childIdx, false, false
			m.redraw()
		}
	case wmLButtonDown, wmLButtonUp:
		m.mouseButton(p.Add(m.frame.Rect.Min), msg == wmLButtonDown)
	case wmMouseWheel:
		m.wheel(p, int(int16(wParam>>16)))
	case wmCaptureChg:
		if m.draggingIdx >= 0 {
			r := &m.rows[m.draggingIdx]
			m.draggingIdx, m.pressedIdx = -1, -1
			m.setVolume(r, r.sliderPct, true)
			m.redraw()
		}
	default:
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}
	return 0
}
