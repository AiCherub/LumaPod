// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

// Package dialogs provides lightweight, pure-Go native Win32 modal dialogs
// (color picker, image file chooser, Add Manual IP HomePod form, AirPlay PIN/Password prompt).
package dialogs

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"lumapod/windows/i18n"
)

// AddDeviceInput holds the values submitted by the "Add Manual HomePod (IP)" dialog.
type AddDeviceInput struct {
	Host     string
	Name     string
	Port     uint16
	Password string
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	procCoInitializeEx      = ole32.NewProc("CoInitializeEx")
	procCoUninitialize      = ole32.NewProc("CoUninitialize")
	procChooseColorW        = comdlg32.NewProc("ChooseColorW")
	procGetOpenFileNameW    = comdlg32.NewProc("GetOpenFileNameW")
	procMessageBoxW         = user32.NewProc("MessageBoxW")
	procRegisterClassExW    = user32.NewProc("RegisterClassExW")
	procCreateWindowExW     = user32.NewProc("CreateWindowExW")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procShowWindow          = user32.NewProc("ShowWindow")
	procUpdateWindow        = user32.NewProc("UpdateWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procSetFocus            = user32.NewProc("SetFocus")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procIsDialogMessageW    = user32.NewProc("IsDialogMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procSendMessageW        = user32.NewProc("SendMessageW")
	procGetWindowTextLength = user32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW      = user32.NewProc("GetWindowTextW")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procLoadCursorW         = user32.NewProc("LoadCursorW")
	procGetDpiForSystem     = user32.NewProc("GetDpiForSystem")
	procGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	procCreateFontW         = gdi32.NewProc("CreateFontW")
	procDeleteObject        = gdi32.NewProc("DeleteObject")
	procGetSysColorBrush    = user32.NewProc("GetSysColorBrush")
)

const (
	ccRGBInit  = 0x00000001
	ccFullOpen = 0x00000002

	ofnPathMustExist = 0x00000800
	ofnFileMustExist = 0x00001000
	ofnNoChangeDir   = 0x00000008
	ofnExplorer      = 0x00080000

	mbOK              = 0x00000000
	mbIconError       = 0x00000010
	mbIconInformation = 0x00000040
	mbSetForeground   = 0x00010000
	mbTopmost         = 0x00040000

	wsOverlapped   = 0x00000000
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsVisible      = 0x10000000
	wsChild        = 0x40000000
	wsTabStop      = 0x00010000
	wsBorder       = 0x00800000
	wsExClientEdge = 0x00000200
	wsExDlgModal   = 0x00000001
	wsExTopmost    = 0x00000008

	esAutoHScroll = 0x0080
	esPassword    = 0x0020
	esNumber      = 0x2000

	bsPushButton    = 0x00000000
	bsDefPushButton = 0x00000001

	wmDestroy = 0x0002
	wmClose   = 0x0010
	wmSetFont = 0x0030
	wmCommand = 0x0111

	idOK     = 1
	idCancel = 2

	swShow        = 5
	smCXScreen    = 0
	smCYScreen    = 1
	idcArrow      = 32512
	colorBtnFace  = 15
	fwNormal      = 400
	defaultChar   = 1
	clearTypeQual = 5
)

var (
	custColorsMu sync.Mutex
	custColors   = [16]uint32{
		hexToColorRef("#9A75FF"), hexToColorRef("#E98BDD"), hexToColorRef("#6FBBFF"), hexToColorRef("#F47C60"),
		hexToColorRef("#FFC26E"), hexToColorRef("#62DAA5"), hexToColorRef("#FF9F39"), hexToColorRef("#DA3250"),
		hexToColorRef("#31C9B2"), hexToColorRef("#3959D5"), hexToColorRef("#F641B1"), hexToColorRef("#2FE2F2"),
		hexToColorRef("#FFF0D4"), hexToColorRef("#E684B0"), hexToColorRef("#C5DA4E"), hexToColorRef("#8C9EB8"),
	}
)

type chooseColorStruct struct {
	lStructSize    uint32
	_              uint32
	hwndOwner      uintptr
	hInstance      uintptr
	rgbResult      uint32
	_              uint32
	lpCustColors   *uint32
	flags          uint32
	_              uint32
	lCustData      uintptr
	lpfnHook       uintptr
	lpTemplateName *uint16
}

// ChooseColor opens the native Windows color picker seeded with initialHex (#RRGGBB).
func ChooseColor(_ uintptr, initialHex string) (string, bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	custColorsMu.Lock()
	localCust := custColors
	custColorsMu.Unlock()

	cc := chooseColorStruct{
		lStructSize:  uint32(unsafe.Sizeof(chooseColorStruct{})),
		hwndOwner:    0,
		rgbResult:    hexToColorRef(initialHex),
		lpCustColors: &localCust[0],
		flags:        ccFullOpen | ccRGBInit,
	}
	r, _, _ := procChooseColorW.Call(uintptr(unsafe.Pointer(&cc)))
	if r == 0 {
		return "", false
	}

	custColorsMu.Lock()
	custColors = localCust
	custColorsMu.Unlock()

	return colorRefToHex(cc.rgbResult), true
}

type openFileNameW struct {
	lStructSize       uint32
	_                 uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	_                 uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	_                 uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

// OpenImageFile opens the native Windows file picker for supported image files.
func OpenImageFile(_ uintptr) (string, bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// Initialize COM STA for modern Windows Vista+/10/11 file dialog shells.
	hr, _, _ := procCoInitializeEx.Call(0, 0x2) // COINIT_APARTMENTTHREADED
	if int32(uint32(hr)) >= 0 {
		defer procCoUninitialize.Call()
	}

	cat := i18n.T()
	filterStr := fmt.Sprintf("%s (*.jpg;*.jpeg;*.png;*.bmp;*.gif;*.webp)\x00*.jpg;*.jpeg;*.png;*.bmp;*.gif;*.webp\x00%s (*.*)\x00*.*\x00\x00",
		cat.ImageFilterImages, cat.ImageFilterAll)
	filterUTF16 := make([]uint16, 0, len(filterStr)+4)
	for _, r := range filterStr {
		filterUTF16 = append(filterUTF16, uint16(r))
	}
	title, _ := syscall.UTF16PtrFromString(cat.ImagePickerTitle)
	fileBuf := make([]uint16, 4096)

	ofn := openFileNameW{
		lStructSize: uint32(unsafe.Sizeof(openFileNameW{})),
		hwndOwner:   0,
		lpstrFilter: &filterUTF16[0],
		lpstrFile:   &fileBuf[0],
		nMaxFile:    uint32(len(fileBuf)),
		lpstrTitle:  title,
		flags:       ofnFileMustExist | ofnPathMustExist | ofnNoChangeDir | ofnExplorer,
	}
	r, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return "", false
	}
	return syscall.UTF16ToString(fileBuf), true
}

// ShowInfo displays a native informational message box.
func ShowInfo(owner uintptr, title, message string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(message)
	procMessageBoxW.Call(owner, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)),
		mbOK|mbIconInformation|mbSetForeground|mbTopmost)
}

