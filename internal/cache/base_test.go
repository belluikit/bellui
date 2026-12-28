package cache

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	ret := m.Run()
	testClearAll()
	os.Exit(ret)
}

func TestCacheClean(t *testing.T) {
	testClearAll()
	tm := &timeMock{}
	for k := 0; k < 2; k++ {
		tm.setTime(10, 10+k*10)
		cachedNow.Store(tm.now.UnixNano())
		for i := 0; i < 20; i++ {
			SetSvg(fmt.Sprintf("%d%d", k, i), nil, nil, i, i+1)
		}
	}
	lastClean.Store(tm.createTime(10, 20))

	tm.setTime(10, 30)
	Clean()
	assert.Equal(t, 40, svgs.Len(), "nothing has expired")
	assert.Equal(t, tm.now, getLastClean())

	tm.setTime(10, 35)
	Clean()
	assert.Less(t, getLastClean().UnixNano(), tm.now.UnixNano(), "less than 10 seconds after the last")

	tm.setTime(11, 12)
	Clean()
	assert.Equal(t, 20, svgs.Len())
	tm.setTime(11, 23)
	Clean()
	assert.Zero(t, svgs.Len())
}

// Time alone takes no renderer: a widget keeps its own while it is attached,
// and package tree says when that ends.
func TestCleanLeavesRenderers(t *testing.T) {
	testClearAll()
	tm := &timeMock{}
	tm.setTime(10, 0)
	destroyed := 0
	w := &dummyWidget{onDestroy: func() { destroyed++ }}
	c := &dummyCanvas{roots: []core.CanvasObject{w}}
	tree.SetRoot(w, c)
	Renderer(w)
	for i := range 5 {
		tm.setTime(12+2*i, 0)
		Clean()
		tree.Settle()
	}
	assert.Zero(t, destroyed)
	assert.True(t, IsRendered(w))

	CleanCanvas(c)
	assert.Equal(t, 1, destroyed)
	assert.False(t, IsRendered(w))
}

func TestCleanCanvas(t *testing.T) {
	destroyedRenderersCnt := 0
	testClearAll()

	dcanvas1 := &dummyCanvas{}
	dcanvas2 := &dummyCanvas{}
	t.Cleanup(func() {
		tree.DropCanvas(dcanvas1)
		tree.DropCanvas(dcanvas2)
	})

	for i := 0; i < 20; i++ {
		dwidget := &dummyWidget{onDestroy: func() {
			destroyedRenderersCnt++
		}}
		Renderer(dwidget)
		dcanvas1.roots = append(dcanvas1.roots, dwidget)
		tree.SetRoot(dwidget, dcanvas1)
	}

	for i := 0; i < 22; i++ {
		dwidget := &dummyWidget{onDestroy: func() {
			destroyedRenderersCnt++
		}}
		Renderer(dwidget)
		dcanvas2.roots = append(dcanvas2.roots, dwidget)
		tree.SetRoot(dwidget, dcanvas2)
	}

	assert.Equal(t, 42, renderers.Len())

	CleanCanvas(dcanvas1)
	assert.Equal(t, 22, renderers.Len())
	assert.Equal(t, 20, destroyedRenderersCnt)

	CleanCanvas(dcanvas2)
	assert.Equal(t, 0, renderers.Len())
	assert.Equal(t, 42, destroyedRenderersCnt)
}

func Test_expiringCache(t *testing.T) {
	tm := &timeMock{}
	tm.setTime(10, 10)

	c := &expiringCache{}
	assert.True(t, c.isExpired(tm.now))

	c.setAlive()

	tm.setTime(10, 20)
	assert.False(t, c.isExpired(tm.now))

	tm.setTime(10, 11)
	tm.now = tm.now.Add(ValidDuration)
	assert.True(t, c.isExpired(tm.now))
}

type dummyCanvas struct {
	core.Canvas
	roots []core.CanvasObject
}

func (c *dummyCanvas) ObjectTrees() []core.CanvasObject { return c.roots }

type dummyWidget struct {
	core.Widget
	onDestroy func()
}

func (w *dummyWidget) CreateRenderer() core.WidgetRenderer {
	return &dummyWidgetRenderer{widget: w}
}

type dummyWidgetRenderer struct {
	widget  *dummyWidget
	objects []core.CanvasObject
}

func (r *dummyWidgetRenderer) Destroy() {
	if r.widget.onDestroy != nil {
		r.widget.onDestroy()
	}
}

func (r *dummyWidgetRenderer) Layout(size geo.Size) {
}

func (r *dummyWidgetRenderer) MinSize() geo.Size {
	return geo.NewSize(0, 0)
}

func (r *dummyWidgetRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *dummyWidgetRenderer) Refresh() {
}

type timeMock struct {
	now time.Time
}

func (t *timeMock) createTime(min, sec int) time.Time {
	return time.Date(2021, time.June, 15, 2, min, sec, 0, time.UTC)
}

// setTime moves the clock and takes the per-frame sample at that time, as if a
// frame had been cleaned then.
func (t *timeMock) setTime(min, sec int) {
	t.now = time.Date(2021, time.June, 15, 2, min, sec, 0, time.UTC)
	timeNow = func() time.Time {
		return t.now
	}
	cachedNow.Store(t.now.UnixNano())
}

func testClearAll() {
	lastClean.Store(time.Time{})
	svgs.Clear()
	textTextures.Clear()
	objectTextures.Clear()
	renderers.Clear()
	timeNow = time.Now
	cachedNow.Store(time.Now().UnixNano())
}
