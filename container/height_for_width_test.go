package container_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

func wrapped(words int) *widget.Label {
	l := widget.NewLabel(strings.TrimSpace(strings.Repeat("several words that wrap ", words)))
	l.SetWrapping(bellui.TextWrapWord)
	return l
}

// geometry is the position and size of all that is shown of o.
func geometry(o core.CanvasObject) string {
	var b strings.Builder
	driver.WalkVisibleObjectTree(o, func(o core.CanvasObject, pos, _ geo.Position, _ geo.Size) bool {
		fmt.Fprintf(&b, "%T %v %v\n", o, pos, o.Size())
		return false
	}, nil)
	return b.String()
}

// holders are the widgets and containers that hold what an app gives them, and
// the widgets that wrap text themselves. Each holds or is a text that wraps.
func holders() map[string]func() core.CanvasObject {
	tabs := func(at container.TabLocation) func() core.CanvasObject {
		return func() core.CanvasObject {
			t := container.NewAppTabs(container.NewTabItem("One", wrapped(14)), container.NewTabItem("Two", wrapped(29)))
			for _, name := range []string{"A third one", "A fourth one", "The fifth"} { // some overflow
				t.Append(container.NewTabItem(name, wrapped(1)))
			}
			t.SetTabLocation(at)
			return t
		}
	}
	split := func(s *container.Split, offset float64) core.CanvasObject {
		s.SetOffset(offset)
		return s
	}
	return map[string]func() core.CanvasObject{
		"theme override":  func() core.CanvasObject { return container.NewThemeOverride(wrapped(8), test.NewTheme()) },
		"direction scope": func() core.CanvasObject { return container.NewDirectionScope(wrapped(8), bellui.DirectionRTL) },
		"opacity":         func() core.CanvasObject { return container.NewOpacity(wrapped(8), 0.5) },
		"boundary":        func() core.CanvasObject { return container.NewRepaintBoundary(wrapped(8)) },
		"navigation":      func() core.CanvasObject { return container.NewNavigationWithTitle(wrapped(8), "Title") },
		"inner window":    func() core.CanvasObject { return container.NewInnerWindow("Title", wrapped(8)) },
		"no scroll": func() core.CanvasObject {
			s := container.NewScroll(wrapped(8))
			s.SetDirection(container.ScrollNone)
			return s
		},
		"horizontal scroll": func() core.CanvasObject { return container.NewHScroll(wrapped(8)) },
		"tabs, top":         tabs(container.TabLocationTop),
		"tabs, bottom":      tabs(container.TabLocationBottom),
		"tabs, leading":     tabs(container.TabLocationLeading),
		"tabs, no bar": func() core.CanvasObject {
			t := container.NewAppTabs(container.NewTabItem("One", wrapped(4)), container.NewTabItem("Two", wrapped(9)))
			t.SetHideTabBar(true)
			return t
		},
		"doc tabs": func() core.CanvasObject {
			return container.NewDocTabs(container.NewTabItem("One", wrapped(4)), container.NewTabItem("Two", wrapped(9)))
		},
		"horizontal split": func() core.CanvasObject { return split(container.NewHSplit(wrapped(3), wrapped(9)), 0.3) },
		"vertical split":   func() core.CanvasObject { return split(container.NewVSplit(wrapped(3), wrapped(9)), 0.3) },
		"split, one side hidden": func() core.CanvasObject {
			s := container.NewHSplit(wrapped(3), wrapped(9))
			s.Leading().Hide()
			return s
		},
		"horizontal panes": func() core.CanvasObject { return container.NewHPaned(wrapped(3), wrapped(9), wrapped(5)) },
		"vertical panes":   func() core.CanvasObject { return container.NewVPaned(wrapped(3), wrapped(9), wrapped(5)) },

		"card":           func() core.CanvasObject { return widget.NewCard("Title", "Subtitle", wrapped(8)) },
		"card, untitled": func() core.CanvasObject { return widget.NewCard("", "", wrapped(8)) },
		"card, image": func() core.CanvasObject {
			c := widget.NewCard("", "Subtitle", wrapped(8))
			c.SetImage(canvas.NewImageFromResource(nil))
			return c
		},
		"accordion": func() core.CanvasObject {
			a := widget.NewAccordion(widget.NewAccordionItem("One", wrapped(5)), widget.NewAccordionItem("Closed", wrapped(20)), widget.NewAccordionItem("Three", wrapped(9)))
			a.SetMultiOpen(true)
			a.Open(0)
			a.Open(2)
			return a
		},
		"carousel":     func() core.CanvasObject { return widget.NewCarousel(wrapped(3), wrapped(9)) },
		"badge":        func() core.CanvasObject { return widget.NewBadgeWithCount(wrapped(8), 3) },
		"tooltip":      func() core.CanvasObject { return widget.NewTooltip(wrapped(8), "tip") },
		"context menu": func() core.CanvasObject { return widget.NewContextMenu(wrapped(8)) },
		"swipe area":   func() core.CanvasObject { return widget.NewSwipeArea(wrapped(8), nil) },
		"interactive":  func() core.CanvasObject { return widget.NewInteractive(wrapped(8)) },
		"simple widget": func() core.CanvasObject {
			text, bg := wrapped(8), canvas.NewRectangle(color.Black)
			return widget.NewSimpleWidget(func() []core.CanvasObject { return []core.CanvasObject{bg, text} }, nil)
		},
		"chip group": func() core.CanvasObject {
			return widget.NewChipGroup([]string{"Apples", "Pears", "Oranges", "Lemons", "Bananas", "Cherries", "Plums", "Figs", "Dates"}, true, nil)
		},
		"form": func() core.CanvasObject {
			item := widget.NewFormItem("Label", wrapped(8))
			item.HintText = "hint"
			f := widget.NewForm(item, widget.NewFormItem("Other", widget.NewEntry()))
			f.SetOnSubmit(func() {})
			return f
		},
		"rich entry": func() core.CanvasObject {
			e := widget.NewRichEntry()
			e.SetWrapping(bellui.TextWrapWord)
			e.SetSegments([]widget.RichTextSegment{&widget.TextSegment{Text: strings.Repeat("several words that wrap ", 8)}})
			return e
		},
		"rich text with a table": func() core.CanvasObject {
			r := widget.NewRichText(&widget.TableSegment{
				Header: []string{"Name", "What it is"},
				Rows: [][]string{
					{"One", strings.Repeat("several words that wrap ", 6)},
					{"Two, wrapping too", strings.Repeat("unevenly_long words ", 5)},
				},
			}, &widget.TextSegment{Text: strings.Repeat("after it ", 20)})
			r.SetWrapping(bellui.TextWrapWord)
			return r
		},
		"nested": func() core.CanvasObject {
			return widget.NewCard("Title", "", container.NewVBox(wrapped(3),
				container.NewThemeOverride(widget.NewCard("", "Sub", wrapped(6)), test.NewTheme()), wrapped(2)))
		},
	}
}

