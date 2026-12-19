package capture

// OutputVolume is the system output control's scalar level and mute state.
type OutputVolume struct {
	Level float32
	Muted bool
}

// OutputVolumeControl represents one output device for the duration of a
// session. Write can restore that device even if it stopped being the default.
type OutputVolumeControl interface {
	IsDefault() bool
	Read() (OutputVolume, error)
	Write(OutputVolume) error
}
