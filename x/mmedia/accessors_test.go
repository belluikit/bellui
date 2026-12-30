package mmedia

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"image/color"
	"io"
	"os"
	"os/exec"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/codecset"
)

// Every public widget of this module is read and changed through methods (#2126,
// #2256): a field anyone can write changes without the widget knowing. The test
// finds them itself, so a new one is checked too.
func TestAccessors_NoExportedFields(t *testing.T) {
	seen := exportedFields(t, "github.com/belluikit/bellui/x/mmedia/v2")
	for _, name := range []string{"TransportControls", "CaptureSelect", "MediaPlayer", "VideoPlayer", "AudioPlayer", "SubtitleOverlay"} {
		assert.Contains(t, seen, "v2."+name, "the search missed a widget")
	}
	for name, fields := range seen {
		assert.Empty(t, fields, "%s has fields; make them methods", name)
	}
}

// exportedFields lists the public canvas objects of a module, by the name an app
// uses for them, each with its exported fields. Those of an embedded struct count,
// and an alias is followed to its type.
func exportedFields(t *testing.T, module string) map[string][]string {
	t.Helper()
	cmd := exec.Command("go", "list", "-export", "-deps", "-json=ImportPath,Export,Name", module+"/...")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if errors.Is(err, exec.ErrNotFound) {
		t.Skip("needs the go command")
	}
	require.NoError(t, err, stderr.String())

	files := map[string]string{}
	var public []string
	for dec := json.NewDecoder(strings.NewReader(string(out))); ; {
		var p struct{ ImportPath, Export, Name string }
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else {
			require.NoError(t, err)
		}
		files[p.ImportPath] = p.Export
		inside := p.ImportPath == module || strings.HasPrefix(p.ImportPath, module+"/")
		if inside && p.Name != "main" && !strings.Contains(p.ImportPath+"/", "/internal/") {
			public = append(public, p.ImportPath)
		}
	}
	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(p string) (io.ReadCloser, error) {
		return os.Open(files[p])
	})
	core, err := imp.Import("github.com/belluikit/bellui/v2/core")
	require.NoError(t, err)
	object := core.Scope().Lookup("CanvasObject").Type().Underlying().(*types.Interface)

	found := map[string][]string{}
	for _, p := range public {
		pkg, err := imp.Import(p)
		require.NoError(t, err)
		for _, name := range pkg.Scope().Names() {
			tn, ok := pkg.Scope().Lookup(name).(*types.TypeName)
			if !ok || !tn.Exported() {
				continue
			}
			typ := types.Unalias(tn.Type())
			st, ok := typ.Underlying().(*types.Struct)
			if !ok || !types.Implements(types.NewPointer(typ), object) {
				continue
			}
			found[path.Base(p)+"."+name] = fieldsOf(st)
		}
	}
	return found
}

func fieldsOf(st *types.Struct) (names []string) {
	for f := range st.Fields() {
		if f.Embedded() {
			typ := types.Unalias(f.Type())
			if p, ok := typ.(*types.Pointer); ok {
				typ = p.Elem()
			}
			if inner, ok := typ.Underlying().(*types.Struct); ok {
				names = append(names, fieldsOf(inner)...)
			}
		} else if f.Exported() {
			names = append(names, f.Name())
		}
	}
	return names
}

// eventCalls sets a handler and a listener for one event, and records their calls.
type eventCalls struct {
	log      []string
	set      func(on bool) // the handler, or nil
	has      func() bool   // whether the getter returns one
	add      func() (remove func())
	fire     func()
	expected string
}

