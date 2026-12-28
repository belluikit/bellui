package own_test

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// elsewhere runs f on a goroutine of its own and returns what it panicked with.
func elsewhere(f func()) (got any) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() { got = recover() }()
		f()
	}()
	<-done
	return got
}

type custom struct{ widget.DisableableWidget }

func (c *custom) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Black))
}

// Every base type names the method that was called, and where.
func TestCheck_NamesTheCall(t *testing.T) {
	if !own.Enabled {
		t.Skip("this build does not check")
	}
	test.NewTempApp(t)
	rect := canvas.NewRectangle(color.Black)
	text := canvas.NewText("t", color.Black)
	line, circle := canvas.NewLine(color.Black), canvas.NewCircle(color.Black)
	raster, img := canvas.NewRaster(nil), canvas.NewImageFromImage(nil)
	box := bellui.NewContainer(nil) // with no layout, which would ask rect too
	label := widget.NewLabel("l")
	mine := &custom{}
	mine.ExtendBaseWidget(mine)

	for want, call := range map[string]func(){
		"canvas.(*baseObject).Size":            func() { rect.Size() },
		"canvas.(*Rectangle).Hide":             func() { rect.Hide() },
		"canvas.(*Rectangle).Refresh":          func() { rect.Refresh() },
		"canvas.Refresh":                       func() { canvas.Refresh(rect) },
		"canvas.(*Text).MinSize":               func() { text.MinSize() },
		"canvas.(*Text).SetRotation":           func() { text.SetRotation(90) },
		"canvas.(*Line).Move":                  func() { line.Move(geo.NewPos(1, 1)) },
		"canvas.(*Circle).Resize":              func() { circle.Resize(geo.NewSize(1, 1)) },
		"canvas.(*Raster).SetPixels":           func() { raster.SetPixels(nil, 0, 0) },
		"canvas.(*Image).Refresh":              func() { img.Refresh() },
		"bellui.(*Container).Add":              func() { box.Add(rect) },
		"bellui.(*Container).Objects":          func() { box.Objects() },
		"container.NewVBox":                    func() { container.NewVBox() },
		"widget.(*BaseWidget).Refresh":         func() { label.Refresh() },
		"widget.(*DisableableWidget).Disable":  func() { mine.Disable() },
		"widget.(*DisableableWidget).Disabled": func() { mine.Disabled() },
		"widget.(*BaseWidget).Theme":           func() { mine.Theme() },
	} {
		t.Run(want, func(t *testing.T) {
			got, _ := elsewhere(call).(string)
			assert.Contains(t, got, "bellui: "+want+" was called from the wrong goroutine")
			assert.Contains(t, got, "own_test.go:")
			assert.Contains(t, got, "bellui.Do")

			assert.Nil(t, elsewhere(func() { bellui.DoAndWait(call) }), "inside DoAndWait")
			assert.NotPanics(t, call, "on the test's own goroutine, a subtest's here")
		})
	}
	got, _ := elsewhere(func() { go1(rect.Refresh) }).(string)
	require.Contains(t, got, "own_test.go:", "through a function of the app's own")
}

//go:noinline
func go1(f func()) { f() }

func TestCheck_AMethodStartedAsAGoroutine(t *testing.T) {
	if !own.Enabled {
		t.Skip("this build does not check")
	}
	done := make(chan any)
	was := own.SetRule(func() bool { return false })
	defer func() { own.SetRule(was) }()
	go func() {
		defer func() { done <- recover() }()
		own.Check()
	}()
	got, _ := (<-done).(string)
	assert.Contains(t, got, "wrong goroutine")
}

func TestCheck_ARightCallDoesNotAllocate(t *testing.T) {
	test.NewTempApp(t)
	own.Check()
	assert.Zero(t, testing.AllocsPerRun(100, own.Check))
}
