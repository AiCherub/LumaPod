// SPDX-License-Identifier: GPL-3.0-only
package api

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// LightMode specifies how LumaPod drives the HomePod Sound Glow top display.
type LightMode string

const (
	LightModeAlbum       LightMode = "album"
	LightModePreset      LightMode = "preset"
	LightModeCustomColor LightMode = "custom_color"
	LightModeCustomImage LightMode = "custom_image"
	LightModeScreen      LightMode = "screen"
	LightModeOff         LightMode = "off"
)

// AppConfig holds the cross-platform LumaPod user preferences persisted
// alongside the underlying engine stores.
type AppConfig struct {
	LightMode         LightMode `json:"lightMode"`
	ScreenBeforeOff   bool      `json:"screenBeforeOff,omitempty"`
	PresetID          string    `json:"presetId"`
	Colors            [3]string `json:"colors"`
	CustomImageFile   string    `json:"customImageFile,omitempty"`
	CustomImageName   string    `json:"customImageName,omitempty"`
	CustomImageColors [3]string `json:"customImageColors,omitempty"`
	AutoConnectLast   bool      `json:"autoConnectLast"`
	StutterNotify     bool      `json:"stutterNotify"`
	LastConnectedID   string    `json:"lastConnectedId,omitempty"`
	Language          string    `json:"language,omitempty"`
	LatencyMode       string    `json:"latencyMode,omitempty"`
	LatencyMS         int       `json:"latencyMs,omitempty"`
	LatencyCustomMS   int       `json:"latencyCustomMs,omitempty"`
}

func defaultAppConfig() AppConfig {
	def := allPresets[0]
	return AppConfig{
		LightMode:       LightModeAlbum,
		PresetID:        def.ID,
		Colors:          def.Colors,
		AutoConnectLast: true,
		StutterNotify:   true,
	}
}

type configStore struct {
	mu   sync.Mutex
	path string
}

func newConfigStore(dir string) *configStore {
	return &configStore{path: filepath.Join(dir, "luma_config.json")}
}

func (s *configStore) Load() AppConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := defaultAppConfig()
	data, err := os.ReadFile(s.path)
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return defaultAppConfig()
	}
	switch cfg.LightMode {
	case LightModeAlbum, LightModePreset, LightModeCustomColor, LightModeCustomImage, LightModeScreen, LightModeOff:
	default:
		cfg.LightMode = LightModeAlbum
	}
	if _, ok := FindPresetByID(cfg.PresetID); !ok {
		cfg.PresetID = allPresets[0].ID
	}
	if _, err := ParsePalette(cfg.Colors); err != nil {
		cfg.Colors = allPresets[0].Colors
	}
	if cfg.LatencyMode != "" || cfg.LatencyMS != 0 {
		mode, ms, custom := normalizeLatencyConfig(cfg.LatencyMode, cfg.LatencyMS, cfg.LatencyCustomMS)
		cfg.LatencyMode = mode
		cfg.LatencyMS = ms
		cfg.LatencyCustomMS = custom
	}
	return cfg
}

func (s *configStore) Save(cfg AppConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		// On Windows os.Rename can fail if destination exists on some filesystems
		// or races; remove & retry atomically enough for user config.
		if !errors.Is(err, fs.ErrNotExist) {
			_ = os.Remove(s.path)
			if err2 := os.Rename(tmp, s.path); err2 == nil {
				return nil
			}
		}
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
