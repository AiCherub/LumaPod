package capture

import (
	"errors"
	"fmt"
	"math"
	"unsafe"

	"lumapod/core/engine/darwin"
)

type macOutputVolume struct {
	device uint32
	uid    string
	volume darwin.AudioObjectPropertyAddress
	mute   darwin.AudioObjectPropertyAddress
}

// DefaultOutputVolumeControl opens the local device controlled by macOS's
// volume keys and slider. The process tap handles local playback routing.
func DefaultOutputVolumeControl() (OutputVolumeControl, error) {
	device, uid, _, err := darwin.DefaultOutputDevice()
	if err != nil {
		return nil, err
	}
	var transport uint32
	size := uint32(unsafe.Sizeof(transport))
	if err := darwin.GetProperty(device, darwin.PropertyAddress(darwin.PropDeviceTransport, darwin.ScopeGlobal),
		unsafe.Pointer(&transport), &size); err != nil {
		return nil, err
	}
	if transport == darwin.TransportAirPlay {
		return nil, errors.New("the current output already uses system AirPlay")
	}

	control := macOutputVolume{device: device, uid: uid}
	for _, selector := range []uint32{darwin.PropVirtualMainVolume, darwin.PropVolumeScalar} {
		addr := darwin.PropertyAddress(selector, darwin.ScopeOutput)
		if darwin.IsPropertySettable(device, addr) {
			control.volume = addr
			break
		}
	}
	if control.volume.Selector == 0 {
		return nil, errors.New("the default output has no system volume control")
	}
	mute := darwin.PropertyAddress(darwin.PropDeviceMute, darwin.ScopeOutput)
	if darwin.IsPropertySettable(device, mute) {
		control.mute = mute
	}
	return control, nil
}

func (c macOutputVolume) IsDefault() bool {
	var device uint32
	size := uint32(unsafe.Sizeof(device))
	err := darwin.GetProperty(darwin.AudioObjectSystemObject,
		darwin.PropertyAddress(darwin.PropDefaultOutputDevice, darwin.ScopeGlobal), unsafe.Pointer(&device), &size)
	return err == nil && device == c.device
}

func (c macOutputVolume) Read() (OutputVolume, error) {
	var v OutputVolume
	size := uint32(unsafe.Sizeof(v.Level))
	if err := darwin.GetProperty(c.device, c.volume, unsafe.Pointer(&v.Level), &size); err != nil {
		return v, err
	}
	if math.IsNaN(float64(v.Level)) || v.Level < 0 || v.Level > 1 {
		return v, fmt.Errorf("invalid system volume value %v", v.Level)
	}
	if c.mute.Selector != 0 {
		var muted uint32
		size := uint32(unsafe.Sizeof(muted))
		if err := darwin.GetProperty(c.device, c.mute, unsafe.Pointer(&muted), &size); err != nil {
			return v, err
		}
		v.Muted = muted != 0
	}
	return v, nil
}

func (c macOutputVolume) Write(v OutputVolume) error {
	uid, err := darwin.GetStringProperty(c.device, darwin.PropDeviceUID, darwin.ScopeGlobal)
	if err != nil || uid != c.uid {
		return errors.New("the local playback device is unavailable")
	}
	current, err := c.Read()
	if err != nil {
		return err
	}
	// Restore a muted device's mute before adjusting its level. When
	// unmuting, apply the level before lifting the mute.
	if v.Muted && !current.Muted {
		if err := c.writeMute(true); err != nil {
			return err
		}
	}
	changedLevel := math.Abs(float64(current.Level-v.Level)) > 0.0001
	if changedLevel {
		if err := darwin.SetProperty(c.device, c.volume, unsafe.Pointer(&v.Level), uint32(unsafe.Sizeof(v.Level))); err != nil {
			return err
		}
	}
	if changedLevel || !v.Muted && current.Muted {
		return c.writeMute(v.Muted)
	}
	return nil
}

func (c macOutputVolume) writeMute(mute bool) error {
	if c.mute.Selector == 0 {
		return nil
	}
	var value uint32
	if mute {
		value = 1
	}
	return darwin.SetProperty(c.device, c.mute, unsafe.Pointer(&value), uint32(unsafe.Sizeof(value)))
}
