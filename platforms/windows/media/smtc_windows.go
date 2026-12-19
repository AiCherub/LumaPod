// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

// Package media reads Windows SMTC via native WinRT and supplements incomplete
// music sessions with app-specific metadata and album artwork.
package media

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"lumapod/windows/i18n"
)

// Track holds the currently playing track.
type Track struct {
	Title       string
	Artist      string
	Album       string
	SourceApp   string
	Playing     bool
	Artwork     []byte
	ArtworkMIME string
	serviceID   string
}

// Watcher periodically polls Windows SMTC on a COM/WinRT MTA thread and
// reports changes to OnTrack.
type Watcher struct {
	// ResolveCovers gates additional player detection and online lookups.
	// Set it before Start. A nil function keeps the watcher SMTC-only.
	ResolveCovers func() bool
	onTrack       func(*Track)
	interval      time.Duration

	stopOnce sync.Once
	trigger  chan struct{}
	stop     chan struct{}
	done     chan struct{}
}

// NewWatcher creates a media watcher that polls SMTC every interval (default 2s).
func NewWatcher(interval time.Duration, onTrack func(*Track)) *Watcher {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	return &Watcher{
		onTrack:  onTrack,
		interval: interval,
		trigger:  make(chan struct{}, 1),
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
}

// Start starts the background WinRT polling goroutine.
func (w *Watcher) Start() {
	go w.run()
}

// Trigger requests an immediate poll pass without waiting for the next interval.
func (w *Watcher) Trigger() {
	select {
	case w.trigger <- struct{}{}:
	default:
	}
}

// Stop stops the watcher and waits for its thread to release WinRT objects.
func (w *Watcher) Stop() {
	w.stopOnce.Do(func() { close(w.stop) })
	<-w.done
}

func (w *Watcher) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(w.done)

	balance, initErr := roInit()
	if initErr == nil {
		defer balance()
	}

	var mgr uintptr
	defer func() {
		if mgr != 0 {
			comRelease(mgr)
		}
	}()

	read := func() *Track {
		if initErr != nil {
			return nil
		}
		if mgr == 0 {
			m, err := requestSessionManager(w.stop)
			if err != nil {
				return nil
			}
			mgr = m
		}
		tr, err := readCurrentTrack(mgr, w.stop)
		if err != nil {
			// Re-acquire manager on transient RPC errors.
			comRelease(mgr)
			mgr = 0
			return nil
		}
		return tr
	}
	resolver := coverResolver{lookup: lookupCover}
	defer resolver.reset()
	poll := func() {
		tr := read()
		if w.ResolveCovers != nil && w.ResolveCovers() {
			tr = playerTrack(tr)
			resolver.apply(tr)
		} else {
			resolver.reset()
		}
		if w.onTrack != nil {
			w.onTrack(tr)
		}
	}

	poll()
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-w.stop:
			return
		case <-w.trigger:
			poll()
		case data := <-resolver.pending:
			resolver.finish(data)
			poll() // Recheck playback before publishing an asynchronous result.
		case <-ticker.C:
			poll()
		}
	}
}

// ReadOnce performs a single synchronous SMTC read on a dedicated MTA thread.
func ReadOnce() (*Track, error) {
	type res struct {
		tr  *Track
		err error
	}
	ch := make(chan res, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		balance, err := roInit()
		if err != nil {
			ch <- res{nil, err}
			return
		}
		defer balance()
		mgr, err := requestSessionManager(nil)
		if err != nil {
			ch <- res{nil, err}
			return
		}
		defer comRelease(mgr)
		tr, err := readCurrentTrack(mgr, nil)
		ch <- res{tr, err}
	}()
	r := <-ch
	return r.tr, r.err
}

// --- WinRT COM plumbing ---

type guid struct {
	data1 uint32
	data2 uint16
	data3 uint16
	data4 [8]byte
}