// Every event has a handler, which is one an app can take back, and listeners
// that run after it until they are removed.
func TestAccessors_Events(t *testing.T) {
	test.NewTempApp(t)
	for name, build := range map[string]func(*eventCalls){
		"play": func(e *eventCalls) {
			tc := NewTransportControls()
			plainEvent(e, tc.OnPlay, tc.SetOnPlay, tc.AddPlayListener)
			e.fire = func() { test.Tap(tc.playBtn) }
		},
		"pause": func(e *eventCalls) {
			tc := NewTransportControls()
			tc.SetPlaying(true)
			plainEvent(e, tc.OnPause, tc.SetOnPause, tc.AddPauseListener)
			e.fire = func() { test.Tap(tc.playBtn) }
		},
		"stop": func(e *eventCalls) {
			tc := NewTransportControls()
			plainEvent(e, tc.OnStop, tc.SetOnStop, tc.AddStopListener)
			e.fire = func() { test.Tap(tc.stopBtn) }
		},
		"scrub end": func(e *eventCalls) {
			tc := NewTransportControls()
			plainEvent(e, tc.OnScrubEnd, tc.SetOnScrubEnd, tc.AddScrubEndListener)
			e.fire = tc.seekBar.HoverOut
		},
		"seek": func(e *eventCalls) {
			tc := NewTransportControls()
			tc.SetTime(0, time.Minute)
			valueEvent(e, tc.OnSeek, tc.SetOnSeek, tc.AddSeekListener)
			e.expected = "1m0s"
			e.fire = func() { tc.Reset(); dragSeekBarToEnd(tc); tc.seekBar.DragEnd() }
		},
		"scrub": func(e *eventCalls) {
			tc := NewTransportControls()
			tc.SetTime(0, time.Minute)
			valueEvent(e, tc.OnScrub, tc.SetOnScrub, tc.AddScrubListener)
			e.expected = "1m0s"
			e.fire = func() { hoverSeekBar(tc, 1000) }
		},
		"volume, by the mute button": func(e *eventCalls) {
			tc := NewTransportControls()
			valueEvent(e, tc.OnVolume, tc.SetOnVolume, tc.AddVolumeListener)
			e.expected = "0"
			e.fire = func() { tc.SetVolume(1); test.Tap(tc.muteBtn) }
		},
		"volume, by the slider": func(e *eventCalls) {
			tc := NewTransportControls()
			valueEvent(e, tc.OnVolume, tc.SetOnVolume, tc.AddVolumeListener)
			e.expected = "0.5"
			e.fire = func() { tc.SetVolume(1); tc.volumeBar.SetValue(0.5) }
		},
		"chosen": func(e *eventCalls) {
			s := NewCaptureSelect(nil)
			cam := CaptureDevice{Name: "7", Description: "Seven"}
			s.publish([]CaptureDevice{cam}, nil, false)
			valueEvent(e, s.OnChosen, s.SetOnChosen, s.AddChosenListener)
			e.expected = fmt.Sprint(cam)
			e.fire = func() { s.sel.SetSelectedSilently(""); s.sel.SetSelected("Seven") }
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := &eventCalls{}
			build(e)
			assert.False(t, e.has(), "a handler before one was set")
			e.fire() // with neither

			e.set(true)
			assert.True(t, e.has())
			remove := e.add()
			e.fire()
			want := []string{"handler " + e.expected, "listener " + e.expected}
			assert.Equal(t, want, e.log)

			remove()
			remove()
			e.log = nil
			e.fire()
			assert.Equal(t, want[:1], e.log, "after the listener was removed")

			e.set(false)
			assert.False(t, e.has(), "a handler after nil was set")
			e.log = nil
			e.fire()
			assert.Empty(t, e.log, "after the handler was taken back")
		})
	}
}

func plainEvent(e *eventCalls, get func() func(), set func(func()), add func(func()) func()) {
	e.has = func() bool { return get() != nil }
	e.set = func(on bool) {
		if !on {
			set(nil)
			return
		}
		set(func() { e.log = append(e.log, "handler ") })
	}
	e.add = func() func() { return add(func() { e.log = append(e.log, "listener ") }) }
}

func valueEvent[T any](e *eventCalls, get func() func(T), set func(func(T)), add func(func(T)) func()) {
	e.has = func() bool { return get() != nil }
	e.set = func(on bool) {
		if !on {
			set(nil)
			return
		}
		set(func(v T) { e.log = append(e.log, "handler "+fmt.Sprint(v)) })
	}
	e.add = func() func() { return add(func(v T) { e.log = append(e.log, "listener "+fmt.Sprint(v)) }) }
}

func TestCaptureSelect_ProbeDepth(t *testing.T) {
	s := NewCaptureSelect(nil)
	assert.Zero(t, s.ProbeDepth())
	s.SetProbeDepth(2)
	assert.Equal(t, 2, s.ProbeDepth())
}

