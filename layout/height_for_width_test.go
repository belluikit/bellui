package layout_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

func wrapped(words int) *widget.Label {
	l := widget.NewLabel(strings.TrimSpace(strings.Repeat("several words that wrap ", words)))
	l.SetWrapping(bellui.TextWrapWord)
	return l
}

// geometry is the position and size of every object in the tree of o.
func geometry(o core.CanvasObject) string {
	var b strings.Builder
	var walk func(o core.CanvasObject, depth int)
	walk = func(o core.CanvasObject, depth int) {
		fmt.Fprintf(&b, "%*s%T %v %v\n", depth, "", o, o.Position(), o.Size())
		if c, ok := o.(*bellui.Container); ok {
			for _, child := range kids.Of(c) {
				walk(child, depth+1)
			}
		}
	}
	walk(o, 0)
	return b.String()
}

type widthCase struct {
	name string
	make func() *bellui.Container
}

func widthCases() []widthCase {
	three := func(l core.Layout) func() *bellui.Container {
		return func() *bellui.Container {
			hidden := wrapped(40)
			hidden.Hide()
			return bellui.NewContainer(l, wrapped(2), hidden, widget.NewLabel("one line"), wrapped(5))
		}
	}
	return []widthCase{
		{"none", three(nil)},
		{"stack", three(layout.NewStackLayout())},
		{"padded", three(layout.NewPaddedLayout())},
		{"custom padded", three(layout.NewCustomPaddedLayout(3, 5, 7, 11))},
		{"vbox", three(layout.NewVBoxLayout())},
		{"hbox", three(layout.NewHBoxLayout())},
		{"center", three(layout.NewCenterLayout())},
		{"flex row", three(layout.NewFlexHBoxLayout([]float32{1, 1, 0, 2}))},
		{"flex column", three(layout.NewFlexVBoxLayout([]float32{0, 1, 0, 1}))},
		{"form", three(layout.NewFormLayout())},
		{"grid columns", three(layout.NewGridLayoutWithColumns(2))},
		{"grid rows", three(layout.NewGridLayoutWithRows(2))},
		{"grid wrap", three(layout.NewGridWrapLayout(geo.NewSize(90, 40)))},
		{"row wrap", three(layout.NewRowWrapLayout())},
		{"row wrap, padded", three(layout.NewRowWrapLayoutWithCustomPadding(9, 13))},
		{"grid adaptive", three(layout.NewAdaptiveGridLayout(3))},
		{"aspect", three(layout.NewAspectStackLayout(1.5))},
		{"flex row, limits", three(&layout.FlexHBoxLayout{
			Flex: []float32{1, 1, 0, 2}, MaxWidth: []float32{70}, MinWidth: []float32{0, 0, 90},
			CrossAlign: layout.CrossCenter, Padding: 6,
		})},
		{"flex column, limits", three(&layout.FlexVBoxLayout{
			MaxWidth: []float32{120}, MinHeight: []float32{0, 0, 60}, CrossAlign: layout.CrossStart,
		})},
		{"responsive", func() *bellui.Container {
			return layout.NewResponsiveLayout(layout.Responsive(wrapped(3), 1, .5), layout.Responsive(wrapped(5), 1, .5),
				widget.NewLabel("one line"), layout.Responsive(wrapped(2), .5, .25))
		}},
		{"border", func() *bellui.Container {
			top, bottom, left, right := wrapped(3), wrapped(4), widget.NewLabel("L"), widget.NewLabel("Right")
			return bellui.NewContainer(layout.NewBorderLayout(top, bottom, left, right), top, bottom, left, right, wrapped(6))
		}},
		{"border, tall side", func() *bellui.Container {
			left := wrapped(3)
			return bellui.NewContainer(layout.NewBorderLayout(nil, nil, left, nil), left, widget.NewLabel("one line"))
		}},
		{"form, long label", func() *bellui.Container {
			return bellui.NewContainer(layout.NewFormLayout(), wrapped(9), widget.NewLabel("x"), wrapped(1), wrapped(2))
		}},
		{"vbox, spacer", func() *bellui.Container {
			return bellui.NewContainer(layout.NewVBoxLayout(), wrapped(2), layout.NewSpacer(), wrapped(4), layout.NewSpacer(), wrapped(3))
		}},
		{"nested", func() *bellui.Container {
			inner := bellui.NewContainer(layout.NewPaddedLayout(), bellui.NewContainer(layout.NewVBoxLayout(), wrapped(3), wrapped(1)))
			head := wrapped(2)
			return bellui.NewContainer(layout.NewVBoxLayout(), wrapped(1),
				bellui.NewContainer(layout.NewBorderLayout(head, nil, nil, nil), head, inner), wrapped(4))
		}},
	}
}

