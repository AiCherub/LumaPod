// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package dialogs

import (
	"fmt"
	"image"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"lumapod/windows/i18n"
	"lumapod/windows/internal/fluent"
)

const (
	formFooterH = 60
	formEditID0 = 100

	swpNoMove = 0x0002
)

type formTarget uint8

const (
	formTargetNone formTarget = iota
	formTargetOK
	formTargetCancel
	formTargetFieldBase // field i is formTargetFieldBase + formTarget(i)
)

type formFieldSpec struct {
	label      string
	initial    string
	password   bool
	numberOnly bool
	selectAll  bool
}

type formRowSpec struct {
	fields []int
}

type formSpec struct {
	clientWidth int
	title       string
	headerIcon  string
	headerText  string
	fields      []formFieldSpec
	rows        []formRowSpec
	okLabel     string
	cancelLabel string
	validate    func(values []string) (errField int, errMsg string, ok bool)
}

type formFieldLayout struct {
	labelRect image.Rectangle
	boxRect   image.Rectangle
	editRect  image.Rectangle
}

type formLayout struct {
	scale  float64
	width  int
	height int

	cardRect   image.Rectangle
	badgeRect  image.Rectangle
	headerRect image.Rectangle
	fields     []formFieldLayout

	errorRect  image.Rectangle
	footerRect image.Rectangle
	okRect     image.Rectangle
	cancelRect image.Rectangle
}

func (l *formLayout) px(v int) int { return int(math.Round(float64(v) * l.scale)) }

func buildFormLayout(scale float64, spec formSpec, errMsg string) formLayout {
	if scale <= 0 {
		scale = 1
	}
	l := formLayout{
		scale:  scale,
		fields: make([]formFieldLayout, len(spec.fields)),
	}
	px := l.px
	clientW := spec.clientWidth
	if clientW <= 0 {
		clientW = 420
	}
	l.width = px(clientW)

	margin := px(16)
	cardLeft := margin
	cardW := l.width - 2*margin
	cardTop := px(14)
	padX := px(18)
	padY := px(16)
	innerLeft := cardLeft + padX
	innerW := cardW - 2*padX
	y := cardTop + padY

	if spec.headerText != "" {
		badgeSz := px(34)
		textLeft := innerLeft
		if spec.headerIcon != "" {
			l.badgeRect = image.Rect(innerLeft, y, innerLeft+badgeSz, y+badgeSz)
			textLeft = l.badgeRect.Max.X + px(12)
		}
		textW := max(px(120), innerLeft+innerW-textLeft)
		headerH := fluent.MeasureWrapHeight(textW, scale, spec.headerText, fluent.Font{Size: 13})
		headerH = max(px(22), headerH+px(4))
		headerTop := y
		if !l.badgeRect.Empty() && headerH < badgeSz {
			headerTop = y + (badgeSz-headerH)/2
		}
		l.headerRect = image.Rect(textLeft, headerTop, innerLeft+innerW, headerTop+headerH)
		y = max(l.badgeRect.Max.Y, l.headerRect.Max.Y) + px(14)
	}

	colGap := px(14)
	boxH := px(34)
	editH := px(19)
	editPadX := px(10)

	for rowIdx, row := range spec.rows {
		if len(row.fields) == 0 {
			continue
		}
		if rowIdx > 0 {
			y += px(14)
		}
		cols := len(row.fields)
		colW := (innerW - colGap*(cols-1)) / cols

		maxLabelH := 0
		for _, fi := range row.fields {
			f := spec.fields[fi]
			if f.label != "" {
				h := fluent.MeasureWrapHeight(colW, scale, f.label, fluent.Font{Size: 12})
				h = max(px(18), h+px(2))
				if h > maxLabelH {
					maxLabelH = h
				}
			}
		}

		for cIdx, fi := range row.fields {
			x0 := innerLeft + cIdx*(colW+colGap)
			x1 := x0 + colW
			if cIdx == cols-1 {
				x1 = innerLeft + innerW
			}
			fl := formFieldLayout{}
			boxTop := y
			if maxLabelH > 0 {
				fl.labelRect = image.Rect(x0, y, x1, y+maxLabelH)
				boxTop = y + maxLabelH + px(6)
			}
			fl.boxRect = image.Rect(x0, boxTop, x1, boxTop+boxH)
			eTop := fl.boxRect.Min.Y + (boxH-editH)/2
			fl.editRect = image.Rect(fl.boxRect.Min.X+editPadX, eTop, fl.boxRect.Max.X-editPadX, eTop+editH)
			l.fields[fi] = fl
		}
		if maxLabelH > 0 {
			y += maxLabelH + px(6) + boxH
		} else {
			y += boxH
		}
	}

	l.cardRect = image.Rect(cardLeft, cardTop, cardLeft+cardW, y+padY)
	curY := l.cardRect.Max.Y

	if strings.TrimSpace(errMsg) != "" {
		errTop := curY + px(10)
		errTextW := max(px(120), cardW-px(46))
		errTextH := fluent.MeasureWrapHeight(errTextW, scale, errMsg, fluent.Font{Size: 12})
		errH := max(px(34), errTextH+px(14))
		l.errorRect = image.Rect(cardLeft, errTop, cardLeft+cardW, errTop+errH)
		curY = l.errorRect.Max.Y
	}

	footerTop := curY + px(14)
	footerH := px(formFooterH)
	l.height = footerTop + footerH
	l.footerRect = image.Rect(0, footerTop, l.width, l.height)

	btnW := px(104)
	btnH := px(32)
	btnGap := px(8)
	btnY := l.footerRect.Min.Y + (footerH-btnH)/2
	cancelX := l.width - margin - btnW
	okX := cancelX - btnGap - btnW
	l.okRect = image.Rect(okX, btnY, okX+btnW, btnY+btnH)
	l.cancelRect = image.Rect(cancelX, btnY, cancelX+btnW, btnY+btnH)
	return l
}

