// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

// Package tray implements the native Windows notification-area (system tray)
// icon, dynamic popup menu, color swatch items, and power/theme event handling.
package tray

import (
	"fmt"
	"image"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"lumapod/core/api"
	"lumapod/windows/autostart"
	"lumapod/windows/dialogs"
	"lumapod/windows/i18n"
	"lumapod/windows/internal/fluent"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procGetDpiForSystem        = user32.NewProc("GetDpiForSystem")
	procGetSystemMetrics       = user32.NewProc("GetSystemMetrics")
	procGetSystemMetricsForDpi = user32.NewProc("GetSystemMetricsForDpi")
	procRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDestroyWindow          = user32.NewProc("DestroyWindow")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procPostMessageW           = user32.NewProc("PostMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
	procDestroyIcon            = user32.NewProc("DestroyIcon")
	procCreateIconIndirect     = user32.NewProc("CreateIconIndirect")
	procGetDC                  = user32.NewProc("GetDC")
	procReleaseDC              = user32.NewProc("ReleaseDC")
	procShellNotifyIconW       = shell32.NewProc("Shell_NotifyIconW")
	procCreateDIBSection       = gdi32.NewProc("CreateDIBSection")
	procCreateBitmap           = gdi32.NewProc("CreateBitmap")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procGetModuleHandleW       = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmNull           = 0x0000
	wmDestroy        = 0x0002
	wmClose          = 0x0010
	wmQueryEndSess   = 0x0011
	wmEndSession     = 0x0016
	wmSettingChange  = 0x001A
	wmPowerBroadcast = 0x0218
	wmLButtonUp      = 0x0202
	wmRButtonUp      = 0x0205
	wmContextMenu    = 0x007B
	wmApp            = 0x8000
	wmTrayCallback   = wmApp + 1
	wmStateChanged   = wmApp + 2
	wmPreviewSampled = wmApp + 3

	pbtAPMResumeSuspend   = 0x0007
	pbtAPMResumeAutomatic = 0x0012

	nimAdd        = 0x00000000
	nimModify     = 0x00000001
	nimDelete     = 0x00000002
	nimSetVersion = 0x00000004

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004
	nifInfo    = 0x00000010

	niifWarning = 0x00000002

	ninBalloonUserClick = 0x0405

	smCXSmIcon = 49
)

type point struct {
	x, y int32
}

type msgStruct struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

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

type notifyIconDataW struct {
	cbSize           uint32
	_                uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	_                uint32
	hIcon            uintptr
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         [16]byte
	hBalloonIcon     uintptr
}

// VolumeHooks connects the inline tray menu volume slider to the Windows
// volume synchronization manager.
type VolumeHooks struct {
	SetVolume  func(percent float64)
	ToggleMute func() int
}

// App manages the Windows system tray window and menu lifecycle.
type App struct {
	ctrl         *api.Controller
	volHooks     VolumeHooks
	sampleScreen func() [3]string
	showBalloon  func(title, body string)

	hwnd              atomic.Uintptr
	msgTaskbarCreated uint32
	trayAdded         bool
	currentIcon       uintptr
	currentIconState  iconState
	currentIconSize   int
	currentLightTheme bool
	currentPaletteKey string
	currentTip        string
	menu              *fluentMenu // UI thread only

	previewMu     sync.Mutex
	previewColors [3]string
	previewBusy   atomic.Bool

	mu              sync.Mutex
	dialogOpen      bool
	promptedPairing string
	lastStutterSeq  uint64
}

var (
	instanceMu sync.Mutex
	activeApp  *App
)

// New creates a new tray App bound to ctrl and optional volume hooks.
func New(ctrl *api.Controller, hooks VolumeHooks) *App {
	return &App{
		ctrl:             ctrl,
		volHooks:         hooks,
		sampleScreen:     fluent.DesktopColors,
		currentIconState: -1,
	}
}

// NotifyStateChanged signals the UI thread to refresh the tray icon, tooltip,
// and check for pairing prompts. Safe to call from any goroutine.
func (a *App) NotifyStateChanged() {
	if h := a.hwnd.Load(); h != 0 {
		procPostMessageW.Call(h, wmStateChanged, 0, 0)
	}
}

// Run starts the Win32 message loop on the calling goroutine until exit.
func (a *App) Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	instanceMu.Lock()
	activeApp = a
	instanceMu.Unlock()
	defer func() {
		instanceMu.Lock()
		if activeApp == a {
			activeApp = nil
		}
		instanceMu.Unlock()
	}()

	tbStr, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	rMsg, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(tbStr)))
	a.msgTaskbarCreated = uint32(rMsg)

	hInst, _, _ := procGetModuleHandleW.Call(0)
	clsName, _ := syscall.UTF16PtrFromString("LumaPodTrayWindow")
	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   syscall.NewCallback(trayWndProc),
		hInstance:     hInst,
		lpszClassName: clsName,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	title, _ := syscall.UTF16PtrFromString("LumaPod")
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(title)),
		0, 0, 0, 0, 0,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("failed to create hidden tray window")
	}
	a.hwnd.Store(hwnd)
	defer func() {
		if a.menu != nil {
			a.menu.close()
		}
		a.removeTrayIcon()
		a.hwnd.Store(0)
		if a.currentIcon != 0 {
			procDestroyIcon.Call(a.currentIcon)
			a.currentIcon = 0
		}
		procDestroyWindow.Call(hwnd)
	}()

	a.refreshTrayIcon(true)

	var m msgStruct
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

func trayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	instanceMu.Lock()
	app := activeApp
	instanceMu.Unlock()
	if app == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}

	if app.msgTaskbarCreated != 0 && msg == app.msgTaskbarCreated {
		app.trayAdded = false
		app.refreshTrayIcon(true)
		return 0
	}

	switch msg {
	case wmTrayCallback:
		ev := uint32(lParam & 0xFFFF)
		if ev == wmLButtonUp || ev == wmRButtonUp || ev == wmContextMenu || ev == ninBalloonUserClick {
			app.showPopupMenu()
		}
		return 0
	case wmStateChanged:
		app.refreshTrayIcon(false)
		app.maybePromptPairing()
		app.maybeNotifyStutter()
		app.syncOpenMenu(true)
		return 0
	case wmPreviewSampled:
		app.syncOpenMenu(false)
		return 0
	case wmSettingChange:
		if i18n.RefreshSystemLocale() {
			if app.ctrl != nil {
				app.ctrl.SetLocale(i18n.Locale())
			}
			dialogs.RefreshAboutLanguage()
		}
		app.refreshTrayIcon(false)
		if app.menu != nil {
			app.menu.close()
		}
		return 0
	case wmPowerBroadcast:
		if wParam == pbtAPMResumeAutomatic || wParam == pbtAPMResumeSuspend {
			app.ctrl.Resumed()
		}
		return 1
	case wmQueryEndSess:
		return 1
	case wmEndSession:
		if wParam != 0 {
			app.ctrl.Stop()
		}
		return 0
	case wmClose:
		procPostQuitMessage.Call(0)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func needsScreenPreview(s api.Snapshot) bool {
	if s.Connected {
		return false
	}
	switch s.LightMode {
	case api.LightModeScreen:
		return true
	case api.LightModeAlbum:
		return s.Track == nil || !s.Track.HasArtwork
	default:
		return false
	}
}

func (a *App) withDisconnectedPreview(s api.Snapshot, sampleNow bool) api.Snapshot {
	if !needsScreenPreview(s) {
		return s
	}
	var cols [3]string
	if sampleNow {
		if a.sampleScreen != nil {
			cols = a.sampleScreen()
		}
		a.previewMu.Lock()
		a.previewColors = cols
		a.previewMu.Unlock()
	} else {
		a.previewMu.Lock()
		cols = a.previewColors
		a.previewMu.Unlock()
	}
	if cols[0] != "" {
		c := cols
		s.ScreenColors = &c
	}
	return s
}

func (a *App) requestPreviewSampleAsync() {
	if a.ctrl == nil || a.sampleScreen == nil {
		return
	}
	if !needsScreenPreview(a.ctrl.Snapshot()) {
		return
	}
	if !a.previewBusy.CompareAndSwap(false, true) {
		return
	}
	sample := a.sampleScreen
	go func() {
		defer a.previewBusy.Store(false)
		cols := sample()
		if cols[0] == "" {
			return
		}
		a.previewMu.Lock()
		a.previewColors = cols
		a.previewMu.Unlock()
		if h := a.hwnd.Load(); h != 0 {
			procPostMessageW.Call(h, wmPreviewSampled, 0, 0)
		}
	}()
}

func (a *App) syncOpenMenu(allowAsyncSample bool) {
	m := a.menu
	if m == nil {
		return
	}
	snap := a.ctrl.Snapshot()
	if m.connected != snap.Connected || (snap.Connected && m.deviceID != snap.ActiveDeviceID) {
		// Never submit a pending drag to a new session.
		m.draggingIdx = -1
		m.close()
		return
	}
	if snap.Connected {
		m.syncVolume(int(math.Round(snap.ActiveVolume)))
	}
	if allowAsyncSample && needsScreenPreview(snap) {
		a.requestPreviewSampleAsync()
	}
	m.syncDetail(a.withDisconnectedPreview(snap, false))
}

func (a *App) refreshTrayIcon(forceAdd bool) {
	snap := a.ctrl.Snapshot()
	cat := i18n.T()

	state := iconIdle
	desc := cat.StatusDisconnected
	switch {
	case snap.Connected:
		state = iconConnected
		name := snap.ActiveDeviceName
		if name == "" {
			name = "HomePod"
		}
		desc = fmt.Sprintf(cat.StatusConnectedFmt, name)
	case snap.Reconnecting:
		state = iconConnecting
		desc = cat.StatusReconnecting
	case snap.Busy:
		state = iconConnecting
		desc = cat.StatusConnecting
	case snap.AutoConnectWaiting:
		state = iconConnecting
		desc = cat.StatusSearchingLast
	}
	tip := "LumaPod · " + desc
	light := fluent.LightTaskbar()
	renderSize := nativeTrayIconSize()
	lampColors, lampOff := activeLampAppearance(snap)
	paletteKey := ""
	if state == iconConnected {
		if lampOff {
			paletteKey = "off"
		} else {
			paletteKey = lampColors[0] + "|" + lampColors[1] + "|" + lampColors[2]
		}
	}

	if !forceAdd && a.trayAdded &&
		state == a.currentIconState &&
		light == a.currentLightTheme &&
		renderSize == a.currentIconSize &&
		paletteKey == a.currentPaletteKey &&
		tip == a.currentTip {
		return
	}

	if state != a.currentIconState ||
		light != a.currentLightTheme ||
		renderSize != a.currentIconSize ||
		paletteKey != a.currentPaletteKey ||
		a.currentIcon == 0 {
		newIcon := createWaveformIcon(state, renderSize, light, lampColors, lampOff)
		if newIcon != 0 {
			old := a.currentIcon
			a.currentIcon = newIcon
			if old != 0 {
				procDestroyIcon.Call(old)
			}
		}
		a.currentIconState = state
		a.currentIconSize = renderSize
		a.currentLightTheme = light
		a.currentPaletteKey = paletteKey
	}
	a.currentTip = tip

	nid := notifyIconDataW{
		cbSize:           uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:             a.hwnd.Load(),
		uID:              1,
		uFlags:           nifMessage | nifIcon | nifTip,
		uCallbackMessage: wmTrayCallback,
		hIcon:            a.currentIcon,
	}
	copyUTF16(nid.szTip[:], tip)

	if !a.trayAdded {
		procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
		a.trayAdded = true
	} else {
		procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
	}
}

func (a *App) removeTrayIcon() {
	if !a.trayAdded {
		return
	}
	nid := notifyIconDataW{
		cbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:   a.hwnd.Load(),
		uID:    1,
	}
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	a.trayAdded = false
}

func (a *App) maybeNotifyStutter() {
	if a.ctrl == nil {
		return
	}
	a.handleStutterSnapshot(a.ctrl.Snapshot())
}

func (a *App) handleStutterSnapshot(snap api.Snapshot) {
	a.mu.Lock()
	if snap.StutterAlertSeq == 0 || snap.StutterAlertSeq <= a.lastStutterSeq {
		a.mu.Unlock()
		return
	}
	a.lastStutterSeq = snap.StutterAlertSeq
	notify := a.showBalloon
	a.mu.Unlock()

	cat := i18n.T()
	title := cat.StutterNotifyTitle
	body := fmt.Sprintf(cat.StutterNotifyBodyFmt, formatLatencyMS(snap.LatencyMS))
	if notify != nil {
		notify(title, body)
		return
	}
	a.showBalloonNotification(title, body)
}

func (a *App) showBalloonNotification(title, body string) {
	if !a.trayAdded {
		return
	}
	nid := notifyIconDataW{
		cbSize:      uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:        a.hwnd.Load(),
		uID:         1,
		uFlags:      nifInfo,
		dwInfoFlags: niifWarning,
	}
	copyUTF16(nid.szInfoTitle[:], title)
	copyUTF16(nid.szInfo[:], body)
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func (a *App) openCustomLatencyDialog(initialMS int) {
	a.mu.Lock()
	if a.dialogOpen {
		a.mu.Unlock()
		return
	}
	a.dialogOpen = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.dialogOpen = false
		a.mu.Unlock()
	}()

	ms, ok := dialogs.ShowLatencyDialog(0, initialMS)
	if !ok || a.ctrl == nil {
		return
	}
	if err := a.ctrl.SetLatency(api.LatencyCustom, ms); err != nil {
		dialogs.ShowError(0, i18n.T().ErrSetLatencyTitle, err.Error())
	}
}

func (a *App) maybePromptPairing() {
	snap := a.ctrl.Snapshot()
	if snap.Pairing == nil {
		a.mu.Lock()
		a.promptedPairing = ""
		a.mu.Unlock()
		return
	}
	key := snap.Pairing.Kind + "|" + snap.Pairing.DeviceID + "|" + snap.Pairing.DeviceName
	a.mu.Lock()
	if a.dialogOpen || a.promptedPairing == key {
		a.mu.Unlock()
		return
	}
	a.promptedPairing = key
	a.mu.Unlock()

	p := *snap.Pairing
	go a.promptPairingAsync(p)
}

func (a *App) promptPairingAsync(p api.PairingPrompt) {
	a.mu.Lock()
	if a.dialogOpen {
		a.mu.Unlock()
		return
	}
	a.dialogOpen = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.dialogOpen = false
		a.mu.Unlock()
	}()

	val, ok := dialogs.ShowPairingDialog(0, p.Kind, p.DeviceName)
	if !ok {
		a.ctrl.CancelPairing()
		return
	}
	if p.Kind == "password" {
		a.ctrl.SubmitPassword(p.DeviceID, p.TargetID, val)
	} else {
		a.ctrl.SubmitPIN(val)
	}
}

