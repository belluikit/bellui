package widget

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/auth"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	intWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/storage"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// A holder disables what it gets, and enables what leaves it, in the setter and
// not at the next frame: the app may ask before that.
func TestDisabledHolders_SettersActAtOnce(t *testing.T) {
	test.NewTempApp(t)
	g, bar, f := NewButtonGroup(), NewBottomAppBar(nil, nil), NewForm()
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewVBoxLayout(), g, bar, f))
	test.Frame(w.Canvas())
	g.Disable()
	bar.Disable()
	f.Disable()
	test.Frame(w.Canvas())

	b, fab, a, c := NewButton("a", nil), NewFAB(theme.HomeIcon(), nil), NewEntry(), NewEntry()
	g.SetButtons([]*Button{b})
	assert.True(t, b.Disabled())
	bar.SetFAB(fab)
	assert.True(t, fab.Disabled())
	f.Append("a", a)
	assert.True(t, a.Disabled())
	f.SetItems([]*FormItem{NewFormItem("c", c)})
	assert.True(t, c.Disabled())
	g.SetButtons(nil)
	assert.False(t, b.Disabled())
	bar.SetFAB(nil)
	assert.False(t, fab.Disabled())
	assert.False(t, a.Disabled())
}

func TestForm_SubmitWorksOnceTheInvalidItemLeft(t *testing.T) {
	test.NewTempApp(t)
	good, bad := NewEntry(), NewEntry()
	bad.Validator = func(string) error { return assert.AnError }
	f := NewForm(NewFormItem("good", good), NewFormItem("bad", bad))
	f.SetOnSubmit(func() {})
	w := test.NewTempWindow(t, f)
	test.Frame(w.Canvas())
	assert.True(t, f.submitButton.Disabled())
	f.SetItems(f.Items()[:1])
	test.Frame(w.Canvas())
	assert.False(t, f.submitButton.Disabled())
}

func TestAuthButton_LogoLeaves(t *testing.T) {
	test.NewTempApp(t)
	b := NewAuthButton("custom", "id", nil)
	require.Nil(t, b.preset().Logo)
	b.SetLogo(theme.HomeIcon())
	w := test.NewTempWindow(t, b)
	test.Frame(w.Canvas())
	r := cache.Renderer(b).(*authButtonRenderer)
	with := len(r.Objects())
	b.SetLogo(nil)
	test.Frame(w.Canvas())
	assert.Nil(t, r.logoImg)
	assert.Len(t, r.Objects(), with-1)
}

func TestAuthButton_SignInReachesHandlerAndListeners(t *testing.T) {
	test.NewTempApp(t)
	prev := authenticate
	t.Cleanup(func() { authenticate = prev })
	used := make(chan auth.OIDCConfig, 1)
	authenticate = func(cfg auth.OIDCConfig) (*auth.OIDCResult, error) {
		used <- cfg
		return &auth.OIDCResult{Email: "a@example.com"}, nil
	}
	heard := make(chan string, 2)
	b := NewAuthButton("google", "tapped", func(r auth.OIDCResult) { heard <- "handler " + r.Email })
	b.AddAuthenticatedListener(func(r auth.OIDCResult) { heard <- "listener " + r.Email })
	b.Tapped(&event.PointEvent{})
	b.SetClientID("later")
	for _, want := range []string{"handler a@example.com", "listener a@example.com"} {
		select {
		case got := <-heard:
			assert.Equal(t, want, got)
		case <-time.After(5 * time.Second):
			t.Fatal("not told: " + want)
		}
	}
	assert.Equal(t, "tapped", (<-used).ClientID, "it signs in with what was set at the tap")
}

func TestBadge_WithoutContent(t *testing.T) {
	test.NewTempApp(t)
	b := NewBadge(nil)
	assert.NotContains(t, cache.Renderer(b).Objects(), nil)
	b.SetContent(NewLabel("a"))
	b.SetContent(nil)
	assert.NotContains(t, cache.Renderer(b).Objects(), nil)
}

