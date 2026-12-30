package widget

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/test"
)

// While an Entry has a selection, its selectable is one of the content's
// objects, under the pointer and deeper than the Entry, so a driver hands
// pointer input over the text to it (#1564: a moto g logged
// `tapdown obj=*widget.selectable`). The selectable must pass that input to
// the Entry, which owns the caret: driving its own model moved only the
// anchor the two share and left the Entry's caret behind.

const selHostText = "hello world\nquick brown fox\njumps over the dog\nlazy cat"

// selHostEntry is a multi-line Entry with "hello" selected, as a long-press
// selects it.
func selHostEntry(t *testing.T) *Entry {
	t.Helper()
	test.NewTempApp(t)
	e := NewMultiLineEntry()
	e.SetText(selHostText)
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(300, 200))
	at := geo.NewPos(20, 15)
	e.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: at}})
	e.LongPressed(&event.PointEvent{Position: at})
	e.TouchUp(&mobile.TouchEvent{})
	require.Equal(t, "hello", e.SelectedText())
	require.True(t, e.sel.selecting)
	return e
}

// selRowPoint is a point on row row of the text, x points in, in the
// selectable's coordinates.
func selRowPoint(e *Entry, row int, x float32) geo.Position {
	h := e.textView.MinSize().Height / 4
	return geo.NewPos(x, h*float32(row)+h/2)
}

// The driver picks the selectable, not the Entry, at that point: otherwise
// these tests would test a path no device takes.
func TestEntry_SelectableIsThePointerTargetWhileSelecting(t *testing.T) {
	e := selHostEntry(t)
	c := bellui.CurrentApp().Driver().CanvasForObject(e)
	require.NotNil(t, c)
	abs := bellui.CurrentApp().Driver().AbsolutePositionForObject(e.sel).Add(selRowPoint(e, 3, 15))
	o, _, _ := intdriver.FindObjectAtPositionMatching(abs, func(o core.CanvasObject) bool {
		_, ok := o.(mobile.Touchable)
		return ok
	}, nil, c.Content())
	assert.Same(t, e.sel, o)
}

func TestEntry_LongPressOnItsSelectableSelectsTheNewWord(t *testing.T) {
	e := selHostEntry(t)
	at := selRowPoint(e, 3, 15)
	e.sel.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: at}})
	e.sel.LongPressed(&event.PointEvent{Position: at})
	e.sel.TouchUp(&mobile.TouchEvent{})
	assert.Equal(t, "lazy", e.SelectedText())
}

// A long-press's drag, delivered to the selectable, extends by whole words
// from the pressed word (#1270), and moves the Entry's caret.
func TestEntry_LongPressDragOnItsSelectableExtendsByWords(t *testing.T) {
	e := selHostEntry(t)
	at := selRowPoint(e, 3, 15)
	e.sel.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: at}})
	e.sel.LongPressed(&event.PointEvent{Position: at})
	require.Equal(t, "lazy", e.SelectedText())
	to := selRowPoint(e, 3, 60)
	e.sel.Dragged(&event.DragEvent{PointEvent: event.PointEvent{Position: to}, Dragged: geo.NewDelta(to.X-at.X, 0)})
	e.sel.DragEnd()
	assert.Equal(t, "lazy cat", e.SelectedText())
	assert.Equal(t, 3, e.cursorRow)
	assert.Equal(t, len("lazy cat"), e.cursorColumn)
}

// A mouse click on the selectable, inside an Entry with a selection, puts the
// caret where it landed and clears the selection, as a click on the Entry
// does.
func TestEntry_ClickOnItsSelectableMovesTheCaret(t *testing.T) {
	e := selHostEntry(t)
	at := selRowPoint(e, 2, 15)
	m := &desktop.MouseEvent{PointEvent: event.PointEvent{Position: at}, Button: desktop.MouseButtonPrimary}
	e.sel.MouseDown(m)
	e.sel.MouseUp(m)
	e.sel.Tapped(&event.PointEvent{Position: at})
	assert.Equal(t, "", e.SelectedText())
	assert.Equal(t, 2, e.cursorRow, "the caret moved to the clicked row")
}