func (a *App) showPopupMenu() {
	if a.menu != nil {
		a.menu.close()
		return
	}
	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	cursor := image.Pt(int(pt.x), int(pt.y))
	work, scale := fluent.WorkArea(cursor)
	snap := a.withDisconnectedPreview(a.ctrl.Snapshot(), true)
	var onPreviewTick func()
	if !snap.Connected && (snap.LightMode == api.LightModeScreen || snap.LightMode == api.LightModeAlbum) {
		onPreviewTick = a.requestPreviewSampleAsync
	}
	m := &fluentMenu{
		rows: a.menuRows(snap, autostart.IsEnabled()), scale: scale, theme: fluent.SystemTheme(),
		work: work, connected: snap.Connected, deviceID: snap.ActiveDeviceID,
		onPreviewTick: onPreviewTick,
		onClose:       func() { a.menu = nil },
	}
	m.layout(312)
	a.menu = m
	if !m.show(a.hwnd.Load(), m.anchor(cursor)) {
		a.menu = nil
	}
}

func (a *App) openAddDeviceDialog() {
	a.mu.Lock()
	if a.dialogOpen {
		a.mu.Unlock()
		return
	}
	a.dialogOpen = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.dialogOpen = false
		a.mu.Unlock()
	}()

	in, ok := dialogs.ShowAddDeviceDialog(0)
	if !ok {
		return
	}
	if err := a.ctrl.AddManualDevice(in.Host, in.Name, in.Port, in.Password); err != nil {
		dialogs.ShowError(0, i18n.T().ErrAddManualTitle, err.Error())
	}
}

