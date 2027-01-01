package test_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

const tall = "a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk"

// Frame gives what grew its room in what holds it, as a window does (#2260).
func TestFrame_LaysOutContentThatGrew(t *testing.T) {
	test.NewTempApp(t)
	b := widget.NewLabel("a")
	w := test.NewTempWindow(t, container.NewVScroll(b))
	w.Resize(geo.NewSize(200, 100))
	test.Frame(w.Canvas())
	b.SetText(tall)
	test.Frame(w.Canvas())
	assert.Equal(t, b.MinSize().Height, b.Size().Height)
	assert.Equal(t, geo.NewSize(200, 100), w.Canvas().Size())

	b.SetText("a")
	test.Frame(w.Canvas())
	assert.Equal(t, 100-2*theme.Padding(), b.Size().Height, "it did not shrink again")
}

// A window grows to fit its content and stays so, unless it has a fixed size.
func TestFrame_WindowGrowsToFit(t *testing.T) {
	test.NewTempApp(t)
	for _, fixed := range []bool{false, true} {
		b := widget.NewLabel("a")
		w := test.NewTempWindow(t, b)
		w.SetFixedSize(fixed)
		small := geo.NewSize(200, 100)
		w.Resize(small)
		test.Frame(w.Canvas())
		assert.Equal(t, small, w.Canvas().Size())

		b.SetText(tall)
		test.Frame(w.Canvas())
		want := small
		if !fixed {
			want.Height = b.MinSize().Height + 2*theme.Padding()
		}
		assert.Equal(t, want, w.Canvas().Size(), "fixed: %v", fixed)
		b.SetText("a")
		test.Frame(w.Canvas())
		assert.Equal(t, want, w.Canvas().Size(), "fixed: %v", fixed)
	}
}

// An overlay gets the room it needs too.
func TestFrame_OverlayGrows(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel("a"))
	w.Resize(geo.NewSize(300, 300))
	l := widget.NewLabel("a")
	p := widget.NewPopUp(container.NewVScroll(container.NewVBox(l)), w.Canvas())
	p.ShowAtPosition(geo.NewPos(0, 0))
	test.Frame(w.Canvas())
	l.SetText(tall)
	test.Frame(w.Canvas())
	assert.Equal(t, l.MinSize().Height, l.Size().Height)
}
