package dialog

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// A dialog asks for a share of its window's usable area, capped, and follows
// the window when it changes size (#1697). A windowed dialog's frame draws
// its own chrome, so the pop-up has no padding and the frame is the size.
func TestCustomDialog_SizeShareAndCap(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(400, 600))

	d := NewCustom("Title", "Close", widget.NewLabel("body"), w)
	d.SetSizeShare(geo.NewSize(0.9, 0.5))
	d.SetMaxSize(geo.NewSize(560, 0))
	d.Show()
	defer d.Hide()

	frame := d.win.Content()
	_, area := w.Canvas().InteractiveArea()
	assert.Equal(t, geo.NewSize(0.9*area.Width, 0.5*area.Height), frame.Size())

	w.Resize(geo.NewSize(1000, 1000))
	_, area = w.Canvas().InteractiveArea()
	assert.Equal(t, geo.NewSize(560, 0.5*area.Height), frame.Size(), "the cap or the share did not follow the window")
}

// The share and cap are kept when SetWindowed rebuilds the pop-up.
func TestCustomDialog_SizeShareSurvivesSetWindowed(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(400, 600))

	d := NewCustom("Title", "Close", widget.NewLabel("body"), w)
	d.SetSizeShare(geo.NewSize(0.5, 0))
	d.SetWindowed(false)
	d.Show()
	defer d.Hide()

	_, area := w.Canvas().InteractiveArea()
	body := d.win.Content().Size().Width
	w.Resize(geo.NewSize(800, 600))
	_, wider := w.Canvas().InteractiveArea()
	assert.Greater(t, wider.Width, area.Width)
	assert.Equal(t, body+0.5*(wider.Width-area.Width), d.win.Content().Size().Width,
		"the rebuilt pop-up lost the share")
}

// The user's own resize of a windowed dialog replaces the app's share and
// cap: afterwards the window's size no longer moves it, and the frame can be
// dragged past the cap.
func TestCustomDialog_UserResizeLiftsShareAndCap(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(800, 800))

	d := NewCustom("Title", "Close", widget.NewLabel("body"), w)
	d.SetSizeShare(geo.NewSize(0.5, 0.5))
	d.SetMaxSize(geo.NewSize(300, 0))
	d.Show()
	defer d.Hide()

	frame := d.win.Content().(*container.InnerWindow)
	before := frame.Size()
	assert.Equal(t, float32(300), before.Width)

	frame.OnResized()(&event.DragEvent{Dragged: geo.NewDelta(50, 20)})
	after := frame.Size()
	assert.Equal(t, before.Add(geo.NewSize(50, 20)), after, "the user's resize did not take, or the cap held against it")

	w.Resize(geo.NewSize(700, 700))
	assert.Equal(t, after, frame.Size(), "the share still moves a dialog the user sized")
}

// A window-hosted dialog works its share out once, from its parent window's
// usable area, and holds it to the cap.
func TestDialog_HostSizeTakesShareAndCap(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(1000, 600))

	d := NewCustom("Title", "Close", widget.NewLabel("body"), w)
	d.Resize(geo.NewSize(200, 150))
	assert.Equal(t, geo.NewSize(200, 150), d.hostSize(), "with no share the size is Resize's, as before")

	d.SetSizeShare(geo.NewSize(0.9, 0))
	d.SetMaxSize(geo.NewSize(560, 0))
	assert.Equal(t, geo.NewSize(560, 150), d.hostSize())

	w.Resize(geo.NewSize(400, 600))
	_, area := w.Canvas().InteractiveArea()
	assert.Equal(t, geo.NewSize(0.9*area.Width, 150), d.hostSize())
}

// Maximising a windowed dialog on the desktop fills the window, past the
// app's cap, as it did before there was one.
func TestCustomDialog_MaximiseLiftsTheCap(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(800, 800))

	d := NewCustom("Title", "Close", widget.NewLabel("body"), w)
	d.SetSizeShare(geo.NewSize(0.5, 0.5))
	d.SetMaxSize(geo.NewSize(300, 200))
	d.Show()
	defer d.Hide()

	frame := d.win.Content().(*container.InnerWindow)
	if frame.OnMaximized() == nil {
		t.Skip("no maximise button on a mobile device")
	}
	frame.OnMaximized()()
	assert.Equal(t, w.Canvas().Size(), frame.Size(), "the cap held against maximise")
}
