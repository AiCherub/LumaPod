// SPDX-License-Identifier: GPL-3.0-only
package api

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"lumapod/core/engine/airplay/creds"
	"lumapod/core/engine/airplay/device"
	"lumapod/core/engine/capture"
	"lumapod/core/engine/diagnostics"
	"lumapod/core/engine/discovery"
	"lumapod/core/engine/engine"
	"lumapod/core/engine/lamp"
	"lumapod/core/engine/receivers"
	"lumapod/core/engine/settings"
)

const (
	autoConnectWindow    = 30 * time.Second
	stutterAlertCooldown = 3 * time.Minute
	stutterMinUptime     = 3 * time.Second
)

// Options configures a cross-platform LumaController instance.
type Options struct {
	DataDir       string
	SenderName    string
	Locale        string
	ExternalAudio *capture.ExternalSource
	// AutoConnectWindow allows slow-booting devices to wait for network discovery.
	// A zero value keeps the desktop default.
	AutoConnectWindow time.Duration
	ExclusivePlayback bool
	OpenVolume        func() (capture.OutputVolumeControl, error)
	BeginPriority     func() (func(), error)
	OnChange          func(Snapshot)
}

type cachedTrack struct {
	info        TrackInfo
	artworkJPEG []byte
	artworkHash [32]byte
}

// Controller is the unified, platform-agnostic controller for LumaPod
// (shared by Windows, macOS, and Android).
type Controller struct {
	opts      Options
	cfgStore  *configStore
	logPath   string
	setsStore *settings.Store

	mu              sync.Mutex
	eng             *engine.Engine
	cfg             AppConfig
	screenColors    [3]string
	customImageJPEG []byte
	track           *cachedTrack
	lastSnap        engine.Snapshot
	lastError       string
	locale          string
	started         bool
	stopped         bool
	autoDeadline       time.Time
	autoAttempted      bool
	autoTimer          *time.Timer
	wantConnected      bool
	stutterAlertSeq    uint64
	lastStutterAlertAt time.Time
	nowFn              func() time.Time
}

// NewController creates a new Controller using opts.
func NewController(opts Options) (*Controller, error) {
	if strings.TrimSpace(opts.DataDir) == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			dir = "."
		}
		opts.DataDir = filepath.Join(dir, "LumaPod")
	}
	if strings.TrimSpace(opts.SenderName) == "" {
		opts.SenderName = "LumaPod"
	}
	if err := os.MkdirAll(opts.DataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	cfgStore := newConfigStore(opts.DataDir)
	cfg := cfgStore.Load()

	c := &Controller{
		opts:     opts,
		cfgStore: cfgStore,
		logPath:  filepath.Join(opts.DataDir, "connection.log"),
		cfg:      cfg,
		locale:   NormalizeLocale(opts.Locale, LocaleZhHans),
		nowFn:    time.Now,
	}

	if cfg.CustomImageFile != "" {
		imgPath := filepath.Join(opts.DataDir, cfg.CustomImageFile)
		if data, err := os.ReadFile(imgPath); err == nil && len(data) > 0 {
			c.customImageJPEG = data
		}
	}

	return c, nil
}

// Start initializes the underlying AirPlay engine, discovery, and auto-connect timer.
func (c *Controller) Start() error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()
		return nil
	}

	sets := settings.NewStoreAt(filepath.Join(c.opts.DataDir, "settings.json"))
	firstRun := !sets.Exists()
	if firstRun {
		if err := sets.Update(func(s *settings.Settings) {
			s.Name = c.opts.SenderName
			s.MuteLocalOnConnect = !c.opts.ExclusivePlayback
			s.Reconnect = true
			if c.cfg.LatencyMode != "" || c.cfg.LatencyMS > 0 {
				mode, ms, custom := normalizeLatencyConfig(c.cfg.LatencyMode, c.cfg.LatencyMS, c.cfg.LatencyCustomMS)
				s.LatencyMode = settings.LatencyMode(mode)
				s.LatencyMS = ms
				s.LatencyCustomMS = custom
			}
		}); err != nil {
			c.mu.Unlock()
			return err
		}
	} else {
		stored := sets.Load()
		needSave := false
		if c.opts.ExclusivePlayback && stored.MuteLocalOnConnect {
			needSave = true
		}
		if c.cfg.LatencyMode != "" || c.cfg.LatencyMS > 0 {
			mode, ms, custom := normalizeLatencyConfig(c.cfg.LatencyMode, c.cfg.LatencyMS, c.cfg.LatencyCustomMS)
			if string(stored.LatencyMode) != mode || stored.LatencyMS != ms || stored.LatencyCustomMS != custom {
				needSave = true
			}
		} else {
			c.cfg.LatencyMode = string(stored.LatencyMode)
			c.cfg.LatencyMS = stored.LatencyMS
			c.cfg.LatencyCustomMS = stored.LatencyCustomMS
		}
		if needSave {
			_ = sets.Update(func(s *settings.Settings) {
				if c.opts.ExclusivePlayback {
					s.MuteLocalOnConnect = false
				}
				if c.cfg.LatencyMode != "" || c.cfg.LatencyMS > 0 {
					mode, ms, custom := normalizeLatencyConfig(c.cfg.LatencyMode, c.cfg.LatencyMS, c.cfg.LatencyCustomMS)
					s.LatencyMode = settings.LatencyMode(mode)
					s.LatencyMS = ms
					s.LatencyCustomMS = custom
				}
			})
		}
	}

	c.setsStore = sets
	diagLog := diagnostics.New(c.logPath)
	credsStore := creds.NewStoreAt(filepath.Join(c.opts.DataDir, "credentials.dat"))
	recvStore := receivers.NewStoreAt(filepath.Join(c.opts.DataDir, "receivers.json"))

	eng := engine.NewWithReceivers(sets, credsStore, recvStore, diagLog, c.onEngineSnapshot)
	c.eng = eng
	c.lastSnap = eng.Snapshot()
	c.started = true
	c.stopped = false

	// Seed LastConnectedID from engine history if app config didn't have one yet.
	if c.cfg.LastConnectedID == "" && c.lastSnap.LastTarget != "" {
		c.cfg.LastConnectedID = c.lastSnap.LastTarget
		_ = c.cfgStore.Save(c.cfg)
	}

	if c.cfg.AutoConnectLast && c.cfg.LastConnectedID != "" {
		window := c.opts.AutoConnectWindow
		if window <= 0 {
			window = autoConnectWindow
		}
		c.autoDeadline = time.Now().Add(window)
		c.autoAttempted = false
		c.autoTimer = time.AfterFunc(window, func() {
			c.mu.Lock()
			if !c.autoDeadline.IsZero() && !time.Now().Before(c.autoDeadline) {
				c.autoDeadline = time.Time{}
				snap := c.buildSnapshotLocked()
				cb := c.opts.OnChange
				c.mu.Unlock()
				if cb != nil {
					cb(snap)
				}
				return
			}
			c.mu.Unlock()
		})
	}

	switch {
	case c.opts.ExternalAudio != nil:
		eng.StartWithExternalCapture(c.opts.ExternalAudio)
	case c.opts.ExclusivePlayback:
		eng.StartDiscoveryWithExclusivePlayback(c.opts.OpenVolume, c.opts.BeginPriority)
	default:
		eng.StartDiscoveryOnly()
	}

	c.applyLightLocked()
	c.tryAutoConnectLocked(c.lastSnap)
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()

	if cb != nil {
		cb(snap)
	}
	return nil
}