func (a *App) openColorPicker(index int, initialHex string) {
	a.mu.Lock()
	if a.dialogOpen {
		a.mu.Unlock()
		return
	}
	a.dialogOpen = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.dialogOpen = false
		a.mu.Unlock()
	}()

	if picked, ok := dialogs.ChooseColor(0, initialHex); ok {
		if err := a.ctrl.SetCustomColorAt(index, picked); err != nil {
			dialogs.ShowError(0, i18n.T().ErrSetColorTitle, err.Error())
		}
	}
}

func (a *App) openImageImporter() {
	a.mu.Lock()
	if a.dialogOpen {
		a.mu.Unlock()
		return
	}
	a.dialogOpen = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.dialogOpen = false
		a.mu.Unlock()
	}()

	path, ok := dialogs.OpenImageFile(0)
	if !ok || path == "" {
		return
	}
	if err := a.ctrl.ImportCustomImage(path); err != nil {
		dialogs.ShowError(0, i18n.T().ErrImportImageTitle, err.Error())
	}
}

func (a *App) setLanguage(pref string) {
	resolved := i18n.SetPreference(pref)
	if a.ctrl != nil {
		_ = a.ctrl.SetLanguage(pref)
		a.ctrl.SetLocale(resolved)
	}
	if a.ctrl != nil && a.hwnd.Load() != 0 {
		a.refreshTrayIcon(false)
	}
	dialogs.RefreshAboutLanguage()
}

