package dialog

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

// newButtonRow holds a dialog's buttons. Side by side they take equal cells,
// as the grid this replaces did; when the dialog is narrower than that row
// they stack (#1895).
func newButtonRow(buttons ...core.CanvasObject) *bellui.Container {
	return container.New(&buttonRowLayout{}, buttons...)
}

// buttonRowLayout lays buttons out in one row of equal cells, the widest
// button's width each, when the width it is given holds that row. Given less,
// it stacks them as Material 3's dialogs do: each button the full width, the
// last one, the confirming action, on top. A button never shrinks below its
// label, so a row wider than the dialog used to run past both of its edges.
//
// Its minimum width is always the row's, so a dialog asks for room for the
// row and goes back to it when its window widens again. Its minimum height is
// the stack's once it was last laid out narrower than the row: the height for
// the width it has, as a wrapping label's is.
type buttonRowLayout struct {
	width float32 // the width of the last Layout; 0 before the first
}

func visibleButtons(objects []core.CanvasObject) []core.CanvasObject {
	visible := make([]core.CanvasObject, 0, len(objects))
	for _, o := range objects {
		if o.Visible() {
			visible = append(visible, o)
		}
	}
	return visible
}

// cell is the size of the largest button.
func cell(buttons []core.CanvasObject) geo.Size {
	var c geo.Size
	for _, b := range buttons {
		c = c.Max(b.MinSize())
	}
	return c
}

func rowSize(buttons []core.CanvasObject) geo.Size {
	if len(buttons) == 0 {
		return geo.Size{}
	}
	c := cell(buttons)
	n := float32(len(buttons))
	return geo.NewSize(c.Width*n+theme.Padding()*(n-1), c.Height)
}

func stackHeight(buttons []core.CanvasObject) float32 {
	h := float32(0)
	for _, b := range buttons {
		h += b.MinSize().Height
	}
	if len(buttons) > 1 {
		h += theme.Padding() * float32(len(buttons)-1)
	}
	return h
}

// stacks reports whether buttons stack at width. The tolerance absorbs float
// rounding in the width a parent works out; a row that much too wide is not
// visible.
func stacks(buttons []core.CanvasObject, width float32) bool {
	return len(buttons) > 1 && width < rowSize(buttons).Width-0.01
}

// sizeFor is the size the buttons need at width: the row's, or the stack's
// when the row does not fit. Its width is never more than width, unless one
// button alone is wider.
func (l *buttonRowLayout) sizeFor(objects []core.CanvasObject, width float32) geo.Size {
	buttons := visibleButtons(objects)
	row := rowSize(buttons)
	if !stacks(buttons, width) {
		return row
	}
	return geo.NewSize(geo.Max(width, cell(buttons).Width), stackHeight(buttons))
}

func (l *buttonRowLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	l.width = size.Width
	buttons := visibleButtons(objects)
	if len(buttons) == 0 {
		return
	}
	pad := theme.Padding()

	if stacks(buttons, size.Width) {
		// the last button, the confirming action, on top; the same in either
		// direction, since each spans the width
		y := float32(0)
		for i := len(buttons) - 1; i >= 0; i-- {
			b := buttons[i]
			h := b.MinSize().Height
			b.Move(geo.NewPos(0, y))
			b.Resize(geo.NewSize(size.Width, h))
			y += h + pad
		}
		return
	}

	n := float32(len(buttons))
	w := (size.Width - pad*(n-1)) / n
	for i, b := range buttons {
		b.Move(geo.NewPos(float32(i)*(w+pad), 0))
		b.Resize(geo.NewSize(w, size.Height))
	}
	if lang.IsRTLDirection() {
		layout.MirrorChildren(objects, size.Width)
	}
}

func (l *buttonRowLayout) MinSize(objects []core.CanvasObject) geo.Size {
	buttons := visibleButtons(objects)
	row := rowSize(buttons)
	if l.width > 0 && stacks(buttons, l.width) {
		return geo.NewSize(row.Width, stackHeight(buttons))
	}
	return row
}

func (l *buttonRowLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	return l.sizeFor(objects, width).Height
}

// buttonsSize is the size the dialog gives its button container when avail
// is the width inside its padding: a button row gets the row's width or, when
// that is wider, avail, and the height for that width. Anything else gets its
// minimum size, and so does a row when avail is not above 0: a renderer lays
// its content out once before it is sized (an InnerWindow at 0×0), and that
// pass is no width to stack for. Stacked by it, the row reported the stack's
// height to everything that measured the dialog before it was shown.
func buttonsSize(buttons core.CanvasObject, avail float32) geo.Size {
	min := buttons.MinSize()
	if avail <= 0 {
		return min
	}
	if c, ok := buttons.(*bellui.Container); ok {
		if l, ok := c.Layout().(*buttonRowLayout); ok {
			return l.sizeFor(kids.Of(c), geo.Min(min.Width, avail))
		}
	}
	return min
}
