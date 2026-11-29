package audio

import (
	"encoding/binary"
	"io"
	"testing"
	"time"
)

// layeredDC is d of audio from a layered source: each frame holds one stereo
// frame per layer, side by side, layer i at the constant value of values[i].
func layeredDC(d time.Duration, values ...int16) []byte {
	frames := int(d.Seconds() * DeviceSampleRate)
	b := make([]byte, 0, frames*4*len(values))
	for range frames {
		for _, v := range values {
			for range 2 {
				b = binary.LittleEndian.AppendUint16(b, uint16(v))
			}
		}
	}
	return b
}

// samples is the left channel of stereo S16LE b.
func samples(b []byte) []int16 {
	s := make([]int16, len(b)/4)
	for i := range s {
		s[i] = int16(binary.LittleEndian.Uint16(b[i*4:]))
	}
	return s
}

// TestLayersAddUpAsTheyArePulled pins #1544's mix: each frame's layers are
// added up as the player pulls them, each at its own volume, into the
// device's channels, and a sum past full scale clips rather than wrapping.
func TestLayersAddUpAsTheyArePulled(t *testing.T) {
	o := NewDetachedOutput(2)
	o.SetLayers([]float64{1, 0.5})
	o.WriteSamples(layeredDC(100*time.Millisecond, 1000, 3000))
	b := make([]byte, chunk)
	o.pull.Read(b)
	got := samples(b)
	frames := int(0.1 * DeviceSampleRate)
	for i, v := range got[:frames] {
		if v != 2500 {
			t.Fatalf("frame %d is %d; want 1000 + 3000 x 0.5 = 2500", i, v)
		}
	}
	for i, v := range got[frames:] {
		if v != 0 {
			t.Fatalf("frame %d, past what was written, is %d; want silence", frames+i, v)
		}
	}
	if b[2] != b[0] || b[3] != b[1] {
		t.Error("the right channel differs from the left")
	}

	o.Stop()
	o.SetLayerVolume(1, 1)
	o.WriteSamples(layeredDC(10*time.Millisecond, 30000, 30000))
	o.pull.Read(b)
	if got := samples(b)[0]; got != 32767 {
		t.Errorf("30000 + 30000 came out as %d; want it clipped to 32767", got)
	}
}

// TestALayerVolumeMovesWithoutAClick pins #1544's "no click": a layer's
// volume changed while it plays moves in a straight line over fadeTime, never
// in a step, and then stays at the new value.
func TestALayerVolumeMovesWithoutAClick(t *testing.T) {
	const level = 16000
	ramp := int(fadeTime.Seconds() * DeviceSampleRate) // frames
	for _, c := range []struct {
		name     string
		from, to float64
	}{{"down", 1, 0}, {"up", 0, 1}, {"part way", 0.25, 0.75}} {
		t.Run(c.name, func(t *testing.T) {
			o := NewDetachedOutput(2)
			o.SetLayers([]float64{1, c.from})
			o.WriteSamples(layeredDC(time.Second, 0, level))
			b := make([]byte, chunk)
			o.pull.Read(b)
			if got, want := samples(b)[0], int16(c.from*level); got != want {
				t.Fatalf("before the change: %d, want %d: a layer starts at its volume, not faded to it", got, want)
			}
			o.SetLayerVolume(1, c.to)
			if got := o.LayerVolume(1); got != c.to {
				t.Errorf("LayerVolume %v right after the change; want the setting, %v", got, c.to)
			}
			o.pull.Read(b)
			got := samples(b)
			maxStep := level*(1/float64(ramp)) + 1
			prev := float64(c.from * level)
			for i, v := range got {
				if d := float64(v) - prev; d > maxStep || d < -maxStep {
					t.Fatalf("frame %d steps by %.0f, from %.0f to %d; want at most %.0f, a ramp over %v", i, d, prev, v, maxStep, fadeTime)
				}
				prev = float64(v)
			}
			want := int16(c.to * level)
			for i, v := range got[ramp+1:] {
				if v != want {
					t.Fatalf("frame %d after the ramp is %d; want %d", ramp+1+i, v, want)
				}
			}
		})
	}
}