var (
	combase                       = syscall.NewLazyDLL("combase.dll")
	procRoInitialize              = combase.NewProc("RoInitialize")
	procRoUninitialize            = combase.NewProc("RoUninitialize")
	procRoGetActivationFactory    = combase.NewProc("RoGetActivationFactory")
	procWindowsCreateString       = combase.NewProc("WindowsCreateString")
	procWindowsDeleteString       = combase.NewProc("WindowsDeleteString")
	procWindowsGetStringRawBuffer = combase.NewProc("WindowsGetStringRawBuffer")

	// Windows.Media.Control.IGlobalSystemMediaTransportControlsSessionManagerStatics
	iidSessionManagerStatics = guid{0x2050c4ee, 0x11a0, 0x57de, [8]byte{0xae, 0xd7, 0xc9, 0x7c, 0x70, 0x33, 0x82, 0x45}}
	// Windows.Foundation.IAsyncInfo
	iidIAsyncInfo = guid{0x00000036, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	// Windows.Storage.Streams.IRandomAccessStream
	iidIRandomAccessStream = guid{0x905a0fe1, 0xbc53, 0x11df, [8]byte{0x8c, 0x49, 0x00, 0x1e, 0x4f, 0xc6, 0x86, 0xda}}
	// Windows.Storage.Streams.IInputStream
	iidIInputStream = guid{0x905a0fe2, 0xbc53, 0x11df, [8]byte{0x8c, 0x49, 0x00, 0x1e, 0x4f, 0xc6, 0x86, 0xda}}
	// Windows.Storage.Streams.IContentTypeProvider
	iidIContentTypeProvider = guid{0x97d098a5, 0x3b99, 0x4de9, [8]byte{0x88, 0xa5, 0xe1, 0x1d, 0x2f, 0x50, 0xc7, 0x95}}
	// Windows.Storage.Streams.IBufferFactory
	iidIBufferFactory = guid{0x71af914d, 0xc10f, 0x484b, [8]byte{0xbc, 0x50, 0x14, 0xbc, 0x62, 0x3b, 0x3a, 0x27}}
	// Windows.Storage.Streams.IBufferByteAccess (IUnknown)
	iidIBufferByteAccess = guid{0x905a0fef, 0xbc53, 0x11df, [8]byte{0x8c, 0x49, 0x00, 0x1e, 0x4f, 0xc6, 0x86, 0xda}}
)

const (
	roInitMultithreaded = 1
	asyncStarted        = 0
	asyncCompleted      = 1
	maxArtworkBytes     = 8 * 1024 * 1024
)

//go:uintptrescapes
func comCall(obj uintptr, slot int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(nativePtr(obj))
	fn := *(*uintptr)(unsafe.Add(nativePtr(vtbl), slot*int(unsafe.Sizeof(uintptr(0)))))
	var a [12]uintptr
	a[0] = obj
	n := copy(a[1:], args)
	r, _, _ := syscall.SyscallN(fn, a[:n+1]...)
	return r
}

func nativePtr(addr uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&addr)) }

func hrFailed(hr uintptr) bool { return int32(uint32(hr)) < 0 }

func comRelease(obj uintptr) {
	if obj != 0 {
		comCall(obj, 2) // IUnknown::Release
	}
}

func comQueryInterface(obj uintptr, iid *guid) (uintptr, error) {
	var out uintptr
	hr := comCall(obj, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if hrFailed(hr) || out == 0 {
		return 0, fmt.Errorf("QueryInterface failed: %#08x", uint32(hr))
	}
	return out, nil
}

func roInit() (func(), error) {
	hr, _, _ := procRoInitialize.Call(roInitMultithreaded)
	if !hrFailed(hr) {
		return func() { procRoUninitialize.Call() }, nil
	}
	if uint32(hr) == 0x80010106 { // RPC_E_CHANGED_MODE
		return func() {}, nil
	}
	return func() {}, fmt.Errorf("RoInitialize failed: %#08x", uint32(hr))
}

func newHString(s string) (uintptr, error) {
	u16, err := syscall.UTF16FromString(s)
	if err != nil {
		return 0, err
	}
	var hs uintptr
	length := uint32(len(u16) - 1)
	var ptr uintptr
	if len(u16) > 0 {
		ptr = uintptr(unsafe.Pointer(&u16[0]))
	}
	hr, _, _ := procWindowsCreateString.Call(ptr, uintptr(length), uintptr(unsafe.Pointer(&hs)))
	if hrFailed(hr) {
		return 0, fmt.Errorf("WindowsCreateString failed: %#08x", uint32(hr))
	}
	return hs, nil
}

func deleteHString(hs uintptr) {
	if hs != 0 {
		procWindowsDeleteString.Call(hs)
	}
}

func hstringToString(hs uintptr) string {
	if hs == 0 {
		return ""
	}
	var length uint32
	ptr, _, _ := procWindowsGetStringRawBuffer.Call(hs, uintptr(unsafe.Pointer(&length)))
	if ptr == 0 || length == 0 {
		return ""
	}
	return syscall.UTF16ToString(unsafe.Slice((*uint16)(nativePtr(ptr)), length))
}

func getActivationFactory(className string, iid *guid) (uintptr, error) {
	hs, err := newHString(className)
	if err != nil {
		return 0, err
	}
	defer deleteHString(hs)
	var factory uintptr
	hr, _, _ := procRoGetActivationFactory.Call(hs, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&factory)))
	if hrFailed(hr) || factory == 0 {
		return 0, fmt.Errorf("RoGetActivationFactory(%s) failed: %#08x", className, uint32(hr))
	}
	return factory, nil
}

