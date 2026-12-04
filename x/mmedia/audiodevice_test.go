package mmedia

import (
	"testing"
	"time"
)

// TestSetAudioDeviceChannelsRefusesNonPositive: a count the device cannot be
// opened with is refused where it is set, not at the first player. The opt-in
// itself, and its refusal once the device is open, are tested in
// internal/pipeline, which can give each test a fresh process's setting.
func TestSetAudioDeviceChannelsRefusesNonPositive(t *testing.T) {
	if err := SetAudioDeviceChannels(0); err == nil {
		t.Error("SetAudioDeviceChannels(0) returned nil")
	}
}

// SetExtraOutputDelay is what the position and OutputDelay take into account
// (tested in internal/audio), clamped to ±1 s.
func TestSetExtraOutputDelayIsClamped(t *testing.T) {
	t.Cleanup(func() { SetExtraOutputDelay(0) })
	SetExtraOutputDelay(440 * time.Millisecond)
	if got := ExtraOutputDelay(); got != 440*time.Millisecond {
		t.Errorf("ExtraOutputDelay %v after setting 440ms", got)
	}
	SetExtraOutputDelay(3 * time.Second)
	if got := ExtraOutputDelay(); got != time.Second {
		t.Errorf("ExtraOutputDelay %v after setting 3s; want it clamped to 1s", got)
	}
}