// Stop gracefully disconnects any active HomePod session, restores local audio,
// and stops the underlying engine.
func (c *Controller) Stop() {
	c.mu.Lock()
	if !c.started || c.stopped {
		c.mu.Unlock()
		return
	}
	c.stopped = true
	c.autoDeadline = time.Time{}
	if c.autoTimer != nil {
		c.autoTimer.Stop()
		c.autoTimer = nil
	}
	eng := c.eng
	c.eng = nil
	c.mu.Unlock()

	if eng != nil {
		eng.Stop()
	}
}

// LogPath returns the path to the engine diagnostics log file.
func (c *Controller) LogPath() string { return c.logPath }

// DataDir returns the controller's data directory.
func (c *Controller) DataDir() string { return c.opts.DataDir }

// SetLocale updates the controller's active locale for user-facing messages.
func (c *Controller) SetLocale(tag string) {
	c.mu.Lock()
	c.locale = NormalizeLocale(tag, LocaleZhHans)
	c.mu.Unlock()
}

// Locale returns the controller's active normalized locale tag.
func (c *Controller) Locale() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.locale
}

// Language returns the persisted UI language preference ("" means follow system).
func (c *Controller) Language() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cfg.Language
}

// SetLanguage persists the UI language preference ("" for follow system, or one
// of the five supported locale tags). When pref is non-empty, the active locale
// is updated immediately to match.
func (c *Controller) SetLanguage(pref string) error {
	norm := ""
	if strings.TrimSpace(pref) != "" {
		norm = NormalizeLocale(pref, LocaleEn)
	}
	c.mu.Lock()
	c.cfg.Language = norm
	if norm != "" {
		c.locale = norm
	}
	err := c.cfgStore.Save(c.cfg)
	c.mu.Unlock()
	return err
}

func (c *Controller) cat() apiCatalog {
	c.mu.Lock()
	loc := c.locale
	c.mu.Unlock()
	return catalogFor(loc)
}

// Snapshot returns the current UI-ready state snapshot.
func (c *Controller) Snapshot() Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.eng != nil {
		c.lastSnap = c.eng.Snapshot()
	}
	return c.buildSnapshotLocked()
}

// Refresh triggers an immediate mDNS / neighbor discovery pass.
func (c *Controller) Refresh() {
	c.mu.Lock()
	eng := c.eng
	c.mu.Unlock()
	if eng != nil {
		eng.Refresh()
	}
}

// ObserveExternalDevices injects platform-native Bonjour / Android NsdManager records.
func (c *Controller) ObserveExternalDevices(records []discovery.BonjourRecord) {
	c.mu.Lock()
	eng := c.eng
	c.mu.Unlock()
	if eng != nil {
		eng.ObserveBonjour(records)
	}
}

// Connect starts audio capture (if on-demand) and connects to the specified HomePod.
func (c *Controller) Connect(deviceID string) error {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return errors.New(c.cat().noDeviceSelected)
	}
	c.mu.Lock()
	eng := c.eng
	if eng == nil {
		loc := c.locale
		c.mu.Unlock()
		return errors.New(catalogFor(loc).engineNotStarted)
	}
	c.cancelAutoConnectLocked()
	c.wantConnected = true
	c.lastError = ""
	external := c.opts.ExternalAudio != nil
	c.mu.Unlock()

	if !external {
		eng.SetCaptureEnabled(true)
	}
	eng.Connect(deviceID)
	return nil
}

// Disconnect terminates the current session and stops on-demand audio capture.
func (c *Controller) Disconnect() {
	c.mu.Lock()
	eng := c.eng
	c.cancelAutoConnectLocked()
	c.wantConnected = false
	c.lastError = ""
	c.lastStutterAlertAt = time.Time{}
	external := c.opts.ExternalAudio != nil
	c.mu.Unlock()

	if eng != nil {
		eng.Disconnect()
		if !external {
			eng.SetCaptureEnabled(false)
		}
	}
}