func (l *formLayout) hitTest(p image.Point) formTarget {
	if p.In(l.okRect) {
		return formTargetOK
	}
	if p.In(l.cancelRect) {
		return formTargetCancel
	}
	for i, f := range l.fields {
		if p.In(f.boxRect) {
			return formTargetFieldBase + formTarget(i)
		}
	}
	return formTargetNone
}

func renderFormDialog(c *fluent.Canvas, l formLayout, spec formSpec, t fluent.Theme, hover, pressed, focusedBtn formTarget, focusedField, errField int, errMsg string) {
	clear(c.Pix)
	s := makeFluentDialogStyle(t, false)
	px := l.px

	c.Fill(c.Rect, s.windowBg)
	drawDialogCard(c, l.cardRect, px(8), s)

	if !l.badgeRect.Empty() && spec.headerIcon != "" {
		drawDialogBadge(c, l.badgeRect, spec.headerIcon, s.badgeBg, s.badgeBorder, s.badgeFg)
	}
	if !l.headerRect.Empty() && spec.headerText != "" {
		c.TextWrap(l.headerRect, spec.headerText, fluent.Font{Size: 13}, s.text, fluent.Left)
	}

	for i, f := range spec.fields {
		fl := l.fields[i]
		if f.label != "" && !fl.labelRect.Empty() {
			c.TextWrap(fl.labelRect, f.label, fluent.Font{Size: 12}, s.secondary, fluent.Left)
		}
		isHover := hover == formTargetFieldBase+formTarget(i)
		isFocus := focusedField == i
		hasErr := errMsg != "" && errField == i
		drawDialogInputFrame(c, fl.boxRect, s, isHover, isFocus, hasErr, t.HighContrast)
	}

	if !l.errorRect.Empty() && errMsg != "" {
		drawDialogErrorBar(c, l.errorRect, errMsg, s)
	}

	// Footer action bar.
	c.Fill(l.footerRect, s.footerBg)
	c.Fill(image.Rect(0, l.footerRect.Min.Y, l.width, l.footerRect.Min.Y+1), s.divider)
	drawDialogButton(c, l.okRect, spec.okLabel, s, true, hover == formTargetOK, pressed == formTargetOK, focusedBtn == formTargetOK, t.HighContrast)
	drawDialogButton(c, l.cancelRect, spec.cancelLabel, s, false, hover == formTargetCancel, pressed == formTargetCancel, focusedBtn == formTargetCancel, t.HighContrast)

	c.Commit()
}

