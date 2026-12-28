package cache

import (
	"os"
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui/core"
)

var (
	ValidDuration     = 1 * time.Minute
	cleanTaskInterval = ValidDuration / 2

	lastClean                     atomic.Value // stores time.Time
	skippedCleanWithCanvasRefresh atomic.Bool

	// CleanHooks are additional cleanup functions called during each Clean() cycle.
	// Used to allow packages like painter to register cache sweeps without circular imports.
	CleanHooks []func()

	// themeCacheGen is bumped every time the text/svg caches are reset for a theme
	// or font change (ResetThemeCaches). Consumers that hold their own measurement
	// memo derived from the global metrics cache read ThemeCacheGeneration to drop
	// it in lock-step, so a theme swap or a late RegisterFontFallback (which pairs
	// ClearFontCache with ResetThemeCaches) never serves stale sizes (pre-rebrand tracker #896).
	themeCacheGen atomic.Uint64
	appThemeGen   atomic.Uint64 // see AppThemeGeneration

	// cachedNow is the clock sample, in Unix nanoseconds, that setAlive stamps
	// entries with. What keeps a renderer alive is the paint walk looking it up
	// (CachedRenderer) for every widget it visits, every frame, under the
	// object in the tree: a renderer kept under any other key is not (#1146).
	// Reading the clock there cost about 15% of a frame's CPU (#458). Clean
	// takes a new sample, once per frame on desktop and the web.
	cachedNow atomic.Int64

	// testing purpose only
	timeNow = time.Now
)

func init() {
	lastClean.Store(time.Time{})
	cachedNow.Store(time.Now().UnixNano())
	if t, err := time.ParseDuration(os.Getenv("BELLUI_CACHE")); err == nil {
		ValidDuration = t
		cleanTaskInterval = ValidDuration / 2
	}
}

func getLastClean() time.Time {
	if v := lastClean.Load(); v != nil {
		return v.(time.Time)
	}
	return time.Time{}
}

// SetClockForTests makes now the clock Clean reads, takes a sample from it,
// and forgets when Clean last ran, so that the next Clean runs. The wall clock
// comes back when the test ends. It lets a test paint past ValidDuration
// without waiting for it.
func SetClockForTests(t interface{ Cleanup(func()) }, now func() time.Time) {
	timeNow = now
	cachedNow.Store(now().UnixNano())
	lastClean.Store(time.Time{})
	t.Cleanup(func() {
		timeNow = time.Now
		cachedNow.Store(time.Now().UnixNano())
		lastClean.Store(time.Time{})
	})
}

// sampledNow returns the clock sample entries are currently stamped with.
func sampledNow() time.Time {
	return time.Unix(0, cachedNow.Load())
}

// Clean run cache clean task, it should be called on paint events.
func Clean(canvasRefreshed bool) {
	// Expire against the sample entries were stamped with, not the clock. The
	// mobile driver cleans only after a paint: after a long idle, that paint
	// stamps the widgets on screen with the old sample, and a cutoff taken
	// from the clock would destroy their renderers while they are shown.
	cutoff := sampledNow()
	now := timeNow()
	cachedNow.Store(now.UnixNano())
	last := getLastClean()
	// do not run clean task too fast
	if now.Sub(last) < 10*time.Second {
		if canvasRefreshed {
			skippedCleanWithCanvasRefresh.Store(true)
		}
		return
	}
	if skippedCleanWithCanvasRefresh.CompareAndSwap(true, false) {
		canvasRefreshed = true
	}
	if !canvasRefreshed && now.Sub(last) < cleanTaskInterval {
		return
	}
	destroyExpiredSvgs(cutoff)
	destroyExpiredFontMetrics(cutoff)
	if canvasRefreshed {
		// Destroy renderers on canvas refresh to avoid flickering screen.
		destroyExpiredRenderers(cutoff)
		// canvases cache should be invalidated only on canvas refresh, otherwise there wouldn't
		// be a way to recover them later
		destroyExpiredCanvases(cutoff)
	}
	for _, hook := range CleanHooks {
		hook()
	}
	lastClean.Store(timeNow())
}

// CleanCanvas performs a complete remove of all the objects that belong to the specified
// canvas. Usually used to free all objects from a closing window.
// Also sweeps any expired renderers to avoid GPU resource leaks from widgets whose
// canvas entries expired before the canvas was closed.
func CleanCanvas(canvas core.Canvas) {
	canvases.Range(func(obj core.CanvasObject, cinfo *canvasInfo) bool {
		if cinfo.canvas != canvas {
			return true
		}

		canvases.Delete(obj)

		wid, ok := obj.(core.Widget)
		if !ok {
			DeleteOverride(obj)
			return true
		}
		rinfo, ok := renderers.LoadAndDelete(wid)
		if !ok {
			return true
		}
		rinfo.renderer.Destroy()
		DeleteOverride(wid)
		return true
	})

	// Sweep any expired renderers that lost their canvas association.
	destroyExpiredRenderers(sampledNow())
}

// ResetThemeCaches clears all the svg and text size cache maps
func ResetThemeCaches() {
	dropMeasured()
	appThemeGen.Add(1)
}

// dropMeasured drops what was drawn or measured, whatever the theme.
func dropMeasured() {
	svgs.Clear()
	fontSizeCache.Clear()
	themeCacheGen.Add(1)
}

// AppThemeGeneration is ThemeCacheGeneration without the overrides of a part's
// theme. What compares the sizes of the theme it is in as well needs no more, and
// is not touched by an override elsewhere.
func AppThemeGeneration() uint64 { return appThemeGen.Load() }

// ThemeCacheGeneration returns a counter bumped each time the theme/font caches
// are reset (ResetThemeCaches). A widget-level measurement memo compares this
// against the generation it was built under and drops itself when it differs, so
// it stays consistent with the authoritative global metrics cache (pre-rebrand tracker #896).
func ThemeCacheGeneration() uint64 {
	return themeCacheGen.Load()
}

// destroyExpiredCanvases deletes objects from the canvases cache.
func destroyExpiredCanvases(now time.Time) {
	canvases.Range(func(obj core.CanvasObject, cinfo *canvasInfo) bool {
		if cinfo.isExpired(now) {
			canvases.Delete(obj)
		}
		return true
	})
}

// destroyExpiredRenderers deletes the renderer from the cache and calls
// renderer.Destroy()
func destroyExpiredRenderers(now time.Time) {
	renderers.Range(func(wid core.Widget, rinfo *rendererInfo) bool {
		if rinfo.isExpired(now) {
			rinfo.renderer.Destroy()
			DeleteOverride(wid)
			renderers.Delete(wid)
		}
		return true
	})
	destroyExpiredScopes(now)
}

type expiringCache struct {
	// expires holds the expiry time as Unix nanoseconds. It is stored
	// atomically because setAlive (reached from MeasureText, possibly off the
	// paint thread) and the paint-thread cleaner access it concurrently; a
	// plain multi-word time.Time would tear under that race.
	expires atomic.Int64
}

// isExpired check if the cache data is expired.
func (c *expiringCache) isExpired(now time.Time) bool {
	return c.expires.Load() < now.UnixNano()
}

// setAlive updates expiration time.
func (c *expiringCache) setAlive() {
	c.expires.Store(cachedNow.Load() + ValidDuration.Nanoseconds())
}