// AddManualDevice validates and persists a manually addressed HomePod (AirPlay 2, default port 7000).
func (c *Controller) AddManualDevice(host, name string, port uint16, password string) error {
	spec := receivers.Spec{
		Name:     strings.TrimSpace(name),
		Type:     receivers.TypeAirPlay2,
		Host:     strings.TrimSpace(host),
		Port:     port,
		Password: password,
	}
	if err := spec.Validate(); err != nil {
		return translateValidationError(err, c.Locale())
	}
	spec = spec.Resolved()

	c.mu.Lock()
	eng := c.eng
	loc := c.locale
	c.mu.Unlock()
	if eng == nil {
		return errors.New(catalogFor(loc).engineNotStarted)
	}
	eng.AddReceiver(spec)
	return nil
}

// RemoveManualDevice deletes a manually added HomePod and its stored credentials.
func (c *Controller) RemoveManualDevice(deviceID string) error {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return errors.New(c.cat().invalidDeviceID)
	}
	c.mu.Lock()
	eng := c.eng
	loc := c.locale
	if c.cfg.LastConnectedID == deviceID {
		c.cfg.LastConnectedID = ""
		_ = c.cfgStore.Save(c.cfg)
	}
	c.mu.Unlock()
	if eng == nil {
		return errors.New(catalogFor(loc).engineNotStarted)
	}
	eng.RemoveReceiver(deviceID)
	return nil
}

// SetVolume sets the active HomePod's output volume (0..100).
func (c *Controller) SetVolume(percent float64) {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	c.mu.Lock()
	eng := c.eng
	targetID := c.activeTargetIDLocked(c.lastSnap)
	c.mu.Unlock()
	if eng != nil && targetID != "" {
		eng.SetTargetVolume(targetID, percent)
	}
}

// SubmitPIN submits the on-screen AirPlay PIN.
func (c *Controller) SubmitPIN(code string) {
	c.mu.Lock()
	eng := c.eng
	c.mu.Unlock()
	if eng != nil {
		eng.SubmitPIN(strings.TrimSpace(code))
	}
}

// SubmitPassword stores the password and reconnects to the target HomePod.
func (c *Controller) SubmitPassword(deviceID, targetID, password string) {
	c.mu.Lock()
	eng := c.eng
	external := c.opts.ExternalAudio != nil
	c.wantConnected = true
	c.mu.Unlock()
	if eng == nil {
		return
	}
	eng.SetReceiverPassword(deviceID, password)
	if !external {
		eng.SetCaptureEnabled(true)
	}
	if targetID == "" {
		targetID = deviceID
	}
	eng.Connect(targetID)
}

// CancelPairing cancels a pending PIN/password prompt and disconnects.
func (c *Controller) CancelPairing() {
	c.mu.Lock()
	eng := c.eng
	c.mu.Unlock()
	if eng != nil {
		eng.DismissPasswordPrompt()
	}
	c.Disconnect()
}

// SetLightMode switches the ambient-light mode and applies it immediately.
func (c *Controller) SetLightMode(mode LightMode) error {
	switch mode {
	case LightModeAlbum, LightModePreset, LightModeCustomColor, LightModeCustomImage, LightModeScreen, LightModeOff:
	default:
		return fmt.Errorf(c.cat().unknownLightMode, mode)
	}
	c.mu.Lock()
	if mode == LightModeCustomImage && len(c.customImageJPEG) == 0 {
		loc := c.locale
		c.mu.Unlock()
		return errors.New(catalogFor(loc).noCustomImage)
	}
	if mode != c.cfg.LightMode {
		c.cfg.ScreenBeforeOff = mode == LightModeOff && c.cfg.LightMode == LightModeScreen
		c.screenColors = [3]string{}
	}
	c.cfg.LightMode = mode
	_ = c.cfgStore.Save(c.cfg)
	c.applyLightLocked()
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()
	if cb != nil {
		cb(snap)
	}
	return nil
}

// UpdateScreenColors applies a transient palette without replacing the user's
// manual colors. Late frames cannot override a new mode or a disconnected sink.
func (c *Controller) UpdateScreenColors(colors [3]string) {
	c.updateScreenColors(LightModeScreen, colors)
}

// UpdateAlbumFallback applies a local screen sample only while waiting for
// album artwork. An empty sample restores the saved palette after a capture error.
func (c *Controller) UpdateAlbumFallback(colors [3]string) {
	if colors == [3]string{} {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.acceptsScreenColorsLocked(LightModeAlbum, colors) {
			c.screenColors = colors
			c.applyLightLocked()
		}
		return
	}
	c.updateScreenColors(LightModeAlbum, colors)
}

func (c *Controller) updateScreenColors(mode LightMode, colors [3]string) {
	palette, err := ParsePalette(colors)
	if err != nil {
		return
	}
	c.mu.Lock()
	ready := c.acceptsScreenColorsLocked(mode, colors)
	c.mu.Unlock()
	if !ready {
		return
	}
	// Encoding must not block the AirPlay event loop's snapshot callback.
	jpeg, err := lamp.CustomJPEG(palette)
	if err != nil {
		return
	}
	c.mu.Lock()
	if !c.acceptsScreenColorsLocked(mode, colors) {
		c.mu.Unlock()
		return
	}
	c.screenColors = colors
	c.eng.SetCustomLamp(jpeg)
	c.mu.Unlock()
}

