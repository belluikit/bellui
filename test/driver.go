package test

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/async"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/memcanvas"
	"github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/internal/painter/software"
	intRepo "github.com/belluikit/bellui/v2/internal/repository"
	"github.com/belluikit/bellui/v2/internal/thread"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/storage/repository"
)

var (
	_ bellui.PositionMappingDriver = (*driver)(nil)
	_ bellui.OnScreenDriver        = (*driver)(nil)
)

// SoftwarePainter describes a simple type that can render canvases
type SoftwarePainter = memcanvas.Painter

type driver struct {
	device       device
	painter      SoftwarePainter
	windows      []bellui.Window
	windowsMutex sync.RWMutex
}

// doMutex serializes all Do/DoAndWait callbacks, matching the real drivers'
// guarantee that callbacks never run concurrently and establishing the
// happens-before edges that make background→UI flows testable under -race.
//
// It is package-level — shared across driver instances — rather than
// per-driver (pre-rebrand tracker #1049): tests in a package each create their own test app, so a
// goroutine leaked from (or still in flight at the end of) one test would
// otherwise hold the previous driver's mutex while the next test's work holds
// the new driver's, and nothing serializes the two. Tests are inherently
// serial per package, so over-serializing across instances costs nothing and
// matches the single-main-thread guarantee the real drivers provide globally.
var (
	doMutex sync.Mutex
	doOwner atomic.Uint64 // goroutine ID currently holding doMutex, for reentrancy
)

// Declare conformity with Driver
var _ bellui.Driver = (*driver)(nil)

// NewDriver sets up and registers a new dummy driver for test purpose
func NewDriver() bellui.Driver {
	drv := &driver{windowsMutex: sync.RWMutex{}}
	repository.Register("file", intRepo.NewFileRepository())

	httpHandler := intRepo.NewHTTPRepository()
	repository.Register("http", httpHandler)
	repository.Register("https", httpHandler)

	// make a single dummy window for rendering tests
	drv.CreateWindow("")

	return drv
}

// NewDriverWithPainter creates a new dummy driver that will pass the given
// painter to all canvases created
func NewDriverWithPainter(painter SoftwarePainter) bellui.Driver {
	return &driver{painter: painter}
}

// DoFromGoroutine on a test driver runs the function synchronously on the calling
// goroutine, but serialized under a driver-level mutex so that concurrent callers
// (a background worker using bellui.Do and a test reading via bellui.DoAndWait) are
// mutually exclusive with a happens-before edge between them, as on real drivers.
// The wait flag is ignored as execution is always synchronous; nested calls from
// within a running callback execute inline.
//
// The called-from-main check only applies once a main goroutine has been
// registered. Until then the mobile build reports every goroutine as main, and
// the check would hand each callback to a bare goroutine outside the mutex: Do
// callbacks then ran concurrently with each other and DoAndWait did not wait
// (#639).
func (d *driver) DoFromGoroutine(f func(), wait bool) {
	switch probe {
	case "1":
		option1(f, wait)
		return
	case "5":
		option5(f)
		return
	case "4":
		option4(f)
		return
	}
	if !thread.MainGoroutineRegistered() {
		doSerialized(f)
		return
	}
	async.EnsureNotMain(func() { doSerialized(f) })
}

// DoRunsInline reports true: DoFromGoroutine runs the call at once, behind the
// driver lock, and never posts it (bellui.DoRunsInline).
func (d *driver) DoRunsInline() bool { return true }

func doSerialized(f func()) {
	gid := thread.GoroutineID()
	if doOwner.Load() == gid {
		f() // nested bellui.Do[AndWait] from within a callback we are running
		return
	}

	doMutex.Lock()
	doOwner.Store(gid)
	defer func() {
		doOwner.Store(0)
		doMutex.Unlock()
	}()
	f()
}

func (d *driver) AbsolutePositionForObject(co core.CanvasObject) geo.Position {
	c := d.CanvasForObject(co)
	if c == nil {
		return geo.NewPos(0, 0)
	}

	return intdriver.AbsolutePositionForObject(co, objectTrees(c))
}

// objectTrees returns c's content and overlays. In Bellui's own tests c can be
// another driver's canvas.
func objectTrees(c core.Canvas) []core.CanvasObject {
	return c.(interface{ ObjectTrees() []core.CanvasObject }).ObjectTrees()
}

// AbsolutePositionForPoint implements bellui.PositionMappingDriver.
func (d *driver) AbsolutePositionForPoint(co core.CanvasObject, pos geo.Position) geo.Position {
	c := d.CanvasForObject(co)
	if c == nil {
		return pos
	}
	return intdriver.AbsolutePositionForPoint(co, pos, objectTrees(c))
}

// PositionForAbsolutePoint implements bellui.PositionMappingDriver.
func (d *driver) PositionForAbsolutePoint(co core.CanvasObject, abs geo.Position) (geo.Position, bool) {
	c := d.CanvasForObject(co)
	if c == nil {
		return abs, false
	}
	return intdriver.PositionForAbsolutePoint(co, abs, objectTrees(c))
}

// AllWindows returns a copy, as the real drivers do: a caller that closes
// windows while ranging over the result (App.Quit does) would otherwise see
// the slice shift under it and reach a nil entry.
func (d *driver) AllWindows() []bellui.Window {
	d.windowsMutex.RLock()
	defer d.windowsMutex.RUnlock()
	return append([]bellui.Window(nil), d.windows...)
}

func (d *driver) CanvasForObject(obj core.CanvasObject) core.Canvas {
	return tree.CanvasNow(obj)
}

// IsOnScreen implements bellui.OnScreenDriver.
func (d *driver) IsOnScreen(obj core.CanvasObject) bool {
	return tree.InSight(obj)
}

func (d *driver) CreateWindow(title string) bellui.Window {
	c := memcanvas.New()
	if d.painter != nil {
		c.SetPainter(d.painter)
	} else {
		c.SetPainter(software.NewPainter())
	}

	w := &window{canvas: c, driver: d, title: title}

	d.windowsMutex.Lock()
	d.windows = append(d.windows, w)
	d.windowsMutex.Unlock()
	return w
}

func (d *driver) Device() bellui.Device {
	return &d.device
}

// RenderedTextSize looks up how bit a string would be if drawn on screen
func (d *driver) RenderedTextSize(text string, size float32, style bellui.TextStyle, source bellui.Resource) (geo.Size, float32) {
	return painter.RenderedTextSize(text, size, style, source)
}

func (d *driver) Run() {
	// no-op
}

func (d *driver) StartAnimation(a *bellui.Animation) {
	// currently no animations in test app, we just initialise it and leave
	a.Tick(1.0)
}

func (d *driver) StopAnimation(a *bellui.Animation) {
	// currently no animations in test app, do nothing
}

func (d *driver) Quit() {
	// no-op
}

func (d *driver) Clipboard() bellui.Clipboard {
	return nil
}

func (d *driver) removeWindow(w *window) {
	d.windowsMutex.Lock()
	i := 0
	for _, win := range d.windows {
		if win == w {
			break
		}
		i++
	}

	copy(d.windows[i:], d.windows[i+1:])
	d.windows[len(d.windows)-1] = nil // Allow the garbage collector to reclaim the memory.
	d.windows = d.windows[:len(d.windows)-1]

	d.windowsMutex.Unlock()
}

func (d *driver) DoubleTapDelay() time.Duration {
	return 300 * time.Millisecond
}

func (d *driver) SetDisableScreenBlanking(_ bool) {
	// no-op for test
}
