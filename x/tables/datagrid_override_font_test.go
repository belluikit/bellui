package tables

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"

	"github.com/belluikit/bellui/x/tables/v2/cell"
	"github.com/belluikit/bellui/x/tables/v2/pipeline"
)

// wideFontTheme draws all text in a font that is wider than the app's.
type wideFontTheme struct{ bellui.Theme }

func (wideFontTheme) Font(bellui.TextStyle) bellui.Resource { return theme.DefaultTextMonospaceFont() }

// textsDrawn returns the texts under o that show, from the renderers that are drawn.
// test.LaidOutObjects makes new renderers, which are outside the override.
func textsDrawn(o core.CanvasObject) (texts []*canvas.Text) {
	if !o.Visible() {
		return nil
	}
	var in []core.CanvasObject
	switch o := o.(type) {
	case *canvas.Text:
		return []*canvas.Text{o}
	case core.Widget:
		in = test.WidgetRenderer(o).Objects()
	case *bellui.Container:
		in = o.Objects()
	}
	for _, c := range in {
		texts = append(texts, textsDrawn(c)...)
	}
	return texts
}

// inWideFont shows a grid in a ThemeOverride with a wider font.
func inWideFont(t *testing.T, g *DataGrid) bellui.Window {
	w := test.NewTempWindow(t, container.NewThemeOverride(g, wideFontTheme{test.Theme()}))
	w.Resize(geo.NewSize(500, 150))
	test.Frame(w.Canvas())
	return w
}

// The text of a grid in a ThemeOverride with a wider font ends in its cell, also in cells
// made later (bellui#2319).
func TestThemeOverride_TextEndsInItsCell(t *testing.T) {
	const long = "iiiii iiiii iiiii iiiii iiiii iiiii iiiii iiiii"
	data := make([]map[string]any, 300)
	for i := range data {
		data[i] = map[string]any{"s": long, "n": 1111111111111111}
	}
	cols := []*ColumnDef{{ColID: "pinned", Field: "s", Width: 90, Pinned: PinLeft}}
	for i := range 12 {
		cols = append(cols, &ColumnDef{ColID: fmt.Sprintf("s%d", i), Field: "s", Width: float32(100 + 3*i)})
	}
	for i := range 12 {
		cols = append(cols, &ColumnDef{ColID: fmt.Sprintf("n%d", i), Field: "n", Width: float32(100 + 3*i), CellRenderer: cell.NewNumberRenderer()})
	}
	g := newTestGrid(t, data, cols)
	w := inWideFont(t, g)
	for _, step := range []struct {
		name string
		do   func()
	}{
		{"first frame", func() {}},
		{"grown", func() { w.Resize(geo.NewSize(500, 700)) }},
		{"scrolled", func() { g.ScrollToRow(200) }},
		{"scrolled a little", func() { g.ScrollToOffset(97) }},
		{"scrolled to other columns", func() { g.API().ScrollToCell(CellID{Row: 200, Col: 24}) }},
		{"refreshed", g.Refresh},
	} {
		step.do()
		test.Frame(w.Canvas())
		n := 0
		for _, x := range textsDrawn(w.Content()) {
			if x.Text() != "" {
				n++
				assert.LessOrEqual(t, x.MinSize().Width, x.Size().Width+0.5, "%s: %q is wider than its cell", step.name, x.Text())
			}
		}
		assert.Greater(t, n, 5, "%s: no text", step.name)
	}
}

// A group row's numbers end in their columns and its label ends before them, also in rows
// made later.
func TestThemeOverride_GroupRowTextsKeepApart(t *testing.T) {
	for _, number := range []int{1111111111111111, 111111111} { // one is shortened and one isn't
		for width := float32(120); width < 134; width++ {
			data := make([]map[string]any, 40)
			for i := range data {
				data[i] = map[string]any{"dept": fmt.Sprintf("iiiii iiiii iiiii iiiii iiiii %d", i), "n": number}
			}
			g := newTestGrid(t, data, []*ColumnDef{
				{ColID: "dept", Field: "dept", Width: 150},
				{ColID: "n", Field: "n", Width: width, AggFunc: bellui.Ptr(pipeline.AggSum)},
			})
			g.API().SetRowGroupColumn("dept")
			g.CollapseAllGroups()
			w := inWideFont(t, g)
			w.Resize(geo.NewSize(500, 400))
			test.Frame(w.Canvas())
			g.ScrollToOffset(97)
			test.Frame(w.Canvas())

			var labelEnd, numberStart float32
			rows := 0
			for _, x := range textsDrawn(w.Content()) {
				switch {
				case strings.HasPrefix(x.Text(), "i"):
					labelEnd = geo.Max(labelEnd, x.Position().X+x.MinSize().Width)
				case strings.HasPrefix(x.Text(), "11111"):
					rows++
					numberStart = x.Position().X + x.Size().Width - x.MinSize().Width
					assert.LessOrEqual(t, x.MinSize().Width, x.Size().Width+0.5, "%q is wider than its column of %v", x.Text(), width)
				}
			}
			require.Greater(t, rows, 8)
			assert.Positive(t, labelEnd)
			assert.LessOrEqual(t, labelEnd, numberStart-8+0.1, "the gap between label and number, in a column of %v", width)
		}
	}
}

// What a grid works out from the width of a text fits the text in a ThemeOverride with a
// wider font.
func TestThemeOverride_WidthsFromText(t *testing.T) {
	const text = "iiiiiiiiiiiiiiiiiiiiiiiii"
	g := newTestGrid(t, []map[string]any{{"s": text}}, []*ColumnDef{{ColID: "s", Field: "s", HeaderName: text, Width: 400}})
	size := theme.TextSize()
	appBold := bellui.MeasureText(text, size, bellui.TextStyle{Bold: true}).Width
	inWideFont(t, g)
	wide := theme.MeasureTextForWidget(text, size, bellui.TextStyle{}, g).Width
	require.Greater(t, wide, appBold+20)

	assert.Empty(t, g.truncatedCellTooltip(0, 0))
	g.OnResizeDragStart(0, 400)
	g.OnResizeDrag(0)
	g.OnResizeDragEnd()
	assert.InDelta(t, wide+2*g.cellPadding(), g.visibleCol(0).width, 0.5, "the narrowest a column gets")
	g.visibleCol(0).width = wide - 10
	assert.Equal(t, text, g.truncatedCellTooltip(0, 0), "the text is cut short, so it has a tooltip")

	label := theme.MeasureTextForWidget(text, g.swipeActionTextSize(), bellui.TextStyle{}, g).Width
	assert.InDelta(t, label+2*swipeActionPadding, g.swipeActionWidth(RowSwipeAction{Label: text}), 0.5)
}