func (c *Controller) acceptsScreenColorsLocked(mode LightMode, colors [3]string) bool {
	return c.cfg.LightMode == mode && c.eng != nil && c.screenColors != colors &&
		(mode != LightModeAlbum || c.track == nil || !c.track.info.HasArtwork) &&
		c.lastSnap.State.String() == "streaming" && !c.lastSnap.TakenOver && !c.lastSnap.Reconnecting
}

// SelectPreset chooses one of the 16 curated presets and activates preset mode.
func (c *Controller) SelectPreset(presetID string) error {
	p, ok := FindPresetByID(presetID)
	if !ok {
		return fmt.Errorf(c.cat().unknownPreset, presetID)
	}
	c.mu.Lock()
	c.cfg.PresetID = p.ID
	c.cfg.Colors = p.Colors
	c.cfg.LightMode = LightModePreset
	c.cfg.ScreenBeforeOff = false
	_ = c.cfgStore.Save(c.cfg)
	c.applyLightLocked()
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()
	if cb != nil {
		cb(snap)
	}
	return nil
}

// SetCustomColors sets all three custom palette colors and activates custom color mode.
func (c *Controller) SetCustomColors(colors [3]string) error {
	loc := c.Locale()
	var norm [3]string
	for i, hex := range colors {
		n, err := NormalizeHex(hex)
		if err != nil {
			return formatColorError(loc, hex)
		}
		norm[i] = n
	}
	c.mu.Lock()
	c.cfg.Colors = norm
	c.cfg.LightMode = LightModeCustomColor
	c.cfg.ScreenBeforeOff = false
	if p, ok := FindPresetByColors(norm); ok {
		c.cfg.PresetID = p.ID
	}
	_ = c.cfgStore.Save(c.cfg)
	c.applyLightLocked()
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()
	if cb != nil {
		cb(snap)
	}
	return nil
}

// SetCustomColorAt updates one of the 3 palette slots (0..2) and activates custom color mode.
func (c *Controller) SetCustomColorAt(index int, hex string) error {
	loc := c.Locale()
	if index < 0 || index > 2 {
		return fmt.Errorf(catalogFor(loc).colorIndexOutRange, index)
	}
	norm, err := NormalizeHex(hex)
	if err != nil {
		return formatColorError(loc, hex)
	}
	c.mu.Lock()
	c.cfg.Colors[index] = norm
	c.cfg.LightMode = LightModeCustomColor
	_ = c.cfgStore.Save(c.cfg)
	c.applyLightLocked()
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()
	if cb != nil {
		cb(snap)
	}
	return nil
}

// ImportCustomImage reads an image file from disk, normalizes it for Sound Glow,
// persists a copy in DataDir, and activates custom image light mode.
func (c *Controller) ImportCustomImage(filePath string) error {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf(c.cat().readImageFailed, err)
	}
	return c.ImportCustomImageBytes(filepath.Base(filePath), raw)
}

// ImportCustomImageBytes normalizes raw image bytes (JPG/PNG/GIF/BMP/WebP),
// persists them, and activates custom image light mode.
func (c *Controller) ImportCustomImageBytes(name string, raw []byte) error {
	cat := c.cat()
	jpegBytes, hexColors, err := lamp.NormalizeImage(raw)
	if err != nil {
		return fmt.Errorf(cat.decodeImageFailed, err)
	}
	if strings.TrimSpace(name) == "" {
		name = cat.defaultImageName
	}
	const storedName = "custom_lamp.jpg"
	dest := filepath.Join(c.opts.DataDir, storedName)
	if err := os.WriteFile(dest, jpegBytes, 0o600); err != nil {
		return fmt.Errorf(cat.saveImageFailed, err)
	}

	c.mu.Lock()
	c.customImageJPEG = jpegBytes
	c.cfg.CustomImageFile = storedName
	c.cfg.CustomImageName = name
	c.cfg.CustomImageColors = hexColors
	c.cfg.LightMode = LightModeCustomImage
	_ = c.cfgStore.Save(c.cfg)
	c.applyLightLocked()
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()

	if cb != nil {
		cb(snap)
	}
	return nil
}