// openAll selects each page of o once at size, and the first again: a page has
// no width before, so MinSize does not know how its text wraps.
func openAll(o core.CanvasObject, size geo.Size) {
	o.Resize(size)
	switch o := o.(type) {
	case *container.AppTabs:
		o.SelectIndex(1)
		tree.CatchUpAll()
		o.SelectIndex(0)
	case *container.DocTabs:
		o.SelectIndex(1)
		tree.CatchUpAll()
		o.SelectIndex(0)
	case *widget.Carousel:
		for _, i := range []int{1, 0} {
			o.SetCurrentItemSilently(i)
			o.Refresh()
			tree.CatchUpAll()
		}
	}
}

var holderWidths = []float32{610, 403.5, 290}

// Each answers the height it turns out to need, without having had the width,
// and asking changes nothing.
func TestHolders_HeightForWidth(t *testing.T) {
	test.NewTempApp(t)
	for name, build := range holders() {
		t.Run(name, func(t *testing.T) {
			var heights []float32
			for _, width := range holderWidths {
				for _, from := range []float32{0, 700} {
					o := build()
					w := test.NewTempWindow(t, container.NewWithoutLayout(o))
					w.Resize(geo.NewSize(1000, 1000))
					if from > 0 {
						o.Resize(geo.NewSize(from, 900))
					}
					before := geometry(o)
					height := o.HeightForWidth(width)
					require.Equal(t, before, geometry(o), "asking moved something")
					require.Equal(t, height, o.HeightForWidth(width), "asked twice")

					settled := build()
					w = test.NewTempWindow(t, container.NewWithoutLayout(settled))
					w.Resize(geo.NewSize(1000, 1000))
					openAll(settled, geo.NewSize(width, height))
					for i := range 5 {
						settled.Resize(geo.NewSize(width, height+float32(i%2))) // so that each lays out
						settled.Refresh()
					}
					assert.InDelta(t, settled.MinSize().Height, height, 0.01, "from %v to %v", from, width)
					heights = append(heights, height)
				}
			}
			assert.Greater(t, heights[len(heights)-1], heights[0], "nothing wrapped")
		})
	}
}

