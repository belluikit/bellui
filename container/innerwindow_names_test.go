package container

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// The buttons of an inner window's title bar are icons, and had no name (#2286).
func TestInnerWindow_ItsButtonsAreNamed(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	w := NewInnerWindow("Notes", widget.NewLabel("text"))
	w.SetIcon(theme.InfoIcon())
	win := test.NewTempWindow(t, w)
	names := func() []string {
		test.Frame(win.Canvas())
		r := cache.Renderer(w).(*innerWindowRenderer)
		var got []string
		for _, b := range append(append([]*borderButton{}, r.buttons...), r.icon) {
			n, ok := core.SnapshotAccessible(b.b)
			assert.True(t, ok)
			assert.Equal(t, core.RoleButton, n.Role)
			got = append(got, n.Label)
		}
		return got
	}
	assert.Equal(t, []string{"Close", "Minimize", "Maximize", "Window icon"}, names())
	w.SetMaximized(true)
	assert.Equal(t, []string{"Close", "Minimize", "Restore", "Window icon"}, names())
	w.SetMaximized(false)
	assert.Equal(t, "Maximize", names()[2])

	lang.SetLocaleForTests(t, "de-DE")
	german := NewInnerWindow("Notizen", widget.NewLabel("Text"))
	german.SetMaximized(true)
	win.SetContent(german)
	w = german
	assert.Equal(t, []string{"Schließen", "Minimieren", "Wiederherstellen", "Fenstersymbol"}, names())
}
