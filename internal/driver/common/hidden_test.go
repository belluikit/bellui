package common

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// What an app hides stays attached: a web view on another tab keeps its page.
func TestHiddenStaysAttached(t *testing.T) {
	for name, mk := range map[string]func(h core.CanvasObject) (o core.CanvasObject, hide, show func()){
		"AppTabs": func(h core.CanvasObject) (core.CanvasObject, func(), func()) {
			a := container.NewAppTabs(container.NewTabItem("a", h), container.NewTabItem("b", widget.NewLabel("b")))
			return a, func() { a.SelectIndex(1) }, func() { a.SelectIndex(0) }
		},
		"DocTabs": func(h core.CanvasObject) (core.CanvasObject, func(), func()) {
			a := container.NewDocTabs(container.NewTabItem("a", h), container.NewTabItem("b", widget.NewLabel("b")))
			return a, func() { a.SelectIndex(1) }, func() { a.SelectIndex(0) }
		},
		"Accordion": func(h core.CanvasObject) (core.CanvasObject, func(), func()) {
			a := widget.NewAccordion(widget.NewAccordionItem("a", h))
			a.Open(0)
			return a, func() { a.Close(0) }, func() { a.Open(0) }
		},
		"Hidden parent": func(h core.CanvasObject) (core.CanvasObject, func(), func()) {
			c := container.NewVBox(container.NewVBox(h))
			return container.NewVBox(c), c.Hide, c.Show
		},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			var log []string
			o, hide, show := mk(newHearer(&log))
			c := walkedCanvas(container.NewStack(o))
			treeFrame(c)
			assert.Contains(t, take(&log), "attached")
			hide()
			treeFrame(c)
			treeFrame(c)
			show()
			treeFrame(c)
			assert.Empty(t, take(&log))
		})
	}
}
