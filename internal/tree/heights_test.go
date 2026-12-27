//go:build v2heights

package tree_test

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/tree"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/widget"
)

// sized is a widget whose height only its Refresh announces.
type sized struct {
	widget.BaseWidget
	h float32
}

func (s *sized) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Black))
}
func (s *sized) MinSize() geo.Size { return geo.NewSize(10, s.h) }

type fixed struct{}

func (fixed) Layout([]core.CanvasObject, geo.Size) {}
func (fixed) MinSize([]core.CanvasObject) geo.Size { return geo.NewSize(1, 33) }

// Each step changes a height deep in a column, asked for before the change
// and again right after it, with no frame between.
func TestKeptHeightsFollowEveryChange(t *testing.T) {
	test.NewTempApp(t)
	long := "a text long enough to take several lines at the width it is given here"
	label := widget.NewLabel("short")
	label.Wrapping = bellui.TextWrapWord
	txt := canvas.NewText("x", color.Black)
	box := canvas.NewRectangle(color.Black)
	late := widget.NewLabel("late")
	own := &sized{h: 10}
	own.ExtendBaseWidget(own)
	// Placing it repaints nothing, so only its joining can be heard.
	plain := container.New(fixed{})
	inner := container.NewVBox(label, txt, box, own)
	outer := container.NewVBox(container.NewStack(inner))
	other := &canvas.Text{Text: "y", TextSize: 12}

	outer.Resize(geo.NewSize(120, 900)) // so a layout after a change resizes little

	for _, s := range []struct {
		name   string
		change func()
	}{
		{"text of a label", func() { label.SetText(long) }},
		{"size of a primitive's text", func() { txt.TextSize = 60; txt.Refresh() }},
		{"a widget's own height, refreshed", func() { own.h = 44; own.Refresh() }},
		{"add an object that is drawn as it is", func() { inner.Add(plain) }},
		{"min size", func() { box.SetMinSize(geo.NewSize(1, 90)) }},
		{"hide", func() { box.Hide() }},
		{"show", func() { box.Show() }},
		{"add", func() { inner.Add(late) }},
		{"text of what was added", func() { late.SetText("two\nlines") }},
		{"remove", func() { inner.Remove(late) }},
		{"list assigned", func() { inner.Objects = []core.CanvasObject{label, other}; inner.Refresh() }},
		{"theme", func() { test.ApplyTheme(t, test.NewTheme()) }},
	} {
		core.HeightAt(outer, 120)
		own.Refresh() // so its rectangle has been painted, and isn't new
		core.HeightAt(outer, 120)
		hits := tree.Hits
		was := core.HeightAt(outer, 120)
		if tree.Hits != hits+1 {
			t.Errorf("%s: asked twice, the answer was not kept", s.name)
		}
		s.change()
		now := core.HeightAt(outer, 120)
		tree.ResetHeights()
		fresh := core.HeightAt(outer, 120)
		if now != fresh || now == was {
			t.Errorf("%s: was %v, answered %v, a new count says %v", s.name, was, now, fresh)
		}
	}
}

// Add links the new child by itself, without comparing the lists.
func TestAddDropsHeights(t *testing.T) {
	test.NewTempApp(t)
	inner := container.New(fixedSum{})
	outer := container.NewStack(inner)
	core.HeightAt(outer, 120)
	inner.Add(container.New(fixed{}))
	if h := core.HeightAt(outer, 120); h != 33 {
		t.Errorf("33 high after the add, answered %v", h)
	}
}

// fixedSum answers for its children and never moves them.
type fixedSum struct{ fixed }

func (fixedSum) MinSize(o []core.CanvasObject) geo.Size { return geo.NewSize(1, 33*float32(len(o))) }
func (f fixedSum) HeightForWidth(o []core.CanvasObject, _ float32) float32 {
	return f.MinSize(o).Height
}

// A colour or a new size is no reason to count again.
func TestARepaintKeepsHeights(t *testing.T) {
	test.NewTempApp(t)
	txt := canvas.NewText("x", color.Black)
	outer := container.NewVBox(container.NewStack(txt))
	core.HeightAt(outer, 120)
	txt.Refresh() // the first counts as new
	core.HeightAt(outer, 120)
	txt.Color = color.White
	txt.Refresh()
	txt.Resize(geo.NewSize(77, 20))
	misses := tree.Misses
	core.HeightAt(outer, 120)
	if tree.Misses != misses {
		t.Error("a repaint dropped the answers")
	}
}