func TestCarousel_SetCurrentItemEndsTheSettle(t *testing.T) {
	c, w, drv, _ := newCarouselBench(t, false)
	test.Drag(w.Canvas(), carouselMid, -100, 0)
	require.Len(t, drv.started, 1)
	drv.started[0].Tick(0.5)
	require.NotZero(t, c.offset)
	c.SetCurrentItem(2)
	test.Frame(w.Canvas())
	assert.Zero(t, c.offset)
	assert.Contains(t, drv.stopped, drv.started[0])
	assert.Zero(t, c.items[2].Position().X)
	assert.True(t, c.items[2].Visible())
	assert.False(t, c.items[1].Visible())
}

func TestFileIcon_FromAFolderToAFile(t *testing.T) {
	test.NewTempApp(t)
	dir, err := os.Getwd()
	require.NoError(t, err)
	i := NewFileIcon(storage.NewFileURI(filepath.Join(dir, "testdata")))
	cache.Renderer(i)
	assert.Equal(t, theme.FolderIcon(), i.resource)
	i.SetURI(storage.NewFileURI("/path/to/a.mp3"))
	assert.Equal(t, theme.FileAudioIcon(), i.resource)
	assert.Equal(t, ".mp3", i.extension)
	i.SetURI(nil)
	assert.Empty(t, i.extension)
}

// The holder is no larger than before, so only a refresh lays out what is new.
func TestNewPartsAreLaidOutWithoutAResize(t *testing.T) {
	test.NewTempApp(t)
	i := NewInteractive(NewLabel("a"))
	bar := NewToolbar(NewToolbarAction(theme.HomeIcon(), nil))
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewGridLayoutWithRows(2), i, bar))
	w.Resize(geo.NewSize(300, 200))
	test.Frame(w.Canvas())
	content := NewLabel("b")
	i.SetContent(content)
	bar.SetItems([]ToolbarItem{NewToolbarSpacer(), NewToolbarAction(theme.InfoIcon(), nil)})
	test.Frame(w.Canvas())
	assert.Equal(t, i.Size(), content.Size())
	objects := cache.Renderer(bar).(*toolbarRenderer).items
	assert.NotZero(t, objects[1].Position().X)
	assert.False(t, objects[1].Size().IsZero())
}

func TestLoadingIndicator_ShapeOfTheSameRenderer(t *testing.T) {
	test.NewTempApp(t)
	l := NewLoadingIndicator(LoadingShapeRect)
	r := cache.Renderer(l).(*loadingRenderer)
	corner := func() float32 { return r.Objects()[0].(*canvas.Rectangle).CornerRadius() }
	assert.Equal(t, float32(8), corner())
	l.SetShape(LoadingShapeText)
	assert.Equal(t, float32(4), corner())
	l.SetShape(LoadingShapeCircle)
	assert.IsType(t, &canvas.Circle{}, r.Objects()[0])
	l.SetShape(LoadingShapeRect)
	assert.Equal(t, float32(8), corner())
}

func TestScrollIndicator_FollowsTheScrollItIsGiven(t *testing.T) {
	test.NewTempApp(t)
	scroll := func(length float32) *intWidget.Scroll {
		r := canvas.NewRectangle(nil)
		r.SetMinSize(geo.NewSize(40, length))
		s := intWidget.NewScroll(r)
		s.Resize(geo.NewSize(100, 100))
		return s
	}
	first, second := scroll(400), scroll(1000)
	si := NewScrollIndicator(first)
	w := test.NewTempWindow(t, si)
	w.Resize(geo.NewSize(200, 200))
	test.Frame(w.Canvas())
	si.SetScroll(second)
	test.Frame(w.Canvas())
	second.ScrollToOffset(geo.NewPos(0, 50))
	test.Frame(w.Canvas())
	assert.Equal(t, geo.NewPos(0, 50), si.offset)
	assert.Equal(t, float32(1000), si.contentSize.Height)
	si.SetScroll(nil)
	assert.Nil(t, si.removeListener)
	test.Frame(w.Canvas())
	assert.True(t, si.contentSize.IsZero())
}
