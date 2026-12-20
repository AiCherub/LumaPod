// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"

	"lumapod/core/api"
	"lumapod/core/engine/discovery"
	"lumapod/core/engine/lamp"
)

type bonjourItem struct {
	Name    string   `json:"name"`
	Service string   `json:"service"`
	Host    string   `json:"host"`
	Port    int      `json:"port"`
	TXT     []string `json:"txt,omitempty"`
}

type inboundMsg struct {
	Action      string        `json:"action"`
	RequestID   string        `json:"requestId,omitempty"`
	DataDir     string        `json:"dataDir,omitempty"`
	SenderName  string        `json:"senderName,omitempty"`
	Locale      string        `json:"locale,omitempty"`
	VaultKeyHex string        `json:"vaultKeyHex,omitempty"`
	ID          string        `json:"id,omitempty"`
	Target      string        `json:"target,omitempty"`
	Name        string        `json:"name,omitempty"`
	Host        string        `json:"host,omitempty"`
	Port        uint16        `json:"port,omitempty"`
	Password    string        `json:"password,omitempty"`
	Text        string        `json:"text,omitempty"`
	Artist      string        `json:"artist,omitempty"`
	Album       string        `json:"album,omitempty"`
	Source      string        `json:"source,omitempty"`
	Value       float64       `json:"value,omitempty"`
	Index       int           `json:"index,omitempty"`
	Enabled     bool          `json:"enabled,omitempty"`
	Mode        api.LightMode `json:"mode,omitempty"`
	PresetID    string        `json:"presetId,omitempty"`
	Colors      [3]string     `json:"colors,omitempty"`
	ImageData   []byte        `json:"imageData,omitempty"`
	ImageMIME   string        `json:"imageMime,omitempty"`
	Records     []bonjourItem `json:"records,omitempty"`
	ScreenRGB   []byte        `json:"screenRgb,omitempty"`
	Fallback    bool          `json:"fallback,omitempty"`
	MaxLines    int           `json:"maxLines,omitempty"`
	LatencyMode string        `json:"latencyMode,omitempty"`
	LatencyMS   int           `json:"latencyMs,omitempty"`
}

type outboundMsg struct {
	Type          string        `json:"type"`
	RequestID     string        `json:"requestId,omitempty"`
	PCMSocket     string        `json:"pcmSocket,omitempty"`
	Snapshot      *api.Snapshot `json:"snapshot,omitempty"`
	Presets       []api.Preset  `json:"presets,omitempty"`
	PCMFrames     uint64        `json:"pcmFrames,omitempty"`
	SignalFrames  uint64        `json:"signalFrames,omitempty"`
	ScreenSamples uint64        `json:"screenSamples,omitempty"`
	Error         string        `json:"error,omitempty"`
	Logs          string        `json:"logs,omitempty"`
}

func dispatchCommand(ctrl *api.Controller, msg inboundMsg, screenSamples *atomic.Uint64) (string, error) {
	switch msg.Action {
	case "snapshot":
		return "", nil
	case "refresh":
		ctrl.Refresh()
		return "", nil
	case "connect":
		return "", ctrl.Connect(msg.ID)
	case "disconnect":
		ctrl.Disconnect()
		return "", nil
	case "addManual":
		port := msg.Port
		if port == 0 {
			port = 7000
		}
		return "", ctrl.AddManualDevice(msg.Host, msg.Name, port, msg.Password)
	case "removeManual":
		return "", ctrl.RemoveManualDevice(msg.ID)
	case "volume":
		ctrl.SetVolume(msg.Value)
		return "", nil
	case "pin":
		ctrl.SubmitPIN(msg.Text)
		return "", nil
	case "password":
		snap := ctrl.Snapshot()
		deviceID := msg.ID
		targetID := msg.Target
		if snap.Pairing != nil {
			if deviceID == "" {
				deviceID = snap.Pairing.DeviceID
			}
			if targetID == "" {
				targetID = snap.Pairing.TargetID
			}
		}
		ctrl.SubmitPassword(deviceID, targetID, msg.Password)
		return "", nil
	case "cancelPairing":
		ctrl.CancelPairing()
		return "", nil
	case "lightMode":
		return "", ctrl.SetLightMode(msg.Mode)
	case "preset":
		return "", ctrl.SelectPreset(msg.PresetID)
	case "customColors":
		return "", ctrl.SetCustomColors(msg.Colors)
	case "customColorAt":
		return "", ctrl.SetCustomColorAt(msg.Index, msg.Text)
	case "importImageBytes":
		return "", ctrl.ImportCustomImageBytes(msg.Name, msg.ImageData)
	case "mediaTrack":
		ctrl.UpdateMediaTrack(msg.Text, msg.Artist, msg.Album, msg.Source, msg.ImageData, msg.ImageMIME)
		return "", nil
	case "clearMedia":
		ctrl.ClearMediaTrack()
		return "", nil
	case "autoConnectLast":
		return "", ctrl.SetAutoConnectLast(msg.Enabled)
	case "stutterNotify":
		return "", ctrl.SetStutterNotify(msg.Enabled)
	case "muteLocal":
		return "", ctrl.SetMuteLocalOnConnect(msg.Enabled)
	case "setLatency":
		return "", ctrl.SetLatency(msg.LatencyMode, msg.LatencyMS)
	case "resume":
		ctrl.Resumed()
		return "", nil
	case "observeBonjour":
		records := make([]discovery.BonjourRecord, 0, len(msg.Records))
		for _, item := range msg.Records {
			records = append(records, discovery.BonjourRecord{
				Name:    item.Name,
				Service: item.Service,
				Host:    item.Host,
				Port:    item.Port,
				TXT:     item.TXT,
			})
		}
		ctrl.ObserveExternalDevices(records)
		return "", nil
	case "screenFrame":
		if len(msg.ScreenRGB) == 0 && msg.Fallback {
			ctrl.UpdateAlbumFallback([3]string{})
			return "", nil
		}
		colors, ok := lamp.ScreenPalette(msg.ScreenRGB)
		if !ok {
			return "", nil
		}
		if screenSamples != nil {
			screenSamples.Add(1)
		}
		if msg.Fallback {
			ctrl.UpdateAlbumFallback(colors)
		} else {
			ctrl.UpdateScreenColors(colors)
		}
		return "", nil
	case "readLogs":
		lines := msg.MaxLines
		if lines <= 0 || lines > 400 {
			lines = 120
		}
		return tailLogFile(ctrl.LogPath(), lines)
	case "setLocale":
		loc := setEngineLocale(msg.Text)
		ctrl.SetLocale(loc)
		return "", nil
	default:
		return "", fmt.Errorf(engCat().unsupportedOp, msg.Action)
	}
}

func decodePCMLE(raw []byte, dst []int16) (samples []int16, hasSignal bool) {
	n := (len(raw) / 4) * 2 // stereo pairs only
	if n == 0 {
		return nil, false
	}
	if cap(dst) < n {
		dst = make([]int16, n)
	}
	samples = dst[:n]
	for i := 0; i < n; i++ {
		v := int16(binary.LittleEndian.Uint16(raw[i*2:]))
		samples[i] = v
		if v > 3 || v < -3 {
			hasSignal = true
		}
	}
	return samples, hasSignal
}

func tailLogFile(path string, maxLines int) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	defer f.Close()

	const maxBytes = 64 * 1024
	if info, err := f.Stat(); err == nil && info.Size() > maxBytes {
		_, _ = f.Seek(info.Size()-maxBytes, io.SeekStart)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes))
	if err != nil {
		return "", err
	}
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return strings.Join(lines, "\n"), nil
}