func (a *App) openAboutDialog() {
	dialogs.ShowAboutDialog(0)
}

func statusLine(s api.Snapshot) string {
	cat := i18n.T()
	name := s.ActiveDeviceName
	if name == "" {
		name = "HomePod"
	}
	switch {
	case s.TakenOver:
		return fmt.Sprintf(cat.StatusTakenOverFmt, name)
	case s.Reconnecting:
		return fmt.Sprintf(cat.StatusReconnectingFmt, name)
	case s.Connected:
		return fmt.Sprintf(cat.StatusConnectedFmt, name)
	case s.Busy:
		return fmt.Sprintf(cat.StatusConnectingFmt, name)
	case s.AutoConnectWaiting:
		return cat.StatusSearchingLast
	default:
		return cat.StatusDisconnected
	}
}

func copyUTF16(dst []uint16, s string) {
	u16, err := syscall.UTF16FromString(s)
	if err != nil {
		return
	}
	n := copy(dst, u16)
	if n > 0 && n == len(dst) {
		dst[len(dst)-1] = 0
	}
}

func activeLampAppearance(snap api.Snapshot) (colors [3]string, off bool) {
	switch snap.LightMode {
	case api.LightModeOff:
		return snap.Colors, true
	case api.LightModeScreen:
		if snap.ScreenColors != nil {
			return *snap.ScreenColors, false
		}
		return snap.Colors, false
	case api.LightModeAlbum:
		if snap.Track != nil && snap.Track.HasArtwork && snap.Track.Colors[0] != "" {
			return snap.Track.Colors, false
		}
		if snap.ScreenColors != nil {
			return *snap.ScreenColors, false
		}
		return snap.Colors, false
	case api.LightModeCustomImage:
		if snap.HasCustomImage && snap.CustomImageColors[0] != "" {
			return snap.CustomImageColors, false
		}
		return snap.Colors, false
	default:
		return snap.Colors, false
	}
}

func nativeTrayIconSize() int {
	if procGetDpiForSystem.Find() == nil && procGetSystemMetricsForDpi.Find() == nil {
		if dpi, _, _ := procGetDpiForSystem.Call(); dpi >= 96 {
			if sz, _, _ := procGetSystemMetricsForDpi.Call(smCXSmIcon, dpi); sz >= 16 {
				return int(sz)
			}
		}
	}
	if sz, _, _ := procGetSystemMetrics.Call(smCXSmIcon); sz >= 16 {
		return int(sz)
	}
	return 16
}
