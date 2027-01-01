//go:build !no_glfw && !mobile

package glfw

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/widget"
)

// A Space that opens a field is not typed into it, and a letter is (#1924).
func TestWindow_SpaceThatMovesTheFocus(t *testing.T) {
	if onLoop(t, TestWindow_SpaceThatMovesTheFocus) {
		return
	}
	for name, tt := range map[string]struct {
		opener func(open func()) core.CanvasObject
		key    event.KeyName
		char   rune
		want   string
	}{
		"button": {func(open func()) core.CanvasObject { return widget.NewButton("b", open) }, event.KeySpace, ' ', ""},
		"list row": {func(open func()) core.CanvasObject {
			l := widget.NewList(func() int { return 3 }, func() core.CanvasObject { return widget.NewLabel("r") }, func(int, core.CanvasObject) {})
			l.SetOnSelected(func(int) { open() })
			return l
		}, event.KeySpace, ' ', ""},
		"key down": {func(open func()) core.CanvasObject { return &spaceOpener{down: open} }, event.KeySpace, ' ', ""},
		"letter":   {func(open func()) core.CanvasObject { return &spaceOpener{typed: open} }, event.KeyK, 'k', "k"},
	} {
		runOnLoop(t, name, func(t *testing.T) {
			entry := widget.NewEntry()
			var w *window
			opener := tt.opener(func() { w.canvas.Focus(entry) })
			w = keyWindow(opener, entry)
			send := func(a action) {
				w.processKeyPressed(tt.key, tt.key, 0, a, 0)
				if a != release {
					w.processCharInput(tt.char)
				}
			}

			w.canvas.Focus(opener.(event.Focusable))
			send(press)
			assert.Equal(t, event.Focusable(entry), w.canvas.Focused())
			assert.Equal(t, tt.want, entry.Text())
			if tt.want != "" {
				return
			}
			send(repeat)
			assert.Empty(t, entry.Text(), "nor while the key is held")
			send(release)
			w.processCharInput(' ')
			assert.Equal(t, " ", entry.Text(), "a space that comes without its key is typed")
			send(press)
			assert.Equal(t, "  ", entry.Text(), "and so is the next Space")

			entry.SetText("")
			w.canvas.Focus(opener.(event.Focusable))
			if l, ok := opener.(*widget.List); ok {
				l.UnselectAll()
			}
			send(press)
			w.processFocused(false) // the release goes to another window
			w.processFocused(true)
			w.canvas.Focus(entry)
			w.processCharInput(' ')
			assert.Equal(t, " ", entry.Text())
		})
	}

	// Without a focused widget the canvas gets the key, and can open a field too.
	entry := widget.NewEntry()
	w := keyWindow(entry)
	w.canvas.SetOnTypedKey(func(*event.KeyEvent) { w.canvas.Focus(entry) })
	w.processKeyPressed(event.KeySpace, event.KeySpace, 0, press, 0)
	w.processCharInput(' ')
	assert.Equal(t, event.Focusable(entry), w.canvas.Focused())
	assert.Empty(t, entry.Text())
}

type spaceOpener struct {
	widget.BaseWidget
	down, typed func()
}

func (s *spaceOpener) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(widget.NewLabel("x"))
}
func (s *spaceOpener) FocusGained()   {}
func (s *spaceOpener) FocusLost()     {}
func (s *spaceOpener) TypedRune(rune) {}
func (s *spaceOpener) TypedKey(*event.KeyEvent) {
	if s.typed != nil {
		s.typed()
	}
}

func (s *spaceOpener) KeyDown(*event.KeyEvent) {
	if s.down != nil {
		s.down()
	}
}
func (s *spaceOpener) KeyUp(*event.KeyEvent) {}
