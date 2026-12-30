package layout_test

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

func square() *bellui.Container {
	r := canvas.NewRectangle(nil)
	r.SetMinSize(geo.NewSize(20, 20))
	return bellui.NewContainer(layout.NewAspectStackLayout(1), r)
}

// picture is an image of 2:1 that was given no size.
func picture() *canvas.Image {
	i := canvas.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 80, 40)))
	i.SetFillMode(canvas.ImageFillContain)
	return i
}

func flexRow(flex ...float32) *layout.FlexHBoxLayout {
	return &layout.FlexHBoxLayout{Flex: flex, Padding: 10, ExactPadding: true}
}

func inSize(o core.CanvasObject, w, h float32) core.CanvasObject {
	o.Resize(geo.NewSize(w, h))
	return o
}

func TestByHeight_RowsGiveTheWidth(t *testing.T) {
	test.NewTempApp(t)

	for name, row := range map[string]func(o core.CanvasObject) core.CanvasObject{
		"hbox":   func(o core.CanvasObject) core.CanvasObject { return bellui.NewContainer(layout.NewHBoxLayout(), o) },
		"flex":   func(o core.CanvasObject) core.CanvasObject { return bellui.NewContainer(flexRow(0), o) },
		"left":   func(o core.CanvasObject) core.CanvasObject { return container.NewBorder(nil, nil, o, nil) },
		"right":  func(o core.CanvasObject) core.CanvasObject { return container.NewBorder(nil, nil, nil, o) },
		"nested": func(o core.CanvasObject) core.CanvasObject { return container.NewHBox(container.NewHBox(o)) },
		"scroll": func(o core.CanvasObject) core.CanvasObject { return container.NewHScroll(container.NewHBox(o)) },
	} {
		t.Run(name, func(t *testing.T) {
			s := square()
			inSize(row(s), 500, 100)
			assert.Equal(t, geo.NewSize(100, 100), s.Size())

			p := picture()
			inSize(row(p), 500, 100)
			assert.Equal(t, geo.NewSize(200, 100), p.Size(), "an image keeps its shape")

			sized := picture()
			sized.SetMinSize(geo.NewSize(32, 32))
			inSize(row(sized), 500, 100)
			assert.Equal(t, float32(32), sized.Size().Width, "an image with a size of its own")

			stretched := picture()
			stretched.SetFillMode(canvas.ImageFillStretch)
			inSize(row(stretched), 500, 100)
			assert.Equal(t, float32(1), stretched.Size().Width, "an image with no shape to keep")
		})
	}
}

func TestByHeight_HoldersPassItOn(t *testing.T) {
	test.NewTempApp(t)
	for name, c := range map[string]struct {
		hold func(o core.CanvasObject) core.CanvasObject
		want float32
	}{
		"stack":  {func(o core.CanvasObject) core.CanvasObject { return container.NewStack(o) }, 100},
		"padded": {func(o core.CanvasObject) core.CanvasObject { return container.NewPadded(o) }, 100},
		"custom": {func(o core.CanvasObject) core.CanvasObject {
			return bellui.NewContainer(layout.NewCustomPaddedLayout(5, 15, 1, 2), o)
		}, 83},
		"boundary": {func(o core.CanvasObject) core.CanvasObject { return container.NewRepaintBoundary(o) }, 100},
		"opacity":  {func(o core.CanvasObject) core.CanvasObject { return container.NewOpacity(o, 0.5) }, 100},
		"theme":    {func(o core.CanvasObject) core.CanvasObject { return container.NewThemeOverride(o, test.Theme()) }, 100},
		"rtl": {func(o core.CanvasObject) core.CanvasObject {
			return container.NewDirectionScope(o, bellui.TextDirectionRTL)
		}, 100},
		"path": {func(o core.CanvasObject) core.CanvasObject {
			return container.NewPathClip(canvas.NewPath(func(*canvas.Path) {}), o)
		}, 100},
		"renderer": {func(o core.CanvasObject) core.CanvasObject {
			return newHolder(func() core.WidgetRenderer { return widget.NewRenderer(o).Build() })
		}, 100},
		"simple renderer": {func(o core.CanvasObject) core.CanvasObject {
			return newHolder(func() core.WidgetRenderer { return widget.NewSimpleRenderer(o) })
		}, 100},
		"border": {func(o core.CanvasObject) core.CanvasObject {
			end := canvas.NewRectangle(nil)
			end.SetMinSize(geo.NewSize(5, 26))
			return bellui.NewContainer(layout.NewBorderLayout(nil, end, nil, nil), o, end)
		}, 100 - 26 - test.Theme().Size("padding")},
	} {
		t.Run(name, func(t *testing.T) {
			o := c.hold(square())
			inSize(container.NewHBox(o), 500, 100)
			assert.InDelta(t, c.want, o.Size().Width, 0.01)
			assert.Zero(t, core.CanvasObject(c.hold(widget.NewLabel("x"))).(core.WidthForHeighter).WidthForHeight(100), "nothing to ask for")
		})
	}
}

