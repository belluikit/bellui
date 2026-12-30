package dagwidget

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"

	"github.com/belluikit/bellui/x/dag/v2/dag"
)

type setterCase[W any] struct {
	name string
	set  func(W)
	got  func(W) any
	want any
}

// checkSetters sets each value on a widget that is drawn already. It then has to
// look as one that had the value from the start, with no Refresh call, and setting
// the value again must not draw.
func checkSetters[W core.Widget](t *testing.T, make func() W, cases []setterCase[W]) {
	t.Helper()
	size := geo.NewSize(600, 400)
	show := func(t *testing.T, w W) core.Canvas {
		w.Resize(size)
		win := test.NewTempWindow(t, container.NewWithoutLayout(w))
		win.Resize(size)
		test.Frame(win.Canvas())
		return win.Canvas()
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			fresh := make()
			tt.set(fresh)
			want := show(t, fresh).Capture()

			w := make()
			c := show(t, w)
			before := c.Capture()
			tt.set(w)
			assert.Equal(t, tt.want, tt.got(w))
			test.Frame(c)
			got := c.Capture()
			assert.True(t, samePicture(t, want, got), "the change is not shown")
			assert.False(t, samePicture(t, before, got), "the case proves nothing: nothing changed")

			// A redraw gives every shape its colour, so a shape that keeps
			// another one wasn't drawn.
			spoiled := spoil(t, w)
			tt.set(w)
			test.Frame(c)
			assert.True(t, spoiled(), "the same value again draws")
			w.Refresh()
			test.Frame(c)
			require.False(t, spoiled(), "the check proves nothing: a redraw keeps the colour")
		})
	}
}

func samePicture(t *testing.T, a, b image.Image) bool {
	t.Helper()
	x, ok := a.(*image.NRGBA)
	require.True(t, ok, "%T", a)
	y, ok := b.(*image.NRGBA)
	require.True(t, ok, "%T", b)
	return x.Rect == y.Rect && bytes.Equal(x.Pix, y.Pix)
}

// spoil gives the widget's shapes a colour that is not theirs, and returns whether
// they all still have it.
func spoil(t *testing.T, w core.Widget) func() bool {
	t.Helper()
	odd := color.NRGBA{R: 1, G: 2, B: 3, A: 255}
	var have []func() color.Color
	for _, o := range test.TempWidgetRenderer(t, w).Objects() {
		switch s := o.(type) {
		case *canvas.Rectangle:
			s.SetFillColor(odd)
			have = append(have, s.FillColor)
		case *canvas.Circle:
			s.SetFillColor(odd)
			have = append(have, s.FillColor)
		case *canvas.Line:
			s.SetStrokeColor(odd)
			have = append(have, s.StrokeColor)
		case *canvas.Path:
			s.SetStrokeColor(odd)
			have = append(have, s.StrokeColor)
		}
	}
	require.NotEmpty(t, have, "no shape to look at")
	return func() bool {
		for _, c := range have {
			if c() != odd {
				return false
			}
		}
		return true
	}
}

// spreadCanvas holds one of each kind of element, none over another: their order
// on the canvas is not fixed.
func spreadCanvas(t *testing.T) *DAGCanvas {
	t.Helper()
	g := dag.NewGraph("g", "G")
	port := func(name string, d dag.PortDirection) []dag.Port {
		return []dag.Port{{Name: name, Direction: d, TypeTag: "text"}}
	}
	for id, pos := range map[string][2]float32{"a": {10, 10}, "b": {300, 40}} {
		require.NoError(t, g.AddNode(&dag.Node{
			ID: id, Label: id, Position: pos,
			Inputs: port("in", dag.PortInput), Outputs: port("out", dag.PortOutput),
		}))
	}
	c := NewDAGCanvas(g)
	require.NoError(t, c.addGroup(&dag.Group{ID: "g1", Label: "One", Position: [2]float32{10, 180}, Size: [2]float32{130, 90}}))
	require.NoError(t, c.addGroup(&dag.Group{ID: "g2", Label: "Two", Position: [2]float32{250, 200}, Size: [2]float32{130, 90}}))
	require.NoError(t, c.addGroupEdge(&dag.GroupEdge{ID: "ge", Source: "g1", Target: "g2"}))
	require.NoError(t, c.addAnnotation(&dag.Annotation{
		ID: "n", Text: "note", Position: [2]float32{420, 180}, AnchorKind: dag.AnchorNode, AnchorID: "b",
	}))
	(&AddEdgeCommand{Canvas: c, Edge: &dag.Edge{
		ID: "e", Source: dag.PortID{NodeID: "a", Name: "out"}, Target: dag.PortID{NodeID: "b", Name: "in"},
	}}).Execute()
	return c
}

