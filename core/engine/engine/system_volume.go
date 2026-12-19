package engine

import (
	"math"
	"time"

	"lumapod/core/engine/airplay/sender"
	"lumapod/core/engine/capture"
)

const (
	systemVolumePoll     = 90 * time.Millisecond
	localVolumeSettle    = 300 * time.Millisecond
	receiverVolumeSettle = 1500 * time.Millisecond
)

// systemVolumeLink belongs to the engine loop, like the transport's volume.
// The output device's original controls are restored before releasing the tap.
type systemVolumeLink struct {
	control  capture.OutputVolumeControl
	original capture.OutputVolume
	target   string
	local    int
	pollAt   time.Time

	expectedLocal     int
	localUntil        time.Time
	requestedReceiver int
	receiverUntil     time.Time
}

func (e *Engine) startSystemVolumeLink() {
	if e.volumeLink != nil || e.openSystemVolume == nil || e.selectedID == "" {
		return
	}
	control, err := e.openSystemVolume()
	if err != nil {
		e.logf("system volume linkage unavailable: %v", err)
		return
	}
	original, err := control.Read()
	if err != nil {
		e.logf("cannot read system volume: %v", err)
		return
	}
	l := &systemVolumeLink{
		control: control, original: original, target: e.selectedID,
		local: outputPercent(original), pollAt: e.now().Add(systemVolumePoll),
	}
	e.volumeLink = l
	if !e.mirrorSpeakerVolume(l, e.volumeFor(l.target)) {
		e.stopSystemVolumeLink()
		return
	}
	e.logf("system volume linked to %s", e.connectedName)
}

func (e *Engine) stopSystemVolumeLink() {
	l := e.volumeLink
	if l == nil {
		return
	}
	e.volumeLink = nil
	if err := l.control.Write(l.original); err != nil {
		e.logf("cannot restore local volume: %v", err)
		return
	}
	e.logf("local output volume restored")
}

func outputPercent(v capture.OutputVolume) int {
	if v.Muted {
		return 0
	}
	return int(math.Round(100 * float64(v.Level)))
}

func (e *Engine) pollSystemVolume(now time.Time) {
	l := e.volumeLink
	if l == nil || now.Before(l.pollAt) {
		return
	}
	if e.tr == nil || e.tr.State() != sender.StateStreaming || !l.control.IsDefault() {
		e.stopSystemVolumeLink()
		e.publish()
		return
	}
	l.pollAt = now.Add(systemVolumePoll)
	current, err := l.control.Read()
	if err != nil {
		return
	}
	percent := outputPercent(current)
	if !l.localUntil.IsZero() {
		if math.Abs(float64(percent-l.expectedLocal)) <= 1 {
			l.local = percent
			l.localUntil = time.Time{}
			return
		}
		if now.Before(l.localUntil) {
			return
		}
		l.localUntil = time.Time{}
	}
	if percent == l.local {
		return
	}
	l.local = percent
	l.requestedReceiver = percent
	l.receiverUntil = now.Add(receiverVolumeSettle)
	e.applyTargetVolume(l.target, float64(percent))
	e.logf("system volume: %d%% sent to %s", percent, e.connectedName)
}

func (e *Engine) acceptReceiverVolume(key string, percent float64) bool {
	l := e.volumeLink
	if l == nil || key != l.target || !l.control.IsDefault() {
		return true
	}
	if !l.receiverUntil.IsZero() && e.now().Before(l.receiverUntil) {
		// An older GET /info can arrive just after a newer volume-key press.
		// A one-point discrepancy can also come from the receiver's dB rounding.
		if math.Abs(percent-float64(l.requestedReceiver)) > 1 {
			return false
		}
		l.receiverUntil = time.Time{}
		return true
	}
	l.receiverUntil = time.Time{}
	if !e.mirrorSpeakerVolume(l, percent) {
		e.stopSystemVolumeLink()
	}
	return true
}

func (e *Engine) mirrorSpeakerVolume(l *systemVolumeLink, level float64) bool {
	percent := int(math.Round(clamp(level, 0, 100)))
	if percent == l.local {
		return true
	}
	if err := l.control.Write(capture.OutputVolume{Level: float32(percent) / 100}); err != nil {
		e.logf("cannot mirror HomePod volume: %v", err)
		return false
	}
	l.expectedLocal = percent
	l.localUntil = e.now().Add(localVolumeSettle)
	return true
}
