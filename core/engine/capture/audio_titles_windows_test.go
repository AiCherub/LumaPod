//go:build windows

package capture

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Model a tray-minimized music app without SMTC, using a hidden top-level
// window and a silent render session. No third-party player is required.
func TestActiveAudioWindows(t *testing.T) {
	if testing.Short() {
		t.Skip("requires a render endpoint")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const caption = "LumaPod test - silent player"
	apps := map[string]string{strings.ToLower(filepath.Base(exe)): "test"}
	class, _ := windows.UTF16PtrFromString("STATIC")
	title, _ := windows.UTF16PtrFromString(caption)
	hwnd, _, err := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer user32.NewProc("DestroyWindow").Call(hwnd)
	if len(ActiveAudioWindows(apps)) != 0 {
		t.Fatal("inactive window counted as playing")
	}
	wav := writeTestTone(t)
	data, err := os.ReadFile(wav)
	if err != nil {
		t.Fatal(err)
	}
	clear(data[44:]) // retain only the PCM header
	if err := os.WriteFile(wav, data, 0600); err != nil {
		t.Fatal(err)
	}
	path, _ := windows.UTF16PtrFromString(wav)
	play := windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")
	const asyncFile = 0x20000 | 0x1 | 0x2 // SND_FILENAME | SND_ASYNC | SND_NODEFAULT
	if ok, _, _ := play.Call(uintptr(unsafe.Pointer(path)), 0, asyncFile); ok == 0 {
		t.Skip("no render endpoint")
	}
	defer play.Call(0, 0, 0)
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); {
		if slices.Contains(ActiveAudioWindows(apps)["test"], caption) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("active player caption missing")
}