type formState struct {
	hwnd          uintptr
	spec          formSpec
	layout        formLayout
	theme         fluent.Theme
	frame         *fluent.Canvas
	font          uintptr
	edits         []uintptr
	brushRest     uintptr
	brushHover    uintptr
	brushFocus    uintptr
	hover         formTarget
	pressed       formTarget
	focusedField  int
	focusedBtn    formTarget
	errField      int
	errMsg        string
	trackingMouse bool
	values        []string
	accepted      bool
	done          bool
}

func (st *formState) rebuildBrushes() {
	st.destroyBrushes()
	s := makeFluentDialogStyle(st.theme, false)
	st.brushRest, _, _ = procCreateSolidBrush.Call(uintptr(colorRef(s.inputBg)))
	st.brushHover, _, _ = procCreateSolidBrush.Call(uintptr(colorRef(s.inputHoverBg)))
	st.brushFocus, _, _ = procCreateSolidBrush.Call(uintptr(colorRef(s.inputFocusBg)))
}

func (st *formState) destroyBrushes() {
	for _, b := range []*uintptr{&st.brushRest, &st.brushHover, &st.brushFocus} {
		if *b != 0 {
			procDeleteObject.Call(*b)
			*b = 0
		}
	}
}

func (st *formState) fieldIndexByHwnd(h uintptr) int {
	for i, ed := range st.edits {
		if ed == h {
			return i
		}
	}
	return -1
}

func (st *formState) focusField(idx int, selectAll bool) {
	if idx < 0 || idx >= len(st.edits) {
		return
	}
	st.focusedBtn = formTargetNone
	st.focusedField = idx
	procSetFocus.Call(st.edits[idx])
	if selectAll {
		procSendMessageW.Call(st.edits[idx], emSetSel, 0, ^uintptr(0))
	}
	procInvalidateRect.Call(st.hwnd, 0, 0)
	procInvalidateRect.Call(st.edits[idx], 0, 1)
}

func (st *formState) focusButton(target formTarget) {
	prevField := st.focusedField
	st.focusedField = -1
	st.focusedBtn = target
	procSetFocus.Call(st.hwnd)
	if prevField >= 0 && prevField < len(st.edits) {
		procInvalidateRect.Call(st.edits[prevField], 0, 1)
	}
	procInvalidateRect.Call(st.hwnd, 0, 0)
}

func (st *formState) cycleFocus(reverse bool) {
	// Focus order: [field 0, ..., field N-1, OK button, Cancel button]
	nFields := len(st.edits)
	total := nFields + 2
	cur := 0
	switch {
	case st.focusedField >= 0:
		cur = st.focusedField
	case st.focusedBtn == formTargetOK:
		cur = nFields
	case st.focusedBtn == formTargetCancel:
		cur = nFields + 1
	default:
		if reverse {
			cur = 0
		} else {
			cur = total - 1
		}
	}
	step := 1
	if reverse {
		step = -1
	}
	next := (cur + step + total) % total
	switch {
	case next < nFields:
		st.focusField(next, true)
	case next == nFields:
		st.focusButton(formTargetOK)
	default:
		st.focusButton(formTargetCancel)
	}
}

