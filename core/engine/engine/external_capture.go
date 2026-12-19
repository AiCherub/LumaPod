// SPDX-License-Identifier: GPL-3.0-only
package engine

import (
	"lumapod/core/engine/capture"
)

// StartWithExternalCapture launches discovery and the event loop using a
// platform-provided push audio source (for example Android's AudioPlaybackCapture).
func (e *Engine) StartWithExternalCapture(ext *capture.ExternalSource) {
	e.captureStartFn = func(cfg capture.Config) (captureSource, error) {
		ext.Attach(cfg)
		return ext, nil
	}
	e.start(true, false, nil, nil)
}

// StartDiscoveryOnly launches discovery and the event loop without starting
// audio capture immediately. Call SetCaptureEnabled(true) when connecting.
func (e *Engine) StartDiscoveryOnly() {
	e.start(false, false, nil, nil)
}