// In a scrolled Entry the selectable's coordinates are the content's, which
// differ from the Entry's by the scroll offset: the click lands on the row
// under the pointer, not one the offset away.
func TestEntry_ClickOnItsSelectableInAScrolledEntry(t *testing.T) {
	test.NewTempApp(t)
	e := NewMultiLineEntry()
	lines := make([]string, 30)
	for i := range lines {
		lines[i] = "line words here"
	}
	e.SetText(strings.Join(lines, "\n"))
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(300, 120))
	rowH := e.textView.MinSize().Height / 30
	e.scroller.ScrollToOffset(geo.NewPos(0, rowH*10))
	require.NotZero(t, e.scroller.Offset().Y)

	press := geo.NewPos(20, rowH*12+rowH/2)
	e.sel.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: press}})
	e.sel.LongPressed(&event.PointEvent{Position: press})
	e.sel.TouchUp(&mobile.TouchEvent{})
	require.Equal(t, 12, e.cursorRow, "the long-press selected on the row under the finger")
	require.True(t, e.sel.selecting)

	at := geo.NewPos(20, rowH*14+rowH/2)
	m := &desktop.MouseEvent{PointEvent: event.PointEvent{Position: at}, Button: desktop.MouseButtonPrimary}
	e.sel.MouseDown(m)
	e.sel.MouseUp(m)
	assert.Equal(t, 14, e.cursorRow, "the caret moved to the clicked row")
}

// An Entry that does not scroll lays its content out directly, with no
// scroll around it to count.
func TestEntry_ClickOnItsSelectableInAnUnscrolledEntry(t *testing.T) {
	test.NewTempApp(t)
	e := NewMultiLineEntry()
	e.wrapping = bellui.TextWrapOff
	e.scroll = widget.ScrollNone
	e.SetText(selHostText)
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(300, 200))
	require.True(t, e.contentUnscrolled())

	press := selRowPoint(e, 1, 15)
	e.sel.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: press}})
	e.sel.LongPressed(&event.PointEvent{Position: press})
	e.sel.TouchUp(&mobile.TouchEvent{})
	require.Equal(t, "quick", e.SelectedText())

	at := selRowPoint(e, 3, 15)
	e.sel.MouseDown(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: at}, Button: desktop.MouseButtonPrimary})
	assert.Equal(t, 3, e.cursorRow, "the caret moved to the clicked row")
}

// inEntry agrees with the driver's places of the two objects, taken while
// the selectable is one of the content's objects so the driver knows it: in
// an Entry that scrolls, scrolled or not, and in one that does not.
func TestEntry_SelectableHostPointMatchesTheDriver(t *testing.T) {
	for name, scroll := range map[string]bool{"scrolling": true, "unscrolled": false} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			e := NewMultiLineEntry()
			if !scroll {
				e.wrapping = bellui.TextWrapOff
				e.scroll = widget.ScrollNone
			}
			lines := make([]string, 30)
			for i := range lines {
				lines[i] = "line words here"
			}
			e.SetText(strings.Join(lines, "\n"))
			w := test.NewTempWindow(t, e)
			w.Resize(geo.NewSize(300, 120))
			if scroll {
				e.scroller.ScrollToOffset(geo.NewPos(0, 50))
			}
			hold := geo.NewPos(20, 30)
			e.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: hold}})
			e.LongPressed(&event.PointEvent{Position: hold})
			e.TouchUp(&mobile.TouchEvent{})
			require.True(t, e.sel.selecting)

			d := bellui.CurrentApp().Driver()
			c := d.CanvasForObject(e)
			p := geo.NewPos(17, 13).Add(e.scroller.Offset())
			abs := d.AbsolutePositionForObject(e.sel).Add(p)
			o, _, _ := intdriver.FindObjectAtPositionMatching(abs, func(o core.CanvasObject) bool { return o == e.sel }, nil, c.Content())
			require.True(t, o == core.CanvasObject(e.sel), "the driver must know where the selectable is for this to compare anything")
			want := p.Add(d.AbsolutePositionForObject(e.sel)).Subtract(d.AbsolutePositionForObject(e))
			assert.Equal(t, want, entrySelectionHost{e: e}.inEntry(p))
		})
	}
}