func (st *formState) setError(errField int, errMsg string) {
	if st.errField == errField && st.errMsg == errMsg {
		return
	}
	oldH := st.layout.height
	st.errField = errField
	st.errMsg = errMsg
	st.layout = buildFormLayout(st.layout.scale, st.spec, errMsg)
	if st.layout.height != oldH {
		const (
			style   = wsOverlapped | wsCaption | wsSysMenu | wsClipChildren
			exStyle = wsExTopmost
		)
		winW, winH := adjustDialogWindowSize(st.layout.width, st.layout.height, st.layout.scale, style, exStyle)
		procSetWindowPos.Call(st.hwnd, 0, 0, 0, uintptr(winW), uintptr(winH), swpNoMove|swpNoZOrder|swpNoActivate|swpNoCopyBits|swpNoOwnerZOrdr)
		if nextFrame := fluent.NewCanvas(st.layout.width, st.layout.height, st.layout.scale); nextFrame != nil {
			st.frame.Close()
			st.frame = nextFrame
		}
		for i, ed := range st.edits {
			r := st.layout.fields[i].editRect
			procMoveWindow.Call(ed, uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Dx()), uintptr(r.Dy()), 1)
		}
	}
	procInvalidateRect.Call(st.hwnd, 0, 0)
	for _, ed := range st.edits {
		procInvalidateRect.Call(ed, 0, 1)
	}
}

func (st *formState) submit() {
	vals := make([]string, len(st.edits))
	for i, ed := range st.edits {
		vals[i] = getControlText(ed)
	}
	if st.spec.validate != nil {
		errField, errMsg, ok := st.spec.validate(vals)
		if !ok {
			if errMsg != "" {
				st.setError(errField, errMsg)
			}
			if errField >= 0 && errField < len(st.edits) {
				st.focusField(errField, true)
			}
			return
		}
	}
	st.values = vals
	st.accepted = true
	st.done = true
}

var (
	formRegOnce sync.Once
	formClass   *uint16
	formMu      sync.Mutex
	activeForms = map[uintptr]*formState{}
)