// The preview can be given to controls that are on screen, resized while it
// shows, and taken away. In v1 it was only looked at when the controls were
// first drawn.
func TestSetScrubPreview_OnScreen(t *testing.T) {
	tc := NewTransportControls()
	tc.SetTime(0, time.Minute)
	w := test.NewTempWindow(t, container.NewBorder(nil, tc, nil, nil))
	w.Resize(geo.NewSize(600, 400))
	marked := func() bool { return containsColor(w.Canvas().Capture(), 0xFF, 0x00, 0xFF) }

	mark := canvas.NewRectangle(color.NRGBA{R: 0xFF, B: 0xFF, A: 0xFF})
	tc.SetScrubPreview(mark, geo.NewSize(80, 40))
	assert.False(t, marked(), "the preview shows before the pointer is on the bar")

	hover := func(x float32) {
		tc.seekBar.HoverMoved(&event.HoverEvent{PointEvent: event.PointEvent{Position: geo.NewPos(x, 5)}})
	}
	middle := tc.seekBar.Size().Width / 2
	hover(middle)
	assert.True(t, marked(), "the preview doesn't show")
	assert.InDelta(t, tc.seekBar.Position().X+middle, mark.Position().X+40, 2, "it is not over the pointer")
	at := mark.Position()
	hover(middle + 30) // the track is a little shorter than the slider, so it moves by more
	assert.InDelta(t, at.X+33, mark.Position().X, 3, "it didn't follow the pointer")

	tc.SetScrubPreview(mark, geo.NewSize(80, 60)) // its aspect ratio is known now
	assert.Equal(t, geo.NewSize(80, 60), mark.Size())
	assert.True(t, marked(), "the preview went when it got another size")
	assert.InDelta(t, at.Y-20, mark.Position().Y, 0.1, "it is not above the controls")

	tc.SetScrubPreview(nil, geo.Size{})
	assert.False(t, marked(), "the preview stayed after it was taken away")
	hover(middle) // nothing to show
	tc.seekBar.HoverOut()
}

// The controls get the height that their width needs, wherever they are: one row
// in a wide window and two in a narrow one. In v1 a holder kept the height of
// two rows, or cut the second one off after a resize.
func TestTransportControls_HeightInAHolder(t *testing.T) {
	tc := NewTransportControls()
	below := widget.NewLabel("below")
	w := test.NewTempWindow(t, container.NewVBox(tc, below))
	oneRow := tc.playBtn.MinSize().Height
	twoRows := oneRow + tc.seekBar.MinSize().Height
	for _, step := range []struct{ width, want float32 }{{800, oneRow}, {360, twoRows}, {800, oneRow}} {
		w.Resize(geo.NewSize(step.width, 300))
		test.Frame(w.Canvas())
		assert.InDelta(t, step.want, tc.Size().Height, 0.1, "at %v", step.width)
		assert.InDelta(t, step.want+theme.Padding(), below.Position().Y, 0.1, "what is below, at %v", step.width)
	}
}

var errAllMain = errors.New("a mobile build takes every goroutine of a test for the main one")

// Opening a file over the network takes time, so an app does it on a goroutine
// of its own. The widget is still made on the main one: a checked build panics
// otherwise.
func TestPlayers_OpenedOnAnotherGoroutine(t *testing.T) {
	codecset.NeedsMedia(t)
	test.NewTempApp(t)
	var players []core.CanvasObject
	done := make(chan error)
	go func() {
		if bellui.IsMainGoroutine() {
			done <- errAllMain
			return
		}
		mp, err := NewMediaPlayerURL(urlTestMedia, WithScrubPreview())
		if err != nil {
			done <- err
			return
		}
		vp, err := NewVideoPlayerURL(urlTestMedia)
		if err != nil {
			done <- err
			return
		}
		ap := NewAudioPlayerFor(nil)
		players = []core.CanvasObject{mp, vp, ap}
		mp.SetVolume(0.5)
		done <- nil
	}()
	err := <-done
	if errors.Is(err, errAllMain) {
		t.Skip(err)
	}
	require.NoError(t, err)
	w := test.NewTempWindow(t, container.NewVBox(players...))
	assert.NotNil(t, w.Canvas().Capture())
	assert.InDelta(t, 0.5, players[0].(*MediaPlayer).controls.volumeBar.Value(), 0.001)
	players[0].(*MediaPlayer).Close()
	players[1].(*VideoPlayer).Close()
}