func TestDAGCanvas_Setters(t *testing.T) {
	test.NewTempApp(t)
	noHandles := AllCapabilities()
	noHandles.LinkEdges, noHandles.GroupEdges = false, false
	checkSetters(t, func() *DAGCanvas { return spreadCanvas(t) }, []setterCase[*DAGCanvas]{
		{"Offset", func(c *DAGCanvas) { c.SetOffset(geo.NewPos(-20, 15)) }, func(c *DAGCanvas) any { return c.Offset() }, geo.NewPos(-20, 15)},
		{"Zoom", func(c *DAGCanvas) { c.SetZoom(1.4) }, func(c *DAGCanvas) any { return c.Zoom() }, float32(1.4)},
		{"ZoomOut", func(c *DAGCanvas) { c.SetZoom(0.6) }, func(c *DAGCanvas) any { return c.Zoom() }, float32(0.6)},
		{"ZoomTooLarge", func(c *DAGCanvas) { c.SetZoom(9) }, func(c *DAGCanvas) any { return c.Zoom() }, float32(3)},
		{"ZoomTooSmall", func(c *DAGCanvas) { c.SetZoom(-1) }, func(c *DAGCanvas) any { return c.Zoom() }, float32(0.1)},
		{"ShowStreamTypes", func(c *DAGCanvas) { c.SetShowStreamTypes(true) }, func(c *DAGCanvas) any { return c.ShowStreamTypes() }, true},
		{"Capabilities", func(c *DAGCanvas) { c.SetCapabilities(noHandles) }, func(c *DAGCanvas) any { return c.Capabilities() }, noHandles},
	})
}

func TestDAGCanvas_SetNodeStyler(t *testing.T) {
	test.NewTempApp(t)
	styler := func(*dag.Node) NodeStyle {
		return NodeStyle{Icon: theme.HomeIcon(), Subtitle: "sub", Accent: color.NRGBA{R: 200, A: 255}}
	}
	fresh := spreadCanvas(t)
	fresh.SetNodeStyler(styler)
	c := spreadCanvas(t)
	assert.Nil(t, c.NodeStyler())
	draw := func(c *DAGCanvas) core.Canvas {
		w := test.NewTempWindow(t, c)
		w.Resize(geo.NewSize(600, 400))
		test.Frame(w.Canvas())
		return w.Canvas()
	}
	want, on := draw(fresh).Capture(), draw(c)
	plain := on.Capture()
	c.SetNodeStyler(styler)
	test.Frame(on)
	assert.NotNil(t, c.NodeStyler())
	assert.True(t, samePicture(t, want, on.Capture()), "the styler is not shown")
	c.SetNodeStyler(nil)
	test.Frame(on)
	assert.True(t, samePicture(t, plain, on.Capture()), "the plain cards are not back")
}

func TestNodeWidget_Setters(t *testing.T) {
	test.NewTempApp(t)
	content := canvas.NewRectangle(color.NRGBA{G: 200, A: 255})
	content.Move(geo.NewPos(40, 40))
	content.Resize(geo.NewSquareSize(30))
	checkSetters(t, func() *NodeWidget {
		return NewNodeWidget(&dag.Node{ID: "a", Label: "A"}, nil)
	}, []setterCase[*NodeWidget]{
		{"Label", func(n *NodeWidget) { n.SetLabel("Other") }, func(n *NodeWidget) any { return n.Label() }, "Other"},
		{"Content", func(n *NodeWidget) { n.SetContent(content) }, func(n *NodeWidget) any { return n.Content() }, content},
		{"Selected", func(n *NodeWidget) { n.SetSelected(true) }, func(n *NodeWidget) any { return n.Selected() }, true},
		{"DropHighlight", func(n *NodeWidget) { n.SetDropHighlight(true) }, func(n *NodeWidget) any { return n.DropHighlight() }, true},
	})
}