// TestALayeredOutputCountsWhatThePlayerPlays: the ring holds a layered
// source's frames, several layers wide, and the player pulls device frames,
// one wide. Every count the Output gives is of the device's: the position,
// what is still to play (the end of a track, #882), and what a seek gives
// back to the ring (#1336). And the ring holds as much time as it does for a
// source that is not layered.
func TestALayeredOutputCountsWhatThePlayerPlays(t *testing.T) {
	f := &fakePlayer{}
	o, now := pullerOutput(f)
	o.SetLayers([]float64{1, 1, 1})
	if got, want := o.BufferCap(), 3*audioBytes(DeviceSampleRate, 2, ringDuration); got != want {
		t.Errorf("ring of %d bytes; want %d, %v of three layers", got, want, ringDuration)
	}
	o.WriteSamples(layeredDC(time.Second, 1, 2, 3))
	if got, want := o.Unplayed(), audioBytes(DeviceSampleRate, 2, time.Second); got != want {
		t.Errorf("%d bytes unplayed with 1 s written; want %d, 1 s of the device's", got, want)
	}

	buf := make([]byte, chunk)
	o.pull.Read(buf)
	f.held = chunk
	*now = now.Add(100 * time.Millisecond)
	f.held = chunk / 3 // two thirds of the pull played
	if got, want := o.PlaybackPosition(), playerChunk*2/3; got != want {
		t.Errorf("position %v; want %v, what the player played", got, want)
	}
	if got, want := o.Unplayed(), audioBytes(DeviceSampleRate, 2, time.Second-playerChunk*2/3); got != want {
		t.Errorf("%d bytes unplayed; want %d", got, want)
	}

	if _, err := o.pull.Seek(0, io.SeekCurrent); err != nil {
		t.Fatal(err)
	}
	if got := o.pull.takeRestored(); got != int64(chunk) {
		t.Errorf("a seek gave back %d bytes of the pull; want the %d the player pulled", got, chunk)
	}
}

// TestALayeredSeekFlushesAtAChunkOfTime: after a seek, the player is emptied
// once the ring holds a chunk of the new position (#855), a chunk of time.
// Counted in the ring's bytes, three layers wide, it was emptied a third of a
// chunk in, and pulled the rest as silence.
func TestALayeredSeekFlushesAtAChunkOfTime(t *testing.T) {
	o := NewDetachedOutput(2)
	o.SetLayers([]float64{1, 1, 1})
	o.player = &seekPlayer{}
	o.Rebase(time.Second)
	o.WriteSamples(layeredDC(playerChunk/2, 1, 2, 3))
	if !o.flushPending.Load() {
		t.Fatal("flushed with half a chunk of the new position in the ring; want it to wait for a whole one")
	}
	o.WriteSamples(layeredDC(playerChunk/2+time.Millisecond, 1, 2, 3))
	if o.flushPending.Load() {
		t.Error("not flushed with a chunk of the new position in the ring")
	}
}

// seekPlayer is a device player that only counts its seeks, for an Output
// with no device.
type seekPlayer struct{ seeks int }

func (p *seekPlayer) Play()                          {}
func (p *seekPlayer) Pause()                         {}
func (p *seekPlayer) Close() error                   { return nil }
func (p *seekPlayer) Seek(int64, int) (int64, error) { p.seeks++; return 0, nil }
func (p *seekPlayer) SetBufferSize(int)              {}
func (p *seekPlayer) BufferedSize() int              { return 0 }
func (p *seekPlayer) UnplayedSize() int              { return 0 }
func (p *seekPlayer) SetVolume(float64)              {}
func (p *seekPlayer) Volume() float64                { return 1 }
func (p *seekPlayer) IsPlaying() bool                { return false }
