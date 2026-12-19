// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

// Package volume synchronizes Windows hardware volume keys (Vol+/Vol-/Mute)
// and system endpoint volume slider changes with the connected HomePod while
// keeping local speakers silent when MuteLocalOnConnect is enabled.
package volume

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// Callbacks connects the Windows volume bridge to the LumaPod controller & OSD.
type Callbacks struct {
	// SetHomePodVolume pushes a new 0..100 volume level to the connected HomePod.
	SetHomePodVolume func(percent float64)
	// ShowOSD displays the Windows 11-style floating HomePod volume HUD.
	ShowOSD func(deviceName string, percent int, muted bool)
}

type guid struct {
	data1 uint32
	data2 uint16
	data3 uint16
	data4 [8]byte
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	procSetWindowsHookExW   = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx      = user32.NewProc("CallNextHookEx")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procPostThreadMessageW  = user32.NewProc("PostThreadMessageW")
	procGetCurrentThreadId  = kernel32.NewProc("GetCurrentThreadId")
	procGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")

	procCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	procCoUninitialize   = ole32.NewProc("CoUninitialize")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")

	clsidMMDeviceEnumerator = guid{0xbcde0395, 0xe52f, 0x467c, [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
	iidIMMDeviceEnumerator  = guid{0xa95664d2, 0x9614, 0x4f35, [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
	iidIAudioEndpointVolume = guid{0x5cdf2c82, 0x841e, 0x4546, [8]byte{0x97, 0x22, 0x0c, 0xf7, 0x40, 0x78, 0x22, 0x9a}}
)

const (
	whKeyboardLL = 13
	wmKeyDown    = 0x0100
	wmSysKeyDown = 0x0104
	wmQuit       = 0x0012

	vkVolumeMute = 0xAD
	vkVolumeDown = 0xAE
	vkVolumeUp   = 0xAF

	clsctxAll           = 0x17
	coinitMultithreaded = 0
	eRender             = 0
	eConsole            = 0

	pollInterval       = 75 * time.Millisecond
	remoteSettleWindow = 1500 * time.Millisecond
	localMirrorSettle  = 350 * time.Millisecond
	volumeStepPercent  = 2.0
)

type kbdLLHookStruct struct {
	vkCode      uint32
	scanCode    uint32
	flags       uint32
	time        uint32
	dwExtraInfo uintptr
}

type msgStruct struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
}

// Manager coordinates global volume hotkey interception and Windows
// IAudioEndpointVolume slider synchronization while connected to a HomePod.
type Manager struct {
	cb Callbacks

	connected atomic.Bool

	mu              sync.Mutex
	deviceName      string
	muteLocal       bool
	homePodVol      float64
	preMuteVol      float64
	lastLocalPct    int
	hasLocalSample  bool
	suppressRemote  time.Time
	suppressLocal   time.Time
	savedLocalStep  uint32
	savedStepCount  uint32
	hasSavedLocal   bool
	mirrorTargetPct int
	mirrorPending   bool

	stopOnce     sync.Once
	stopCh       chan struct{}
	pollDone     chan struct{}
	hookDone     chan struct{}
	hookThreadID atomic.Uint32
}

var (
	hookMu        sync.Mutex
	activeManager *Manager
)

// NewManager creates a Windows volume synchronization manager.
func NewManager(cb Callbacks) *Manager {
	return &Manager{
		cb:         cb,
		homePodVol: 80,
		preMuteVol: 40,
		stopCh:     make(chan struct{}),
		pollDone:   make(chan struct{}),
		hookDone:   make(chan struct{}),
	}
}

// Start launches the keyboard hook thread and the endpoint volume poller.
func (m *Manager) Start() {
	hookMu.Lock()
	activeManager = m
	hookMu.Unlock()

	go m.runHookLoop()
	go m.runEndpointPollLoop()
}

// Stop unhooks keyboard interception and stops endpoint polling.
func (m *Manager) Stop() {
	m.stopOnce.Do(func() {
		m.connected.Store(false)
		close(m.stopCh)
		if tid := m.hookThreadID.Load(); tid != 0 {
			procPostThreadMessageW.Call(uintptr(tid), wmQuit, 0, 0)
		}
	})
	<-m.pollDone
	<-m.hookDone

	hookMu.Lock()
	if activeManager == m {
		activeManager = nil
	}
	hookMu.Unlock()
}

// UpdateSession informs the manager of the latest HomePod connection & volume state.
func (m *Manager) UpdateSession(connected bool, deviceName string, volumePct float64, muteLocal bool) {
	if deviceName == "" {
		deviceName = "HomePod"
	}
	volumePct = clampVolume(volumePct)

	m.mu.Lock()
	wasConnected := m.connected.Load()
	m.connected.Store(connected)
	m.deviceName = deviceName
	m.muteLocal = muteLocal

	if !connected {
		m.hasLocalSample = false
		m.mirrorPending = false
		m.mu.Unlock()
		return
	}

	now := time.Now()
	if !wasConnected {
		// Newly connected: adopt initial HomePod volume without popping OSD.
		m.homePodVol = volumePct
		if volumePct > 0 {
			m.preMuteVol = volumePct
		}
		m.hasLocalSample = false
		m.suppressLocal = now.Add(500 * time.Millisecond)
		m.mirrorTargetPct = int(math.Round(volumePct))
		m.mirrorPending = true
		m.mu.Unlock()
		return
	}

	// Remote HomePod volume change (e.g., user tapped +/- on HomePod top display).
	if now.After(m.suppressRemote) && math.Abs(volumePct-m.homePodVol) >= 1.0 {
		m.homePodVol = volumePct
		if volumePct > 0 {
			m.preMuteVol = volumePct
		}
		pct := int(math.Round(volumePct))
		m.mirrorTargetPct = pct
		m.mirrorPending = true
		m.suppressLocal = now.Add(localMirrorSettle)
		name := m.deviceName
		cb := m.cb.ShowOSD
		m.mu.Unlock()
		if cb != nil {
			cb(name, pct, pct == 0)
		}
		return
	}
	m.mu.Unlock()
}

// NotifyAppVolumeChange records a volume change initiated inside LumaPod's own UI
// (such as dragging the tray menu volume slider) so we mirror Windows' slider
// cleanly without triggering a feedback loop.
func (m *Manager) NotifyAppVolumeChange(volumePct float64, showOSD bool) {
	volumePct = clampVolume(volumePct)
	now := time.Now()

	m.mu.Lock()
	m.homePodVol = volumePct
	if volumePct > 0 {
		m.preMuteVol = volumePct
	}
	m.suppressRemote = now.Add(remoteSettleWindow)
	m.suppressLocal = now.Add(localMirrorSettle)
	pct := int(math.Round(volumePct))
	m.mirrorTargetPct = pct
	m.mirrorPending = true
	name := m.deviceName
	connected := m.connected.Load()
	m.mu.Unlock()

	if connected && m.cb.SetHomePodVolume != nil {
		m.cb.SetHomePodVolume(volumePct)
	}
	if connected && showOSD && m.cb.ShowOSD != nil {
		m.cb.ShowOSD(name, pct, pct == 0)
	}
}

// ToggleMute toggles HomePod volume between 0% and the previously remembered level,
// returning the resulting 0..100 percentage.
func (m *Manager) ToggleMute(showOSD bool) int {
	m.mu.Lock()
	cur := m.homePodVol
	var next float64
	if cur > 0.5 {
		m.preMuteVol = cur
		next = 0
	} else {
		next = m.preMuteVol
		if next <= 0 {
			next = 40
		}
	}
	m.mu.Unlock()
	m.NotifyAppVolumeChange(next, showOSD)
	return int(math.Round(next))
}

func (m *Manager) handleVolumeKey(vk uint32) {
	if !m.connected.Load() {
		return
	}
	switch vk {
	case vkVolumeUp:
		m.mu.Lock()
		next := clampVolume(math.Round(m.homePodVol/volumeStepPercent)*volumeStepPercent + volumeStepPercent)
		m.mu.Unlock()
		m.NotifyAppVolumeChange(next, true)
	case vkVolumeDown:
		m.mu.Lock()
		next := clampVolume(math.Round(m.homePodVol/volumeStepPercent)*volumeStepPercent - volumeStepPercent)
		m.mu.Unlock()
		m.NotifyAppVolumeChange(next, true)
	case vkVolumeMute:
		m.ToggleMute(true)
	}
}

func lowLevelKeyboardProc(nCode int32, wParam, lParam uintptr) uintptr {
	if nCode >= 0 && (wParam == wmKeyDown || wParam == wmSysKeyDown) && lParam != 0 {
		hookMu.Lock()
		mgr := activeManager
		hookMu.Unlock()
		if mgr != nil && mgr.connected.Load() {
			ks := (*kbdLLHookStruct)(nativePtr(lParam))
			switch ks.vkCode {
			case vkVolumeUp, vkVolumeDown, vkVolumeMute:
				vk := ks.vkCode
				go mgr.handleVolumeKey(vk)
				// Consume the key so Windows doesn't unmute the local speakers
				// or show the conflicting system muted OSD.
				return 1
			}
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
	return r
}

func (m *Manager) runHookLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(m.hookDone)

	tid, _, _ := procGetCurrentThreadId.Call()
	m.hookThreadID.Store(uint32(tid))

	hInst, _, _ := procGetModuleHandleW.Call(0)
	hook, _, _ := procSetWindowsHookExW.Call(
		whKeyboardLL,
		syscall.NewCallback(lowLevelKeyboardProc),
		hInst,
		0,
	)
	if hook != 0 {
		defer procUnhookWindowsHookEx.Call(hook)
	}

	var msg msgStruct
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
	}
}

func (m *Manager) runEndpointPollLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(m.pollDone)

	balance, err := comInit()
	if err != nil {
		return
	}
	defer balance()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	wasConnected := false
	for {
		select {
		case <-m.stopCh:
			m.restoreSavedLocalVolume()
			return
		case <-ticker.C:
			connected := m.connected.Load()
			if !connected {
				if wasConnected {
					wasConnected = false
					m.restoreSavedLocalVolume()
				}
				continue
			}
			if !wasConnected {
				wasConnected = true
				m.snapshotLocalVolume()
			}
			m.pollOnce()
		}
	}
}

func (m *Manager) snapshotLocalVolume() {
	step, count, err := readDefaultVolumeSteps()
	if err != nil || count == 0 {
		return
	}
	m.mu.Lock()
	m.savedLocalStep = step
	m.savedStepCount = count
	m.hasSavedLocal = true
	m.mu.Unlock()
}

func (m *Manager) restoreSavedLocalVolume() {
	m.mu.Lock()
	if !m.hasSavedLocal {
		m.mu.Unlock()
		return
	}
	step, count := m.savedLocalStep, m.savedStepCount
	m.hasSavedLocal = false
	m.mu.Unlock()

	if count > 1 {
		pct := int(math.Round(float64(step) * 100.0 / float64(count-1)))
		_ = stepDefaultVolumeToPercent(pct)
	}
}

func (m *Manager) pollOnce() {
	// First apply any pending mirror target (HomePod/hotkey/tray slider -> Windows slider)
	// while keeping the local endpoint muted when MuteLocalOnConnect is active.
	m.mu.Lock()
	mirrorPending := m.mirrorPending
	mirrorTarget := m.mirrorTargetPct
	muteLocal := m.muteLocal
	m.mirrorPending = false
	m.mu.Unlock()

	if mirrorPending {
		if err := stepDefaultVolumeToPercent(mirrorTarget); err == nil {
			if muteLocal {
				_ = setDefaultEndpointMute(true)
			}
			m.mu.Lock()
			m.lastLocalPct = mirrorTarget
			m.hasLocalSample = true
			m.suppressLocal = time.Now().Add(localMirrorSettle)
			m.mu.Unlock()
		}
		return
	}

	scalar, muted, err := readDefaultEndpointState()
	if err != nil {
		return
	}
	pct := int(math.Round(float64(scalar) * 100.0))

	now := time.Now()
	m.mu.Lock()
	if !m.connected.Load() {
		m.mu.Unlock()
		return
	}
	muteLocal = m.muteLocal
	if !m.hasLocalSample {
		m.lastLocalPct = pct
		m.hasLocalSample = true
		m.mu.Unlock()
		return
	}

	// If the user dragged the Windows taskbar volume slider, Windows automatically
	// unmutes the local endpoint. Immediately re-assert mute so local speakers stay silent.
	if muteLocal && !muted {
		m.mu.Unlock()
		_ = setDefaultEndpointMute(true)
		m.mu.Lock()
	}

	if now.Before(m.suppressLocal) {
		m.lastLocalPct = pct
		m.mu.Unlock()
		return
	}

	if pct != m.lastLocalPct {
		m.lastLocalPct = pct
		m.homePodVol = float64(pct)
		if pct > 0 {
			m.preMuteVol = float64(pct)
		}
		m.suppressRemote = now.Add(remoteSettleWindow)
		name := m.deviceName
		setVol := m.cb.SetHomePodVolume
		showOSD := m.cb.ShowOSD
		m.mu.Unlock()

		if setVol != nil {
			setVol(float64(pct))
		}
		if showOSD != nil {
			showOSD(name, pct, pct == 0)
		}
		return
	}
	m.mu.Unlock()
}

// --- Pure-Go COM helpers for IAudioEndpointVolume (no float ABI calls!) ---

//go:uintptrescapes
func comCall(obj uintptr, slot int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(nativePtr(obj))
	fn := *(*uintptr)(unsafe.Add(nativePtr(vtbl), slot*int(unsafe.Sizeof(uintptr(0)))))
	var a [10]uintptr
	a[0] = obj
	n := copy(a[1:], args)
	r, _, _ := syscall.SyscallN(fn, a[:n+1]...)
	return r
}

func nativePtr(addr uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&addr)) }
func hrFailed(hr uintptr) bool              { return int32(uint32(hr)) < 0 }
func comRelease(obj uintptr) {
	if obj != 0 {
		comCall(obj, 2)
	}
}