func TestPortWidget_Setters(t *testing.T) {
	test.NewTempApp(t)
	checkSetters(t, func() *PortWidget {
		return NewPortWidget(dag.PortID{NodeID: "a", Name: "in"}, dag.PortInput, "text", nil)
	}, []setterCase[*PortWidget]{
		{"Connected", func(p *PortWidget) { p.SetConnected(true) }, func(p *PortWidget) any { return p.Connected() }, true},
		{"Hovered", func(p *PortWidget) { p.SetHovered(true) }, func(p *PortWidget) any { return p.Hovered() }, true},
		{"ValidDrop", func(p *PortWidget) { p.SetValidDrop(true) }, func(p *PortWidget) any { return p.ValidDrop() }, true},
	})
}

func TestEdgeWidgets_Setters(t *testing.T) {
	test.NewTempApp(t)
	from, to := geo.NewPos(20, 30), geo.NewPos(300, 200)
	t.Run("Edge", func(t *testing.T) {
		checkSetters(t, func() *EdgeWidget {
			e := NewEdgeWidget("e", dag.PortID{NodeID: "a"}, dag.PortID{NodeID: "b"}, nil)
			e.p0, e.p3 = from, to
			e.p1, e.p2 = ComputeControlPoints(from, to)
			return e
		}, []setterCase[*EdgeWidget]{
			{"Selected", func(e *EdgeWidget) { e.SetSelected(true) }, func(e *EdgeWidget) any { return e.Selected() }, true},
			{"Hovered", func(e *EdgeWidget) { e.SetHovered(true) }, func(e *EdgeWidget) any { return e.Hovered() }, true},
			{"Label", func(e *EdgeWidget) { e.SetLabel("text") }, func(e *EdgeWidget) any { return e.Label() }, "text"},
		})
	})
	t.Run("GroupEdge", func(t *testing.T) {
		checkSetters(t, func() *GroupEdgeWidget {
			e := NewGroupEdgeWidget("e", "a", "b", nil)
			e.p0, e.p1 = from, to
			return e
		}, []setterCase[*GroupEdgeWidget]{
			{"Selected", func(e *GroupEdgeWidget) { e.SetSelected(true) }, func(e *GroupEdgeWidget) any { return e.Selected() }, true},
		})
	})
	t.Run("LinkEdge", func(t *testing.T) {
		checkSetters(t, func() *LinkEdgeWidget {
			e := NewLinkEdgeWidget("e", "a", "b", nil)
			e.p0, e.p1 = from, to
			return e
		}, []setterCase[*LinkEdgeWidget]{
			{"Selected", func(e *LinkEdgeWidget) { e.SetSelected(true) }, func(e *LinkEdgeWidget) any { return e.Selected() }, true},
			{"Dashed", func(e *LinkEdgeWidget) { e.SetDashed(true) }, func(e *LinkEdgeWidget) any { return e.Dashed() }, true},
		})
	})
}

func TestGroupAndAnnotation_Setters(t *testing.T) {
	test.NewTempApp(t)
	t.Run("Group", func(t *testing.T) {
		checkSetters(t, func() *GroupWidget { return NewGroupWidget(&dag.Group{ID: "g"}, nil) }, []setterCase[*GroupWidget]{
			{"Selected", func(g *GroupWidget) { g.SetSelected(true) }, func(g *GroupWidget) any { return g.Selected() }, true},
			{"DropHighlight", func(g *GroupWidget) { g.SetDropHighlight(true) }, func(g *GroupWidget) any { return g.DropHighlight() }, true},
		})
	})
	t.Run("Annotation", func(t *testing.T) {
		checkSetters(t, func() *AnnotationWidget { return NewAnnotationWidget(&dag.Annotation{ID: "n"}, nil) }, []setterCase[*AnnotationWidget]{
			{"Selected", func(a *AnnotationWidget) { a.SetSelected(true) }, func(a *AnnotationWidget) any { return a.Selected() }, true},
		})
	})
}

