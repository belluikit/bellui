package embedded_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/widget"
)

// What holds content that grew is laid out again in the next frame (#2260).
func TestFrame_LaysOutContentThatGrew(t *testing.T) {
	r := newDrawRig(t)
	var label *widget.Label
	r.on(func() {
		label = widget.NewLabel("a")
		r.front.SetContent(container.NewVScroll(label))
	})
	r.settle()
	r.drawn(func() { label.SetText("a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk") })
	r.on(func() { assert.GreaterOrEqual(t, label.Size().Height, label.MinSize().Height) })
}

// Content larger than the screen does not make the canvas larger than it.
func TestFrame_CanvasStaysAsLargeAsTheScreen(t *testing.T) {
	r := newDrawRig(t)
	r.drawn(func() { r.front.SetContent(container.NewVBox(widget.NewLabel("a"))) })
	frames := r.drawn(func() { r.front.Content().(*bellui.Container).Add(widget.NewLabel("a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk")) })
	require.NotEmpty(t, frames)
	r.on(func() { assert.Equal(t, squareSize(), r.front.Canvas().Size()) })
}
