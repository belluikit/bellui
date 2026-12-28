package widget

import (
	"testing"
	"time"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
	"github.com/stretchr/testify/assert"
)

func TestActivity_Start(t *testing.T) {
	test.NewTempApp(t)
	test.ApplyTheme(t, test.NewTheme())

	a := NewActivity()
	w := test.NewWindow(a)
	defer w.Close()
	w.Resize(geo.NewSize(50, 50))

	img1 := w.Canvas().Capture()
	a.Start()
	time.Sleep(time.Millisecond * 50)
	img2 := w.Canvas().Capture()
	a.Stop()

	assert.NotEqual(t, img1, img2)
}

func TestActivity_Stop(t *testing.T) {
	test.NewTempApp(t)
	test.ApplyTheme(t, test.NewTheme())

	a := NewActivity()
	w := test.NewWindow(a)
	defer w.Close()
	w.Resize(geo.NewSize(50, 50))

	a.Start()
	time.Sleep(time.Millisecond * 50)
	a.Stop()

	img1 := w.Canvas().Capture()
	time.Sleep(time.Millisecond * 50)
	img2 := w.Canvas().Capture()
	assert.Equal(t, img1, img2)
}

// A widget taken out of its window and put back gets a new renderer, which
// goes on as the app left it (#2154).
func TestActivity_GoesOnWithANewRenderer(t *testing.T) {
	test.NewTempApp(t)
	a := NewActivity()
	again := func() bool {
		cache.DestroyRenderer(a)
		return cache.Renderer(a).(*activityRenderer).wasStarted
	}
	assert.False(t, again())
	a.Start()
	assert.True(t, again())
	assert.True(t, again())
	a.Stop()
	assert.False(t, again())
}
