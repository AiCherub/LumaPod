// SPDX-License-Identifier: GPL-3.0-only
package api

import "lumapod/core/engine/settings"

// Connection latency preset identifiers and bounds shared across all platforms.
const (
	LatencyLow      = string(settings.LatencyLow)
	LatencyBalanced = string(settings.LatencyBalanced)
	LatencyStandard = string(settings.LatencyStandard)
	LatencyStable   = string(settings.LatencyStable)
	LatencyCustom   = string(settings.LatencyCustom)

	LatencyMinMS           = 20
	LatencyMaxMS           = 2000
	LatencyLowMS           = settings.LatencyLowMS
	LatencyBalancedMS      = settings.LatencyBalancedMS
	LatencyStandardMS      = settings.LatencyStandardMS
	LatencyStableMS        = settings.LatencyStableMS
	DefaultLatencyCustomMS = settings.DefaultLatencyCustomMS
)

// DeviceView represents a discovered or manually added HomePod shown in the UI.
type DeviceView struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Host       string  `json:"host,omitempty"`
	Port       uint16  `json:"port,omitempty"`
	Model      string  `json:"model"`
	Firmware   string  `json:"firmware,omitempty"`
	Online     bool    `json:"online"`
	Manual     bool    `json:"manual"`
	Glow       bool    `json:"glow"`
	Stereo     bool    `json:"stereo"`
	Connected  bool    `json:"connected"`
	Connecting bool    `json:"connecting"`
	Volume     float64 `json:"volume"`
}

// TrackInfo describes the currently playing media reported by the OS.
type TrackInfo struct {
	Title      string    `json:"title"`
	Artist     string    `json:"artist"`
	Album      string    `json:"album"`
	Source     string    `json:"source,omitempty"`
	HasArtwork bool      `json:"hasArtwork"`
	Colors     [3]string `json:"colors,omitempty"`
}

// PairingPrompt asks the user for an AirPlay PIN or Password.
type PairingPrompt struct {
	Kind       string `json:"kind"` // "pin" or "password"
	DeviceName string `json:"deviceName"`
	DeviceID   string `json:"deviceId"`
	TargetID   string `json:"targetId"`
}

// EndpointView describes an OS audio render endpoint available for loopback capture.
type EndpointView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Selected bool   `json:"selected"`
}

// Snapshot is the immutable cross-platform UI state emitted by LumaController.
type Snapshot struct {
	Phase              string         `json:"phase"`
	Connected          bool           `json:"connected"`
	Busy               bool           `json:"busy"`
	Reconnecting       bool           `json:"reconnecting"`
	TakenOver          bool           `json:"takenOver"`
	ActiveDeviceID     string         `json:"activeDeviceId,omitempty"`
	ActiveDeviceName   string         `json:"activeDeviceName,omitempty"`
	ActiveVolume       float64        `json:"activeVolume"`
	LastConnectedID    string         `json:"lastConnectedId,omitempty"`
	AutoConnectLast    bool           `json:"autoConnectLast"`
	AutoConnectWaiting bool           `json:"autoConnectWaiting"`
	MuteLocalOnConnect bool           `json:"muteLocalOnConnect"`
	LocalMuted         bool           `json:"localMuted"`
	LocalMuteError     string         `json:"localMuteError,omitempty"`
	CaptureRunning     bool           `json:"captureRunning"`
	CaptureName        string         `json:"captureName,omitempty"`
	CaptureEndpointID  string         `json:"captureEndpointId,omitempty"`
	CaptureError       string         `json:"captureError,omitempty"`
	LatencyMode        string         `json:"latencyMode"`
	LatencyMS          int            `json:"latencyMs"`
	LatencyCustomMS    int            `json:"latencyCustomMs"`
	ReceiverLatencyMS  int            `json:"receiverLatencyMs,omitempty"`
	StutterNotify      bool           `json:"stutterNotify"`
	StutterAlertSeq    uint64         `json:"stutterAlertSeq,omitempty"`
	Devices            []DeviceView   `json:"devices"`
	LightMode          LightMode      `json:"lightMode"`
	ScreenBeforeOff    bool           `json:"screenBeforeOff,omitempty"`
	ScreenColors       *[3]string     `json:"screenColors,omitempty"`
	PresetID           string         `json:"presetId"`
	Colors             [3]string      `json:"colors"`
	CustomImageName    string         `json:"customImageName,omitempty"`
	CustomImageColors  [3]string      `json:"customImageColors,omitempty"`
	HasCustomImage     bool           `json:"hasCustomImage"`
	Track              *TrackInfo     `json:"track,omitempty"`
	Pairing            *PairingPrompt `json:"pairing,omitempty"`
	Error              string         `json:"error,omitempty"`
	ErrorKey           string         `json:"errorKey,omitempty"`
	ErrorArgs          []string       `json:"errorArgs,omitempty"`
}

// Command is a JSON-serializable action used by FFI bridges (macOS C-ABI, Android gomobile).
type Command struct {
	Action    string    `json:"action"`
	ID        string    `json:"id,omitempty"`
	Target    string    `json:"target,omitempty"`
	Name      string    `json:"name,omitempty"`
	Host      string    `json:"host,omitempty"`
	Port      uint16    `json:"port,omitempty"`
	Password  string    `json:"password,omitempty"`
	Text      string    `json:"text,omitempty"`
	Artist    string    `json:"artist,omitempty"`
	Album     string    `json:"album,omitempty"`
	Source    string    `json:"source,omitempty"`
	Value     float64   `json:"value,omitempty"`
	Index     int       `json:"index,omitempty"`
	Enabled   bool      `json:"enabled,omitempty"`
	Mode      LightMode `json:"mode,omitempty"`
	PresetID  string    `json:"presetId,omitempty"`
	Colors    [3]string `json:"colors,omitempty"`
	ImageData []byte    `json:"imageData,omitempty"`
	ImageMIME   string    `json:"imageMime,omitempty"`
	FilePath    string    `json:"filePath,omitempty"`
	LatencyMode string    `json:"latencyMode,omitempty"`
	LatencyMS   int       `json:"latencyMs,omitempty"`
}
