//go:build linux && !android && cgo

package webview

import (
	"testing"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/belluikit/gocef"
	"github.com/stretchr/testify/assert"
)

// The #126 contract: a live page owns plain Tab; an inert host declines the
// capture so it cannot strand keyboard focus (the WCAG 2.1.2 concern).
func TestOffscreenHostAcceptsTab(t *testing.T) {
	test.NewTempApp(t)

	v := New("about:blank")
	h := newOffscreenHost(v)
	assert.False(t, h.AcceptsTab(), "no engine: an ordinary Tab stop")

	// A zero-value Browser is enough for the capture decision — AcceptsTab
	// only checks liveness, and no CEF call is made.
	v.eng.browser = &gocef.Browser{}
	assert.True(t, h.AcceptsTab(), "live page: the host owns plain Tab")
}

// A live page owns Escape, so the Escape-then-Tab way out never arms on the
// host (#423); an inert host leaves Escape its default meaning, so it doesn't
// keep a dialog open.
func TestOffscreenHostHandlesEscape(t *testing.T) {
	test.NewTempApp(t)

	v := New("about:blank")
	var h event.EscapeHandler = newOffscreenHost(v)
	assert.False(t, h.HandlesEscape(), "no engine: Escape belongs to whatever is around the host")

	v.eng.browser = &gocef.Browser{}
	assert.True(t, h.HandlesEscape(), "live page: Escape is the page's")
}

func TestOffscreenHostTabEscape(t *testing.T) {
	assert.True(t, tabEscape(&event.KeyEvent{Name: event.KeyTab, Modifier: event.KeyModifierControl}))
	assert.True(t, tabEscape(&event.KeyEvent{
		Name:     event.KeyTab,
		Modifier: event.KeyModifierControl | event.KeyModifierShift,
	}))
	assert.False(t, tabEscape(&event.KeyEvent{Name: event.KeyTab}), "plain Tab belongs to the page")
	assert.False(t, tabEscape(&event.KeyEvent{Name: event.KeyTab, Modifier: event.KeyModifierShift}),
		"Shift+Tab is backward page traversal, not the exit")
	assert.False(t, tabEscape(&event.KeyEvent{Name: event.KeyA, Modifier: event.KeyModifierControl}))
}

// Ctrl+Tab / Ctrl+Shift+Tab move bellui's focus off the host — the documented
// exit from the page's tab order. The host is deliberately inert here (nil
// browser): the escape must work whether or not a page is alive.
func TestOffscreenHostCtrlTabMovesFocus(t *testing.T) {
	test.NewTempApp(t)

	v := New("about:blank")
	h := newOffscreenHost(v)
	entry := widget.NewEntry()

	w := test.NewTempWindow(t, container.NewVBox(h, entry))
	c := w.Canvas()
	c.Focus(h)
	assert.True(t, h.focused)

	h.KeyDown(&event.KeyEvent{Name: event.KeyTab, Modifier: event.KeyModifierControl})
	assert.Equal(t, entry, c.Focused(), "Ctrl+Tab leaves the page for the next focusable")

	c.Focus(h)
	h.KeyDown(&event.KeyEvent{Name: event.KeyTab, Modifier: event.KeyModifierControl | event.KeyModifierShift})
	assert.Equal(t, entry, c.Focused(), "Ctrl+Shift+Tab exits backwards (wraps to the only other focusable)")
}

// The escape halves never reach the page, and TypedKey ignores everything but
// Tab — with no engine none of these may panic.
func TestOffscreenHostKeyHandlersInert(t *testing.T) {
	test.NewTempApp(t)

	v := New("about:blank")
	h := newOffscreenHost(v)

	h.TypedKey(&event.KeyEvent{Name: event.KeyTab})
	h.TypedKey(&event.KeyEvent{Name: event.KeyA})
	h.KeyDown(&event.KeyEvent{Name: event.KeyTab, Modifier: event.KeyModifierControl})
	h.KeyUp(&event.KeyEvent{Name: event.KeyTab, Modifier: event.KeyModifierControl})
	h.KeyUp(&event.KeyEvent{Name: event.KeyTab})
}

