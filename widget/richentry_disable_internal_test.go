package widget

import (
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// A disabled RichEntry is visible but inert (#1216): its text is dimmed, it
// takes no tap, drag, key, shortcut (Copy included), composition or focus, and
// Enable gives all of that back.
func TestRichEntry_Disable(t *testing.T) {
	test.NewTempApp(t)
	cb := bellui.CurrentApp().Clipboard()

	e := NewRichEntry()
	e.SetSegments([]RichTextSegment{
		&TextSegment{Style: RichTextStyle{Inline: true, ColorName: theme.ColorNamePrimary}, Text: "hello"},
		&TextSegment{Style: RichTextStyleInline, Text: " world\nsecond line"},
	})
	changes := 0
	e.onChanged = func() { changes++ }

	// Disable before the first draw: no window, no renderer.
	e.Disable()
	require.True(t, e.Disabled())

	before, after := NewEntry(), NewEntry()
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewVBoxLayout(), before, e, after))
	w.Resize(geo.NewSize(400, 300))
	c := w.Canvas()
	r := cache.Renderer(e).(*richEntryRenderer)

	assertLook := func(disabled bool) {
		t.Helper()
		th, v := e.Theme(), bellui.CurrentApp().Settings().ThemeVariant()
		want := []bellui.ThemeColorName{theme.ColorNamePrimary, RichTextStyleInline.ColorName}
		border := th.Color(theme.ColorNameInputBorder, v)
		if disabled {
			want = []bellui.ThemeColorName{theme.ColorNameDisabled, theme.ColorNameDisabled}
			border = th.Color(theme.ColorNameDisabled, v)
		}
		// Read the colours off the text the provider's cached renderer draws, not
		// off the segments it is handed: its rows point at the segments it laid
		// out, which a stale row model would keep undimmed.
		texts := renderedTexts(&e.provider)
		require.NotEmpty(t, texts, "the provider drew no text, so the check would prove nothing")
		for _, txt := range texts {
			name := want[1]
			if txt.Text() == "hello" {
				name = want[0]
			}
			assert.Equal(t, th.Color(name, v), txt.Color(), "colour of %q", txt.Text())
		}
		assert.Equal(t, border, r.border.StrokeColor(), "border colour")
		// The document keeps its own colours: only the drawn copies are dimmed.
		assert.Equal(t, theme.ColorNamePrimary, e.doc.segments()[0].(*TextSegment).Style.ColorName)
	}
	assertLook(true)

	// A position on the text, in canvas coordinates.
	abs := bellui.CurrentApp().Driver().AbsolutePositionForObject(e)
	onText := abs.AddXY(30, e.Size().Height/4)

	// A selection made while enabled, to test that Copy refuses it.
	e.Enable()
	e.selectAll()
	require.NotEmpty(t, e.SelectedText())
	e.Disable()
	assert.Empty(t, e.SelectedText(), "a disabled editor reports no selection")
	assert.False(t, e.sel.selecting, "the selection is drawn while disabled")
	e.anchor, e.caret, e.selecting = 0, 0, false

	t.Run("pointer", func(t *testing.T) {
		// The real hit object is the embedded selectable, which forwards to the
		// editor; a mouse press on it used to grab the focus, which the focus
		// manager grants a disabled widget that has SelectedText.
		e.sel.MouseDown(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: geo.NewPos(30, 10)}, Button: desktop.MouseButtonPrimary})
		assert.Nil(t, c.Focused(), "a click focused the disabled editor")

		test.TapCanvas(c, onText)
		test.DoubleTap(e.sel)
		test.LongPress(e.sel)
		test.TapSecondary(e.sel)
		test.Drag(c, onText, 60, 0)
		assert.Nil(t, c.Focused(), "a gesture focused the disabled editor")
		assert.Equal(t, 0, e.caret, "a gesture moved the caret")
		assert.False(t, e.selecting, "a gesture selected text")
		assert.Nil(t, c.Overlays().Top(), "a gesture opened the context menu")

		// RichEntry does not scroll its own content: a scroll over it reaches
		// whatever scrollable is behind it, so there is nothing of the editor's
		// to refuse. Send one anyway to show it changes nothing here.
		test.Scroll(c, onText, 0, 20)
		assert.Equal(t, 0, e.caret)
	})

	t.Run("keys", func(t *testing.T) {
		cb.SetContent("pasted")
		e.TypedRune('x')
		e.TypedKey(&event.KeyEvent{Name: event.KeyBackspace})
		e.TypedKey(&event.KeyEvent{Name: event.KeyReturn})
		e.KeyDown(&event.KeyEvent{Name: desktop.KeyShiftLeft})
		e.TypedKey(&event.KeyEvent{Name: event.KeyRight})
		e.TypedShortcut(&bellui.ShortcutPaste{Clipboard: cb})
		e.TypedShortcut(&bellui.ShortcutCut{Clipboard: cb})
		e.TypedShortcut(&bellui.ShortcutSelectAll{})
		e.TypedShortcut(&bellui.ShortcutCopy{Clipboard: cb})
		e.Compose(&event.PreeditEvent{Text: "ka", CursorPos: 2})
		e.ComposeCommit("か")
		e.ReplaceAccessibleSelection("ax")
		e.SetAccessibleSelection(0, 3)
		e.PerformAccessibleAction("undo")

		assert.Equal(t, "hello world\nsecond line", e.String(), "input edited the disabled editor")
		assert.Equal(t, 0, changes, "OnChanged fired while disabled")
		assert.Equal(t, 0, e.caret, "a key moved the caret")
		assert.False(t, e.selecting, "a key selected text")
		assert.False(t, e.composing, "the disabled editor took a composition")
		assert.Equal(t, "pasted", cb.Content(), "Copy or Cut reached the clipboard")
		assert.Empty(t, e.AccessibleActions(), "a disabled editor offers accessible edits")
	})

	t.Run("focus", func(t *testing.T) {
		c.Focus(before)
		c.FocusNext()
		assert.Equal(t, after, c.Focused(), "Tab did not skip the disabled editor")

		e.Enable()
		c.Focus(e)
		require.Equal(t, e, c.Focused())
		e.Compose(&event.PreeditEvent{Text: "ka", CursorPos: 2})
		require.True(t, e.composing)
		e.Disable()
		assert.Nil(t, c.Focused(), "Disable left the focus on the editor")
		assert.False(t, e.composing, "Disable left a composition in progress")
		assert.Equal(t, "hello world\nsecond line", e.String(), "the cancelled composition was committed")
	})

	t.Run("enable", func(t *testing.T) {
		e.Enable()
		tree.CatchUpAll()
		assertLook(false)

		c.Focus(e)
		require.Equal(t, e, c.Focused(), "an enabled editor takes the focus")
		e.caret, e.anchor = 0, 0
		e.TypedRune('x')
		assert.Equal(t, "xhello world\nsecond line", e.String())
		assert.Equal(t, 1, changes, "typing in the enabled editor fires OnChanged")

		// Disable after the first draw dims it again.
		e.Disable()
		assertLook(true)
	})
}