// awaitAsync polls IAsyncInfo::get_Status until completion or timeout.
func awaitAsync(op uintptr, stop <-chan struct{}, timeout time.Duration) error {
	info, err := comQueryInterface(op, &iidIAsyncInfo)
	if err != nil {
		return err
	}
	defer comRelease(info)

	deadline := time.Now().Add(timeout)
	for {
		var status uint32
		if hr := comCall(info, 7, uintptr(unsafe.Pointer(&status))); hrFailed(hr) {
			return fmt.Errorf("IAsyncInfo.get_Status failed: %#08x", uint32(hr))
		}
		if status != asyncStarted {
			if status == asyncCompleted {
				return nil
			}
			var errCode uint32
			_ = comCall(info, 8, uintptr(unsafe.Pointer(&errCode)))
			return fmt.Errorf("async failed (status=%d, hr=%#08x)", status, errCode)
		}
		if time.Now().After(deadline) {
			return errors.New("winrt async timed out")
		}
		if stop != nil {
			select {
			case <-stop:
				return errors.New("stopped")
			case <-time.After(8 * time.Millisecond):
			}
		} else {
			time.Sleep(8 * time.Millisecond)
		}
	}
}

func requestSessionManager(stop <-chan struct{}) (uintptr, error) {
	statics, err := getActivationFactory(
		"Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager",
		&iidSessionManagerStatics,
	)
	if err != nil {
		return 0, err
	}
	defer comRelease(statics)

	var op uintptr
	if hr := comCall(statics, 6, uintptr(unsafe.Pointer(&op))); hrFailed(hr) || op == 0 {
		return 0, fmt.Errorf("RequestAsync failed: %#08x", uint32(hr))
	}
	defer comRelease(op)

	if err := awaitAsync(op, stop, 3*time.Second); err != nil {
		return 0, err
	}
	var mgr uintptr
	if hr := comCall(op, 8, uintptr(unsafe.Pointer(&mgr))); hrFailed(hr) || mgr == 0 {
		return 0, fmt.Errorf("RequestAsync.GetResults failed: %#08x", uint32(hr))
	}
	return mgr, nil
}

