// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package main

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"lumapod/core/api"
	"lumapod/windows/dialogs"
	"lumapod/windows/i18n"
	"lumapod/windows/internal/fluent"
	"lumapod/windows/media"
	"lumapod/windows/osd"
	"lumapod/windows/tray"
	"lumapod/windows/volume"
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procCreateMutexW = kernel32.NewProc("CreateMutexW")
	procCloseHandle  = kernel32.NewProc("CloseHandle")
)

const errAlreadyExists = 183

func acquireSingleInstance() (func(), bool) {
	name, _ := syscall.UTF16PtrFromString(`Local\LumaPod_SingleInstance_Mutex`)
	handle, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if handle == 0 {
		return func() {}, true
	}
	if errno, ok := err.(syscall.Errno); ok && errno == errAlreadyExists {
		procCloseHandle.Call(handle)
		return nil, false
	}
	return func() { procCloseHandle.Call(handle) }, true
}

func defaultDataDir() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "LumaPod")
}

// The menu already shows the current level next to its slider.
func menuVolumeHooks(m *volume.Manager) tray.VolumeHooks {
	return tray.VolumeHooks{
		SetVolume:  func(pct float64) { m.NotifyAppVolumeChange(pct, false) },
		ToggleMute: func() int { return m.ToggleMute(false) },
	}
}

func main() {
	fluent.EnableDPIAwareness()
	dataDir := defaultDataDir()
	locale := i18n.Init(dataDir)
	release, ok := acquireSingleInstance()
	if !ok {
		dialogs.ShowInfo(0, "LumaPod", i18n.T().AlreadyRunning)
		return
	}
	defer release()

	var (
		app                *tray.App
		ctrl               *api.Controller
		volMgr             *volume.Manager
		screen             *screenSampler
		watcher            *media.Watcher
		lastAlbumMode      atomic.Bool
		lastAlbumConnected atomic.Bool
	)

	volOSD := osd.New()
	defer volOSD.Stop()

	ctrl, err := api.NewController(api.Options{
		DataDir:    dataDir,
		SenderName: "LumaPod",
		Locale:     locale,
		OnChange: func(snap api.Snapshot) {
			if volMgr != nil {
				volMgr.UpdateSession(snap.Connected, snap.ActiveDeviceName, snap.ActiveVolume, snap.MuteLocalOnConnect)
			}
			if screen != nil {
				screen.SetActive(snap.Connected && snap.LightMode == api.LightModeScreen)
			}
			albumMode := snap.LightMode == api.LightModeAlbum
			albumConnected := snap.Connected && albumMode
			enteredAlbum := !lastAlbumMode.Swap(albumMode) && albumMode
			connectedAlbum := !lastAlbumConnected.Swap(albumConnected) && albumConnected
			if watcher != nil && (enteredAlbum || connectedAlbum) {
				watcher.Trigger()
			}
			if app != nil {
				app.NotifyStateChanged()
			}
		},
	})
	if err != nil {
		dialogs.ShowError(0, i18n.T().ErrLaunchTitle, err.Error())
		return
	}

	volMgr = volume.NewManager(volume.Callbacks{
		SetHomePodVolume: func(pct float64) {
			ctrl.SetVolume(pct)
		},
		ShowOSD: func(deviceName string, percent int, muted bool) {
			volOSD.Show(deviceName, percent, muted)
		},
	})
	volMgr.Start()
	defer volMgr.Stop()

	screen = newScreenSampler(screenSampleInterval, fluent.DesktopColors, ctrl.UpdateScreenColors)

	app = tray.New(ctrl, menuVolumeHooks(volMgr))

	if err := ctrl.Start(); err != nil {
		dialogs.ShowError(0, i18n.T().ErrEngineStartTitle, err.Error())
		return
	}
	defer ctrl.Stop()

	screen.Start()
	defer screen.Stop()

	watcher = media.NewWatcher(2*time.Second, func(tr *media.Track) {
		if tr == nil {
			ctrl.ClearMediaTrack()
		} else {
			ctrl.UpdateMediaTrack(tr.Title, tr.Artist, tr.Album, tr.SourceApp, tr.Artwork, tr.ArtworkMIME)
		}
		s := ctrl.Snapshot()
		if s.Connected && s.LightMode == api.LightModeAlbum && (s.Track == nil || !s.Track.HasArtwork) {
			ctrl.UpdateAlbumFallback(fluent.DesktopColors())
		}
	})
	watcher.ResolveCovers = func() bool {
		return ctrl.Snapshot().LightMode == api.LightModeAlbum
	}
	watcher.Start()
	defer watcher.Stop()

	if err := app.Run(); err != nil {
		dialogs.ShowError(0, i18n.T().ErrRuntimeTitle, err.Error())
	}
}
