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
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// Arabic, then a Latin "!": in a right-to-left paragraph the "!" is drawn on
// the left of the Arabic, in a left-to-right one on its right (#1733).
const (
	arabic  = "مرحبا!"
	arabic2 = "سلام!"
	latin   = "Hello!"
)

// textShape renders o and returns its ink, column by column, across the
// middle half of the window, away from a widget's corners: pixels unlike o's
// own background (the commonest colour there), with the empty columns at
// either end trimmed. Trimming
// makes it the shape of what is drawn, wherever it is drawn: a text whose
// paragraph direction flips changes shape, a text that only moves does not.
func textShape(t *testing.T, o core.CanvasObject) []int {
	t.Helper()
	w := test.NewWindow(o)
	defer w.Close()
	w.Resize(geo.NewSize(240, 100))
	return inkShape(w.Canvas().Capture())
}

func inkShape(img image.Image) []int {
	b := img.Bounds()
	band := image.Rect(b.Min.X+20, b.Min.Y+b.Dy()/4, b.Max.X-20, b.Max.Y-b.Dy()/4)
	counts := map[color.Color]int{}
	var bg color.Color
	for x := band.Min.X; x < band.Max.X; x++ {
		for y := band.Min.Y; y < band.Max.Y; y++ {
			c := img.At(x, y)
			counts[c]++
			if bg == nil || counts[c] > counts[bg] {
				bg = c
			}
		}
	}
	var cols []int
	for x := band.Min.X; x < band.Max.X; x++ {
		n := 0
		for y := band.Min.Y; y < band.Max.Y; y++ {
			if img.At(x, y) != bg {
				n++
			}
		}
		cols = append(cols, n)
	}
	i, j := 0, len(cols)
	for i < j && cols[i] == 0 {
		i++
	}
	for j > i && cols[j-1] == 0 {
		j--
	}
	return cols[i:j]
}

func firstStrong(o core.CanvasObject) core.CanvasObject {
	return container.NewDirectionScope(o, bellui.TextDirectionFirstStrong)
}

// The text a widget draws itself, which its TextStyle does not reach, takes
// its direction from its letters inside a first-strong scope, and the layout
// around it does not mirror (#1733).
func TestDirectionScopeFirstStrong_WidgetText(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	widgets := map[string]func(string) core.CanvasObject{
		"Button": func(s string) core.CanvasObject { return widget.NewButton(s, nil) },
		"Chip":   func(s string) core.CanvasObject { return widget.NewChip(s, nil) },
		"Check":  func(s string) core.CanvasObject { return widget.NewCheck(s, nil) },
		"Card":   func(s string) core.CanvasObject { return widget.NewCard(s, "", nil) },
		"Select": func(s string) core.CanvasObject {
			sel := widget.NewSelect([]string{s}, nil)
			sel.SetSelected(s)
			return sel
		},
		// Centred, as a Label filling the window draws its text at the top,
		// above the band textShape reads with some fonts' metrics.
		"Label": func(s string) core.CanvasObject { return container.NewCenter(widget.NewLabel(s)) },
		"Tabs": func(s string) core.CanvasObject {
			return container.NewAppTabs(container.NewTabItem(s, canvas.NewRectangle(nil)))
		},
		"TopAppBar": func(s string) core.CanvasObject { return widget.NewTopAppBar(s, nil, nil) },
		"NavigationBar": func(s string) core.CanvasObject {
			return widget.NewNavigationBar([]*widget.NavigationBarItem{{Label: s, Icon: theme.HomeIcon()}}, nil)
		},
	}
	for name, mk := range widgets {
		t.Run(name, func(t *testing.T) {
			plain := textShape(t, mk(arabic))
			require.NotEmpty(t, plain, "nothing drawn")
			assert.NotEqual(t, plain, textShape(t, firstStrong(mk(arabic))),
				"the Arabic text kept the UI's direction inside the scope")
			// Latin text is left-to-right either way, and nothing around it
			// mirrors: the whole widget draws as it does outside the scope.
			assert.Equal(t, textShape(t, mk(latin)), textShape(t, firstStrong(mk(latin))),
				"the scope changed a Latin widget: its layout mirrored")
		})
	}

	// A Button centres its text, so a right-to-left layout scope changes only
	// the text's direction: the first-strong one must draw it the same.
	button := func() core.CanvasObject { return widget.NewButton(arabic, nil) }
	assert.Equal(t, textShape(t, container.NewDirectionScope(button(), bellui.DirectionRTL)),
		textShape(t, firstStrong(button())))
}

