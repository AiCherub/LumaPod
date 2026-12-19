//go:build darwin

package capture

import (
	"errors"
	"fmt"
	"unsafe"

	"lumapod/core/engine/darwin"
)

// SetExclusivePlayback sends the captured mix to the tap alone while it is
// being read. The device's volume and mute setting are independent of this.
func (s *Source) SetExclusivePlayback(exclusive bool) error {
	st := activeIO.Load()
	if st == nil || st.src != s || st.perApp {
		if !exclusive {
			s.muteReq.Store(false)
			return nil
		}
		return errors.New("capture: no active system audio tap")
	}
	st.tapMu.Lock()
	defer st.tapMu.Unlock()
	if st.tapID == 0 {
		if !exclusive {
			s.muteReq.Store(false)
			return nil
		}
		return errors.New("capture: system audio tap closed")
	}
	if st.exclusive.Load() != exclusive {
		if err := setTapPlayback(st.tapID, globalTapMuteBehavior(exclusive)); err != nil {
			if !exclusive {
				// The pump reopens the tap unmuted if a live change fails.
				s.muteReq.Store(false)
			}
			return err
		}
		st.exclusive.Store(exclusive)
	}
	s.muteReq.Store(exclusive)
	return nil
}

func setTapPlayback(tapID uint32, behavior uintptr) error {
	var description darwin.ID
	size := uint32(unsafe.Sizeof(description))
	addr := darwin.PropertyAddress(darwin.PropTapDescription, darwin.ScopeGlobal)
	if err := darwin.GetProperty(tapID, addr, unsafe.Pointer(&description), &size); err != nil {
		return fmt.Errorf("capture: read tap playback: %w", err)
	}
	if description == 0 {
		return errors.New("capture: missing system audio tap description")
	}
	defer darwin.CFRelease(uintptr(description))
	darwin.Send(description, "setMuteBehavior:", behavior)
	if err := darwin.SetProperty(tapID, addr, unsafe.Pointer(&description), size); err != nil {
		return fmt.Errorf("capture: set tap playback: %w", err)
	}
	return nil
}

// Mute-local on macOS mutes the output device the settings selected, the
// default output when the stored endpoint is empty. The tap keeps capturing
// regardless: capture and local playback are independent decisions here,
// where the Windows endpoint mute is driver-dependent.

func muteDevice(endpointID string) (uint32, error) {
	if endpointID == "" {
		id, _, _, err := darwin.DefaultOutputDevice()
		return id, err
	}
	return darwin.DeviceForUID(endpointID)
}

// EndpointMuted reports the output device's mute state.
func EndpointMuted(endpointID string) (bool, error) {
	dev, err := muteDevice(endpointID)
	if err != nil {
		return false, err
	}
	var muted uint32
	size := uint32(4)
	if err := darwin.GetProperty(dev, darwin.PropertyAddress(darwin.PropDeviceMute, darwin.ScopeOutput), unsafe.Pointer(&muted), &size); err != nil {
		return false, err
	}
	return muted != 0, nil
}

// SetEndpointMuted mutes or unmutes the output device.
func SetEndpointMuted(endpointID string, muted bool) error {
	dev, err := muteDevice(endpointID)
	if err != nil {
		return err
	}
	var value uint32
	if muted {
		value = 1
	}
	size := uint32(4)
	if err := darwin.SetProperty(dev, darwin.PropertyAddress(darwin.PropDeviceMute, darwin.ScopeOutput), unsafe.Pointer(&value), size); err != nil {
		return fmt.Errorf("capture: set mute: %w", err)
	}
	return nil
}
