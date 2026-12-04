// Command heardprobe is the live check #1530 asks for: does the playback
// position match the sound as it is heard, on a phone with Bluetooth output
// and on the Mac's speakers?
//
// It plays a generated clip with a short 1 kHz beep on every whole second, and
// flashes the screen white when the position reaches a beep. The position is
// read two ways, in blocks of eight seconds labelled A and B:
//
//   - heard: CurrentTime, which since #1530 is the position as heard;
//   - raw: CurrentTime + OutputDelay, the position as handed to the device,
//     which is what CurrentTime said before #1530.
//
// Which letter is which is chosen at random and printed only to the log, so a
// listener can judge the two blind:
//
//	heardprobe mapping A=raw B=heard
//
// Every second it logs the position and the delay the platform reports:
//
//	heardprobe t=5.003 block=A pos=4.861s delay=148ms
//
// PASS: in the heard blocks the flash and the beep land together, and in the
// raw blocks the flash comes first, by about the logged delay (about 150 ms on
// a Mac's speakers, more over Bluetooth). FAIL: the heard blocks are out of
// step, or the two blocks look the same while the delay is large.
//
// When the heard blocks are out of step too, measure by how much: choose
// "heard" and move the flash delay slider until the flash lands with the
// beep. The slider's value is how much later the sound is than the position
// says, so how much the platform under-reports its delay. Each change is
// logged ("extra=120ms set"). The clip loops, so there is time to tune.
//
//	go run .              # blind A/B
//	go run . -mode heard  # one way only: heard or raw
//
// On Android, from this directory (see docs/notes for the NDK setup):
//
//	bellui package --target android/arm64 --app-id io.bellui.heardprobe
//
// and read the log with adb logcat -s 'Bellui:*'.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand/v2"
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/app"
	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/widget"

	"github.com/belluikit/bellui/x/mmedia"
)

const (
	rate    = 48000
	seconds = 64
	block   = 8 * time.Second        // one A or B block
	beepLen = 30 * time.Millisecond  // each beep
	flashOn = 100 * time.Millisecond // how long the screen stays white
	poll    = 2 * time.Millisecond   // how often the position is read
	ramp    = 2 * time.Millisecond   // fade in and out, so a beep does not click
	freq    = 1000.0                 // beep pitch, Hz
	volume  = 20000.0                // of 32767
	logStep = time.Second            // how often the position is logged
)

// clip is a 16-bit mono WAV, silent but for a beep at every whole second from 1 s.
func clip() []byte {
	n := rate * seconds
	var b bytes.Buffer
	w := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	b.WriteString("RIFF")
	w(uint32(36 + n*2))
	b.WriteString("WAVEfmt ")
	w(uint32(16))
	w(uint16(1))
	w(uint16(1))
	w(uint32(rate))
	w(uint32(rate * 2))
	w(uint16(2))
	w(uint16(16))
	b.WriteString("data")
	w(uint32(n * 2))
	beep := int(beepLen.Seconds() * rate)
	edge := int(ramp.Seconds() * rate)
	for i := 0; i < n; i++ {
		s := i % rate // samples since the whole second
		if i < rate || s >= beep {
			w(int16(0))
			continue
		}
		gain := min(1, float64(s)/float64(edge), float64(beep-s)/float64(edge))
		w(int16(volume * gain * math.Sin(2*math.Pi*freq*float64(s)/rate)))
	}
	return b.Bytes()
}