// The Composable methods must be inert without an engine, and the caret-rect
// seam converts CEF's last-character bound into a content-point rectangle.
func TestOffscreenHostComposableInert(t *testing.T) {
	test.NewTempApp(t)

	v := New("about:blank")
	h := newOffscreenHost(v)

	h.Compose(&event.PreeditEvent{Text: "にほ", CursorPos: 2})
	h.ComposeCommit("日本")
	h.ComposeCancel()
	h.TypedRune('😀') // astral: routed to ImeCommitText, nil-guarded

	assert.True(t, h.PreeditCursorRectangle().Size.IsZero(),
		"no composition-range report yet: the rect is the documented zero")

	h.engineImeCompositionRange(gocef.Range{}, []gocef.Rect{{X: 10, Y: 20, Width: 8, Height: 16}})
	pr := h.PreeditCursorRectangle()
	assert.Equal(t, float32(18), pr.Pos.X, "caret sits at the last bound's right edge")
	assert.Equal(t, float32(16), pr.Size.Height)
}

// utf16Units converts rune indices to cef_range_t's UTF-16 code units.
func TestUTF16Units(t *testing.T) {
	assert.Equal(t, 0, utf16Units("にほ", 0))
	assert.Equal(t, 2, utf16Units("にほ", 2), "BMP runes are one unit each")
	assert.Equal(t, 1, utf16Units("に", 5), "past-the-end clamps to the string's units")
	assert.Equal(t, 2, utf16Units("😀", 1), "an astral rune is a surrogate pair")
	assert.Equal(t, 3, utf16Units("😀a", 2))
}

// A press in a live page gives it the keyboard: bellui owns it on this
// backend, and no driver focuses a widget at a click. A host with no engine
// has no page to type into and leaves the focus where it is.
func TestOffscreenHostClickTakesTheKeyboard(t *testing.T) {
	test.NewTempApp(t)

	v := New("")
	h := newOffscreenHost(v)
	entry := widget.NewEntry()
	w := test.NewTempWindow(t, container.NewVBox(entry, h))
	press := &desktop.MouseEvent{Button: desktop.MouseButtonPrimary}

	w.Canvas().Focus(entry)
	h.MouseDown(press)
	assert.True(t, w.Canvas().Focused() == event.Focusable(entry), "no engine: the entry keeps the focus")

	v.eng.browser = &gocef.Browser{}
	defer func() { v.eng.browser = nil }()
	h.MouseDown(press)
	assert.True(t, w.Canvas().Focused() == event.Focusable(h), "a live page takes it")
	assert.True(t, v.HasFocus())
}

// A disabled host gives the page no input (#1279): every handler reads the
// browser through input(), and the host claims neither Tab nor Escape. What
// reaches the page itself is checked by hack/webdisableprobe.
func TestOffscreenHostDisabledTakesNoInput(t *testing.T) {
	test.NewTempApp(t)

	host, v := NewHost("about:blank")
	h := host.impl.(*offscreenHost)
	live := &gocef.Browser{}
	v.eng.browser = live
	assert.Same(t, live, h.input())
	h.cursor = desktop.PointerCursor

	v.inputOff = true // Disable itself calls into the live browser
	assert.True(t, host.Disabled())
	assert.Nil(t, h.input())
	assert.False(t, h.AcceptsTab(), "a disabled page does not keep Tab")
	assert.False(t, h.HandlesEscape(), "a disabled page does not keep Escape")
	assert.Equal(t, desktop.DefaultCursor, h.Cursor(), "the page's cursor goes with its input")
	assert.False(t, h.focusSelf())

	press := &desktop.MouseEvent{Button: desktop.MouseButtonPrimary}
	h.MouseDown(press)
	h.MouseUp(press)
	h.HoverIn(&event.HoverEvent{})
	h.HoverMoved(&event.HoverEvent{})
	h.HoverOut()
	h.Dragged(&event.DragEvent{})
	h.Scrolled(&event.ScrollEvent{})
	h.TypedRune('a')
	h.TypedKey(&event.KeyEvent{Name: event.KeyTab})
	h.KeyDown(&event.KeyEvent{Name: event.KeyA})
	h.KeyUp(&event.KeyEvent{Name: event.KeyA})
	h.Compose(&event.PreeditEvent{Text: "a"})
	h.ComposeCommit("a")
	assert.Zero(t, h.buttonMask)
	assert.False(t, h.composing, "an input method's text does not reach it")
	assert.False(t, h.focused, "a press does not give it the keyboard")

	v.inputOff = false
	assert.Same(t, live, h.input())
	v.eng.browser = nil
}
