// Command voswipeprobe checks VoiceOver swipe navigation on iOS (#592): with
// VoiceOver on, a one-finger swipe right must move focus to the next element
// in reading order, and a swipe left to the previous one.
//
// The same seven elements (six labels and a button) are shown in one of
// three containers, picked with the buttons at the top: no layout (where
// #592 was first seen), a VBox, and a two-column grid. Swipe through each
// and listen: VoiceOver should read "Label one" … "Label six", then
// "Seven, button".
//
// Two more screens serve the rest of #592:
//   - Text: a five-line text box holding 30 lines. Move through its lines
//     with VoiceOver and watch whether the ring draws outside the box (#194);
//     select a word, then dismiss the menu that opens with the two-finger
//     scrub (#195).
//   - Table: a 200-row table. Slide one finger quickly across its cells:
//     each cell should be announced, not the empty-space sound (#197).
//
// Build for the device with the trace, which logs the element order handed
// to VoiceOver and every focus change:
//
//	bellui package -os ios --app-id <id> --cert <identity> --tags accessibility,a11ydebug
//
// then read the "a11ydbg" lines from `xcrun devicectl device process launch
// --console`. A swipe that works shows a "focus lost" line for one element
// followed by a "focus focused" line for the next.
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/widget"
)

var words = []string{"one", "two", "three", "four", "five", "six"}

// items builds the seven elements afresh for a container.
func items(mode string) []core.CanvasObject {
	out := make([]core.CanvasObject, 0, len(words)+1)
	for _, w := range words {
		out = append(out, widget.NewLabel("Label "+w))
	}
	out = append(out, widget.NewButton("Seven", func() {
		log.Printf("voswipe: Seven pressed (%s)", mode)
	}))
	return out
}

// noLayout places the elements by hand, two columns in reading order, the
// way the scratch app of #592 placed them.
func noLayout() *bellui.Container {
	objs := items("no layout")
	c := container.NewWithoutLayout(objs...)
	for i, o := range objs {
		o.Resize(o.MinSize().Max(geo.NewSize(160, 0)))
		o.Move(geo.NewPos(float32(20+(i%2)*200), float32(20+(i/2)*60)))
	}
	return c
}

// textScreen holds a five-line text box with 30 lines in it, so lines sit
// partly or wholly outside its viewport (#194), and a one-line field with a
// sentence to select words in (#195).
func textScreen() *bellui.Container {
	var lines []string
	for i := 1; i <= 30; i++ {
		lines = append(lines, fmt.Sprintf("Line %d of the long text", i))
	}
	long := widget.NewMultiLineEntry()
	long.SetText(strings.Join(lines, "\n"))
	long.SetMinRowsVisible(5)
	long.OnChanged = func(string) { log.Print("voswipe: long text changed") }

	short := widget.NewEntry()
	short.SetText("The quick brown fox jumps over the lazy dog")
	short.OnChanged = func(t string) { log.Printf("voswipe: short text now %q", t) }

	return container.NewVBox(
		widget.NewLabel("Long text, five lines shown"), long,
		widget.NewLabel("Short text"), short,
	)
}

// tableScreen is a virtualized 200 x 4 table, the grid VoiceOver explores
// cell by cell (#197).
func tableScreen() *bellui.Container {
	t := widget.NewTable(
		func() (int, int) { return 200, 4 },
		func() core.CanvasObject { return widget.NewLabel("row 000 col 0") },
		func(id widget.TableCellID, o core.CanvasObject) {
			o.(*widget.Label).SetText(fmt.Sprintf("row %d col %d", id.Row+1, id.Col+1))
		},
	)
	t.OnSelected = func(id widget.TableCellID) {
		log.Printf("voswipe: table cell row %d col %d selected", id.Row+1, id.Col+1)
	}
	return container.NewStack(t)
}

func main() {
	a := app.NewWithID("io.bellui.voswipeprobe")
	w := a.NewWindow("VoiceOver swipe probe (#592)")

	title := widget.NewLabel("")
	body := container.NewStack()
	show := func(mode string, c *bellui.Container) {
		title.SetText("Layout: " + mode)
		body.Objects = []core.CanvasObject{c}
		body.Refresh()
		log.Printf("voswipe: showing %s", mode)
	}

	modes := container.NewHBox(
		widget.NewButton("No layout", func() { show("no layout", noLayout()) }),
		widget.NewButton("VBox", func() { show("VBox", container.NewVBox(items("VBox")...)) }),
		widget.NewButton("Grid", func() {
			show("grid", container.New(layout.NewGridLayout(2), items("grid")...))
		}),
		widget.NewButton("Text", func() { show("text", textScreen()) }),
		widget.NewButton("Table", func() { show("table", tableScreen()) }),
	)
	show("no layout", noLayout())

	w.SetContent(container.NewBorder(container.NewVBox(modes, title), nil, nil, nil, body))
	w.Resize(geo.NewSize(600, 600))
	log.Printf("voswipe: ready, %d elements per layout", len(words)+1)
	bellui.ShowAndRun(w)
}
