package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/cache"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

type myWidget struct {
	DisableableWidget

	refreshed chan bool
}

func (m *myWidget) Refresh() {
	m.refreshed <- true
}

func (m *myWidget) CreateRenderer() core.WidgetRenderer {
	m.ExtendBaseWidget(m)
	return internalWidget.NewSimpleRenderer(&bellui.Container{})
}

func TestApplyThemeCalled(t *testing.T) {
	widget := &myWidget{refreshed: make(chan bool, 10)}

	test.NewTempWindow(t, widget)
	bellui.CurrentApp().Settings().SetTheme(test.NewTheme())

	func() {
		select {
		case <-widget.refreshed:
		case <-time.After(1 * time.Second):
			assert.Fail(t, "Timed out waiting for theme apply")
		}
	}()
}

func TestApplyThemeCalledChild(t *testing.T) {
	child := &myWidget{refreshed: make(chan bool, 10)}
	parent := bellui.NewContainer(layout.NewVBoxLayout(), child)

	test.NewTempWindow(t, parent)
	bellui.CurrentApp().Settings().SetTheme(test.NewTheme())
	func() {
		select {
		case <-child.refreshed:
		case <-time.After(1 * time.Second):
			assert.Fail(t, "Timed out waiting for child theme apply")
		}
	}()
}

// themeRaceWidget is a minimal BaseWidget-backed widget used to exercise the
// pre-rebrand tracker #604 theme-cache race in isolation.
// A widget asked for its theme right after it left an override, or came into
// one, answers for where it is now, and not for where it was last refreshed.
func TestBaseWidget_ThemeRightAfterAMove(t *testing.T) {
	test.NewTempApp(t)

	w := newTestWidget(canvas.NewRectangle(color.Black)).(*testWidget)
	box := bellui.NewContainer(layout.NewStackLayout())
	over := test.NewTheme()
	cache.OverrideTheme(box, over)
	assert.Equal(t, theme.Current(), w.Theme())
	box.Add(w)
	assert.Equal(t, over, w.Theme())
	box.Remove(w)
	assert.Equal(t, theme.Current(), w.Theme())
}

func TestSimpleRenderer(t *testing.T) {
	test.NewTempApp(t)

	c := bellui.NewContainer(layout.NewStackLayout(),
		newTestWidget(canvas.NewRectangle(color.Gray{Y: 0x79})),
		newTestWidget(canvas.NewText("Hi", color.Black)),
	)

	window := test.NewWindow(c)
	defer window.Close()

	test.AssertImageMatches(t, "simple_renderer.png", window.Canvas().Capture())
}

type testWidget struct {
	BaseWidget
	obj core.CanvasObject
}

func newTestWidget(o core.CanvasObject) core.Widget {
	t := &testWidget{obj: o}
	t.ExtendBaseWidget(t)
	return t
}

func (t *testWidget) CreateRenderer() core.WidgetRenderer {
	return NewSimpleRenderer(t.obj)
}

func waitForBinding() {
	time.Sleep(time.Millisecond * 100) // data resolves on background thread
}

// TestBaseWidgetThemeDoesNotAllocate pins #492: asking a widget with no theme
// override for its theme allocates nothing.
func TestBaseWidgetThemeDoesNotAllocate(t *testing.T) {
	test.NewTempApp(t)
	w := &myWidget{}
	w.ExtendBaseWidget(w)
	w.Theme()
	assert.Zero(t, testing.AllocsPerRun(100, func() { w.Theme() }))
}
