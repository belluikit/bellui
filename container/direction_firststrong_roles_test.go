package container_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// roleWidth is how wide each widget is drawn: much wider than its text, so a
// text that follows its own direction and one that stays at the leading edge
// end up far apart.
const roleWidth = 400

// skipWithoutArabicGlyphs skips a test where an Arabic text draws no ink at
// all, so where it sits cannot be measured. Where no font has Arabic but
// missing glyphs draw as boxes (a bare Linux container), the tests run: they
// measure where the text sits, which the boxes show, not its shape.
func skipWithoutArabicGlyphs(t *testing.T) {
	t.Helper()
	w := test.NewWindow(canvas.NewText("مرحبا بالعالم", color.Black))
	defer w.Close()
	w.SetPadded(false)
	w.Resize(geo.NewSize(200, 40))
	img := w.Canvas().Capture()
	b := img.Bounds()
	bg := img.At(b.Max.X-1, b.Max.Y-1)
	ink := 0
	for x := b.Min.X; x < b.Max.X; x++ {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			if img.At(x, y) != bg {
				ink++
				break
			}
		}
	}
	if ink < 20 {
		t.Skipf("no font draws Arabic here (%d columns of ink)", ink)
	}
}

// textColumns returns the first and last columns where the captures of make(a)
// and make(b) differ, inside a first-strong scope 400 wide: where the widget
// draws its text, whatever borders, boxes or icons it draws around it, since
// those are the same in both.
func textColumns(t *testing.T, make func(string) core.CanvasObject, a, b string) (first, last int) {
	t.Helper()
	capture := func(s string) image.Image {
		w := test.NewWindow(container.NewVBox(container.NewDirectionScope(make(s), bellui.TextDirectionFirstStrong)))
		defer w.Close()
		w.SetPadded(false)
		w.Resize(geo.NewSize(roleWidth, 200))
		return w.Canvas().Capture()
	}
	ia, ib := capture(a), capture(b)
	require.Equal(t, ia.Bounds(), ib.Bounds())
	r := ia.Bounds()
	first, last = -1, -1
	for x := r.Min.X; x < r.Max.X; x++ {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			if ia.At(x, y) != ib.At(x, y) {
				if first < 0 {
					first = x
				}
				last = x
				break
			}
		}
	}
	require.GreaterOrEqual(t, first, 0, "the two texts drew the same")
	return first, last
}

// Inside a first-strong scope in a left-to-right UI, text that heads its own
// row or area sits at the edge its own direction gives, and a label that
// names a control beside it stays beside the control (#1735, decided by the
// owner). Latin text stays at the leading edge in every widget.
func TestDirectionScopeFirstStrong_TextByRole(t *testing.T) {
	test.NewTempApp(t)
	skipWithoutArabicGlyphs(t)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	const long = "A much longer second entry, wider than the first"
	for _, c := range []struct {
		name  string
		make  func(string) core.CanvasObject
		moves bool
	}{
		// Text that heads its own row or area.
		{"Card title", func(s string) core.CanvasObject { return widget.NewCard(s, "", nil) }, true},
		{"Card subtitle", func(s string) core.CanvasObject { return widget.NewCard("", s, nil) }, true},
		{"TopAppBar title", func(s string) core.CanvasObject { return widget.NewTopAppBar(s, nil, nil) }, true},
		{"InnerWindow title", func(s string) core.CanvasObject {
			return container.NewInnerWindow(s, widget.NewLabel(""))
		}, true},
		{"Select value", func(s string) core.CanvasObject {
			sel := widget.NewSelect([]string{s}, nil)
			sel.SetSelected(s)
			return sel
		}, true},
		{"Menu item", func(s string) core.CanvasObject {
			return widget.NewMenu(bellui.NewMenu("", bellui.NewMenuItem(s, func() {}),
				bellui.NewMenuItem(long, func() {})))
		}, true},
		// Labels that name a control beside them.
		{"Check", func(s string) core.CanvasObject { return widget.NewCheck(s, nil) }, false},
		{"Radio", func(s string) core.CanvasObject {
			return widget.NewRadioGroup([]string{s, long}, nil)
		}, false},
		{"Accordion header", func(s string) core.CanvasObject {
			return widget.NewAccordion(widget.NewAccordionItem(s, widget.NewLabel("")))
		}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, lastLatin := textColumns(t, c.make, "Hello world", "Howdy there")
			assert.Less(t, lastLatin, roleWidth/2, "Latin text left the leading edge")

			first, last := textColumns(t, c.make, "مرحبا بالعالم", "سلام عليكم يا")
			if c.moves {
				assert.Greater(t, first, roleWidth/2, "Arabic text stayed at the leading edge (ink %d..%d)", first, last)
			} else {
				assert.Less(t, last, roleWidth/2, "Arabic text left its control (ink %d..%d)", first, last)
			}
		})
	}
}

// The same rule in a right-to-left UI: a Latin title moves to the left end of
// its room, and a Latin label stays beside its box, which is on the right
// (#1735).
func TestDirectionScopeFirstStrong_TextByRoleRTL(t *testing.T) {
	test.NewTempApp(t)
	skipWithoutArabicGlyphs(t)
	bellui.SetLayoutDirection(bellui.DirectionRTL)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	t.Run("TopAppBar title moves", func(t *testing.T) {
		mk := func(s string) core.CanvasObject { return widget.NewTopAppBar(s, nil, nil) }
		_, last := textColumns(t, mk, "Hello world", "Howdy there")
		assert.Less(t, last, roleWidth/2, "the Latin title stayed at the bar's leading (right) edge")
		first, _ := textColumns(t, mk, "مرحبا بالعالم", "سلام عليكم يا")
		assert.Greater(t, first, roleWidth/2, "the Arabic title left the bar's leading (right) edge")
	})
	t.Run("Check label stays", func(t *testing.T) {
		mk := func(s string) core.CanvasObject { return widget.NewCheck(s, nil) }
		first, _ := textColumns(t, mk, "Hello world", "Howdy there")
		assert.Greater(t, first, roleWidth/2, "the Latin label left its box on the right")
	})
}
