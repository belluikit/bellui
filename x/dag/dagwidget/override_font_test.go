package dagwidget

import (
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

	"github.com/belluikit/bellui/x/dag/v2/dag"
)

// wideFontTheme draws all text in a font that is wider than the app's.
type wideFontTheme struct{ bellui.Theme }

func (wideFontTheme) Font(bellui.TextStyle) bellui.Resource { return theme.DefaultTextMonospaceFont() }

// inWideFont shows o in a ThemeOverride with a wider font, and returns the texts that are
// drawn. test.LaidOutObjects makes new renderers, which are outside the override.
func inWideFont(t *testing.T, o core.CanvasObject) map[string]*canvas.Text {
	w := test.NewTempWindow(t, container.NewThemeOverride(o, wideFontTheme{test.Theme()}))
	w.Resize(geo.NewSize(500, 400))
	test.Frame(w.Canvas())
	texts := map[string]*canvas.Text{}
	var walk func(core.CanvasObject)
	walk = func(o core.CanvasObject) {
		if !o.Visible() {
			return
		}
		var in []core.CanvasObject
		switch o := o.(type) {
		case *canvas.Text:
			texts[o.Text()] = o
		case core.Widget:
			in = test.WidgetRenderer(o).Objects()
		case *bellui.Container:
			in = o.Objects()
		}
		for _, c := range in {
			walk(c)
		}
	}
	walk(w.Content())
	return texts
}

// A note's box and a label's background fit their text in a ThemeOverride with a wider
// font (bellui#2319).
func TestThemeOverride_RoomForText(t *testing.T) {
	test.NewTempApp(t)
	const note, link = "iiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiiii", "iiiiiiii link"
	g := dag.NewGraph("test", "Test")
	require.NoError(t, g.AddNode(&dag.Node{ID: "a", Position: [2]float32{10, 10}, Outputs: []dag.Port{{Name: "out", Direction: dag.PortOutput}}}))
	require.NoError(t, g.AddNode(&dag.Node{ID: "b", Position: [2]float32{300, 200}, Inputs: []dag.Port{{Name: "in", Direction: dag.PortInput}}}))
	require.NoError(t, g.AddLinkEdge(&dag.LinkEdge{ID: "l", Source: "a", Target: "b", Label: link}))
	require.NoError(t, g.AddEdge(&dag.Edge{ID: "e", Source: dag.PortID{NodeID: "a", Name: "out"}, Target: dag.PortID{NodeID: "b", Name: "in"}}))
	require.NoError(t, g.AddAnnotation(&dag.Annotation{ID: "n", Text: note, Position: [2]float32{10, 250}}))
	c := NewDAGCanvas(g)
	c.edges["e"].SetLabel("iiiiiiii edge")
	texts := inWideFont(t, c)
	for _, text := range []string{note, link, "iiiiiiii edge"} {
		x := texts[text]
		require.NotNil(t, x, text)
		assert.InDelta(t, x.MinSize().Width, x.Size().Width, 0.5, text)
	}
}