// What a part stands for is read through methods too.
func TestParts_Identity(t *testing.T) {
	test.NewTempApp(t)
	in, out := dag.PortID{NodeID: "a", Name: "in"}, dag.PortID{NodeID: "a", Name: "out"}
	n := NewNodeWidget(&dag.Node{
		ID:      "a",
		Inputs:  []dag.Port{{Name: "in", TypeTag: "text"}},
		Outputs: []dag.Port{{Name: "out"}},
	}, nil)
	assert.Equal(t, "a", n.NodeID())
	require.Len(t, n.Inputs(), 1)
	require.Len(t, n.Outputs(), 1)
	assert.Equal(t, in, n.Inputs()[0].PortID())
	assert.Equal(t, dag.PortInput, n.Inputs()[0].Direction())
	assert.Equal(t, "text", n.Inputs()[0].TypeTag())
	assert.Equal(t, out, n.Outputs()[0].PortID())
	assert.Equal(t, dag.PortOutput, n.Outputs()[0].Direction())
	n.Inputs()[0] = nil
	n.Outputs()[0] = nil
	assert.NotNil(t, n.Inputs()[0], "the list is a copy")
	assert.NotNil(t, n.Outputs()[0], "the list is a copy")

	e := NewEdgeWidget("e", out, in, nil)
	assert.Equal(t, []any{"e", out, in}, []any{e.EdgeID(), e.Source(), e.Target()})
	ge := NewGroupEdgeWidget("ge", "g1", "g2", nil)
	assert.Equal(t, []string{"ge", "g1", "g2"}, []string{ge.EdgeID(), ge.Source(), ge.Target()})
	le := NewLinkEdgeWidget("le", "a", "b", nil)
	assert.Equal(t, []string{"le", "a", "b"}, []string{le.EdgeID(), le.Source(), le.Target()})
	assert.Equal(t, "g", NewGroupWidget(&dag.Group{ID: "g"}, nil).GroupID())
	assert.Equal(t, "n", NewAnnotationWidget(&dag.Annotation{ID: "n"}, nil).AnnotationID())
}

// A widget nobody has drawn only keeps what is set, so it can be set up before
// there is an app.
func TestSetters_BeforeAnApp(t *testing.T) {
	bellui.SetCurrentApp(nil)
	c := NewDAGCanvas(dag.NewGraph("g", "G"))
	c.SetZoom(2)
	c.SetOffset(geo.NewPos(3, 4))
	c.SetShowStreamTypes(true)
	c.SetCapabilities(Capabilities{})
	n := NewNodeWidget(&dag.Node{ID: "a"}, c)
	c.nodes["a"] = n
	c.SetNodeStyler(func(*dag.Node) NodeStyle { return NodeStyle{} })
	n.SetLabel("A")
	n.SetSelected(true)
	assert.Equal(t, float32(2), c.Zoom())
	assert.Equal(t, "A", n.Label())
}

type idEvent struct {
	set  func(func(string))
	add  func(func(string)) func()
	get  func() func(string)
	fire func(id string)
	id   string
}