type holder struct {
	widget.BaseWidget
	render func() core.WidgetRenderer
}

func newHolder(render func() core.WidgetRenderer) *holder {
	h := &holder{render: render}
	h.ExtendBaseWidget(h)
	return h
}

func (h *holder) CreateRenderer() core.WidgetRenderer { return h.render() }

// The square gets no more than leaves what is beside it as it needs to be.
func TestByHeight_NothingBesideItSuffers(t *testing.T) {
	test.NewTempApp(t)
	rows := map[string]func(text, sq core.CanvasObject) core.CanvasObject{
		"hbox": func(text, sq core.CanvasObject) core.CanvasObject { return container.NewHBox(text, sq) },
		"flex": func(text, sq core.CanvasObject) core.CanvasObject {
			return bellui.NewContainer(flexRow(0, 0), text, sq)
		},
		"flex text": func(text, sq core.CanvasObject) core.CanvasObject {
			return bellui.NewContainer(flexRow(1, 0), text, sq)
		},
		"border": func(text, sq core.CanvasObject) core.CanvasObject {
			return container.NewBorder(nil, nil, nil, sq, text)
		},
	}
	for name, build := range rows {
		t.Run(name, func(t *testing.T) {
			grew := 0
			for words := 1; words <= 30; words++ {
				for _, width := range []float32{250, 400, 610} {
					for _, more := range []float32{0, 20, 100} {
						text, sq := wrapped(words), square()
						row := build(text, sq)
						h := row.HeightForWidth(width) + more
						inSize(row, width, h)
						require.LessOrEqual(t, text.HeightForWidth(text.Size().Width), h+0.01, "%d words in %v", words, width)
						require.LessOrEqual(t, sq.Position().X+sq.Size().Width, width+0.5)
						if sq.Size().Width > 20 {
							grew++
						}
					}
				}
			}
			assert.Greater(t, grew, 90, "the square hardly ever got more")
		})
	}
}

func TestByHeight_TextIsNotCut(t *testing.T) {
	test.NewTempApp(t)
	for _, flex := range []float32{0, 1} {
		title, sq := widget.NewLabel("The title of a song"), square()
		title.SetTruncation(bellui.TextTruncateEllipsis)
		inSize(bellui.NewContainer(flexRow(flex, 0), title, sq), 300, 280)
		assert.GreaterOrEqual(t, title.Size().Width, title.FitWidth()-0.02, "flex %v", flex)
		assert.Greater(t, sq.Size().Width, float32(80), "the square has the rest")
	}
}

func TestByHeight_NothingGetsLessThanItsMinSize(t *testing.T) {
	test.NewTempApp(t)
	button, sq := widget.NewButton("A button", nil), square()
	inSize(bellui.NewContainer(flexRow(1, 0), button, sq), 300, 280)
	assert.GreaterOrEqual(t, button.Size().Width, button.MinSize().Width-0.02)
	assert.Greater(t, sq.Size().Width, float32(100))
}

func TestByHeight_FlexLimits(t *testing.T) {
	test.NewTempApp(t)
	size := func(change func(l *layout.FlexHBoxLayout)) float32 {
		l, sq := flexRow(0), square()
		change(l)
		inSize(bellui.NewContainer(l, sq), 500, 100)
		return sq.Size().Width
	}
	assert.Equal(t, float32(70), size(func(l *layout.FlexHBoxLayout) { l.MaxWidth = []float32{70} }))
	assert.Equal(t, float32(60), size(func(l *layout.FlexHBoxLayout) { l.MaxHeight = []float32{60} }), "as wide as it is high")
	assert.Equal(t, float32(20), size(func(l *layout.FlexHBoxLayout) { l.CrossAlign = layout.CrossCenter }), "not stretched")
	assert.Equal(t, float32(50), size(func(l *layout.FlexHBoxLayout) {
		l.CrossAlign, l.MinHeight = layout.CrossCenter, []float32{50}
	}), "not stretched, and 50 high")

	l := flexRow(0, 0)
	l.MaxWidth = []float32{70}
	assert.Equal(t, float32(70+10+100), l.WidthForHeight([]core.CanvasObject{square(), square()}, 100))
}

