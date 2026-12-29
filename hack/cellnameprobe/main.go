// Command cellnameprobe checks what a mobile screen reader reads for the cells
// and rows of bellui's collections (#1965, #1957). Touched with VoiceOver or
// TalkBack, a cell or row must read its text, and "selected" when it is; a
// double-tap must select it; a swipe must read each text once; and a button
// or checkbox inside a cell must still be reached and used on its own.
//
// One screen at a time, picked with the tabs at the top:
//   - Table: 5 rows by 3 columns, "r<row>c<col>". The third column holds an
//     "Open" button and a "Done" checkbox instead.
//   - List: five rows, "item <n>".
//   - Grid: a GridWrap of four tiles, "tile <n>".
//   - Tree: "Fruit" with "Apple" and "Pear" under it.
//
// Each selection, tap and toggle is logged, so a run shows what a double-tap
// reached:
//
//	cellnameprobe selected=table row=1 col=0
//	cellnameprobe tapped=open row=2
//	cellnameprobe checked=done row=2 value=true
//
// Build with the accessibility tags; on iOS add a11ydebug to log the element
// list handed to VoiceOver ("a11ydbg" lines):
//
//	bellui package -os ios --app-id <id> --tags accessibility,a11ydebug
//	bellui package --target android/arm64 --app-id <id> --tags accessibility
//
// On Android, `uiautomator dump` lists the same elements (content-desc).
package main

import (
	"fmt"
	"log"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

func main() {
	a := app.NewWithID("io.bellui.cellnameprobe")
	w := a.NewWindow("cellnameprobe (#1965)")

	tabs := container.NewAppTabs(
		container.NewTabItem("Table", table()),
		container.NewTabItem("List", list()),
		container.NewTabItem("Grid", grid()),
		container.NewTabItem("Tree", tree()),
	)
	w.SetContent(tabs)
	w.Resize(geo.NewSize(420, 720))
	bellui.ShowAndRun(w)
}

func table() core.CanvasObject {
	t := widget.NewTable(
		func() (int, int) { return 5, 3 },
		func() core.CanvasObject {
			return container.NewStack(widget.NewLabel("r0c0"),
				container.NewHBox(widget.NewButton("Open", nil), widget.NewCheck("Done", nil)))
		},
		func(id widget.TableCellID, o core.CanvasObject) {
			stack := o.(*bellui.Container)
			label := stack.Objects()[0].(*widget.Label)
			controls := stack.Objects()[1].(*bellui.Container)
			if id.Col < 2 {
				label.SetText(fmt.Sprintf("r%dc%d", id.Row, id.Col))
				label.Show()
				controls.Hide()
				return
			}
			label.Hide()
			controls.Show()
			open := controls.Objects()[0].(*widget.Button)
			open.SetOnTapped(func() { log.Printf("cellnameprobe tapped=open row=%d", id.Row) })
			done := controls.Objects()[1].(*widget.Check)
			done.SetOnChanged(func(v bool) { log.Printf("cellnameprobe checked=done row=%d value=%v", id.Row, v) })
		},
	)
	t.SetColumnWidth(0, 90)
	t.SetColumnWidth(1, 90)
	t.SetColumnWidth(2, 200)
	t.SetOnSelected(func(id widget.TableCellID) {
		log.Printf("cellnameprobe selected=table row=%d col=%d", id.Row, id.Col)
	})
	return t
}

func list() core.CanvasObject {
	l := widget.NewList(
		func() int { return 5 },
		func() core.CanvasObject { return widget.NewLabel("item") },
		func(id widget.ListItemID, o core.CanvasObject) { o.(*widget.Label).SetText(fmt.Sprintf("item %d", id)) },
	)
	l.SetOnSelected(func(id widget.ListItemID) { log.Printf("cellnameprobe selected=list row=%d", id) })
	return l
}

func grid() core.CanvasObject {
	g := widget.NewGridWrap(
		func() int { return 4 },
		func() core.CanvasObject { return widget.NewLabel("tile") },
		func(id widget.GridWrapItemID, o core.CanvasObject) {
			o.(*widget.Label).SetText(fmt.Sprintf("tile %d", id))
		},
	)
	g.SetOnSelected(func(id widget.GridWrapItemID) { log.Printf("cellnameprobe selected=grid item=%d", id) })
	return g
}

func tree() core.CanvasObject {
	t := widget.NewTreeWithStrings(map[string][]string{
		"":      {"Fruit"},
		"Fruit": {"Apple", "Pear"},
	})
	t.OpenBranch("Fruit")
	t.SetOnSelected(func(id widget.TreeNodeID) { log.Printf("cellnameprobe selected=tree node=%s", id) })
	return t
}