func readCurrentTrack(mgr uintptr, stop <-chan struct{}) (*Track, error) {
	// IGlobalSystemMediaTransportControlsSessionManager::GetCurrentSession (slot 6)
	var session uintptr
	if hr := comCall(mgr, 6, uintptr(unsafe.Pointer(&session))); hrFailed(hr) {
		return nil, fmt.Errorf("GetCurrentSession failed: %#08x", uint32(hr))
	}
	if session == 0 {
		return nil, nil
	}
	defer comRelease(session)

	tr := &Track{}

	// get_SourceAppUserModelId (slot 6)
	var appHS uintptr
	if hr := comCall(session, 6, uintptr(unsafe.Pointer(&appHS))); !hrFailed(hr) && appHS != 0 {
		tr.SourceApp = friendlyAppName(hstringToString(appHS))
		deleteHString(appHS)
	}

	// GetPlaybackInfo (slot 9) -> get_PlaybackStatus (slot 7): 4 = Playing
	var pbInfo uintptr
	if hr := comCall(session, 9, uintptr(unsafe.Pointer(&pbInfo))); !hrFailed(hr) && pbInfo != 0 {
		var status int32
		if hr2 := comCall(pbInfo, 7, uintptr(unsafe.Pointer(&status))); !hrFailed(hr2) {
			tr.Playing = status == 4
		}
		comRelease(pbInfo)
	}

	// TryGetMediaPropertiesAsync (slot 7)
	var propsOp uintptr
	if hr := comCall(session, 7, uintptr(unsafe.Pointer(&propsOp))); hrFailed(hr) || propsOp == 0 {
		return nil, nil
	}
	defer comRelease(propsOp)

	if err := awaitAsync(propsOp, stop, 2*time.Second); err != nil {
		return nil, nil
	}
	var props uintptr
	if hr := comCall(propsOp, 8, uintptr(unsafe.Pointer(&props))); hrFailed(hr) || props == 0 {
		return nil, nil
	}
	defer comRelease(props)

	readPropString := func(slot int) string {
		var hs uintptr
		if hr := comCall(props, slot, uintptr(unsafe.Pointer(&hs))); !hrFailed(hr) && hs != 0 {
			val := hstringToString(hs)
			deleteHString(hs)
			return strings.TrimSpace(val)
		}
		return ""
	}

	tr.Title = readPropString(6)  // get_Title
	tr.Artist = readPropString(9) // get_Artist
	if tr.Artist == "" {
		tr.Artist = readPropString(8) // get_AlbumArtist
	}
	tr.Album = readPropString(10) // get_AlbumTitle
	if tr.SourceApp == netease || tr.SourceApp == qqMusic {
		tr.serviceID = readServiceID(props, tr.SourceApp)
	}

	// get_Thumbnail (slot 15)
	var thumbRef uintptr
	if hr := comCall(props, 15, uintptr(unsafe.Pointer(&thumbRef))); !hrFailed(hr) && thumbRef != 0 {
		defer comRelease(thumbRef)
		if data, mime, err := readStreamReference(thumbRef, stop); err == nil && len(data) > 0 {
			tr.Artwork = data
			tr.ArtworkMIME = mime
		}
	}

	if tr.Title == "" && tr.Artist == "" && len(tr.Artwork) == 0 {
		return nil, nil
	}
	return tr, nil
}

// Some media integrations include NCM-<id> or QQ-<id> in the genre list.
func readServiceID(props uintptr, app string) string {
	var genres uintptr
	if hrFailed(comCall(props, 12, uintptr(unsafe.Pointer(&genres)))) || genres == 0 {
		return ""
	}
	defer comRelease(genres)
	var size uint32
	if hrFailed(comCall(genres, 7, uintptr(unsafe.Pointer(&size)))) {
		return ""
	}
	for i := range min(size, 16) {
		var hs uintptr
		if !hrFailed(comCall(genres, 6, uintptr(i), uintptr(unsafe.Pointer(&hs)))) {
			id := serviceID(app, hstringToString(hs))
			deleteHString(hs)
			if id != "" {
				return id
			}
		}
	}
	return ""
}

