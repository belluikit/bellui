package dialog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// shownConfirm shows a confirm dialog with two long button labels, the shape
// DaySong's owner reported (#1895), in a window width wide.
func shownConfirm(t *testing.T, width float32, dir bellui.Direction) (*ConfirmDialog, bellui.Window) {
	t.Helper()
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(width, 640))

	d := NewCustomConfirm("Party", "Play this from the next song", "Keep the current song playing",
		widget.NewLabel("Play now?"), nil, w)
	d.SetDirection(dir)
	d.Show()
	return d, w
}

// bounds is obj's rectangle in the dialog body's coordinates.
func bounds(d *dialog, obj core.CanvasObject) (geo.Position, geo.Size) {
	row := d.body.Objects()[3]
	return row.Position().Add(obj.Position()), obj.Size()
}

// assertInsideBody checks that each button lies within the dialog's frame,
// and the frame within the window.
func assertInsideBody(t *testing.T, d *dialog, w bellui.Window, buttons ...core.CanvasObject) {
	t.Helper()
	body := d.body.Size()
	for _, b := range buttons {
		pos, size := bounds(d, b)
		assert.GreaterOrEqual(t, pos.X, float32(0), "%q starts inside the dialog", b.(*widget.Button).Text())
		assert.LessOrEqual(t, pos.X+size.Width, body.Width, "%q ends inside the dialog", b.(*widget.Button).Text())
		assert.GreaterOrEqual(t, pos.Y, float32(0))
		assert.LessOrEqual(t, pos.Y+size.Height, body.Height, "%q ends above the dialog's bottom", b.(*widget.Button).Text())
	}
	frame := d.win.Content()
	assert.GreaterOrEqual(t, frame.Position().X, float32(0), "the dialog starts inside the window")
	assert.LessOrEqual(t, frame.Position().X+frame.Size().Width, w.Canvas().Size().Width, "the dialog ends inside the window")
}

// At a phone's width the two buttons do not fit side by side: they stack,
// each the dialog's width, the confirming one on top, and the content sits
// above them (#1895).
func TestDialog_ButtonsStackWhenNarrow(t *testing.T) {
	for _, dir := range []bellui.Direction{bellui.DirectionLTR, bellui.DirectionRTL} {
		t.Run(map[bellui.Direction]string{bellui.DirectionLTR: "ltr", bellui.DirectionRTL: "rtl"}[dir], func(t *testing.T) {
			d, w := shownConfirm(t, 360, dir)
			row := rowSize(visibleButtons(d.body.Objects()[3].(*bellui.Container).Objects()))
			require.Greater(t, row.Width, d.body.Size().Width-padWidth, "the row is wider than the dialog, or this tests nothing")

			assertInsideBody(t, d.dialog, w, d.dismiss, d.confirm)

			cPos, cSize := bounds(d.dialog, d.confirm)
			dPos, dSize := bounds(d.dialog, d.dismiss)
			assert.Less(t, cPos.Y+cSize.Height, dPos.Y+0.5, "confirm above dismiss, in either direction")
			assert.Equal(t, cPos.X, dPos.X)
			assert.Equal(t, cSize.Width, dSize.Width)
			assert.InDelta(t, d.body.Size().Width-padWidth, cSize.Width, 0.01, "each spans the dialog inside its padding")

			content := d.body.Objects()[2]
			assert.LessOrEqual(t, content.Position().Y+content.Size().Height, cPos.Y, "the content ends above the buttons")
			assert.GreaterOrEqual(t, content.Size().Height, content.MinSize().Height, "and keeps its height")
		})
	}
}

// Where the row fits, the buttons stay side by side as before: equal cells,
// dismiss leading.
func TestDialog_ButtonsRowWhenWide(t *testing.T) {
	d, w := shownConfirm(t, 900, bellui.DirectionLTR)
	assertInsideBody(t, d.dialog, w, d.dismiss, d.confirm)

	cPos, cSize := bounds(d.dialog, d.confirm)
	dPos, dSize := bounds(d.dialog, d.dismiss)
	assert.Equal(t, cPos.Y, dPos.Y, "one row")
	assert.Equal(t, cSize.Width, dSize.Width, "equal cells")
	assert.Less(t, dPos.X, cPos.X, "dismiss leading")
}