// UpdateMediaTrack updates the currently playing media and album artwork from
// the OS media session (Windows SMTC / macOS MediaRemote / Android MediaSession).
func (c *Controller) UpdateMediaTrack(title, artist, album, source string, artwork []byte, _ string) {
	title = strings.TrimSpace(title)
	artist = strings.TrimSpace(artist)
	album = strings.TrimSpace(album)
	source = strings.TrimSpace(source)

	var hash [32]byte
	if len(artwork) > 0 {
		hash = sha256.Sum256(artwork)
	}

	c.mu.Lock()
	if c.track != nil &&
		c.track.info.Title == title &&
		c.track.info.Artist == artist &&
		c.track.info.Album == album &&
		c.track.info.Source == source &&
		c.track.artworkHash == hash {
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()

	var jpegBytes []byte
	var colors [3]string
	hasArt := false
	if len(artwork) > 0 {
		if norm, cols, err := lamp.NormalizeImage(artwork); err == nil {
			jpegBytes = norm
			colors = cols
			hasArt = true
		}
	}

	next := &cachedTrack{
		info: TrackInfo{
			Title:      title,
			Artist:     artist,
			Album:      album,
			Source:     source,
			HasArtwork: hasArt,
			Colors:     colors,
		},
		artworkJPEG: jpegBytes,
		artworkHash: hash,
	}

	c.mu.Lock()
	c.track = next
	if c.cfg.LightMode == LightModeAlbum {
		if hasArt {
			c.screenColors = [3]string{}
		}
		c.applyLightLocked()
	}
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()

	if cb != nil {
		cb(snap)
	}
}

// ClearMediaTrack clears the current OS media track (e.g. player closed).
func (c *Controller) ClearMediaTrack() {
	c.mu.Lock()
	if c.track == nil {
		c.mu.Unlock()
		return
	}
	c.track = nil
	if c.cfg.LightMode == LightModeAlbum {
		c.applyLightLocked()
	}
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()

	if cb != nil {
		cb(snap)
	}
}

// SetAutoConnectLast toggles auto-connecting the last connected HomePod on launch.
func (c *Controller) SetAutoConnectLast(enabled bool) error {
	c.mu.Lock()
	c.cfg.AutoConnectLast = enabled
	if !enabled {
		c.cancelAutoConnectLocked()
	}
	err := c.cfgStore.Save(c.cfg)
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()

	if cb != nil {
		cb(snap)
	}
	return err
}

// SetStutterNotify toggles popping notifications/toasts when audio stuttering is detected.
func (c *Controller) SetStutterNotify(enabled bool) error {
	c.mu.Lock()
	c.cfg.StutterNotify = enabled
	if enabled {
		c.lastStutterAlertAt = time.Time{}
	}
	err := c.cfgStore.Save(c.cfg)
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()

	if cb != nil {
		cb(snap)
	}
	return err
}

// SetMuteLocalOnConnect toggles muting the local speakers while streaming to HomePod.
func (c *Controller) SetMuteLocalOnConnect(enabled bool) error {
	c.mu.Lock()
	eng := c.eng
	loc := c.locale
	c.mu.Unlock()
	if eng == nil {
		return errors.New(catalogFor(loc).engineNotStarted)
	}
	eng.SetMuteLocal(enabled)
	return nil
}

// CaptureEndpoints lists active OS audio output endpoints (Windows/macOS).
func (c *Controller) CaptureEndpoints() ([]EndpointView, error) {
	eps, err := capture.Endpoints()
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	selectedID := c.lastSnap.CaptureEndpoint
	c.mu.Unlock()

	out := make([]EndpointView, 0, len(eps))
	for _, ep := range eps {
		out = append(out, EndpointView{
			ID:       ep.ID,
			Name:     ep.Name,
			Selected: ep.ID == selectedID,
		})
	}
	return out, nil
}

// SetCaptureEndpoint selects a specific audio render endpoint (or "" to follow default).
func (c *Controller) SetCaptureEndpoint(id, name string) {
	c.mu.Lock()
	eng := c.eng
	c.mu.Unlock()
	if eng != nil {
		eng.SetCaptureEndpoint(id, name)
	}
}

// SetLatency updates the connection latency preset/value and applies it to any
// active session immediately. mode may be "low", "balanced", "standard",
// "stable", "custom", or "" (inferred from latencyMS).
func (c *Controller) SetLatency(mode string, latencyMS int) error {
	c.mu.Lock()
	loc := c.locale
	curCustom := c.cfg.LatencyCustomMS
	if curCustom < LatencyMinMS || curCustom > LatencyMaxMS {
		curCustom = DefaultLatencyCustomMS
	}
	resolvedMode, resolvedMS, resolvedCustom, ok := resolveLatencyInput(mode, latencyMS, curCustom)
	if !ok {
		c.mu.Unlock()
		return errors.New(catalogFor(loc).invalidLatency)
	}
	c.cfg.LatencyMode = resolvedMode
	c.cfg.LatencyMS = resolvedMS
	c.cfg.LatencyCustomMS = resolvedCustom
	c.lastStutterAlertAt = time.Time{}
	err := c.cfgStore.Save(c.cfg)
	eng := c.eng
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()

	if eng != nil {
		eng.SetLatencySettings(settings.LatencyMode(resolvedMode), resolvedCustom, true)
		eng.ApplyLatency(resolvedMS)
	}
	if cb != nil {
		cb(snap)
	}
	return err
}

func normalizeLatencyConfig(mode string, ms, custom int) (string, int, int) {
	if custom < LatencyMinMS || custom > LatencyMaxMS {
		custom = DefaultLatencyCustomMS
	}
	if m, v, c, ok := resolveLatencyInput(mode, ms, custom); ok {
		return m, v, c
	}
	return LatencyLow, LatencyLowMS, custom
}

func resolveLatencyInput(mode string, latencyMS, fallbackCustom int) (string, int, int, bool) {
	if fallbackCustom < LatencyMinMS || fallbackCustom > LatencyMaxMS {
		fallbackCustom = DefaultLatencyCustomMS
	}
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case LatencyLow:
		return LatencyLow, LatencyLowMS, fallbackCustom, true
	case LatencyBalanced:
		return LatencyBalanced, LatencyBalancedMS, fallbackCustom, true
	case LatencyStandard:
		return LatencyStandard, LatencyStandardMS, fallbackCustom, true
	case LatencyStable:
		return LatencyStable, LatencyStableMS, fallbackCustom, true
	case LatencyCustom:
		if latencyMS == 0 {
			latencyMS = fallbackCustom
		}
		if latencyMS < LatencyMinMS || latencyMS > LatencyMaxMS {
			return "", 0, 0, false
		}
		return LatencyCustom, latencyMS, latencyMS, true
	case "":
		if latencyMS < LatencyMinMS || latencyMS > LatencyMaxMS {
			return "", 0, 0, false
		}
		inferred := string(settings.LatencyModeForMS(latencyMS))
		custom := fallbackCustom
		if inferred == LatencyCustom {
			custom = latencyMS
		}
		return inferred, latencyMS, custom, true
	default:
		return "", 0, 0, false
	}
}

// Resumed notifies the engine that the host woke from sleep/hibernation.
func (c *Controller) Resumed() {
	c.mu.Lock()
	eng := c.eng
	c.mu.Unlock()
	if eng != nil {
		eng.Resumed()
	}
}