func comInit() (func(), error) {
	hr, _, _ := procCoInitializeEx.Call(0, coinitMultithreaded)
	if !hrFailed(hr) {
		return func() { procCoUninitialize.Call() }, nil
	}
	if uint32(hr) == 0x80010106 { // RPC_E_CHANGED_MODE
		return func() {}, nil
	}
	return func() {}, fmt.Errorf("CoInitializeEx failed: %#08x", uint32(hr))
}

func withDefaultEndpointVolume(fn func(vol uintptr) error) error {
	var en uintptr
	if hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, clsctxAll,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)), uintptr(unsafe.Pointer(&en)),
	); hrFailed(hr) || en == 0 {
		return fmt.Errorf("CoCreateInstance(MMDeviceEnumerator) failed: %#08x", uint32(hr))
	}
	defer comRelease(en)

	var dev uintptr
	if hr := comCall(en, 4, eRender, eConsole, uintptr(unsafe.Pointer(&dev))); hrFailed(hr) || dev == 0 {
		return fmt.Errorf("GetDefaultAudioEndpoint failed: %#08x", uint32(hr))
	}
	defer comRelease(dev)

	var vol uintptr
	if hr := comCall(dev, 3, uintptr(unsafe.Pointer(&iidIAudioEndpointVolume)), clsctxAll, 0, uintptr(unsafe.Pointer(&vol))); hrFailed(hr) || vol == 0 {
		return fmt.Errorf("Activate(IAudioEndpointVolume) failed: %#08x", uint32(hr))
	}
	defer comRelease(vol)

	return fn(vol)
}