// A TextStyle whose Direction is not automatic keeps it inside the scope.
func TestDirectionScopeFirstStrong_ExplicitDirectionKept(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	ltr := func() core.CanvasObject {
		l := widget.NewLabel(arabic)
		l.SetAlignment(bellui.TextAlignCenter)
		l.SetTextStyle(bellui.TextStyle{Direction: bellui.TextDirectionLTR})
		return l
	}
	assert.Equal(t, textShape(t, ltr()), textShape(t, firstStrong(ltr())))
}

// Text changed outside a layout or paint walk (a binding, a timer) is laid
// out again in the scope's text direction.
func TestDirectionScopeFirstStrong_RefreshOutsideWalk(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	want := textShape(t, firstStrong(widget.NewButton(arabic2, nil)))
	require.NotEqual(t, textShape(t, widget.NewButton(arabic2, nil)), want)

	b := widget.NewButton(latin, nil)
	w := test.NewWindow(firstStrong(b))
	defer w.Close()
	w.Resize(geo.NewSize(240, 100))
	_ = w.Canvas().Capture()
	b.SetText(arabic2)
	assert.Equal(t, want, inkShape(w.Canvas().Capture()))
}

// The scope leaves layout to the direction it sits in, keeps its text
// direction through a layout scope inside it, and hands it to a popup a
// widget inside opens.
func TestDirectionScopeFirstStrong_Directions(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	inner := widget.NewLabel(arabic)
	nested := widget.NewLabel(arabic)
	content := container.NewVBox(inner, container.NewDirectionScope(nested, bellui.DirectionRTL))
	scope := container.NewDirectionScope(content, bellui.TextDirectionFirstStrong)
	w := test.NewWindow(scope)
	defer w.Close()
	w.Resize(geo.NewSize(240, 120))
	_ = w.Canvas().Capture()

	assert.Equal(t, bellui.DirectionLTR, container.DirectionOf(inner), "the layout mirrored")
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(inner))
	assert.Equal(t, bellui.DirectionRTL, container.DirectionOf(nested))
	assert.Equal(t, bellui.TextDirectionFirstStrong, driver.TextDirectionOf(nested),
		"a layout scope inside dropped the text direction")
	assert.Equal(t, bellui.DirectionAuto, driver.TextDirectionOf(scope), "a scope's own applies to its content")

	popup := widget.NewLabel(arabic)
	driver.InheritDirection(popup, inner)
	defer uidir.ForgetInherited(popup)
	got, ok := uidir.Inherited(popup)
	require.True(t, ok, "the popup inherited nothing")
	assert.Equal(t, uidir.Scope{Text: bellui.TextDirectionFirstStrong}, got,
		"a popup takes the text direction and no layout one")
}

// inkSpan returns the first and last columns of w with ink: pixels unlike the
// background at the left edge, halfway down.
func inkSpan(t *testing.T, w bellui.Window) (first, last int) {
	t.Helper()
	img := w.Canvas().Capture()
	b := img.Bounds()
	bg := img.At(b.Min.X+1, b.Min.Y+b.Dy()/2)
	first, last = -1, -1
	for x := b.Min.X + 1; x < b.Max.X-1; x++ {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			if img.At(x, y) != bg {
				if first < 0 {
					first = x
				}
				last = x
				break
			}
		}
	}
	return first, last
}

func leadingLabel(s string) *widget.Label {
	return widget.NewLabelWithStyle(s, bellui.TextAlignLeading, bellui.TextStyle{})
}

// onRight reports whether w's text sits in the right half of the window.
func onRight(t *testing.T, w bellui.Window) bool {
	t.Helper()
	first, last := inkSpan(t, w)
	require.GreaterOrEqual(t, first, 0, "nothing drawn")
	mid := int(w.Canvas().Size().Width) / 2
	return first > mid && last > mid
}

func labelWindow(o core.CanvasObject) bellui.Window {
	w := test.NewWindow(o)
	w.Resize(geo.NewSize(300, 48))
	return w
}