// ExecuteJSON dispatches a JSON-encoded Command (used by C-ABI & Android bridges).
func (c *Controller) ExecuteJSON(raw string) error {
	var cmd Command
	if err := json.Unmarshal([]byte(raw), &cmd); err != nil {
		return err
	}
	switch cmd.Action {
	case "refresh":
		c.Refresh()
		return nil
	case "connect":
		return c.Connect(cmd.ID)
	case "disconnect":
		c.Disconnect()
		return nil
	case "addManual":
		return c.AddManualDevice(cmd.Host, cmd.Name, cmd.Port, cmd.Password)
	case "removeManual":
		return c.RemoveManualDevice(cmd.ID)
	case "volume":
		c.SetVolume(cmd.Value)
		return nil
	case "pin":
		c.SubmitPIN(cmd.Text)
		return nil
	case "password":
		c.SubmitPassword(cmd.ID, cmd.Target, cmd.Password)
		return nil
	case "cancelPairing":
		c.CancelPairing()
		return nil
	case "lightMode":
		return c.SetLightMode(cmd.Mode)
	case "preset":
		return c.SelectPreset(cmd.PresetID)
	case "customColors":
		return c.SetCustomColors(cmd.Colors)
	case "customColorAt":
		return c.SetCustomColorAt(cmd.Index, cmd.Text)
	case "importImagePath":
		return c.ImportCustomImage(cmd.FilePath)
	case "importImageBytes":
		return c.ImportCustomImageBytes(cmd.Name, cmd.ImageData)
	case "mediaTrack":
		c.UpdateMediaTrack(cmd.Text, cmd.Artist, cmd.Album, cmd.Source, cmd.ImageData, cmd.ImageMIME)
		return nil
	case "clearMedia":
		c.ClearMediaTrack()
		return nil
	case "autoConnectLast":
		return c.SetAutoConnectLast(cmd.Enabled)
	case "stutterNotify":
		return c.SetStutterNotify(cmd.Enabled)
	case "muteLocal":
		return c.SetMuteLocalOnConnect(cmd.Enabled)
	case "captureEndpoint":
		c.SetCaptureEndpoint(cmd.ID, cmd.Name)
		return nil
	case "setLatency":
		return c.SetLatency(cmd.LatencyMode, cmd.LatencyMS)
	case "resume":
		c.Resumed()
		return nil
	case "setLocale":
		c.SetLocale(cmd.Text)
		return nil
	default:
		return fmt.Errorf(c.cat().unknownAction, cmd.Action)
	}
}

func (c *Controller) onEngineSnapshot(s engine.Snapshot) {
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		return
	}
	c.lastSnap = s
	if (c.cfg.LightMode == LightModeAlbum || c.cfg.LightMode == LightModeScreen) && (s.State.String() != "streaming" || s.TakenOver || s.Reconnecting) {
		c.screenColors = [3]string{}
	}

	// Persist LastConnectedID once a session successfully streams.
	if s.State.String() == "streaming" && len(s.ActiveTargets) > 0 {
		id := s.ActiveTargets[0]
		if id != "" && c.cfg.LastConnectedID != id {
			c.cfg.LastConnectedID = id
			_ = c.cfgStore.Save(c.cfg)
		}
	}

	// Release on-demand capture if a session ended cleanly with no pending reconnect/auth.
	if c.wantConnected && c.opts.ExternalAudio == nil {
		phase := s.State.String()
		idle := phase != "connecting" && phase != "streaming" && !s.Reconnecting && !s.PinRequired && !s.PasswordRequired
		if idle && len(s.ActiveTargets) == 0 && s.CaptureRunning {
			c.wantConnected = false
			eng := c.eng
			go func() {
				if eng != nil {
					eng.SetCaptureEnabled(false)
				}
			}()
		}
	}

	c.evaluateStutterLocked(s)
	c.tryAutoConnectLocked(s)
	snap := c.buildSnapshotLocked()
	cb := c.opts.OnChange
	c.mu.Unlock()

	if cb != nil {
		cb(snap)
	}
}

func (c *Controller) evaluateStutterLocked(s engine.Snapshot) {
	if !c.cfg.StutterNotify {
		return
	}
	connected := s.State.String() == "streaming" && !s.Reconnecting && !s.TakenOver
	if !connected {
		return
	}
	if s.Diagnostics.SessionUptime < stutterMinUptime {
		return
	}
	_, latencyMS, _ := c.currentLatencyLocked()
	if latencyMS >= LatencyStableMS {
		return
	}
	d := s.Diagnostics
	stuttering := d.RecentLateRetransmits >= 2 ||
		d.RecentRetransmits >= 16 ||
		d.RecentUnderruns >= 3 ||
		d.RecentDropped >= 4096
	if !stuttering {
		return
	}
	now := time.Now()
	if c.nowFn != nil {
		now = c.nowFn()
	}
	if !c.lastStutterAlertAt.IsZero() && now.Sub(c.lastStutterAlertAt) < stutterAlertCooldown {
		return
	}
	c.stutterAlertSeq++
	c.lastStutterAlertAt = now
}

func (c *Controller) currentLatencyLocked() (string, int, int) {
	if c.cfg.LatencyMode != "" || c.cfg.LatencyMS > 0 {
		return normalizeLatencyConfig(c.cfg.LatencyMode, c.cfg.LatencyMS, c.cfg.LatencyCustomMS)
	}
	if c.lastSnap.LatencyMS > 0 {
		return normalizeLatencyConfig(string(c.lastSnap.LatencyMode), c.lastSnap.LatencyMS, c.lastSnap.LatencyCustomMS)
	}
	return LatencyLow, LatencyLowMS, DefaultLatencyCustomMS
}