// renderedTexts walks a widget's cached renderers and returns the text objects
// they draw.
func renderedTexts(o core.CanvasObject) []*canvas.Text {
	var out []*canvas.Text
	var walk func(core.CanvasObject)
	walk = func(o core.CanvasObject) {
		switch x := o.(type) {
		case *canvas.Text:
			if x.Visible() && strings.TrimSpace(x.Text()) != "" {
				out = append(out, x)
			}
		case *bellui.Container:
			for _, c := range x.Objects() {
				walk(c)
			}
		case core.Widget:
			for _, c := range cache.Renderer(x).Objects() {
				walk(c)
			}
		}
	}
	walk(o)
	return out
}

// A disabled editor lays out dimmed copies of its segments. With wrapping on,
// its row model is built from those copies, keyed by identity, and must match
// the enabled one row for row (#1216).
func TestRichEntry_DisableKeepsWrapRows(t *testing.T) {
	test.NewTempApp(t)

	e := NewRichEntry()
	e.wrapping = bellui.TextWrapWord
	e.SetSegments([]RichTextSegment{
		&TextSegment{Style: RichTextStyleInline, Text: "a long first run that wraps "},
		&TextSegment{Style: RichTextStyle{Inline: true, TextStyle: bellui.TextStyle{Bold: true}}, Text: "and a bold second run that wraps too"},
	})
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(140, 300))

	enabled := append([]richRow(nil), e.doc.activeRowModel()...)
	require.Greater(t, len(enabled), 2, "the text did not wrap, so the check would prove nothing")

	e.Disable()
	assert.Equal(t, enabled, e.doc.activeRowModel(), "the disabled row model differs")
	e.Enable()
	assert.Equal(t, enabled, e.doc.activeRowModel())
}

// A disabled RichEntry draws its images, block and inline, at the disabled
// look's 38% opacity, and Enable draws them opaque again (#1232). The paint walk
// leaves a RichEntry alone (core.DisabledLook), so nothing else dims them.
func TestRichEntry_DisableDimsImages(t *testing.T) {
	test.NewTempApp(t)

	e := NewRichEntry()
	e.SetSegments([]RichTextSegment{
		&TextSegment{Style: RichTextStyleInline, Text: "before "},
		&ImageSegment{Resource: theme.HomeIcon(), InlineImage: true},
		&TextSegment{Style: RichTextStyleParagraph, Text: " after"},
		&ImageSegment{Resource: theme.InfoIcon()},
		&TextSegment{Style: RichTextStyleInline, Text: "last line"},
	})
	// Disable before the first draw, so the visuals are built dimmed.
	e.Disable()
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(400, 300))

	assertImages := func(want float64) {
		t.Helper()
		// Read the images off the provider's cached renderers: the visuals it
		// draws, not the segments it is handed.
		imgs := renderedImages(&e.provider)
		require.Len(t, imgs, 2, "the provider did not draw both images, so the check would prove nothing")
		for _, img := range imgs {
			assert.InDelta(t, want, img.Translucency(), 1e-9, "translucency of %v", img.Resource())
		}
	}
	dimmed := 1 - disabledImageOpacity
	assertImages(dimmed)

	e.Enable()
	assertImages(0)

	// Disable after the first draw updates the visuals already built.
	e.Disable()
	assertImages(dimmed)

	e.Enable()
	assertImages(0)
}

// renderedImages walks a widget's cached renderers and returns the image
// objects they draw.
func renderedImages(o core.CanvasObject) []*canvas.Image {
	var out []*canvas.Image
	var walk func(core.CanvasObject)
	walk = func(o core.CanvasObject) {
		switch x := o.(type) {
		case *canvas.Image:
			if x.Visible() {
				out = append(out, x)
			}
		case *bellui.Container:
			for _, c := range x.Objects() {
				walk(c)
			}
		case core.Widget:
			for _, c := range cache.Renderer(x).Objects() {
				walk(c)
			}
		}
	}
	walk(o)
	return out
}