// Each layout answers the height that its content turns out to need, without
// having been laid out at the width, and asking moves nothing.
func TestLayouts_HeightForWidth(t *testing.T) {
	test.NewTempApp(t)
	for _, tc := range widthCases() {
		t.Run(tc.name, func(t *testing.T) {
			for _, from := range []float32{0, 640} {
				for _, width := range []float32{610, 403.5, 250, 181} {
					c := tc.make()
					if from > 0 {
						c.Resize(geo.NewSize(from, 900))
					}
					before := geometry(c)
					height := c.HeightForWidth(width)
					require.Equal(t, before, geometry(c), "asking moved something")
					require.Equal(t, height, c.HeightForWidth(width), "asked twice")

					if c.Layout() == nil {
						require.Equal(t, c.MinSize().Height, height)
						continue
					}
					settled := tc.make()
					for range 4 {
						settled.Resize(geo.NewSize(width, height))
						settled.Refresh()
						settled.Layout().Layout(kids.Of(settled), settled.Size())
					}
					switch tc.name {
					case "aspect":
						// MinSize is of a box of any width, so only that the text fits
					default:
						assert.InDelta(t, settled.MinSize().Height, height, 0.01, "from %v to %v", from, width)
					}
					if tc.name == "grid wrap" {
						continue // its cells have a fixed size
					}
					for _, o := range kids.Of(settled) {
						if o.Visible() && o.Size().Width >= o.MinSize().Width {
							assert.GreaterOrEqual(t, o.Size().Height+0.01, o.MinSize().Height, "too low for a child, at %v", width)
							assert.LessOrEqual(t, o.Position().Y+o.Size().Height, height+0.01, "a child sticks out, at %v", width)
						}
					}
				}
			}
		})
	}
}

// The first layout at a new width puts everything where later ones do.
func TestLayouts_FirstLayoutAtAWidthIsFinal(t *testing.T) {
	test.NewTempApp(t)
	for _, tc := range widthCases() {
		if tc.name == "none" {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			for _, width := range []float32{610, 403.5, 250, 181} {
				c := tc.make()
				c.Resize(geo.NewSize(640, 900))
				c.Resize(geo.NewSize(width, 900))
				first := geometry(c)
				for range 3 {
					c.Refresh()
					c.Layout().Layout(kids.Of(c), c.Size())
				}
				assert.Equal(t, geometry(c), first, "at %v", width)
			}
		})
	}
}

// BenchmarkResizeWrappedText resizes a page of wrapped labels, in boxes nested
// to a depth, between two widths.
func BenchmarkResizeWrappedText(b *testing.B) {
	for _, depth := range []int{1, 4, 16} {
		b.Run(fmt.Sprintf("depth %d", depth), func(b *testing.B) {
			test.NewTempApp(b)
			page := bellui.NewContainer(layout.NewVBoxLayout())
			for range 20 {
				var o core.CanvasObject = wrapped(6)
				for range depth - 1 {
					o = bellui.NewContainer(layout.NewVBoxLayout(), o)
				}
				page.Add(o)
			}
			widths := []float32{400, 300}
			b.ResetTimer()
			for i := 0; b.Loop(); i++ {
				page.Resize(geo.NewSize(widths[i%2], 5000))
			}
		})
	}
}