func readDefaultEndpointState() (scalar float32, muted bool, err error) {
	err = withDefaultEndpointVolume(func(vol uintptr) error {
		// Slot 9: GetMasterVolumeLevelScalar(float* pfLevel)
		if hr := comCall(vol, 9, uintptr(unsafe.Pointer(&scalar))); hrFailed(hr) {
			return fmt.Errorf("GetMasterVolumeLevelScalar failed: %#08x", uint32(hr))
		}
		// Slot 15: GetMute(BOOL* pbMute)
		var m int32
		if hr := comCall(vol, 15, uintptr(unsafe.Pointer(&m))); hrFailed(hr) {
			return fmt.Errorf("GetMute failed: %#08x", uint32(hr))
		}
		muted = m != 0
		return nil
	})
	return scalar, muted, err
}

func setDefaultEndpointMute(muted bool) error {
	return withDefaultEndpointVolume(func(vol uintptr) error {
		var v uintptr
		if muted {
			v = 1
		}
		// Slot 14: SetMute(BOOL bMute, LPCGUID pguidEventContext)
		if hr := comCall(vol, 14, v, 0); hrFailed(hr) {
			return fmt.Errorf("SetMute failed: %#08x", uint32(hr))
		}
		return nil
	})
}

func readDefaultVolumeSteps() (step, count uint32, err error) {
	err = withDefaultEndpointVolume(func(vol uintptr) error {
		// Slot 16: GetVolumeStepInfo(UINT* pnStep, UINT* pnStepCount)
		if hr := comCall(vol, 16, uintptr(unsafe.Pointer(&step)), uintptr(unsafe.Pointer(&count))); hrFailed(hr) {
			return fmt.Errorf("GetVolumeStepInfo failed: %#08x", uint32(hr))
		}
		return nil
	})
	return step, count, err
}

