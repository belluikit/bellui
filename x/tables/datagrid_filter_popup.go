package tables

import (
	"fmt"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// ShowFilterPopup shows a filter popup for the given column at the given position.
func (g *DataGrid) ShowFilterPopup(col int, pos geo.Position) {
	// A disabled grid opens no popup, from a gesture or from the app.
	if g.disabled {
		return
	}
	rc := g.visibleCol(col)
	if rc == nil {
		return
	}
	if !rc.def.isFilterable(g.DefaultColDef) {
		return
	}

	colID := rc.def.ID()

	c := bellui.CurrentApp().Driver().CanvasForObject(g)
	if c == nil {
		return
	}

	entry := widget.NewEntry()
	entry.SetPlaceHolder("Filter " + rc.def.Header() + "...")
	entry.SetText(g.filterModel[colID].text) // the filter to change, if any

	clearBtn := widget.NewButton("Clear", nil)
	applyBtn := widget.NewButton("Apply", nil)

	content := container.NewVBox(
		widget.NewLabel("Filter: "+rc.def.Header()),
		entry,
		container.NewHBox(clearBtn, applyBtn),
	)

	popup := widget.NewPopUp(content, c)
	widget.InheritDirection(popup, g) // a direction scope around the grid reaches it (#1744)

	clearBtn.SetOnTapped(func() {
		g.setColumnFilter(colID, nil)
		popup.Hide()
	})

	applyBtn.SetOnTapped(func() {
		g.setTextFilter(colID, entry.Text())
		popup.Hide()
	})

	entry.SetOnSubmitted(func(_ string) {
		applyBtn.OnTapped()()
	})

	popup.ShowAtPosition(pos)
}

func formatForFilter(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}
