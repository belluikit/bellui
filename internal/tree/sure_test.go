package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// wrapper has the node of the label it points at.
type wrapper struct{ *widget.Label }

// An object whose children are the ones it had looks at none of them again, if each
// was in its place and stays so (#2179). These are what moves one all the same.
func TestSync_FindsAChildThatMovedInAnUnchangedList(t *testing.T) {
	test.NewTempApp(t)
	settled := func(held ...core.CanvasObject) *holder {
		h := &holder{held: held}
		h.ExtendBaseWidget(h)
		h.Refresh()
		for range 3 { // it is sure of them by then
			tree.Mark(h)
			tree.Flush()
		}
		return h
	}

	t.Run("taken by another and given back", func(t *testing.T) {
		child, next := canvas.NewText("", nil), canvas.NewText("", nil)
		h := settled(child, next)
		other := container.NewStack(child)
		tree.Flush()
		assert.Same(t, other, tree.Parent(child))
		for range 2 { // not sure of it yet the first time
			other.SetObjects()
			tree.Mark(h)
			tree.Flush()
			assert.Same(t, h, tree.Parent(child))
			other.SetObjects(child)
			tree.Flush()
			assert.Same(t, other, tree.Parent(child))
		}
	})

	t.Run("taken by what is on a canvas", func(t *testing.T) {
		child := canvas.NewText("", nil)
		h := settled(child)
		w := test.NewTempWindow(t, container.NewStack(child))
		test.Frame(w.Canvas())
		for range 3 {
			tree.Mark(h)
			tree.Flush()
		}
		assert.Same(t, w.Content(), tree.Parent(child), "the one on a canvas keeps it")
	})

	t.Run("taken by what is on a canvas, from what stays attached off it", func(t *testing.T) {
		child := canvas.NewText("", nil)
		h := settled(child)
		tree.Pin(h, true)
		defer tree.Pin(h, false)
		top := container.NewStack(child)
		w := test.NewTempWindow(t, top)
		test.Frame(w.Canvas())
		for range 3 {
			tree.Mark(h)
			tree.Flush()
		}
		assert.Same(t, top, tree.Parent(child))
		top.SetObjects()
		tree.Mark(h)
		tree.Flush()
		assert.Same(t, h, tree.Parent(child))
	})

	t.Run("another widget in the same struct", func(t *testing.T) {
		wrap := &wrapper{widget.NewLabel("one")}
		h := settled(wrap)
		wrap.Label = widget.NewLabel("two")
		tree.Mark(h)
		tree.Flush()
		assert.Same(t, h, tree.Parent(wrap.Label))
	})

	t.Run("moved out and in again", func(t *testing.T) {
		child := canvas.NewText("", nil)
		h := settled(child)
		h.held = nil
		tree.Mark(h)
		tree.Flush()
		assert.Nil(t, tree.Parent(child))
		h.held = []core.CanvasObject{child}
		tree.Mark(h)
		tree.Flush()
		assert.Same(t, h, tree.Parent(child))
	})
}