func TestDialog_ButtonsRowMirroredRTL(t *testing.T) {
	d, _ := shownConfirm(t, 900, bellui.DirectionRTL)
	cPos, _ := bounds(d.dialog, d.confirm)
	dPos, _ := bounds(d.dialog, d.dismiss)
	assert.Equal(t, cPos.Y, dPos.Y, "one row")
	assert.Less(t, cPos.X, dPos.X, "dismiss leading, at the right")
}

// A window that widens again puts the row back, at the row's height: the
// dialog asks for the row's width throughout, so it never stays narrow.
func TestDialog_ButtonsUnstackWhenWidened(t *testing.T) {
	d, w := shownConfirm(t, 900, bellui.DirectionLTR)
	wide := d.body.Size()

	w.Resize(geo.NewSize(360, 640))
	d.Refresh() // a driver measures again in its next frame
	_, cSize := bounds(d.dialog, d.confirm)
	require.InDelta(t, d.body.Size().Width-padWidth, cSize.Width, 0.01, "stacked at 360")
	require.Greater(t, d.body.Size().Height, wide.Height, "and taller")

	w.Resize(geo.NewSize(900, 640))
	d.Refresh()
	cPos, _ := bounds(d.dialog, d.confirm)
	dPos, _ := bounds(d.dialog, d.dismiss)
	assert.Equal(t, cPos.Y, dPos.Y, "one row again")
	assert.Equal(t, wide, d.body.Size(), "at the size it had")
}

// SetButtons rows stack the same way, the last button on top.
func TestCustomDialog_SetButtonsStack(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(360, 640))

	a := widget.NewButton("The first of three buttons", nil)
	b := widget.NewButton("The second of three buttons", nil)
	c := widget.NewButton("The third of three buttons", nil)
	d := NewCustomWithoutButtons("Three", widget.NewLabel("content"), w)
	d.SetButtons([]core.CanvasObject{a, b, c})
	d.Show()

	assertInsideBody(t, d.dialog, w, a, b, c)
	aPos, _ := bounds(d.dialog, a)
	bPos, _ := bounds(d.dialog, b)
	cPos, _ := bounds(d.dialog, c)
	assert.Less(t, cPos.Y, bPos.Y)
	assert.Less(t, bPos.Y, aPos.Y)
}

// A layout before the dialog has a size, as an InnerWindow's first one at
// 0×0, does not stack: measured before it is shown, a dialog reports the
// row's height.
func TestDialog_UnsizedLayoutDoesNotStack(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(900, 640))
	d := NewCustomConfirm("Party", "Play this from the next song", "Keep the current song playing",
		widget.NewLabel("Play now?"), nil, w)
	row := d.body.Objects()[3].(*bellui.Container)

	d.body.Resize(geo.NewSize(-16, -32))
	assert.Equal(t, rowSize(visibleButtons(row.Objects())).Height, row.MinSize().Height)
}

// A dialog made while its window was wide and shown after the window
// narrowed, as a phone turned upright between the two, is shown stacked at
// the stack's height.
func TestDialog_ButtonsStackWhenNarrowedBeforeShow(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel("app"))
	w.Resize(geo.NewSize(900, 640))
	d := NewCustomConfirm("Party", "Play this from the next song", "Keep the current song playing",
		widget.NewLabel("Play now?"), nil, w)

	w.Resize(geo.NewSize(360, 640))
	d.Show()

	assertInsideBody(t, d.dialog, w, d.dismiss, d.confirm)
	cPos, cSize := bounds(d.dialog, d.confirm)
	require.InDelta(t, d.body.Size().Width-padWidth, cSize.Width, 0.01, "stacked")
	content := d.body.Objects()[2]
	assert.LessOrEqual(t, content.Position().Y+content.Size().Height, cPos.Y, "the content ends above the buttons")
	assert.GreaterOrEqual(t, content.Size().Height, content.MinSize().Height, "and keeps its height")
}

// One layout at a new width places the content above the buttons as they are
// now, not as the last layout left them.
func TestDialog_ContentEndsAboveButtonsInOneLayout(t *testing.T) {
	d, _ := shownConfirm(t, 900, bellui.DirectionLTR)
	h := d.body.Size().Height

	d.body.Resize(geo.NewSize(330, h+20)) // taller, so the content has room, but not by a stack
	cPos, cSize := bounds(d.dialog, d.confirm)
	require.InDelta(t, 330-padWidth, cSize.Width, 0.01, "stacked")
	content := d.body.Objects()[2]
	assert.LessOrEqual(t, content.Position().Y+content.Size().Height, cPos.Y, "the content ends above the buttons")
}