// Each event calls the handler, then the listeners, and the ones taken away no
// more.
func TestDAGCanvas_Events(t *testing.T) {
	test.NewTempApp(t)
	c := spreadCanvas(t)
	require.NoError(t, c.addLinkEdge(&dag.LinkEdge{ID: "l", Source: "a", Target: "b"}))
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(600, 400))
	test.Frame(w.Canvas())

	pick := func(f func(string) bool) func(string) { return func(id string) { require.True(t, f(id)) } }
	menu := func(f func(string) bool) func(string) {
		return func(id string) { require.True(t, f(id)); c.contextMenuSelection() }
	}
	enter := func(f func(string) bool) func(string) {
		return func(id string) { require.True(t, f(id)); c.activateSelection() }
	}
	// The events with a pointer event, seen as the others.
	ids := func(set func(func(string, *event.PointEvent)), add func(func(string, *event.PointEvent)) func(), get func() func(string, *event.PointEvent)) (func(func(string)), func(func(string)) func(), func() func(string)) {
		wrap := func(f func(string)) func(string, *event.PointEvent) {
			if f == nil {
				return nil
			}
			return func(id string, ev *event.PointEvent) { require.NotNil(t, ev); f(id) }
		}
		return func(f func(string)) { set(wrap(f)) },
			func(f func(string)) func() { return add(wrap(f)) },
			func() func(string) {
				if f := get(); f != nil {
					return func(id string) { f(id, &event.PointEvent{}) }
				}
				return nil
			}
	}
	nodeSet, nodeAdd, nodeGet := ids(c.SetOnNodeSecondaryTapped, c.AddNodeSecondaryTappedListener, c.OnNodeSecondaryTapped)
	edgeSet, edgeAdd, edgeGet := ids(c.SetOnEdgeSecondaryTapped, c.AddEdgeSecondaryTappedListener, c.OnEdgeSecondaryTapped)
	groupSet, groupAdd, groupGet := ids(c.SetOnGroupSecondaryTapped, c.AddGroupSecondaryTappedListener, c.OnGroupSecondaryTapped)
	linkSet, linkAdd, linkGet := ids(c.SetOnLinkEdgeSecondaryTapped, c.AddLinkEdgeSecondaryTappedListener, c.OnLinkEdgeSecondaryTapped)
	noteSet, noteAdd, noteGet := ids(c.SetOnAnnotationSecondaryTapped, c.AddAnnotationSecondaryTappedListener, c.OnAnnotationSecondaryTapped)
	plain := func(f func(string)) func() {
		if f == nil {
			return nil
		}
		return func() { f("") }
	}
	seen := func(f func()) func(string) {
		if f == nil {
			return nil
		}
		return func(string) { f() }
	}

	for name, e := range map[string]idEvent{
		"NodeSelected":              {c.SetOnNodeSelected, c.AddNodeSelectedListener, c.OnNodeSelected, pick(c.SelectNode), "a"},
		"EdgeSelected":              {c.SetOnEdgeSelected, c.AddEdgeSelectedListener, c.OnEdgeSelected, pick(c.SelectEdge), "e"},
		"GroupSelected":             {c.SetOnGroupSelected, c.AddGroupSelectedListener, c.OnGroupSelected, pick(c.SelectGroup), "g1"},
		"LinkEdgeSelected":          {c.SetOnLinkEdgeSelected, c.AddLinkEdgeSelectedListener, c.OnLinkEdgeSelected, pick(c.SelectLinkEdge), "l"},
		"AnnotationSelected":        {c.SetOnAnnotationSelected, c.AddAnnotationSelectedListener, c.OnAnnotationSelected, pick(c.SelectAnnotation), "n"},
		"NodeActivated":             {c.SetOnNodeActivated, c.AddNodeActivatedListener, c.OnNodeActivated, enter(c.SelectNode), "a"},
		"GroupActivated":            {c.SetOnGroupActivated, c.AddGroupActivatedListener, c.OnGroupActivated, enter(c.SelectGroup), "g1"},
		"NodeSecondaryTapped":       {nodeSet, nodeAdd, nodeGet, menu(c.SelectNode), "a"},
		"EdgeSecondaryTapped":       {edgeSet, edgeAdd, edgeGet, menu(c.SelectEdge), "e"},
		"GroupSecondaryTapped":      {groupSet, groupAdd, groupGet, menu(c.SelectGroup), "g1"},
		"LinkEdgeSecondaryTapped":   {linkSet, linkAdd, linkGet, menu(c.SelectLinkEdge), "l"},
		"AnnotationSecondaryTapped": {noteSet, noteAdd, noteGet, menu(c.SelectAnnotation), "n"},
		"SelectionCleared": {
			func(f func(string)) { c.SetOnSelectionCleared(plain(f)) },
			func(f func(string)) func() { return c.AddSelectionClearedListener(plain(f)) },
			func() func(string) { return seen(c.OnSelectionCleared()) },
			func(string) { c.ClearSelection() }, "",
		},
	} {
		t.Run(name, func(t *testing.T) { checkEvent(t, e) })
	}
	t.Run("GraphChanged", func(t *testing.T) {
		n := 0
		next := func(string) {
			n++
			require.NoError(t, c.AddNode(&dag.Node{ID: "new" + string(rune('0'+n))}))
		}
		checkEvent(t, idEvent{
			func(f func(string)) { c.SetOnGraphChanged(plain(f)) },
			func(f func(string)) func() { return c.AddGraphChangedListener(plain(f)) },
			func() func(string) { return seen(c.OnGraphChanged()) },
			next, "",
		})
	})
}

func checkEvent(t *testing.T, e idEvent) {
	t.Helper()
	assert.Nil(t, e.get())
	var got []string
	remove := e.add(func(id string) { got = append(got, "listener "+id) })
	e.fire(e.id)
	assert.Equal(t, []string{"listener " + e.id}, got, "a listener is enough")

	got = nil
	e.set(func(id string) { got = append(got, "handler "+id) })
	e.fire(e.id)
	assert.Equal(t, []string{"handler " + e.id, "listener " + e.id}, got)

	got = nil
	require.NotNil(t, e.get())
	e.get()(e.id)
	assert.Equal(t, []string{"handler " + e.id}, got, "the getter gives the handler")

	got = nil
	e.set(nil)
	remove()
	remove()
	e.fire(e.id)
	assert.Empty(t, got)
	assert.Nil(t, e.get())
}

