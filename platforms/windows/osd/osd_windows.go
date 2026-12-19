// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

// Package osd displays a Windows 11-style floating HomePod volume overlay
// above the taskbar whenever the connected HomePod's volume changes.
package osd

import (
	"fmt"
	"image"
	"math"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"lumapod/windows/i18n"
	"lumapod/windows/internal/fluent"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procShowWindow       = user32.NewProc("ShowWindow")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procDispatchMessageW = user32.NewProc("DispatchMessageW")
	procPostMessageW     = user32.NewProc("PostMessageW")
	procSetTimer         = user32.NewProc("SetTimer")
	procKillTimer        = user32.NewProc("KillTimer")
	procSetWindowText    = user32.NewProc("SetWindowTextW")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

const (
	wsPopup         = 0x80000000
	wsExTopmost     = 0x00000008
	wsExTransparent = 0x00000020
	wsExToolWindow  = 0x00000080
	wsExLayered     = 0x00080000
	wsExNoActivate  = 0x08000000

	swHide           = 0
	swShowNoActivate = 4

	wmTimer = 0x0113
	wmApp   = 0x8000
	wmShow  = wmApp + 10
	wmQuit  = 0x0012

	timerHoldID = 1
	timerFadeID = 2
	holdMs      = 1750
	fadeStepMs  = 16
)

type point struct{ x, y int32 }
type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type msgStruct struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

type osdPayload struct {
	deviceName string
	percent    int
	muted      bool
}

// Overlay manages the Windows 11-style floating volume HUD window.
type Overlay struct {
	mu          sync.Mutex
	payload     osdPayload
	hwnd        uintptr
	alpha       byte
	visible     bool
	frame       *fluent.Canvas
	pos         image.Point
	showPending bool
	ready       chan struct{}
	done        chan struct{}
	stopped     bool
}

var (
	instMu  sync.Mutex
	instMap = map[uintptr]*Overlay{}
)

// New creates and starts the background OSD window thread.
func New() *Overlay {
	o := &Overlay{
		ready: make(chan struct{}),
		done:  make(chan struct{}),
	}
	go o.run()
	<-o.ready
	return o
}

// Show displays or updates the Windows 11-style HomePod volume OSD.
func (o *Overlay) Show(deviceName string, percent int, muted bool) {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	if deviceName == "" {
		deviceName = "HomePod"
	}
	o.mu.Lock()
	if o.stopped || o.hwnd == 0 {
		o.mu.Unlock()
		return
	}
	o.payload = osdPayload{
		deviceName: deviceName,
		percent:    percent,
		muted:      muted || percent == 0,
	}
	// Coalesce repeated key presses while the UI thread paints the previous frame.
	if !o.showPending {
		ok, _, _ := procPostMessageW.Call(o.hwnd, wmShow, 0, 0)
		o.showPending = ok != 0
	}
	o.mu.Unlock()
}

// Stop destroys the OSD window and stops its UI thread.
func (o *Overlay) Stop() {
	o.mu.Lock()
	if o.stopped {
		o.mu.Unlock()
		return
	}
	o.stopped = true
	hwnd := o.hwnd
	o.mu.Unlock()

	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmQuit, 0, 0)
	}
	<-o.done
}

func (o *Overlay) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(o.done)
	defer func() { o.frame.Close() }()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	cls, _ := syscall.UTF16PtrFromString("LumaPodVolumeOSD")
	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   syscall.NewCallback(osdWndProc),
		hInstance:     hInst,
		lpszClassName: cls,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	title, _ := syscall.UTF16PtrFromString("LumaPod Volume")
	hwnd, _, _ := procCreateWindowExW.Call(
		wsExLayered|wsExTransparent|wsExToolWindow|wsExNoActivate|wsExTopmost,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(title)),
		wsPopup,
		0, 0, 1, 1,
		0, 0, hInst, 0,
	)

	o.mu.Lock()
	o.hwnd = hwnd
	o.mu.Unlock()

	if hwnd != 0 {
		instMu.Lock()
		instMap[hwnd] = o
		instMu.Unlock()
	}
	close(o.ready)
	if hwnd == 0 {
		return
	}
	defer func() {
		instMu.Lock()
		delete(instMap, hwnd)
		instMu.Unlock()
		procDestroyWindow.Call(hwnd)
	}()

	var msg msgStruct
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func osdWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	instMu.Lock()
	o := instMap[hwnd]
	instMu.Unlock()

	if o != nil {
		switch msg {
		case wmShow:
			o.handleShow()
			return 0
		case wmTimer:
			if wParam == timerHoldID {
				procKillTimer.Call(hwnd, timerHoldID)
				procSetTimer.Call(hwnd, timerFadeID, fadeStepMs, 0)
			} else if wParam == timerFadeID {
				o.handleFadeTick()
			}
			return 0
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (o *Overlay) handleShow() {
	o.mu.Lock()
	p := o.payload
	o.showPending = false
	o.mu.Unlock()
	work, scale := fluent.WorkArea(image.Point{})
	// Keep the device name in the accessible window title without adding
	// a second line to the volume indicator.
	if name, err := syscall.UTF16PtrFromString(fmt.Sprintf(i18n.T().OSDVolumeTitleFmt, p.deviceName)); err == nil {
		procSetWindowText.Call(o.hwnd, uintptr(unsafe.Pointer(name)))
	}
	next, card := buildOSDBitmap(p, scale, fluent.SystemTheme())
	if next == nil {
		return
	}
	pos := image.Pt(work.Min.X+(work.Dx()-next.Rect.Dx())/2, work.Max.Y-card.Max.Y-next.Px(16))
	if !next.Present(o.hwnd, pos, 255) {
		next.Close()
		return
	}
	procKillTimer.Call(o.hwnd, timerFadeID)
	o.frame.Close()
	o.frame, o.pos, o.alpha = next, pos, 255
	if !o.visible {
		procShowWindow.Call(o.hwnd, swShowNoActivate)
		o.visible = true
	}
	procSetTimer.Call(o.hwnd, timerHoldID, holdMs, 0)
}

func (o *Overlay) handleFadeTick() {
	if o.alpha <= 24 {
		procKillTimer.Call(o.hwnd, timerFadeID)
		procShowWindow.Call(o.hwnd, swHide)
		o.alpha = 0
		o.visible = false
		o.frame.Close()
		o.frame = nil
		return
	}
	o.alpha -= 24
	// Reuse the committed DIB during the fade. Only the window opacity changes.
	o.frame.Present(o.hwnd, o.pos, o.alpha)
}

func buildOSDBitmap(p osdPayload, scale float64, t fluent.Theme) (*fluent.Canvas, image.Rectangle) {
	px := func(v float64) int { return int(math.Round(v * scale)) }
	pad := px(14)
	card := image.Rect(pad, pad, pad+px(238), pad+px(48))
	frame := fluent.NewCanvas(card.Max.X+pad, card.Max.Y+pad, scale)
	if frame == nil {
		return nil, image.Rectangle{}
	}
	frame.Panel(card, t, true)
	if p.muted {
		p.percent = 0
	}
	box := func(left, right float64) image.Rectangle {
		return image.Rect(pad+px(left), card.Min.Y, pad+px(right), card.Max.Y)
	}
	frame.Volume(t, box(12, 40), box(48, 185), box(190, 221), p.percent, false, false, false)
	frame.Commit()
	return frame, card
}