func (c *Controller) tryAutoConnectLocked(s engine.Snapshot) {
	if c.autoAttempted || c.autoDeadline.IsZero() || !c.cfg.AutoConnectLast {
		return
	}
	if !time.Now().Before(c.autoDeadline) {
		c.autoDeadline = time.Time{}
		return
	}
	targetID := c.cfg.LastConnectedID
	if targetID == "" {
		c.cancelAutoConnectLocked()
		return
	}
	phase := s.State.String()
	if phase == "connecting" || phase == "streaming" || s.Reconnecting || len(s.ActiveTargets) > 0 {
		c.cancelAutoConnectLocked()
		return
	}
	for _, r := range s.Receivers {
		if r.Key != targetID && !(r.IsManual() && r.ClaimedID == targetID) {
			continue
		}
		if r.Hidden || r.Invalid || r.Local {
			continue
		}
		if r.Online || r.IsManual() {
			connectKey := r.Key
			c.autoAttempted = true
			c.cancelAutoConnectLocked()
			c.wantConnected = true
			eng := c.eng
			external := c.opts.ExternalAudio != nil
			go func() {
				if eng == nil {
					return
				}
				if !external {
					eng.SetCaptureEnabled(true)
				}
				eng.Connect(connectKey)
			}()
			return
		}
	}
}

func (c *Controller) cancelAutoConnectLocked() {
	c.autoDeadline = time.Time{}
	if c.autoTimer != nil {
		c.autoTimer.Stop()
		c.autoTimer = nil
	}
}

func (c *Controller) applyLightLocked() {
	if c.eng == nil {
		return
	}
	switch c.cfg.LightMode {
	case LightModeOff:
		c.eng.SetLamp(true, false, lamp.DefaultID)
	case LightModePreset:
		p, ok := FindPresetByID(c.cfg.PresetID)
		if !ok {
			p = allPresets[0]
		}
		c.sendPaletteLocked(p.Colors)
	case LightModeCustomColor:
		c.sendPaletteLocked(c.cfg.Colors)
	case LightModeCustomImage:
		if len(c.customImageJPEG) > 0 {
			c.eng.SetCustomLamp(c.customImageJPEG)
		} else {
			c.sendPaletteLocked(c.cfg.Colors)
		}
	case LightModeAlbum:
		if c.track != nil && len(c.track.artworkJPEG) > 0 {
			c.eng.SetNowPlaying(
				c.track.info.Title,
				c.track.info.Artist,
				c.track.info.Album,
				c.track.artworkJPEG,
				"image/jpeg",
			)
			c.eng.SetLamp(false, true, lamp.DefaultID)
			return
		}
		fallthrough
	case LightModeScreen:
		if c.screenColors[0] != "" {
			c.sendPaletteLocked(c.screenColors)
		} else {
			c.sendPaletteLocked(c.cfg.Colors)
		}
	}
}

func (c *Controller) sendPaletteLocked(hexColors [3]string) {
	palette, err := ParsePalette(hexColors)
	if err != nil {
		palette, _ = ParsePalette(allPresets[0].Colors)
	}
	jpegBytes, err := lamp.CustomJPEG(palette)
	if err != nil {
		return
	}
	c.eng.SetCustomLamp(jpegBytes)
}

func (c *Controller) activeTargetIDLocked(s engine.Snapshot) string {
	if len(s.ActiveTargets) > 0 {
		return s.ActiveTargets[0]
	}
	return s.SelectedID
}

