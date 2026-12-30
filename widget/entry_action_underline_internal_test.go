package widget

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// underlineRows captures w and returns, for each row of the filled field's
// underline (two input borders above the bottom border, at its thickest), the
// colour at x in the text area and at x under the field's action item.
func underlineRows(t *testing.T, w bellui.Window, field core.CanvasObject, item core.CanvasObject, rows int) (text, under []color.NRGBA) {
	t.Helper()
	img := w.Canvas().Capture()
	nrgba := image.NewNRGBA(img.Bounds())
	draw.Draw(nrgba, img.Bounds(), img, image.Point{}, draw.Src)
	scale := float32(img.Bounds().Dx()) / w.Canvas().Size().Width
	d := bellui.CurrentApp().Driver()
	fieldPos := d.AbsolutePositionForObject(field)
	itemPos := d.AbsolutePositionForObject(item)
	border := theme.InputBorderSize()
	bottom := fieldPos.Y + field.Size().Height - border // the line ends here
	xText := int((fieldPos.X + 3) * scale)              // inside the box, before the text
	xItem := int((itemPos.X + item.Size().Width/2) * scale)
	for i := 1; i <= rows; i++ {
		y := int(bottom*scale) - i
		text = append(text, nrgba.NRGBAAt(xText, y))
		under = append(under, nrgba.NRGBAAt(xItem, y))
	}
	return text, under
}

// The trailing button of a filled DateEntry, DateTimeEntry, SelectEntry and
// SearchField leaves the underline whole: idle, with the field focused, and
// with the button hovered, focused or pressed. On main its tinted pill was
// drawn over the line (#2024).
func TestEntryActionButton_LeavesTheUnderline(t *testing.T) {
	fields := map[string]func() (core.Widget, *Entry){
		"DateEntry":     func() (core.Widget, *Entry) { e := NewDateEntry(); return e, &e.Entry },
		"DateTimeEntry": func() (core.Widget, *Entry) { e := NewDateTimeEntry(); return e, &e.Entry },
		"SelectEntry":   func() (core.Widget, *Entry) { e := NewSelectEntry([]string{"a"}); return e, &e.Entry },
		"SearchField": func() (core.Widget, *Entry) {
			e := NewSearchField(nil)
			e.SetText("query") // the clear button shows only with text
			return e, &e.Entry
		},
	}
	states := map[string]func(c core.Canvas, field core.Widget, b *entryActionButton){
		"idle":           func(core.Canvas, core.Widget, *entryActionButton) {},
		"field focused":  func(c core.Canvas, f core.Widget, _ *entryActionButton) { c.Focus(f.(event.Focusable)) },
		"button hovered": func(_ core.Canvas, _ core.Widget, b *entryActionButton) { b.HoverIn(&event.HoverEvent{}) },
		"button focused": func(c core.Canvas, _ core.Widget, b *entryActionButton) { c.Focus(b) },
		"button pressed": func(_ core.Canvas, _ core.Widget, b *entryActionButton) {
			b.MouseDown(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: geo.NewPos(b.Size().Width/2, b.Size().Height-2)}, Button: desktop.MouseButtonPrimary})
		},
	}
	for name, build := range fields {
		for state, apply := range states {
			t.Run(name+"/"+state, func(t *testing.T) {
				a := test.NewTempApp(t)
				a.Settings().SetTheme(theme.DefaultTheme())
				field, entry := build()
				w := test.NewTempWindow(t, field)
				w.SetPadded(false)
				// A whole height puts the line on whole pixel rows.
				w.Resize(geo.NewSize(240, float32(math.Ceil(float64(field.MinSize().Height)))))
				b, ok := entry.actionItem.(*entryActionButton)
				require.True(t, ok, "the trailing button is an entryActionButton, not %T", entry.actionItem)
				apply(w.Canvas(), field, b)

				rows := 1
				if state == "field focused" {
					rows = 2 // the focused line is two borders thick
				}
				text, under := underlineRows(t, w, field, b, rows)
				box := theme.DefaultTheme().Color(theme.ColorNameInputBackground, a.Settings().ThemeVariant())
				if state == "idle" {
					// An icon with no container: inside the state layers'
					// circle, left of the icon, the button shows the field's
					// box, as the text area does.
					img := w.Canvas().Capture()
					pos := bellui.CurrentApp().Driver().AbsolutePositionForObject(b)
					circlePos, _ := circleIn(b.Size())
					scale := float32(img.Bounds().Dx()) / w.Canvas().Size().Width
					y := int((pos.Y + b.Size().Height/2) * scale)
					x := int((pos.X + circlePos.X + 3) * scale)
					assert.Equal(t, color.NRGBAModel.Convert(img.At(int(3*scale), y)), color.NRGBAModel.Convert(img.At(x, y)),
						"inside the circle, beside the icon, is the field's box")
				}
				if state == "button hovered" {
					// The hover layer is the circle around the icon: the
					// button's corner, outside it, stays the field's box.
					img := w.Canvas().Capture()
					pos := bellui.CurrentApp().Driver().AbsolutePositionForObject(b)
					scale := float32(img.Bounds().Dx()) / w.Canvas().Size().Width
					y := int((pos.Y + 2) * scale)
					mid := int(field.Size().Width / 2 * scale) // the box, clear of its rounded corners
					assert.Equal(t, color.NRGBAModel.Convert(img.At(mid, y)), color.NRGBAModel.Convert(img.At(int((pos.X+2)*scale), y)),
						"the hovered button's corner is the field's box")
					yMid := int((pos.Y + b.Size().Height/2) * scale)
					assert.Equal(t, color.NRGBAModel.Convert(img.At(mid, y)), color.NRGBAModel.Convert(img.At(int((pos.X+1)*scale), yMid)),
						"left of the circle, the hovered button is the field's box")
				}
				for i := range text {
					assert.NotEqual(t, color.NRGBAModel.Convert(box), text[i], "row %d of the text area is the line, not the box", i)
					assert.Equal(t, text[i], under[i], "row %d of the line under the button", i)
				}
			})
		}
	}
}

