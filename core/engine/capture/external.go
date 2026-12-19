// SPDX-License-Identifier: GPL-3.0-only
package capture

import (
	"sync"
	"sync/atomic"

	"lumapod/core/engine/audio/ring"
)

// ExternalSource allows platforms without built-in Go audio capture
// (such as Android AudioPlaybackCapture via Kotlin/JNI) to push interleaved
// stereo int16 PCM samples directly into the engine's audio ring.
type ExternalSource struct {
	mu      sync.Mutex
	ring    ring.Sink
	onFmt   func(int)
	onDev   func(string)
	rate    int
	device  string
	running bool
	openSeq uint64
	frames  atomic.Uint64
}

// NewExternalSource creates a push-based audio capture source.
func NewExternalSource(deviceName string, initialRate int) *ExternalSource {
	if deviceName == "" {
		deviceName = "External Audio"
	}
	if initialRate <= 0 {
		initialRate = 48000
	}
	return &ExternalSource{
		device: deviceName,
		rate:   initialRate,
	}
}

// Attach connects this source to the engine's capture config.
func (s *ExternalSource) Attach(cfg Config) {
	s.mu.Lock()
	s.ring = cfg.Ring
	s.onFmt = cfg.OnFormat
	s.onDev = cfg.OnDevice
	s.running = true
	s.openSeq++
	rate := s.rate
	dev := s.device
	onFmt := s.onFmt
	onDev := s.onDev
	s.mu.Unlock()

	if onFmt != nil && rate > 0 {
		onFmt(rate)
	}
	if onDev != nil && dev != "" {
		onDev(dev)
	}
}

// PushPCM feeds interleaved stereo int16 samples at sampleRate Hz into the ring.
func (s *ExternalSource) PushPCM(samples []int16, sampleRate int) {
	if len(samples) == 0 {
		return
	}
	s.mu.Lock()
	r := s.ring
	running := s.running
	var rateChanged bool
	var onFmt func(int)
	if sampleRate > 0 && sampleRate != s.rate {
		s.rate = sampleRate
		s.openSeq++
		rateChanged = true
		onFmt = s.onFmt
	}
	s.mu.Unlock()

	if !running || r == nil {
		return
	}
	if rateChanged && onFmt != nil {
		onFmt(sampleRate)
	}
	r.Push(samples)
	s.frames.Add(uint64(len(samples) / 2))
}

// Stop detaches the ring sink.
func (s *ExternalSource) Stop() {
	s.mu.Lock()
	s.running = false
	s.ring = nil
	s.mu.Unlock()
}

// Stats reports the current capture state to the engine.
func (s *ExternalSource) Stats() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	var dropped uint64
	if s.ring != nil {
		dropped = s.ring.Dropped()
	}
	return Stats{
		Running: s.running,
		Rate:    s.rate,
		Device:  s.device,
		Frames:  s.frames.Load(),
		Dropped: dropped,
		OpenSeq: s.openSeq,
	}
}