func main() {
	modeFlag := flag.String("mode", "ab", "ab: blind A/B blocks; heard or raw: that one only")
	flag.Parse()
	// mode and extra are set from the UI as well, so they are read atomically
	// by the polling goroutine.
	var mode atomic.Value
	mode.Store(*modeFlag)
	var extra atomic.Int64 // how much later than the position the flash comes

	start := time.Now()
	logf := func(format string, args ...any) {
		log.Printf("heardprobe t=%.3f "+format, append([]any{time.Since(start).Seconds()}, args...)...)
	}

	aIsHeard := rand.IntN(2) == 0
	if aIsHeard {
		log.Print("heardprobe mapping A=heard B=raw")
	} else {
		log.Print("heardprobe mapping A=raw B=heard")
	}
	// letter and heard say which block a position is in.
	letter := func(pos time.Duration) string {
		switch m := mode.Load().(string); m {
		case "heard", "raw":
			return m
		}
		if int(pos/block)%2 == 0 {
			return "A"
		}
		return "B"
	}
	heard := func(l string) bool {
		switch l {
		case "heard":
			return true
		case "raw":
			return false
		case "A":
			return aIsHeard
		}
		return !aIsHeard
	}

	a := app.New()
	w := a.NewWindow("heardprobe")
	flash := canvas.NewRectangle(color.Black)
	label := canvas.NewText("", color.Gray{Y: 160})
	label.TextSize = 96
	label.Alignment = bellui.TextAlignCenter

	p, err := mmedia.NewAudioPlayer(
		bytes.NewReader(clip()),
		mmedia.WithAutoPlay(),
		mmedia.WithLoop(),
		mmedia.WithOnEnd(func() { logf("end") }),
		mmedia.WithOnError(func(err error) { logf("error=%v", err) }),
	)
	if err != nil {
		log.Fatalf("heardprobe open: %v", err)
	}

	go func() {
		var lastBeep int
		var lastPos time.Duration
		var lastLog time.Duration = -logStep
		var offAt time.Time
		shown := ""
		for range time.Tick(poll) {
			now := time.Since(start)
			pos := p.CurrentTime()
			delay := p.OutputDelay()
			if pos < lastPos-time.Second {
				lastBeep = 0 // the clip looped
			}
			lastPos = pos
			l := letter(pos)
			// The next beep's own block decides how its position is read.
			// Deciding by the current position instead let the first beep
			// of a raw block flash at its heard time, in step with the sound.
			k := lastBeep + 1
			kl := letter(time.Duration(k) * time.Second)
			at := pos - time.Duration(extra.Load())
			if !heard(kl) {
				at += delay
			}
			beep := time.Duration(k) * time.Second
			switch {
			case at >= beep+flashOn:
				lastBeep = int(at / time.Second) // missed, after a stall: skip ahead
			case at >= beep:
				lastBeep = k
				offAt = time.Now().Add(flashOn)
				logf("flash beep=%d block=%s pos=%v delay=%v extra=%v", k, kl, pos.Round(time.Millisecond), delay.Round(time.Millisecond), time.Duration(extra.Load()))
				bellui.Do(func() { flash.FillColor = color.White; flash.Refresh() })
			}
			if !offAt.IsZero() && time.Now().After(offAt) {
				offAt = time.Time{}
				bellui.Do(func() { flash.FillColor = color.Black; flash.Refresh() })
			}
			if l != shown {
				shown = l
				bellui.Do(func() { label.Text = l; label.Refresh() })
			}
			if now-lastLog >= logStep {
				lastLog = now
				logf("block=%s pos=%v delay=%v extra=%v", l, pos.Round(time.Millisecond), delay.Round(time.Millisecond), time.Duration(extra.Load()))
			}
		}
	}()

	// The extra delay moves the flash later, in every mode, until it lands
	// with the beep: in the heard mode, what it takes is how much the
	// platform under-reports the delay.
	extraLabel := widget.NewLabel("flash delay: 0 ms")
	slider := widget.NewSlider(0, 600)
	slider.Step = 5
	slider.OnChanged = func(v float64) {
		extra.Store(int64(time.Duration(v) * time.Millisecond))
		extraLabel.SetText(fmt.Sprintf("flash delay: %.0f ms", v))
	}
	slider.OnChangeEnded = func(v float64) { logf("extra=%.0fms set", v) }
	modes := widget.NewRadioGroup([]string{"ab", "heard", "raw"}, func(m string) {
		if m == "" {
			return
		}
		mode.Store(m)
		logf("mode=%s set", m)
	})
	modes.Horizontal = true
	modes.SetSelected(*modeFlag)
	controls := container.NewVBox(extraLabel, slider, modes, p)
	w.SetContent(container.NewStack(flash, container.NewBorder(label, controls, nil, nil)))
	w.Resize(geo.NewSize(480, 640))
	bellui.ShowAndRun(w)
}
