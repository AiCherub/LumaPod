// SPDX-License-Identifier: GPL-3.0-only
// Package mobile provides a gomobile-compatible facade over core/api so an
// Android Kotlin app (or iOS/macOS Swift app) can bind LumaPod's shared
// engine with zero business-logic duplication.
package mobile

import (
	"encoding/binary"
	"encoding/json"
	"sync"

	"lumapod/core/api"
	"lumapod/core/engine/capture"
	"lumapod/core/engine/discovery"
)

// SnapshotListener receives JSON-encoded api.Snapshot updates on state changes.
type SnapshotListener interface {
	OnSnapshot(snapshotJSON string)
}

// Engine wraps api.Controller and an optional ExternalSource for Android's
// AudioPlaybackCapture PCM push pipeline.
type Engine struct {
	mu       sync.Mutex
	ctrl     *api.Controller
	extAudio *capture.ExternalSource
	pcmBuf   []int16
}

// NewEngine creates a mobile engine instance storing state under dataDir.
// If useExternalAudio is true (Android), call PushPCMBytes from AudioRecord.
func NewEngine(dataDir, senderName string, useExternalAudio bool, listener SnapshotListener) (*Engine, error) {
	e := &Engine{}
	if useExternalAudio {
		e.extAudio = capture.NewExternalSource("Android AudioPlaybackCapture", 48000)
	}
	ctrl, err := api.NewController(api.Options{
		DataDir:       dataDir,
		SenderName:    senderName,
		ExternalAudio: e.extAudio,
		OnChange: func(s api.Snapshot) {
			if listener == nil {
				return
			}
			if data, err := json.Marshal(s); err == nil {
				listener.OnSnapshot(string(data))
			}
		},
	})
	if err != nil {
		return nil, err
	}
	e.ctrl = ctrl
	return e, nil
}

// Start begins discovery and engine event processing.
func (e *Engine) Start() error { return e.ctrl.Start() }

// Stop shuts down the engine cleanly.
func (e *Engine) Stop() { e.ctrl.Stop() }

// SnapshotJSON returns the current api.Snapshot serialized as JSON.
func (e *Engine) SnapshotJSON() string {
	data, err := json.Marshal(e.ctrl.Snapshot())
	if err != nil {
		return "{}"
	}
	return string(data)
}

// PresetsJSON returns the 16 curated presets serialized as JSON.
func (e *Engine) PresetsJSON() string {
	data, err := json.Marshal(api.Presets())
	if err != nil {
		return "[]"
	}
	return string(data)
}

// ExecuteJSON runs a JSON-encoded api.Command.
func (e *Engine) ExecuteJSON(commandJSON string) error {
	return e.ctrl.ExecuteJSON(commandJSON)
}

// ObserveBonjourJSON feeds platform-discovered mDNS records (Android NsdManager).
func (e *Engine) ObserveBonjourJSON(recordsJSON string) error {
	var records []discovery.BonjourRecord
	if err := json.Unmarshal([]byte(recordsJSON), &records); err != nil {
		return err
	}
	e.ctrl.ObserveExternalDevices(records)
	return nil
}

// PushPCMBytes feeds little-endian interleaved stereo 16-bit PCM bytes from
// Android's AudioRecord into the AirPlay sender ring buffer.
func (e *Engine) PushPCMBytes(pcmLE []byte, sampleRate int) {
	if e.extAudio == nil || len(pcmLE) < 4 {
		return
	}
	samples := len(pcmLE) / 2
	e.mu.Lock()
	if cap(e.pcmBuf) < samples {
		e.pcmBuf = make([]int16, samples)
	}
	buf := e.pcmBuf[:samples]
	for i := 0; i < samples; i++ {
		buf[i] = int16(binary.LittleEndian.Uint16(pcmLE[i*2:]))
	}
	e.mu.Unlock()
	e.extAudio.PushPCM(buf, sampleRate)
}