// stepDefaultVolumeToPercent moves the default Windows render endpoint to
// targetPct using integer-only VolumeStepUp/VolumeStepDown calls (avoiding
// Win64 XMM float-register ABI issues in syscall.SyscallN).
func stepDefaultVolumeToPercent(targetPct int) error {
	if targetPct < 0 {
		targetPct = 0
	}
	if targetPct > 100 {
		targetPct = 100
	}
	return withDefaultEndpointVolume(func(vol uintptr) error {
		var cur, count uint32
		if hr := comCall(vol, 16, uintptr(unsafe.Pointer(&cur)), uintptr(unsafe.Pointer(&count))); hrFailed(hr) {
			return fmt.Errorf("GetVolumeStepInfo failed: %#08x", uint32(hr))
		}
		if count <= 1 || count > 200 {
			return nil
		}
		targetStep := uint32(math.Round(float64(targetPct) * float64(count-1) / 100.0))
		if targetStep >= count {
			targetStep = count - 1
		}
		for cur < targetStep {
			// Slot 17: VolumeStepUp
			if hr := comCall(vol, 17, 0); hrFailed(hr) {
				break
			}
			cur++
		}
		for cur > targetStep {
			// Slot 18: VolumeStepDown
			if hr := comCall(vol, 18, 0); hrFailed(hr) {
				break
			}
			cur--
		}
		return nil
	})
}

func clampVolume(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
