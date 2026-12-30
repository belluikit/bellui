package cache

import (
	"fmt"
	"log"
	"sync"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/async"
	"github.com/belluikit/bellui/v2/internal/dirhook"
	"github.com/belluikit/bellui/v2/internal/tree"
)

var renderers async.Map[core.Widget, *rendererInfo]

// extendedBy are the base widgets' reports of the widget a base widget was
// extended by: widget.BaseWidget's and internal/widget.Base's, registered by
// their packages, as package cache cannot name their unexported fields.
var extendedBy []func(core.Widget) (core.Widget, bool)

// RegisterExtendedBy adds f, which returns the widget wid's base widget was
// extended by, nil when it was never extended, and whether wid has that base.
func RegisterExtendedBy(f func(wid core.Widget) (core.Widget, bool)) {
	extendedBy = append(extendedBy, f)
}

var warnedWrappers sync.Map

// warnIfWrapper logs, once per pair of types, a widget whose base widget was
// extended by another object (#1146). Such a widget is a wrapper standing in
// the tree for the widget it embeds: the walk looks its renderer up under the
// wrapper, and the widget's own methods under the widget, so each gets a
// renderer. The two share the widget's node, so both renderers last while it is
// shown, but the widget refreshes the one that is not drawn.
func warnIfWrapper(wid core.Widget) {
	for _, f := range extendedBy {
		impl, _ := f(wid)
		if impl == nil {
			continue
		}
		if impl == wid {
			return
		}
		key := fmt.Sprintf("%T in place of %T", wid, impl)
		if _, warned := warnedWrappers.LoadOrStore(key, true); !warned {
			log.Printf("bellui: a %T is in the tree in place of the %T it embeds, whose ExtendBaseWidget was "+
				"called with the %[2]T. The two get separate renderers, and a refresh of the %[2]T reaches "+
				"the one that is not drawn. Put the %[2]T itself in the tree, or build it without "+
				"its constructor and call ExtendBaseWidget with the %[1]T: ExtendBaseWidget keeps the first "+
				"widget it is given.", wid, impl)
		}
		return
	}
}

// ResetWrapperWarningsForTests clears the once-per-type set behind the
// wrapper warning, and clears it again when the test ends.
func ResetWrapperWarningsForTests(t interface{ Cleanup(func()) }) {
	warnedWrappers.Clear()
	t.Cleanup(func() { warnedWrappers.Clear() })
}

// Renderer looks up the render implementation for a widget.
// If one does not exist, it creates and caches a renderer for the widget.
// If two goroutines race to create the renderer, the loser's renderer
// is destroyed to prevent leaks.
//
// A widget that changed is brought up to date first, so its renderer is never
// seen behind it.
func Renderer(wid core.Widget) core.WidgetRenderer {
	tree.CatchUp(wid)
	renderer, ok := CachedRenderer(wid)
	if !ok && wid != nil {
		warnIfWrapper(wid)
		late := neverExtended(wid)
		renderer = create(wid)
		rinfo := &rendererInfo{renderer: renderer}
		if existing, loaded := renderers.LoadOrStore(wid, rinfo); loaded {
			// Another goroutine created a renderer first — destroy ours.
			renderer.Destroy()
			rinfo = existing
			renderer = rinfo.renderer
		}
		bindRenderer(wid, renderer)
		tree.Rendered(wid)
		if again := tree.Bare(wid); renderer != nil && (again || late && !neverExtended(wid)) {
			// A literal such as &widget.Button{} sets itself up when it makes
			// its renderer. If it was resized before that, nothing laid it out,
			// and a second Resize to the same size does nothing. The same goes
			// for a widget back on a canvas, whose renderer went when it left.
			if size := wid.Size(); !size.IsZero() {
				layoutInDirection(wid, renderer, size)
				tree.Mark(wid)
			}
		}
	}

	return renderer
}

// create makes wid's renderer. What it refreshes for that does not wait.
func create(wid core.Widget) core.WidgetRenderer {
	tree.Begin()
	defer tree.End()
	return wid.CreateRenderer()
}

// neverExtended reports whether wid has one of Bellui's base widgets that was
// not set up yet: ExtendBaseWidget was not called.
func neverExtended(wid core.Widget) bool {
	known := false
	for _, f := range extendedBy {
		impl, ok := f(wid)
		if impl != nil {
			return false
		}
		known = known || ok
	}
	return known
}

// CachedRenderer looks up the cached render implementation for a widget
// If a renderer does not exist in the cache, it returns nil, false.
func CachedRenderer(wid core.Widget) (core.WidgetRenderer, bool) {
	if wid == nil {
		return nil, false
	}

	rinfo, ok := renderers.Load(wid)
	if !ok {
		return nil, false
	}

	return rinfo.renderer, true
}

// layoutInDirection lays r out in the direction wid sits in (#749).
func layoutInDirection(wid core.Widget, r core.WidgetRenderer, size geo.Size) {
	if dirhook.InUse() {
		defer dirhook.Exit(dirhook.Enter(wid))
	}
	tree.Begin()
	defer tree.End()
	r.Layout(size)
}

// DestroyRenderer frees a render implementation for a widget.
// This is typically for internal use only.
func DestroyRenderer(wid core.Widget) {
	rinfo, ok := renderers.LoadAndDelete(wid)
	if !ok {
		return
	}
	if rinfo != nil {
		rinfo.renderer.Destroy()
	}
	tree.Released(wid)
	tree.Mark(wid)
}

// IsRendered returns true of the widget currently has a renderer.
// One is created the first time a widget is measured or shown, and is destroyed when it leaves its window.
func IsRendered(wid core.Widget) bool {
	_, found := renderers.Load(wid)
	return found
}

type rendererInfo struct {
	renderer core.WidgetRenderer
}

// RenderedWidgets returns the widgets that currently have a cached renderer.
// Tests and benchmarks use it to release, at the end, the renderers they
// created: with no frame to let go of them, a benchmark that builds a large
// widget per run piled them up by the gigabyte (#508).
func RenderedWidgets() map[core.Widget]struct{} {
	ws := make(map[core.Widget]struct{})
	renderers.Range(func(w core.Widget, _ *rendererInfo) bool {
		ws[w] = struct{}{}
		return true
	})
	return ws
}
