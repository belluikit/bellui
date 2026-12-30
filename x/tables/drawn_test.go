package tables

import (
	"os"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
)

// A dropped row's tint ends by a timer, whose work would run beside the test that
// comes next. A test about the tint puts its own function here.
func TestMain(m *testing.M) {
	afterLandedTint = func(func()) {}
	os.Exit(m.Run())
}

// drawnBy is the renderer of w as its window shows it: a change is drawn at the
// next frame, so that frame runs first.
func drawnBy(w core.Widget) core.WidgetRenderer {
	frame(w)
	return test.WidgetRenderer(w)
}

// frame draws what has changed in the window that o is in.
func frame(o core.CanvasObject) {
	if c := bellui.CurrentApp().Driver().CanvasForObject(o); c != nil {
		test.Frame(c)
	}
}

// setOptions changes some of the grid's options.
func setOptions(g *DataGrid, change func(*GridOptions)) {
	o := g.Options()
	change(&o)
	g.SetOptions(o)
}