// The first layout at a new width puts everything where later ones do.
func TestHolders_FirstLayoutAtAWidthIsFinal(t *testing.T) {
	test.NewTempApp(t)
	all := holders()
	for name, content := range map[string]func() core.CanvasObject{
		"scrolled":         func() core.CanvasObject { return container.NewVBox(wrapped(150), wrapped(3)) },
		"scrolled, fits":   func() core.CanvasObject { return container.NewVBox(wrapped(4), wrapped(3)) },
		"scrolled, nearly": func() core.CanvasObject { return container.NewVBox(wrapped(70), wrapped(3)) },
	} {
		all[name] = func() core.CanvasObject { return container.NewVScroll(content()) }
	}
	all["scrolled in both directions"] = func() core.CanvasObject { return container.NewScroll(wrapped(150)) }
	all["clip"] = func() core.CanvasObject { return container.NewClip(wrapped(150)) }
	all["path clip"] = func() core.CanvasObject { return container.NewPathClip(nil, wrapped(150)) }

	for name, build := range all {
		t.Run(name, func(t *testing.T) {
			for _, height := range []float32{420, 110} { // in the lower one, all have their least height
				for _, width := range holderWidths {
					o := build()
					w := test.NewTempWindow(t, container.NewWithoutLayout(o))
					w.Resize(geo.NewSize(1000, 1000))
					o.Resize(geo.NewSize(700, height))
					o.Refresh()
					o.Resize(geo.NewSize(width, height))
					first := geometry(o)
					for range 3 {
						o.Refresh()
					}
					assert.Equal(t, geometry(o), first, "at %v by %v", width, height)
				}
			}
		})
	}
}

// Tabs down the side of pages lower than they are get the height that shows
// them all, where there is one.
func TestAppTabs_HeightForWidth_LowPages(t *testing.T) {
	test.NewTempApp(t)
	tabs := container.NewAppTabs(container.NewTabItem("One", wrapped(1)), container.NewTabItem("Two", wrapped(1)))
	tabs.SetTabLocation(container.TabLocationLeading)
	height := tabs.HeightForWidth(500)
	tabs.Resize(geo.NewSize(500, height))
	assert.LessOrEqual(t, tabs.MinSize().Height, height)
	assert.Contains(t, test.RenderObjectToMarkup(tabs), "Two")
	assert.Equal(t, height, tabs.HeightForWidth(500))
}

// An inner window dragged narrower stays as tall as its content needs.
func TestMultipleWindows_ResizedNarrower(t *testing.T) {
	test.NewTempApp(t)
	inner := container.NewInnerWindow("Title", wrapped(20))
	w := test.NewTempWindow(t, container.NewMultipleWindows(inner))
	w.Resize(geo.NewSize(1000, 1000))
	inner.Resize(geo.NewSize(700, 10))
	objs := test.WidgetRenderer(inner).Objects()
	corner := objs[len(objs)-1].(event.Draggable)
	corner.Dragged(&event.DragEvent{Dragged: geo.NewDelta(-400, 0)})
	assert.Equal(t, float32(300), inner.Size().Width)
	assert.Equal(t, inner.MinSize().Height, inner.Size().Height)
}