// The app's own OnChange on the stack leaves OnGraphChanged alone.
func TestDAGCanvas_SetCommands(t *testing.T) {
	test.NewTempApp(t)
	c := spreadCanvas(t)
	changes := 0
	c.SetOnGraphChanged(func() { changes++ })
	move := func() Command {
		return &MoveNodeCommand{Canvas: c, NodeID: "a", NewPos: [2]float32{5, 5}}
	}
	old, stackChanges := c.Commands(), 0
	old.SetOnChange(func() { stackChanges++ })
	old.Do(move())
	assert.Equal(t, []int{1, 1}, []int{changes, stackChanges})

	stack := NewCommandStack()
	c.SetCommands(stack)
	c.SetCommands(stack)
	assert.Same(t, stack, c.Commands())
	stack.Do(move())
	assert.Equal(t, 2, changes, "the new stack reports, once")
	old.Undo()
	assert.Equal(t, 2, changes, "the old one is the canvas's no more")

	c.SetCommands(nil)
	c.do(move())
	assert.Equal(t, 3, changes, "without a stack the canvas reports")
	stack.Undo()
	assert.Equal(t, 3, changes)
}

func TestPalette_Setters(t *testing.T) {
	test.NewTempApp(t)
	reg := func(name string) *dag.Registry {
		r := dag.NewRegistry()
		require.NoError(t, r.Register(&dag.Component{ID: name, Name: name, Category: "c"}))
		return r
	}
	first, second := reg("one"), reg("two")
	c := spreadCanvas(t)
	names := func(p *Palette) (out []string) {
		for _, o := range p.content.Objects() {
			if item, ok := o.(*paletteItem); ok {
				out = append(out, item.component.Name)
			}
		}
		return out
	}
	p := NewPalette(first, nil)
	assert.Equal(t, []string{"one"}, names(p))
	p.SetRegistry(second)
	assert.Same(t, second, p.Registry())
	assert.Equal(t, []string{"two"}, names(p))
	p.SetRegistry(nil)
	assert.Empty(t, names(p))
	assert.Nil(t, p.DAGCanvas())
	p.SetDAGCanvas(c)
	assert.Same(t, c, p.DAGCanvas())
}

func TestPropertiesPanel_Setters(t *testing.T) {
	test.NewTempApp(t)
	c := spreadCanvas(t)
	reg := dag.NewRegistry()
	require.NoError(t, reg.Register(&dag.Component{ID: "x", Name: "X", Properties: []dag.PropertyDef{{Key: "k", Label: "K"}}}))
	n := c.graph.Nodes["a"]
	n.TypeTag = "x"
	labels := func(p *PropertiesPanel) (out []string) {
		for _, i := range p.form.Items() {
			out = append(out, i.Text)
		}
		return out
	}
	p := NewPropertiesPanel(nil, nil)
	p.SetCanvasRef(c)
	assert.Nil(t, p.form, "nothing to show yet")
	p.SetCanvasRef(nil)
	p.SetNode(n)
	assert.Empty(t, labels(p))
	p.SetCanvasRef(c)
	assert.Same(t, c, p.CanvasRef())
	assert.Equal(t, []string{"Name"}, labels(p))
	p.SetRegistry(reg)
	assert.Same(t, reg, p.Registry())
	assert.Equal(t, []string{"Name", "K"}, labels(p))
	form := p.form
	p.SetRegistry(reg)
	p.SetCanvasRef(c)
	assert.Same(t, form, p.form, "the same value makes no new form")
	p.SetCommands(c.commands)
	assert.Same(t, c.commands, p.Commands())

	for name, show := range map[string]func(){
		"group":      func() { p.SetGroup(c.graph.Groups["g1"]) },
		"annotation": func() { p.SetAnnotation(c.graph.Annotations["n"]) },
		"link":       func() { p.SetLinkEdge(&dag.LinkEdge{ID: "l"}) },
	} {
		show()
		was, form := labels(p), p.form
		p.SetRegistry(nil)
		assert.NotSame(t, form, p.form, name)
		assert.Equal(t, was, labels(p), name)
		p.SetRegistry(reg)
	}
}

func TestCommandStack_Events(t *testing.T) {
	s := NewCommandStack()
	checkEvent(t, idEvent{
		set: func(f func(string)) {
			if f == nil {
				s.SetOnChange(nil)
				return
			}
			s.SetOnChange(func() { f("") })
		},
		add: func(f func(string)) func() { return s.AddChangeListener(func() { f("") }) },
		get: func() func(string) {
			if f := s.OnChange(); f != nil {
				return func(string) { f() }
			}
			return nil
		},
		fire: func(string) { s.PushDone(&MoveNodeCommand{}) },
	})
}
