package editor

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// An editor moved by a transform keeps its popovers within the canvas as
// drawn: the canvas's origin, in the editor's own coordinates, takes the
// transform into account (#1010).
func TestEditor_PopoverBoundsFollowTransform(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	box := newShiftBox(geo.NewTranslation(40, 30), e)
	w := test.NewTempWindow(t, bellui.NewContainer(nil, box))
	w.Resize(geo.NewSize(400, 400))
	box.Resize(geo.NewSize(300, 300))
	e.Resize(geo.NewSize(200, 150))
	e.Move(geo.NewPos(10, 5))

	laidOut := bellui.CurrentApp().Driver().AbsolutePositionForObject(e.entry)
	b := e.popoverBounds()
	assert.Equal(t, geo.NewPos(-(laidOut.X+40), -(laidOut.Y+30)), b.Pos)
}
