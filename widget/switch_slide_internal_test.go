package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/test"
)

// The thumb slides after a tap. When the switch is turned again meanwhile, as by a
// handler that refuses the change, that slide must not take the thumb along to
// where it went.
func TestSwitch_ASlideEndsWhenTheSwitchIsTurnedAgain(t *testing.T) {
	test.NewTempApp(t)
	s := NewSwitch(nil)
	w := test.NewTempWindow(t, s)
	r := test.TempWidgetRenderer(t, s).(*switchRenderer)
	w.Canvas().Capture()
	off := r.thumb.Position()

	s.on = true
	r.animateThumb()
	slide := r.sliding
	slide.Tick(0.5)
	assert.Greater(t, r.thumb.Position().X, off.X, "it slides")

	s.SetOnSilently(false)
	w.Canvas().Capture()
	assert.Equal(t, off, r.thumb.Position())
	slide.Tick(0.7)
	assert.Equal(t, off, r.thumb.Position())

	// Turned back on, only the latest slide moves it.
	s.on = true
	r.animateThumb()
	r.sliding.Tick(0.2)
	at := r.thumb.Position()
	slide.Tick(0.9)
	assert.Equal(t, at, r.thumb.Position())
}
