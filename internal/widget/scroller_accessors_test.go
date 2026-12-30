package widget_test

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	pubWidget "github.com/belluikit/bellui/v2/widget"
)

func block(w, h float32) core.CanvasObject {
	r := canvas.NewRectangle(color.Black)
	r.SetMinSize(geo.NewSize(w, h))
	return r
}

type madeScroll struct {
	widget.Scroll
	made int
}

func (m *madeScroll) CreateRenderer() core.WidgetRenderer {
	m.made++
	return m.Scroll.CreateRenderer()
}

// Setting up a scroller nobody has drawn makes no renderer, and works before
// ExtendBaseWidget and without content.
func TestScroll_SettersBeforeItIsDrawn(t *testing.T) {
	test.NewTempApp(t)
	s := &madeScroll{}
	s.SetDirection(widget.ScrollVerticalOnly)
	assert.Equal(t, float32(32), s.HeightForWidth(10), "it has no content")
	s.ExtendBaseWidget(s)
	s.SetReserveBarSpace(true)
	s.SetHideShadows(true)
	s.SetInert(nil)
	s.SetContent(block(50, 500))
	s.ScrollToOffset(geo.NewPos(0, 100))
	assert.Zero(t, s.made)

	s.Resize(geo.NewSize(50, 50))
	assert.Equal(t, geo.NewPos(0, 100), s.Offset())
	assert.Equal(t, geo.NewPos(0, -100), s.Content().Position())
}

// An app gives a new scroller the offset the user left it at. Text that wraps has its
// height only once it has a width, so the offset has to wait for that.
func TestScroll_ScrollToOffsetBeforeTheFirstLayout(t *testing.T) {
	test.NewTempApp(t)
	text := pubWidget.NewLabel("One and two and three and four and five and six and seven and eight and nine and ten")
	text.SetWrapping(bellui.TextWrapWord)
	s := widget.NewVScroll(text)
	want := geo.NewPos(0, 150)
	s.ScrollToOffset(want)
	s.Resize(geo.NewSize(60, 40))
	assert.Greater(t, text.Size().Height, float32(190), "the case proves nothing")
	assert.Equal(t, want, s.Offset())

	s = widget.NewVScroll(block(50, 100))
	s.ScrollToOffset(geo.NewPos(0, 9000))
	s.Resize(geo.NewSize(50, 40))
	assert.Equal(t, geo.NewPos(0, 60), s.Offset(), "the first layout brings it into range")
}

func TestScroll_SetContentKeepsTheOffsetInRange(t *testing.T) {
	test.NewTempApp(t)
	s := widget.NewVScroll(block(50, 500))
	w := test.NewTempWindow(t, s)
	w.Resize(geo.NewSize(100, 100))
	view := s.Size().Height
	s.ScrollToOffset(geo.NewPos(0, 200))
	var told []geo.Position
	s.SetOnScrolled(func(p geo.Position) { told = append(told, p) })

	s.SetContent(block(50, 400))
	test.Frame(w.Canvas())
	assert.Equal(t, geo.NewPos(0, 200), s.Offset())
	assert.Equal(t, float32(-200), s.Content().Position().Y)
	assert.Empty(t, told)

	s.SetContent(block(50, 150))
	test.Frame(w.Canvas())
	want := geo.NewPos(0, 150-view)
	assert.Equal(t, want, s.Offset())
	assert.Equal(t, []geo.Position{want}, told)

	s.SetContent(nil)
	test.Frame(w.Canvas())
	assert.Zero(t, s.Offset())
	assert.Equal(t, geo.NewSize(32, 32), s.MinSize())
	assert.NotPanics(t, func() {
		s.Refresh()
		s.ScrollToBottom()
		s.Resize(geo.NewSize(40, 40))
		test.Scroll(w.Canvas(), geo.NewPos(5, 5), 0, -10)
	})
}

func TestScroll_ScrolledHandlerAndListeners(t *testing.T) {
	test.NewTempApp(t)
	s := widget.NewVScroll(block(50, 500))
	s.Resize(geo.NewSize(50, 50))
	var got []string
	say := func(who string) func(geo.Position) { return func(geo.Position) { got = append(got, who) } }
	remove := s.AddScrolledListener(say("a"))
	s.AddScrolledListener(say("b"))
	s.AddScrolledListener(say("c"))
	assert.Nil(t, s.OnScrolled())
	s.SetOnScrolled(say("handler"))
	assert.NotNil(t, s.OnScrolled())

	s.ScrollToOffset(geo.NewPos(0, 10))
	assert.Equal(t, []string{"handler", "a", "b", "c"}, got)

	got = nil
	remove()
	s.SetOnScrolled(nil)
	s.ScrollToBottom()
	assert.Equal(t, []string{"b", "c"}, got)

	got = nil
	s.ScrollToBottom()
	assert.Empty(t, got, "it is there already")
}

// wide is a layout that likes a width of twice the height.
type wide struct{}

func (wide) MinSize([]core.CanvasObject) geo.Size                         { return geo.NewSize(300, 300) }
func (wide) HeightForWidth([]core.CanvasObject, float32) float32          { return 300 }
func (wide) WidthForHeight(_ []core.CanvasObject, height float32) float32 { return 2 * height }
func (wide) Layout([]core.CanvasObject, geo.Size)                         {}

// A refresh places only the bars when the content has the size it needs. Another
// direction gives the same content another size all the same.
func TestScroll_SetDirectionAfterARefresh(t *testing.T) {
	test.NewTempApp(t)
	content := bellui.NewContainer(wide{})
	s := widget.NewVScroll(content)
	w := test.NewTempWindow(t, s)
	w.SetPadded(false)
	w.Resize(geo.NewSize(250, 200))
	s.Refresh()
	test.Frame(w.Canvas())
	assert.Equal(t, geo.NewSize(300, 300), content.Size())

	s.SetDirection(widget.ScrollHorizontalOnly)
	test.Frame(w.Canvas())
	assert.Greater(t, s.Size().Height, float32(150), "the case proves nothing")
	assert.Equal(t, 2*s.Size().Height, content.Size().Width)
}

func TestScroll_SetContentOutsideAWindowIsMeasuredAgain(t *testing.T) {
	test.NewTempApp(t)
	s := widget.NewHScroll(block(10, 40))
	box := bellui.NewContainer(layout.NewCustomPaddedVBoxLayout(0), s)
	assert.Equal(t, float32(40), box.HeightForWidth(60))
	s.SetContent(block(10, 70))
	assert.Equal(t, float32(70), box.HeightForWidth(60))
}