func ensureFormClass() (*uint16, uintptr) {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	formRegOnce.Do(func() {
		formClass, _ = syscall.UTF16PtrFromString("LumaPodFluentFormDialog")
		cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
		icon := loadAppIcon(hInst)
		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   syscall.NewCallback(formWndProc),
			hInstance:     hInst,
			hIcon:         icon,
			hIconSm:       icon,
			hCursor:       cursor,
			lpszClassName: formClass,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
	return formClass, hInst
}

func formWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	formMu.Lock()
	st := activeForms[hwnd]
	formMu.Unlock()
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
				renderFormDialog(st.frame, st.layout, st.spec, st.theme, st.hover, st.pressed, st.focusedBtn, st.focusedField, st.errField, st.errMsg)
				st.frame.Paint(dc)
			}
			procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		}
		return 0
	case wmCtlColorEdit:
		hdc := wParam
		idx := st.fieldIndexByHwnd(lParam)
		s := makeFluentDialogStyle(st.theme, false)
		bgCol, brush := s.inputBg, st.brushRest
		if idx >= 0 && idx == st.focusedField {
			bgCol, brush = s.inputFocusBg, st.brushFocus
		} else if idx >= 0 && st.hover == formTargetFieldBase+formTarget(idx) {
			bgCol, brush = s.inputHoverBg, st.brushHover
		}
		procSetTextColorGDI.Call(hdc, uintptr(colorRef(s.inputText)))
		procSetBkColorGDI.Call(hdc, uintptr(colorRef(bgCol)))
		if brush != 0 {
			return brush
		}
	case wmCommand:
		code := uint16(wParam >> 16)
		idx := int(uint16(wParam&0xFFFF)) - formEditID0
		if idx >= 0 && idx < len(st.edits) {
			switch code {
			case enSetFocus:
				prev := st.focusedField
				st.focusedField = idx
				st.focusedBtn = formTargetNone
				if prev >= 0 && prev < len(st.edits) && prev != idx {
					procInvalidateRect.Call(st.edits[prev], 0, 1)
				}
				procInvalidateRect.Call(st.edits[idx], 0, 1)
				procInvalidateRect.Call(hwnd, 0, 0)
				return 0
			case enKillFocus:
				if st.focusedField == idx {
					st.focusedField = -1
					procInvalidateRect.Call(st.edits[idx], 0, 1)
					procInvalidateRect.Call(hwnd, 0, 0)
				}
				return 0
			case enChange:
				if st.errMsg != "" && (st.errField < 0 || st.errField == idx) {
					st.setError(-1, "")
				}
				return 0
			}
		}
	case wmSetCursor:
		if uint16(lParam&0xFFFF) == htClient {
			id := uintptr(idcArrow)
			switch {
			case st.hover == formTargetOK || st.hover == formTargetCancel:
				id = idcHand
			case st.hover >= formTargetFieldBase:
				id = idcIBeam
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
			prev := st.hover
			st.hover = next
			if prev >= formTargetFieldBase {
				if idx := int(prev - formTargetFieldBase); idx < len(st.edits) {
					procInvalidateRect.Call(st.edits[idx], 0, 1)
				}
			}
			if next >= formTargetFieldBase {
				if idx := int(next - formTargetFieldBase); idx < len(st.edits) {
					procInvalidateRect.Call(st.edits[idx], 0, 1)
				}
			}
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmMouseLeave:
		st.trackingMouse = false
		if st.hover != formTargetNone || st.pressed != formTargetNone {
			prev := st.hover
			st.hover = formTargetNone
			st.pressed = formTargetNone
			if prev >= formTargetFieldBase {
				if idx := int(prev - formTargetFieldBase); idx < len(st.edits) {
					procInvalidateRect.Call(st.edits[idx], 0, 1)
				}
			}
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmLButtonDown:
		hit := st.layout.hitTest(pt)
		if hit >= formTargetFieldBase {
			idx := int(hit - formTargetFieldBase)
			st.focusField(idx, false)
			return 0
		}
		if hit != st.pressed {
			st.pressed = hit
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmLButtonUp:
		hit := st.layout.hitTest(pt)
		pressed := st.pressed
		st.pressed = formTargetNone
		if hit == pressed {
			switch hit {
			case formTargetOK:
				st.submit()
				return 0
			case formTargetCancel:
				st.accepted = false
				st.done = true
				return 0
			}
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmSettingChange, wmThemeChanged, wmDwmCompositionChanged:
		st.theme = fluent.SystemTheme()
		applySolidFluentChrome(hwnd, st.theme)
		st.rebuildBrushes()
		procInvalidateRect.Call(hwnd, 0, 0)
		for _, ed := range st.edits {
			procInvalidateRect.Call(ed, 0, 1)
		}
		return 0
	case wmClose:
		st.accepted = false
		st.done = true
		return 0
	case wmDestroy:
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func runFluentForm(owner uintptr, spec formSpec) ([]string, bool) {
	type res struct {
		vals []string
		ok   bool
	}
	ch := make(chan res, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		cls, hInst := ensureFormClass()
		work, scale := cursorWorkArea()
		layout := buildFormLayout(scale, spec, "")

		const (
			style   = wsOverlapped | wsCaption | wsSysMenu | wsClipChildren
			exStyle = wsExTopmost
		)
		winW, winH := adjustDialogWindowSize(layout.width, layout.height, scale, style, exStyle)
		pos := centerInWorkArea(work, winW, winH)

		title, _ := syscall.UTF16PtrFromString(spec.title)
		hwnd, _, _ := procCreateWindowExW.Call(
			exStyle,
			uintptr(unsafe.Pointer(cls)),
			uintptr(unsafe.Pointer(title)),
			style,
			uintptr(pos.X), uintptr(pos.Y), uintptr(winW), uintptr(winH),
			owner, 0, hInst, 0,
		)
		if hwnd == 0 {
			ch <- res{}
			return
		}

		frame := fluent.NewCanvas(layout.width, layout.height, scale)
		if frame == nil {
			procDestroyWindow.Call(hwnd)
			ch <- res{}
			return
		}

		font := makeUIFont(scale)
		defer func() {
			if font != 0 {
				procDeleteObject.Call(font)
			}
		}()

		theme := fluent.SystemTheme()
		applySolidFluentChrome(hwnd, theme)

		st := &formState{
			hwnd:         hwnd,
			spec:         spec,
			layout:       layout,
			theme:        theme,
			frame:        frame,
			font:         font,
			edits:        make([]uintptr, len(spec.fields)),
			focusedField: -1,
			errField:     -1,
		}
		defer func() {
			st.frame.Close()
		}()
		st.rebuildBrushes()
		defer st.destroyBrushes()

		formMu.Lock()
		activeForms[hwnd] = st
		formMu.Unlock()
		defer func() {
			formMu.Lock()
			delete(activeForms, hwnd)
			formMu.Unlock()
			procDestroyWindow.Call(hwnd)
		}()

		for i, f := range spec.fields {
			edStyle := uint32(wsChild | wsVisible | wsTabStop | esAutoHScroll)
			if f.password {
				edStyle |= esPassword
			}
			if f.numberOnly {
				edStyle |= esNumber
			}
			r := layout.fields[i].editRect
			st.edits[i] = createControl(hInst, hwnd, font, "EDIT", f.initial, edStyle, 0, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), uintptr(formEditID0+i))
		}

		procShowWindow.Call(hwnd, swShow)
		procUpdateWindow.Call(hwnd)
		procSetForegroundWindow.Call(hwnd)
		if len(st.edits) > 0 {
			st.focusField(0, spec.fields[0].selectAll)
		}

		var m msgStruct
		for !st.done {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			if m.message == wmKeyDown {
				switch m.wParam {
				case vkEscape:
					st.accepted = false
					st.done = true
					continue
				case vkReturn:
					if st.focusedBtn == formTargetCancel {
						st.accepted = false
						st.done = true
					} else {
						st.submit()
					}
					continue
				case vkSpace:
					if st.focusedBtn == formTargetOK && m.hwnd == hwnd {
						st.submit()
						continue
					}
					if st.focusedBtn == formTargetCancel && m.hwnd == hwnd {
						st.accepted = false
						st.done = true
						continue
					}
				case vkTab:
					st.cycleFocus(keyDownNow(vkShift))
					continue
				case 'A':
					if keyDownNow(vkControl) && st.fieldIndexByHwnd(m.hwnd) >= 0 {
						procSendMessageW.Call(m.hwnd, emSetSel, 0, ^uintptr(0))
						continue
					}
				}
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}

		ch <- res{vals: st.values, ok: st.accepted}
	}()
	r := <-ch
	return r.vals, r.ok
}

func validateAddDeviceValues(vals []string, cat *i18n.Catalog) (AddDeviceInput, int, string, bool) {
	if len(vals) < 4 {
		return AddDeviceInput{}, 0, cat.AddDeviceErrHost, false
	}
	host := strings.TrimSpace(vals[0])
	if host == "" {
		return AddDeviceInput{}, 0, cat.AddDeviceErrHost, false
	}
	portStr := strings.TrimSpace(vals[2])
	port := uint16(7000)
	if portStr != "" {
		v, err := strconv.Atoi(portStr)
		if err != nil || v < 1 || v > 65535 {
			return AddDeviceInput{}, 2, cat.AddDeviceErrPort, false
		}
		port = uint16(v)
	}
	return AddDeviceInput{
		Host:     host,
		Name:     strings.TrimSpace(vals[1]),
		Port:     port,
		Password: vals[3],
	}, -1, "", true
}

func validateLatencyValue(raw string, cat *i18n.Catalog) (int, string, bool) {
	val, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || val < 20 || val > 2000 {
		return 0, cat.LatencyDialogErrRange, false
	}
	return val, "", true
}

func addDeviceFormSpec(cat *i18n.Catalog, out *AddDeviceInput) formSpec {
	return formSpec{
		clientWidth: 440,
		title:       cat.AddDeviceTitle,
		fields: []formFieldSpec{
			{label: cat.AddDeviceHostLabel},
			{label: cat.AddDeviceNameLabel},
			{label: cat.AddDevicePortLabel, initial: "7000", numberOnly: true},
			{label: cat.AddDevicePassLabel, password: true},
		},
		rows: []formRowSpec{
			{fields: []int{0}},
			{fields: []int{1}},
			{fields: []int{2, 3}},
		},
		okLabel:     cat.AddDeviceBtnAdd,
		cancelLabel: cat.BtnCancel,
		validate: func(vals []string) (int, string, bool) {
			in, errField, errMsg, ok := validateAddDeviceValues(vals, cat)
			if ok && out != nil {
				*out = in
			}
			return errField, errMsg, ok
		},
	}
}

func pairingFormSpec(cat *i18n.Catalog, kind, deviceName string, out *string) formSpec {
	isPassword := kind == "password"
	title := cat.PairingPINTitle
	prompt := fmt.Sprintf(cat.PairingPINPromptFmt, deviceName)
	if isPassword {
		title = cat.PairingPassTitle
		prompt = fmt.Sprintf(cat.PairingPassPromptFmt, deviceName)
	}
	return formSpec{
		clientWidth: 420,
		title:       title,
		headerIcon:  "\uE72E",
		headerText:  prompt,
		fields: []formFieldSpec{
			{password: isPassword},
		},
		rows: []formRowSpec{
			{fields: []int{0}},
		},
		okLabel:     cat.BtnContinue,
		cancelLabel: cat.BtnCancel,
		validate: func(vals []string) (int, string, bool) {
			val := ""
			if len(vals) > 0 {
				val = strings.TrimSpace(vals[0])
			}
			if val == "" {
				return 0, "", false
			}
			if out != nil {
				*out = val
			}
			return -1, "", true
		},
	}
}

func latencyFormSpec(cat *i18n.Catalog, initialMS int, out *int) formSpec {
	if initialMS < 20 || initialMS > 2000 {
		initialMS = 700
	}
	return formSpec{
		clientWidth: 420,
		title:       cat.LatencyDialogTitle,
		headerIcon:  "\uE916",
		headerText:  cat.LatencyDialogPrompt,
		fields: []formFieldSpec{
			{initial: strconv.Itoa(initialMS), numberOnly: true, selectAll: true},
		},
		rows: []formRowSpec{
			{fields: []int{0}},
		},
		okLabel:     cat.BtnContinue,
		cancelLabel: cat.BtnCancel,
		validate: func(vals []string) (int, string, bool) {
			raw := ""
			if len(vals) > 0 {
				raw = vals[0]
			}
			v, errMsg, ok := validateLatencyValue(raw, cat)
			if ok && out != nil {
				*out = v
			}
			return 0, errMsg, ok
		},
	}
}

// ShowAddDeviceDialog shows a Fluent Design dialog to add a HomePod by IP address.
func ShowAddDeviceDialog(owner uintptr) (AddDeviceInput, bool) {
	cat := i18n.T()
	var out AddDeviceInput
	_, ok := runFluentForm(owner, addDeviceFormSpec(cat, &out))
	return out, ok
}

// ShowPairingDialog prompts the user for an AirPlay PIN or Password using a Fluent Design dialog.
func ShowPairingDialog(owner uintptr, kind, deviceName string) (string, bool) {
	cat := i18n.T()
	var out string
	_, ok := runFluentForm(owner, pairingFormSpec(cat, kind, deviceName, &out))
	return out, ok
}

// ShowLatencyDialog prompts the user for a custom connection latency in milliseconds (20..2000).
func ShowLatencyDialog(owner uintptr, initialMS int) (int, bool) {
	cat := i18n.T()
	var out int
	_, ok := runFluentForm(owner, latencyFormSpec(cat, initialMS, &out))
	return out, ok
}