func (c *Controller) buildSnapshotLocked() Snapshot {
	s := c.lastSnap
	phase := s.State.String()
	connected := phase == "streaming" && !s.Reconnecting && !s.TakenOver
	busy := phase == "connecting" || phase == "streaming" || s.Reconnecting

	activeID := ""
	if len(s.ActiveTargets) > 0 {
		activeID = s.ActiveTargets[0]
	}
	activeVol := 80.0
	for _, t := range s.Targets {
		if t.ID == activeID {
			activeVol = t.Volume
			break
		}
	}

	muteOn := true
	if c.setsStore != nil {
		muteOn = c.setsStore.Load().MuteLocalOnConnect
	}

	devs := make([]DeviceView, 0, len(s.Receivers))
	for _, r := range s.Receivers {
		d := r.Device
		if r.Hidden || r.Invalid || r.Local {
			continue
		}
		isManual := r.IsManual()
		if !isManual && device.FamilyFor(d.Model, d.AM) != device.FamilyHomePod {
			continue
		}
		isActive := slices.Contains(s.ActiveTargets, r.Key)
		if !isManual && !r.Online && !isActive {
			continue
		}
		model := device.HomePodModelName(d.Model)
		if model == "" {
			if isManual {
				model = catalogFor(c.locale).manualModel
			} else {
				model = "HomePod"
			}
		}
		glow := isManual || device.TopDisplayCapable(d)
		for _, member := range d.Members {
			glow = glow || device.TopDisplayCapable(member)
		}
		host := d.Host
		port := d.Port
		if isManual {
			if host == "" {
				host = r.Entry.Host
			}
			if port == 0 {
				port = r.Entry.Port
			}
		}
		devs = append(devs, DeviceView{
			ID:         r.Key,
			Name:       r.Name,
			Host:       host,
			Port:       port,
			Model:      model,
			Firmware:   d.OSVersion,
			Online:     r.Online || isManual,
			Manual:     isManual,
			Glow:       glow,
			Stereo:     r.Stereo,
			Connected:  isActive && connected,
			Connecting: isActive && busy && !connected,
			Volume:     r.Volume,
		})
	}
	sort.Slice(devs, func(i, j int) bool {
		if devs[i].Manual != devs[j].Manual {
			return !devs[i].Manual
		}
		if strings.ToLower(devs[i].Name) == strings.ToLower(devs[j].Name) {
			return devs[i].ID < devs[j].ID
		}
		return strings.ToLower(devs[i].Name) < strings.ToLower(devs[j].Name)
	})

	var trackCopy *TrackInfo
	if c.track != nil {
		t := c.track.info
		trackCopy = &t
	}

	var pairing *PairingPrompt
	if s.PinRequired {
		pairing = &PairingPrompt{
			Kind:       "pin",
			DeviceName: s.PinDevice,
			DeviceID:   activeID,
			TargetID:   activeID,
		}
	} else if s.PasswordRequired {
		target := s.PasswordTargetID
		if target == "" {
			target = activeID
		}
		pairing = &PairingPrompt{
			Kind:       "password",
			DeviceName: s.PasswordDevice,
			DeviceID:   s.PasswordDeviceID,
			TargetID:   target,
		}
	}

	errText := c.lastError
	var errKey string
	var errArgs []string
	if errText == "" {
		errText = formatEngineError(s, c.locale)
		if s.ErrorKey != "" {
			errKey = string(s.ErrorKey)
			errArgs = append([]string(nil), s.ErrorArgs...)
		}
	}

	var preview *[3]string
	if (c.cfg.LightMode == LightModeScreen || c.cfg.LightMode == LightModeAlbum) && c.screenColors[0] != "" {
		colors := c.screenColors
		preview = &colors
	}
	latencyMode, latencyMS, latencyCustomMS := c.currentLatencyLocked()
	return Snapshot{
		Phase:              phase,
		Connected:          connected,
		Busy:               busy,
		Reconnecting:       s.Reconnecting,
		TakenOver:          s.TakenOver,
		ActiveDeviceID:     activeID,
		ActiveDeviceName:   s.ConnectedName,
		ActiveVolume:       activeVol,
		LastConnectedID:    c.cfg.LastConnectedID,
		AutoConnectLast:    c.cfg.AutoConnectLast,
		AutoConnectWaiting: !c.autoDeadline.IsZero() && time.Now().Before(c.autoDeadline),
		MuteLocalOnConnect: muteOn,
		LocalMuted:         s.MuteLocal == engine.MuteLocalActive,
		LocalMuteError:     s.MuteLocalError,
		CaptureRunning:     s.CaptureRunning,
		CaptureName:        s.CaptureName,
		CaptureEndpointID:  s.CaptureEndpoint,
		CaptureError:       s.CaptureError,
		LatencyMode:        latencyMode,
		LatencyMS:          latencyMS,
		LatencyCustomMS:    latencyCustomMS,
		ReceiverLatencyMS:  s.ReceiverLatencyMS,
		StutterNotify:      c.cfg.StutterNotify,
		StutterAlertSeq:    c.stutterAlertSeq,
		Devices:            devs,
		LightMode:          c.cfg.LightMode,
		ScreenBeforeOff:    c.cfg.LightMode == LightModeOff && c.cfg.ScreenBeforeOff,
		ScreenColors:       preview,
		PresetID:           c.cfg.PresetID,
		Colors:             c.cfg.Colors,
		CustomImageName:    c.cfg.CustomImageName,
		CustomImageColors:  c.cfg.CustomImageColors,
		HasCustomImage:     len(c.customImageJPEG) > 0,
		Track:              trackCopy,
		Pairing:            pairing,
		Error:              errText,
		ErrorKey:           errKey,
		ErrorArgs:          errArgs,
	}
}

func translateValidationError(err error, locale string) error {
	var ve *receivers.ValidationError
	if !errors.As(err, &ve) {
		return err
	}
	cat := catalogFor(locale)
	switch ve.Field {
	case receivers.FieldHost:
		return errors.New(cat.invalidHost)
	case receivers.FieldPort:
		return errors.New(cat.invalidPort)
	default:
		return err
	}
}

func formatEngineError(s engine.Snapshot, locale string) string {
	cat := catalogFor(locale)
	arg0 := ""
	if len(s.ErrorArgs) > 0 {
		arg0 = s.ErrorArgs[0]
	}
	switch s.ErrorKey {
	case "":
		return s.Error
	case engine.ErrDeviceMissing:
		return cat.errDeviceMissing
	case engine.ErrDeviceOffline:
		if arg0 != "" {
			return fmt.Sprintf(cat.errDeviceOfflineN, arg0)
		}
		return cat.errDeviceOffline
	case engine.ErrStereoMembersOffline:
		return cat.errStereoOffline
	case engine.ErrPasswordRejected:
		if arg0 != "" {
			return fmt.Sprintf(cat.errPwdRejectedN, arg0)
		}
		return cat.errPwdRejected
	case engine.ErrSavePassword:
		return cat.errSavePassword
	case engine.ErrSaveReceiver:
		return cat.errSaveReceiver
	case engine.ErrLocalReceiver:
		return cat.errLocalReceiver
	case engine.ErrFairPlay:
		return cat.errFairPlay
	case engine.ErrEndpointMoved:
		return cat.errEndpointMoved
	case engine.ErrSessionOpen:
		if arg0 != "" {
			return fmt.Sprintf(cat.errSessionOpenN, arg0)
		}
		return cat.errSessionOpen
	case engine.ErrReconnectStopped:
		return cat.errReconnectStop
	case engine.ErrReceiverMissing:
		return cat.errReceiverMissing
	case engine.ErrDeletePassword:
		return cat.errDeletePassword
	default:
		if s.Error != "" {
			return s.Error
		}
		return string(s.ErrorKey)
	}
}
