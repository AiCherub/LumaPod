// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

// Package dialogs provides lightweight, pure-Go native Win32 modal dialogs
// (color picker, image file chooser, Fluent Add Manual IP HomePod form,
// AirPlay PIN/Password prompt, custom latency prompt, alerts, and About dialog).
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
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procSendMessageW        = user32.NewProc("SendMessageW")
	procGetWindowTextLength = user32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW      = user32.NewProc("GetWindowTextW")
	procLoadCursorW         = user32.NewProc("LoadCursorW")
	procGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	procCreateFontW         = gdi32.NewProc("CreateFontW")
	procDeleteObject        = gdi32.NewProc("DeleteObject")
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

	wsOverlapped = 0x00000000
	wsCaption    = 0x00C00000
	wsSysMenu    = 0x00080000
	wsVisible    = 0x10000000
	wsChild      = 0x40000000
	wsTabStop    = 0x00010000
	wsExTopmost  = 0x00000008

	esAutoHScroll = 0x0080
	esPassword    = 0x0020
	esNumber      = 0x2000

	wmDestroy = 0x0002
	wmClose   = 0x0010
	wmSetFont = 0x0030
	wmCommand = 0x0111

	swShow        = 5
	idcArrow      = 32512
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

// --- Shared Win32 window structs and child-control helpers ---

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