func readStreamReference(ref uintptr, stop <-chan struct{}) ([]byte, string, error) {
	// IRandomAccessStreamReference::OpenReadAsync (slot 6)
	var openOp uintptr
	if hr := comCall(ref, 6, uintptr(unsafe.Pointer(&openOp))); hrFailed(hr) || openOp == 0 {
		return nil, "", fmt.Errorf("OpenReadAsync failed: %#08x", uint32(hr))
	}
	defer comRelease(openOp)

	if err := awaitAsync(openOp, stop, 2*time.Second); err != nil {
		return nil, "", err
	}
	var stream uintptr
	if hr := comCall(openOp, 8, uintptr(unsafe.Pointer(&stream))); hrFailed(hr) || stream == 0 {
		return nil, "", fmt.Errorf("OpenReadAsync.GetResults failed: %#08x", uint32(hr))
	}
	defer comRelease(stream)

	mime := ""
	if ct, err := comQueryInterface(stream, &iidIContentTypeProvider); err == nil {
		var hs uintptr
		if hr := comCall(ct, 6, uintptr(unsafe.Pointer(&hs))); !hrFailed(hr) && hs != 0 {
			mime = hstringToString(hs)
			deleteHString(hs)
		}
		comRelease(ct)
	}

	ras, err := comQueryInterface(stream, &iidIRandomAccessStream)
	if err != nil {
		return nil, mime, err
	}
	defer comRelease(ras)

	var size uint64
	if hr := comCall(ras, 6, uintptr(unsafe.Pointer(&size))); hrFailed(hr) {
		return nil, mime, fmt.Errorf("get_Size failed: %#08x", uint32(hr))
	}
	if size == 0 || size > maxArtworkBytes {
		return nil, mime, nil
	}

	inStream, err := comQueryInterface(stream, &iidIInputStream)
	if err != nil {
		return nil, mime, err
	}
	defer comRelease(inStream)

	bufFactory, err := getActivationFactory("Windows.Storage.Streams.Buffer", &iidIBufferFactory)
	if err != nil {
		return nil, mime, err
	}
	defer comRelease(bufFactory)

	var ibuf uintptr
	if hr := comCall(bufFactory, 6, uintptr(uint32(size)), uintptr(unsafe.Pointer(&ibuf))); hrFailed(hr) || ibuf == 0 {
		return nil, mime, fmt.Errorf("Buffer.Create failed: %#08x", uint32(hr))
	}
	defer comRelease(ibuf)

	// IInputStream::ReadAsync (slot 6): ReadAsync(buffer, count, InputStreamOptions::None=0, &op)
	var readOp uintptr
	if hr := comCall(inStream, 6, ibuf, uintptr(uint32(size)), 0, uintptr(unsafe.Pointer(&readOp))); hrFailed(hr) || readOp == 0 {
		return nil, mime, fmt.Errorf("ReadAsync failed: %#08x", uint32(hr))
	}
	defer comRelease(readOp)

	if err := awaitAsync(readOp, stop, 2*time.Second); err != nil {
		return nil, mime, err
	}

	// IAsyncOperationWithProgress::GetResults is slot 10 (6=put_Progress, 7=get_Progress, 8=put_Completed, 9=get_Completed, 10=GetResults).
	var outBuf uintptr
	if hr := comCall(readOp, 10, uintptr(unsafe.Pointer(&outBuf))); hrFailed(hr) || outBuf == 0 {
		return nil, mime, fmt.Errorf("ReadAsync.GetResults failed: %#08x", uint32(hr))
	}
	defer comRelease(outBuf)

	// IBuffer::get_Length (slot 7)
	var length uint32
	if hr := comCall(outBuf, 7, uintptr(unsafe.Pointer(&length))); hrFailed(hr) || length == 0 {
		return nil, mime, nil
	}

	byteAccess, err := comQueryInterface(outBuf, &iidIBufferByteAccess)
	if err != nil {
		return nil, mime, err
	}
	defer comRelease(byteAccess)

	// IBufferByteAccess::Buffer (slot 3, inherits IUnknown)
	var rawPtr uintptr
	if hr := comCall(byteAccess, 3, uintptr(unsafe.Pointer(&rawPtr))); hrFailed(hr) || rawPtr == 0 {
		return nil, mime, fmt.Errorf("IBufferByteAccess.Buffer failed: %#08x", uint32(hr))
	}
	data := make([]byte, length)
	copy(data, unsafe.Slice((*byte)(nativePtr(rawPtr)), length))
	return data, mime, nil
}

func friendlyAppName(aumid string) string {
	aumid = strings.TrimSpace(aumid)
	if aumid == "" {
		return ""
	}
	lower := strings.ToLower(aumid)
	if app := musicApp(aumid); app != "" {
		return app
	}
	switch {
	case strings.Contains(lower, "spotify"):
		return "Spotify"
	case strings.Contains(lower, "applemusic") || strings.Contains(lower, "appleinc.applemusic"):
		return "Apple Music"
	case strings.Contains(lower, "chrome"):
		return "Chrome"
	case strings.Contains(lower, "msedge") || strings.Contains(lower, "edge"):
		return "Edge"
	case strings.Contains(lower, "firefox"):
		return "Firefox"
	case strings.Contains(lower, "foobar"):
		return "foobar2000"
	case strings.Contains(lower, "zunemusic") || strings.Contains(lower, "mediaplayer"):
		return i18n.T().MediaPlayerName
	}
	if idx := strings.LastIndex(aumid, `\`); idx >= 0 {
		aumid = aumid[idx+1:]
	}
	aumid = strings.TrimSuffix(aumid, ".exe")
	aumid = strings.TrimSuffix(aumid, ".EXE")
	if idx := strings.Index(aumid, "!"); idx >= 0 {
		aumid = aumid[:idx]
	}
	return aumid
}
