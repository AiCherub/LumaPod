package engine

import (
	"testing"

	"lumapod/core/engine/capture"
)

type fakeOutputVolume struct {
	level     capture.OutputVolume
	isDefault bool
}

func (f *fakeOutputVolume) IsDefault() bool                     { return f.isDefault }
func (f *fakeOutputVolume) Read() (capture.OutputVolume, error) { return f.level, nil }
func (f *fakeOutputVolume) Write(v capture.OutputVolume) error {
	f.level = v
	return nil
}

type volumeTestTap struct {
	fakeCaptureSource
	volume    *fakeOutputVolume
	atRelease capture.OutputVolume
}

func (tap *volumeTestTap) SetExclusivePlayback(exclusive bool) error {
	if !exclusive {
		tap.atRelease = tap.volume.level
	}
	return nil
}

func TestSystemVolumeFollowsExclusiveSpeakerAndRestores(t *testing.T) {
	h := newHarness(t)
	original := capture.OutputVolume{Level: 0.63, Muted: true}
	local := &fakeOutputVolume{level: original, isDefault: true}
	tap := &volumeTestTap{volume: local}
	h.e.capture = tap
	h.e.captureRunning = true
	h.e.exclusivePlayback = true
	h.e.openSystemVolume = func() (capture.OutputVolumeControl, error) { return local, nil }
	h.e.storeTargetVolume(testDeviceID, 42)
	h.addDevice()
	h.connect()
	if h.e.Snapshot().SystemVolumeLinked || local.level != original {
		t.Fatal("system volume changed before exclusive playback")
	}

	poll := func() {
		h.now = h.now.Add(systemVolumePoll)
		h.e.pollSystemVolume(h.now)
	}
	h.launch()
	if !h.e.Snapshot().SystemVolumeLinked || local.level != (capture.OutputVolume{Level: 0.42}) {
		t.Fatalf("initial Mac controls = %+v, want HomePod at 42%%", local.level)
	}
	poll()

	local.level = capture.OutputVolume{Level: 0.36}
	poll()
	if got := h.fake.targetVolumes[testDeviceID]; got != 36 {
		t.Fatalf("Mac volume sent %v%%, want 36%%", got)
	}
	h.e.onReceiverVolume(testDeviceID, 42)
	if local.level.Level != 0.36 || h.e.volumeFor(testDeviceID) != 36 {
		t.Fatalf("an older reply replaced the user's new level: %+v", local.level)
	}
	h.e.onReceiverVolume(testDeviceID, 35) // AirPlay's dB quantization.
	if local.level.Level != 0.36 {
		t.Fatalf("received volume echo moved the macOS slider: %+v", local.level)
	}
	h.e.onReceiverVolume(testDeviceID, 24)
	if local.level.Level != 0.24 {
		t.Fatalf("physical HomePod change did not move the macOS slider: %+v", local.level)
	}
	poll()
	if h.fake.targetVolumes[testDeviceID] != 36 {
		t.Fatal("mirroring the receiver sent its volume back a second time")
	}

	local.level.Muted = true
	poll()
	if h.fake.targetVolumes[testDeviceID] != 0 {
		t.Fatal("the system mute key did not send the HomePod mute level")
	}

	h.e.disconnectAll()
	if h.e.Snapshot().SystemVolumeLinked || local.level != original || tap.atRelease != original {
		t.Fatalf("local volume was not restored before playback resumed: %+v, release %+v", local.level, tap.atRelease)
	}
}