// ShowError displays a native error message box.
func ShowError(owner uintptr, title, message string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(message)
	procMessageBoxW.Call(owner, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)),
		mbOK|mbIconError|mbSetForeground|mbTopmost)
}

// --- Lightweight custom Win32 modal form dialogs ---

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
	pt      struct{ x, y int32 }
}

type modalState struct {
	done     bool
	accepted bool
	onOK     func(hwnd uintptr) bool
}

var (
	modalRegOnce sync.Once
	modalClass   *uint16
	modalMu      sync.Mutex
	activeModals = map[uintptr]*modalState{}
)

func modalWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmCommand:
		id := uint16(wParam & 0xFFFF)
		if id == idOK || id == idCancel {
			modalMu.Lock()
			st := activeModals[hwnd]
			modalMu.Unlock()
			if st != nil {
				if id == idOK {
					if st.onOK == nil || st.onOK(hwnd) {
						st.accepted = true
						st.done = true
					}
				} else {
					st.accepted = false
					st.done = true
				}
			}
			return 0
		}
	case wmClose:
		modalMu.Lock()
		if st := activeModals[hwnd]; st != nil {
			st.accepted = false
			st.done = true
		}
		modalMu.Unlock()
		return 0
	case wmDestroy:
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func ensureModalClass() (*uint16, uintptr) {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	modalRegOnce.Do(func() {
		modalClass, _ = syscall.UTF16PtrFromString("LumaPodModalDialog")
		cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
		brush, _, _ := procGetSysColorBrush.Call(colorBtnFace)
		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   syscall.NewCallback(modalWndProc),
			hInstance:     hInst,
			hCursor:       cursor,
			hbrBackground: brush,
			lpszClassName: modalClass,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
	return modalClass, hInst
}

func dpiScale() float64 {
	if procGetDpiForSystem.Find() == nil {
		dpi, _, _ := procGetDpiForSystem.Call()
		if dpi >= 96 {
			return float64(dpi) / 96.0
		}
	}
	return 1.0
}

func makeUIFont(scale float64) uintptr {
	face, _ := syscall.UTF16PtrFromString(i18n.UIFont())
	height := -int32(14*scale + 0.5)
	hFont, _, _ := procCreateFontW.Call(
		uintptr(height), 0, 0, 0, fwNormal, 0, 0, 0,
		defaultChar, 0, 0, clearTypeQual, 0, uintptr(unsafe.Pointer(face)),
	)
	return hFont
}

func createControl(hInst, parent, font uintptr, class, text string, style, exStyle uint32, x, y, w, h int, id uintptr) uintptr {
	cls, _ := syscall.UTF16PtrFromString(class)
	txt, _ := syscall.UTF16PtrFromString(text)
	hwnd, _, _ := procCreateWindowExW.Call(
		uintptr(exStyle),
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(txt)),
		uintptr(style),
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, id, hInst, 0,
	)
	if hwnd != 0 && font != 0 {
		procSendMessageW.Call(hwnd, wmSetFont, font, 1)
	}
	return hwnd
}

func getControlText(hwnd uintptr) string {
	n, _, _ := procGetWindowTextLength.Call(hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

// ShowAddDeviceDialog shows a native Win32 dialog to add a HomePod by IP address.
func ShowAddDeviceDialog(owner uintptr) (AddDeviceInput, bool) {
	type res struct {
		in AddDeviceInput
		ok bool
	}
	ch := make(chan res, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		cls, hInst := ensureModalClass()
		s := dpiScale()
		px := func(v int) int { return int(float64(v)*s + 0.5) }
		cat := i18n.T()

		winW, winH := px(420), px(294)
		scrW, _, _ := procGetSystemMetrics.Call(smCXScreen)
		scrH, _, _ := procGetSystemMetrics.Call(smCYScreen)
		posX := (int(scrW) - winW) / 2
		posY := (int(scrH) - winH) / 2

		title, _ := syscall.UTF16PtrFromString(cat.AddDeviceTitle)
		hwnd, _, _ := procCreateWindowExW.Call(
			wsExDlgModal|wsExTopmost,
			uintptr(unsafe.Pointer(cls)),
			uintptr(unsafe.Pointer(title)),
			wsOverlapped|wsCaption|wsSysMenu,
			uintptr(posX), uintptr(posY), uintptr(winW), uintptr(winH),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			ch <- res{}
			return
		}

		font := makeUIFont(s)
		defer func() {
			if font != 0 {
				procDeleteObject.Call(font)
			}
		}()

		padX := px(18)
		fieldW := px(368)
		labelH := px(20)
		editH := px(26)
		y := px(14)

		createControl(hInst, hwnd, font, "STATIC", cat.AddDeviceHostLabel, wsChild|wsVisible, 0, padX, y, fieldW, labelH, 0)
		y += px(22)
		edHost := createControl(hInst, hwnd, font, "EDIT", "", wsChild|wsVisible|wsTabStop|wsBorder|esAutoHScroll, wsExClientEdge, padX, y, fieldW, editH, 101)
		y += px(34)

		createControl(hInst, hwnd, font, "STATIC", cat.AddDeviceNameLabel, wsChild|wsVisible, 0, padX, y, fieldW, labelH, 0)
		y += px(22)
		edName := createControl(hInst, hwnd, font, "EDIT", "", wsChild|wsVisible|wsTabStop|wsBorder|esAutoHScroll, wsExClientEdge, padX, y, fieldW, editH, 102)
		y += px(34)

		halfW := px(176)
		gap := px(16)
		createControl(hInst, hwnd, font, "STATIC", cat.AddDevicePortLabel, wsChild|wsVisible, 0, padX, y, halfW, labelH, 0)
		createControl(hInst, hwnd, font, "STATIC", cat.AddDevicePassLabel, wsChild|wsVisible, 0, padX+halfW+gap, y, halfW, labelH, 0)
		y += px(22)
		edPort := createControl(hInst, hwnd, font, "EDIT", "7000", wsChild|wsVisible|wsTabStop|wsBorder|esNumber, wsExClientEdge, padX, y, halfW, editH, 103)
		edPass := createControl(hInst, hwnd, font, "EDIT", "", wsChild|wsVisible|wsTabStop|wsBorder|esAutoHScroll|esPassword, wsExClientEdge, padX+halfW+gap, y, halfW, editH, 104)
		y += px(42)

		btnW, btnH := px(92), px(30)
		createControl(hInst, hwnd, font, "BUTTON", cat.AddDeviceBtnAdd, wsChild|wsVisible|wsTabStop|bsDefPushButton, 0, padX+fieldW-btnW*2-px(10), y, btnW, btnH, idOK)
		createControl(hInst, hwnd, font, "BUTTON", cat.BtnCancel, wsChild|wsVisible|wsTabStop|bsPushButton, 0, padX+fieldW-btnW, y, btnW, btnH, idCancel)

		var out AddDeviceInput
		st := &modalState{
			onOK: func(h uintptr) bool {
				host := strings.TrimSpace(getControlText(edHost))
				if host == "" {
					ShowError(h, cat.AddDeviceErrTitle, cat.AddDeviceErrHost)
					procSetFocus.Call(edHost)
					return false
				}
				portStr := strings.TrimSpace(getControlText(edPort))
				port := uint16(7000)
				if portStr != "" {
					v, err := strconv.Atoi(portStr)
					if err != nil || v < 1 || v > 65535 {
						ShowError(h, cat.AddDeviceErrTitle, cat.AddDeviceErrPort)
						procSetFocus.Call(edPort)
						return false
					}
					port = uint16(v)
				}
				out = AddDeviceInput{
					Host:     host,
					Name:     strings.TrimSpace(getControlText(edName)),
					Port:     port,
					Password: getControlText(edPass),
				}
				return true
			},
		}

		modalMu.Lock()
		activeModals[hwnd] = st
		modalMu.Unlock()

		procShowWindow.Call(hwnd, swShow)
		procUpdateWindow.Call(hwnd)
		procSetForegroundWindow.Call(hwnd)
		procSetFocus.Call(edHost)

		var m msgStruct
		for !st.done {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			isDlg, _, _ := procIsDialogMessageW.Call(hwnd, uintptr(unsafe.Pointer(&m)))
			if isDlg == 0 {
				procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
				procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
			}
		}

		modalMu.Lock()
		delete(activeModals, hwnd)
		modalMu.Unlock()
		procDestroyWindow.Call(hwnd)

		ch <- res{in: out, ok: st.accepted}
	}()
	r := <-ch
	return r.in, r.ok
}

// ShowPairingDialog prompts the user for an AirPlay PIN or Password.
func ShowPairingDialog(owner uintptr, kind, deviceName string) (string, bool) {
	type res struct {
		val string
		ok  bool
	}
	ch := make(chan res, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		cls, hInst := ensureModalClass()
		s := dpiScale()
		px := func(v int) int { return int(float64(v)*s + 0.5) }
		cat := i18n.T()

		winW, winH := px(400), px(200)
		scrW, _, _ := procGetSystemMetrics.Call(smCXScreen)
		scrH, _, _ := procGetSystemMetrics.Call(smCYScreen)
		posX := (int(scrW) - winW) / 2
		posY := (int(scrH) - winH) / 2

		isPassword := kind == "password"
		titleText := cat.PairingPINTitle
		promptText := fmt.Sprintf(cat.PairingPINPromptFmt, deviceName)
		editStyle := uint32(wsChild | wsVisible | wsTabStop | wsBorder | esAutoHScroll)
		if isPassword {
			titleText = cat.PairingPassTitle
			promptText = fmt.Sprintf(cat.PairingPassPromptFmt, deviceName)
			editStyle |= esPassword
		}

		title, _ := syscall.UTF16PtrFromString(titleText)
		hwnd, _, _ := procCreateWindowExW.Call(
			wsExDlgModal|wsExTopmost,
			uintptr(unsafe.Pointer(cls)),
			uintptr(unsafe.Pointer(title)),
			wsOverlapped|wsCaption|wsSysMenu,
			uintptr(posX), uintptr(posY), uintptr(winW), uintptr(winH),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			ch <- res{}
			return
		}

		font := makeUIFont(s)
		defer func() {
			if font != 0 {
				procDeleteObject.Call(font)
			}
		}()

		padX := px(18)
		fieldW := px(348)
		y := px(16)
		createControl(hInst, hwnd, font, "STATIC", promptText, wsChild|wsVisible, 0, padX, y, fieldW, px(34), 0)
		y += px(38)
		edInput := createControl(hInst, hwnd, font, "EDIT", "", editStyle, wsExClientEdge, padX, y, fieldW, px(26), 201)
		y += px(42)

		btnW, btnH := px(92), px(30)
		createControl(hInst, hwnd, font, "BUTTON", cat.BtnContinue, wsChild|wsVisible|wsTabStop|bsDefPushButton, 0, padX+fieldW-btnW*2-px(10), y, btnW, btnH, idOK)
		createControl(hInst, hwnd, font, "BUTTON", cat.BtnCancel, wsChild|wsVisible|wsTabStop|bsPushButton, 0, padX+fieldW-btnW, y, btnW, btnH, idCancel)

		var out string
		st := &modalState{
			onOK: func(h uintptr) bool {
				val := strings.TrimSpace(getControlText(edInput))
				if val == "" {
					return false
				}
				out = val
				return true
			},
		}

		modalMu.Lock()
		activeModals[hwnd] = st
		modalMu.Unlock()

		procShowWindow.Call(hwnd, swShow)
		procUpdateWindow.Call(hwnd)
		procSetForegroundWindow.Call(hwnd)
		procSetFocus.Call(edInput)

		var m msgStruct
		for !st.done {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			isDlg, _, _ := procIsDialogMessageW.Call(hwnd, uintptr(unsafe.Pointer(&m)))
			if isDlg == 0 {
				procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
				procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
			}
		}

		modalMu.Lock()
		delete(activeModals, hwnd)
		modalMu.Unlock()
		procDestroyWindow.Call(hwnd)

		ch <- res{val: out, ok: st.accepted}
	}()
	r := <-ch
	return r.val, r.ok
}

func hexToColorRef(hex string) uint32 {
	digits := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(digits) != 6 {
		return 0x00FF759A
	}
	v, err := strconv.ParseUint(digits, 16, 24)
	if err != nil {
		return 0x00FF759A
	}
	r := uint32((v >> 16) & 0xFF)
	g := uint32((v >> 8) & 0xFF)
	b := uint32(v & 0xFF)
	return (b << 16) | (g << 8) | r
}

func colorRefToHex(ref uint32) string {
	r := ref & 0xFF
	g := (ref >> 8) & 0xFF
	b := (ref >> 16) & 0xFF
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}