// A shelf of covers is as wide as they like to be, and scrolls.
func TestByHeight_ScrolledShelf(t *testing.T) {
	test.NewTempApp(t)
	a, b, c := square(), picture(), square()
	shelf := bellui.NewContainer(layout.NewCustomPaddedHBoxLayout(10), a, b, c)
	inSize(container.NewHScroll(shelf), 150, 100)
	assert.Equal(t, geo.NewSize(100+10+200+10+100, 100), shelf.Size())
	assert.Equal(t, float32(200), b.Size().Width)
}

func TestByHeight_SpacersGetTheRest(t *testing.T) {
	test.NewTempApp(t)
	a, b := square(), square()
	inSize(bellui.NewContainer(layout.NewCustomPaddedHBoxLayout(10), a, layout.NewSpacer(), b), 500, 100)
	assert.Equal(t, float32(100), a.Size().Width)
	assert.Equal(t, geo.NewPos(400, 0), b.Position())
}

// A row on a short screen of DaySong, listen_tab.pxf: 206 by hand there.
func TestByHeight_CoverRow(t *testing.T) {
	test.NewTempApp(t)
	for h, want := range map[float32]float32{200: 200, 260: 260, 300: 300} {
		sq := square()
		side := func() core.CanvasObject { return canvas.NewRectangle(nil) }
		inSize(bellui.NewContainer(flexRow(1, 0, 1), side(), sq, side()), 780, h)
		assert.Equal(t, want, sq.Size().Width)
	}
}

func TestByHeight_TwoShareAShortRow(t *testing.T) {
	test.NewTempApp(t)
	for name, l := range map[string]core.Layout{"hbox": layout.NewCustomPaddedHBoxLayout(10), "flex": flexRow(0, 0)} {
		a, b := square(), square()
		inSize(bellui.NewContainer(l, a, b), 160, 100)
		assert.InDelta(t, 75, a.Size().Width, 1, name)
		assert.InDelta(t, 75, b.Size().Width, 1, name)
		assert.LessOrEqual(t, b.Position().X+b.Size().Width, float32(160.02), name)
	}
}

// What is too tall for the row at any width is no reason to give nothing.
func TestByHeight_BesideSomethingTooTall(t *testing.T) {
	test.NewTempApp(t)
	tall, sq := canvas.NewRectangle(nil), square()
	tall.SetMinSize(geo.NewSize(30, 150))
	inSize(bellui.NewContainer(flexRow(1, 0), tall, sq), 400, 100)
	assert.Equal(t, float32(100), sq.Size().Width)
}

// unasking wants no width for its height, and counts how often it is asked for
// its MinSize.
type unasking struct {
	*canvas.Rectangle
	n int
}

func (u *unasking) MinSize() geo.Size {
	u.n++
	return u.Rectangle.MinSize()
}

func (u *unasking) HeightForWidth(float32) float32 { return u.MinSize().Height }

func (u *unasking) WidthForHeight(float32) float32 { return 0 }

// Every object is asked for its width in each frame it is resized in, and each
// asks what is in it, so an object that wants none must cost no MinSize. When it
// did, DaySong's main screen took up to 25% longer to resize than in v1 (#2161).
func TestByHeight_NoWishCostsNoMinSize(t *testing.T) {
	test.NewTempApp(t)
	for name, hold := range map[string]func(o core.CanvasObject) core.CanvasObject{
		"row":    func(o core.CanvasObject) core.CanvasObject { return container.NewHBox(o) },
		"flex":   func(o core.CanvasObject) core.CanvasObject { return bellui.NewContainer(flexRow(1), o) },
		"stack":  func(o core.CanvasObject) core.CanvasObject { return container.NewStack(o) },
		"padded": func(o core.CanvasObject) core.CanvasObject { return container.NewPadded(o) },
		"custom": func(o core.CanvasObject) core.CanvasObject {
			return bellui.NewContainer(layout.NewCustomPaddedLayout(1, 2, 3, 4), o)
		},
		"left":   func(o core.CanvasObject) core.CanvasObject { return container.NewBorder(nil, nil, o, nil) },
		"right":  func(o core.CanvasObject) core.CanvasObject { return container.NewBorder(nil, nil, nil, o) },
		"middle": func(o core.CanvasObject) core.CanvasObject { return container.NewBorder(nil, nil, nil, nil, o) },
	} {
		t.Run(name, func(t *testing.T) {
			o := &unasking{Rectangle: canvas.NewRectangle(nil)}
			held := hold(o)
			o.n = 0
			assert.Zero(t, held.(core.WidthForHeighter).WidthForHeight(100))
			assert.Zero(t, o.n)
		})
	}
}