// An Arabic label in a left-to-right UI sits at the trailing edge inside the
// scope, as with TextDirectionFirstStrong on its TextStyle; a Latin one stays
// at the leading edge.
func TestDirectionScopeFirstStrong_LeadingEdge(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	for _, c := range []struct {
		name  string
		o     core.CanvasObject
		right bool
	}{
		{"Arabic outside", leadingLabel(arabic), false},
		{"Arabic inside", firstStrong(leadingLabel(arabic)), true},
		{"Latin inside", firstStrong(leadingLabel(latin)), false},
	} {
		w := labelWindow(c.o)
		assert.Equal(t, c.right, onRight(t, w), c.name)
		w.Close()
	}
}

// Text set outside a layout or paint walk, by a binding or a timer, and
// content a scope's Refresh adopts, are laid out in the scope's text
// direction: the edge a label is aligned to is fixed then, not when drawn.
func TestDirectionScopeFirstStrong_LaidOutOutsideWalk(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	l := leadingLabel(latin)
	w := labelWindow(firstStrong(l))
	defer w.Close()
	require.False(t, onRight(t, w))
	l.SetText(arabic)
	assert.True(t, onRight(t, w), "SetText laid the label out in the UI's direction")

	scope := container.NewDirectionScope(leadingLabel(latin), bellui.TextDirectionFirstStrong)
	w2 := labelWindow(container.NewStack(scope))
	defer w2.Close()
	require.False(t, onRight(t, w2))
	scope.SetContent(leadingLabel(arabic))
	scope.Refresh()
	assert.True(t, onRight(t, w2), "the scope's Refresh laid its new content out in the UI's direction")
}

// A layout scope inside a first-strong one keeps its text direction: Latin
// text in it stays left-to-right, though the layout is right-to-left.
func TestDirectionScopeFirstStrong_NestedLayoutScope(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	centred := func() core.CanvasObject {
		return widget.NewLabelWithStyle(latin, bellui.TextAlignCenter, bellui.TextStyle{})
	}
	rtl := func(o core.CanvasObject) core.CanvasObject {
		return container.NewDirectionScope(o, bellui.DirectionRTL)
	}
	require.NotEqual(t, textShape(t, centred()), textShape(t, rtl(centred())),
		"a Latin label in a right-to-left layout should end with its \"!\" first")
	assert.Equal(t, textShape(t, centred()), textShape(t, firstStrong(rtl(centred()))))
}

// StyledText runs whose direction is automatic take theirs from the letters
// of all the runs inside the scope.
func TestDirectionScopeFirstStrong_StyledText(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	// The second run has no letters: it follows the paragraph, which the
	// first run's Arabic makes right-to-left, so it draws as "2 - 1".
	styled := func(dir bellui.TextDirection) core.CanvasObject {
		st := bellui.TextStyle{Direction: dir}
		return canvas.NewStyledText([]canvas.TextRun{
			{Text: "مرحبا ", TextStyle: st}, {Text: "1 - 2", TextStyle: st},
		}, color.Black)
	}
	explicit := textShape(t, styled(bellui.TextDirectionFirstStrong))
	assert.NotEqual(t, textShape(t, styled(bellui.TextDirectionAuto)), explicit)
	assert.Equal(t, explicit, textShape(t, firstStrong(styled(bellui.TextDirectionAuto))))
}

// Text whose direction is automatic is measured in the scope's direction:
// "مرحبا " is wider by a fraction of a pixel laid out right to left, where
// its space ends the line, and a width measured outside the scope must not
// be reused inside it (#1733).
func TestDirectionScopeFirstStrong_Measured(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionLTR)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	const s = "مرحبا "
	width := func(dir bellui.TextDirection) float32 {
		size, _ := painter.RenderedTextSize(s, 14, bellui.TextStyle{Direction: dir}, nil)
		return size.Width
	}
	ltr := width(bellui.TextDirectionAuto) // cached outside every scope
	explicit := width(bellui.TextDirectionFirstStrong)
	if ltr == explicit {
		// Where no font has Arabic, as on the wasm runner, the text draws as
		// missing-glyph boxes, as wide either way, and nothing tells the
		// scope's width from the outside one.
		t.Skipf("the text measures %v both ways here: no font shapes Arabic", ltr)
	}

	fs := uidir.ScopeOf(bellui.TextDirectionFirstStrong)
	uidir.PushScope(fs)
	inScope := width(bellui.TextDirectionAuto)
	uidir.PopScope(fs)
	assert.Equal(t, explicit, inScope, "the scope reused the width measured outside it")
}