// An action item the app supplies stops above the filled field's underline
// too, whatever it draws (#2024). In the outlined style, with no underline, it
// keeps the field's height inside the border.
func TestEntry_ActionItemStopsAboveTheUnderline(t *testing.T) {
	for _, style := range []EntryStyle{EntryStyleFilled, EntryStyleOutlined} {
		test.NewTempApp(t)
		e := NewEntry()
		e.style = style
		item := canvas.NewRectangle(color.NRGBA{R: 0xff, A: 0xff})
		item.SetMinSize(geo.NewSquareSize(30))
		e.actionItem = item
		w := test.NewTempWindow(t, e)
		w.SetPadded(false)
		w.Resize(geo.NewSize(240, float32(math.Ceil(float64(e.MinSize().Height)))))

		border := theme.InputBorderSize()
		bottom := item.Position().Y + item.Size().Height
		if style == EntryStyleFilled {
			assert.Equal(t, e.Size().Height-border*3, bottom, "filled: it ends where the thickest line begins")
			text, under := underlineRows(t, w, e, item, 1)
			assert.Equal(t, text[0], under[0], "filled: the line shows under a red item")
		} else {
			assert.Equal(t, e.Size().Height-border, bottom, "outlined: it ends at the border")
		}
	}
}

// The trailing button keeps what the Button it replaced did for the keyboard
// (#2024): Tab moves from the field to it, and Space presses it, opening the
// DateEntry's calendar.
func TestEntryActionButton_Keyboard(t *testing.T) {
	test.NewTempApp(t)
	e := NewDateEntry()
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(300, 300))
	c := w.Canvas()
	c.Focus(e)
	c.FocusNext()
	require.Equal(t, e.actionItem, c.Focused(), "Tab moves from the field to its button")

	c.Focused().TypedKey(&event.KeyEvent{Name: event.KeySpace})
	_, open := c.Overlays().Top().(*PopUp)
	assert.True(t, open, "Space opens the calendar")
}
