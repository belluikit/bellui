package cache

import (
	"github.com/belluikit/bellui/internal/tree"
	"github.com/belluikit/bellui/internal/v2mode"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/internal/async"
)

var (
	overrides     async.Map[core.CanvasObject, *overrideScope]
	overrideCount atomic.Uint32

	// ownedScopes holds the current scope of each owner OverrideThemeFor was
	// given, so the expiry sweep can release it once the owner is gone.
	ownedScopes async.Map[core.Widget, *overrideScope]
)

// anchorMark marks where one anchor's own entries begin: an anchor owns the
// objects stored after it until the next anchor, so destroying its renderer
// releases exactly its part of the walk, not a nested anchor's.
type anchorMark struct {
	obj   core.CanvasObject
	start int
}

type overrideScope struct {
	expiringCache // owned scopes only: alive while the owner has a renderer

	th      bellui.Theme
	cacheID string

	mu      sync.Mutex
	objects []core.CanvasObject // everything the scope put in the map, in walk order
	markers []anchorMark        // one per anchor (widget or container) of this scope
	// stored holds what objects holds, so store finds a repeat without
	// scanning the list: a scan made a walk of n objects cost O(n²) (#1831).
	stored map[core.CanvasObject]struct{}
}

// OverrideTheme allows an app to specify that a single object should use a different theme to the app.
// This should be used sparingly to avoid a jarring user experience.
// If the object is a container it will theme the children, if it is a canvas primitive it will do nothing.
//
// Since: 1.0
func OverrideTheme(o core.CanvasObject, th bellui.Theme) {
	if v2mode.Tree {
		treeOverride(o, newScope(th), nil)
		return
	}
	overrideTheme(o, newScope(th))
}

// OverrideThemeFor is OverrideTheme for a scope that owner keeps, replacing
// the scope owner kept before. The scope lives while owner has a renderer;
// when it has none, from the start or once its renderer is destroyed, the
// expiry sweep releases the scope after ValidDuration. Without an owner, a
// container's part of the scope would stay until its window closed, since a
// container has no renderer whose destruction releases it (#1065).
func OverrideThemeFor(o core.CanvasObject, th bellui.Theme, owner core.Widget) {
	s := newScope(th)
	if v2mode.Tree {
		treeOverride(o, s, owner)
		return
	}
	s.setAlive()
	overrideTheme(o, s)
	if old, ok := ownedScopes.Swap(owner, s); ok && old != s {
		old.release()
	}
}

func newScope(th bellui.Theme) *overrideScope {
	id := overrideCount.Add(1)
	return &overrideScope{th: th, cacheID: strconv.Itoa(int(id))}
}

// destroyExpiredScopes releases the owned scopes whose owner has had no
// renderer for ValidDuration.
func destroyExpiredScopes(now time.Time) {
	ownedScopes.Range(func(owner core.Widget, s *overrideScope) bool {
		if IsRendered(owner) {
			s.setAlive()
			return true
		}
		if s.isExpired(now) && ownedScopes.CompareAndDelete(owner, s) {
			s.release()
		}
		return true
	})
}

// release removes every entry the map still holds for s.
func (s *overrideScope) release() {
	s.mu.Lock()
	objs := s.objects
	s.objects, s.markers, s.stored = nil, nil, nil
	s.mu.Unlock()

	for _, obj := range objs {
		deleteIfScope(obj, s)
	}
}

func OverrideThemeMatchingScope(o, parent core.CanvasObject) bool {
	if v2mode.Tree {
		tree.MadeFor(o, parent)
		return treeScope(parent) != nil
	}
	scope, ok := overrides.Load(parent)
	if !ok { // not overridden in parent
		return false
	}

	overrideTheme(o, scope)
	return true
}

func WidgetScopeID(o core.CanvasObject) string {
	if v2mode.Tree {
		if s := treeScope(o); s != nil {
			return s.cacheID
		}
		return ""
	}
	scope, ok := overrides.Load(o)
	if !ok {
		return ""
	}

	return scope.cacheID
}

func WidgetTheme(o core.CanvasObject) bellui.Theme {
	if v2mode.Tree {
		if s := treeScope(o); s != nil {
			return s.th
		}
		return nil
	}
	scope, ok := overrides.Load(o)
	if !ok {
		return nil
	}

	return scope.th
}

// OverriddenObjects returns the objects that currently hold a theme override
// scope. Tests and benchmarks use it to assert that an overridden subtree that
// is built and then dropped releases its entries (#741).
func OverriddenObjects() int {
	return overrides.Len()
}

// DeleteOverride removes one entry's theme scope. When the entry is an anchor
// (a widget or container the scope was applied to), the part of the walk it
// owns goes with it: the primitives its renderer reached would otherwise stay
// in the map for the life of the process once the subtree is dropped. The
// renderer cleanup paths go through here.
func DeleteOverride(o core.CanvasObject) {
	s, ok := overrides.Load(o)
	if !ok || s == nil {
		return
	}

	s.mu.Lock()
	marked := -1
	for i, m := range s.markers {
		if m.obj == o {
			marked = i
			break
		}
	}
	if marked < 0 { // a plain object: its anchor releases it, so this is only an early drop (CleanCanvas)
		s.mu.Unlock()
		deleteIfScope(o, s)
		return
	}
	end := len(s.objects)
	if marked+1 < len(s.markers) {
		end = s.markers[marked+1].start
	}
	release := append([]core.CanvasObject(nil), s.objects[s.markers[marked].start:end]...)
	for _, obj := range release {
		delete(s.stored, obj)
	}
	s.objects = append(s.objects[:s.markers[marked].start], s.objects[end:]...)
	shift := end - s.markers[marked].start
	for j := marked + 1; j < len(s.markers); j++ {
		s.markers[j].start -= shift
	}
	s.markers = append(s.markers[:marked], s.markers[marked+1:]...)
	var rest []core.CanvasObject
	if len(s.markers) == 0 {
		rest = s.objects
		s.objects, s.stored = nil, nil
	}
	s.mu.Unlock()

	for _, obj := range release {
		deleteIfScope(obj, s)
	}
	for _, obj := range rest { // nothing anchors the scope any more: clear what is left
		deleteIfScope(obj, s)
	}
}

// deleteIfScope removes o's entry only when the map still holds it for s, so a
// stale object re-overridden under a newer scope is not dropped with this one.
func deleteIfScope(o core.CanvasObject, s *overrideScope) {
	if cur, ok := overrides.Load(o); ok && cur == s {
		overrides.Delete(o)
	}
}

func (s *overrideScope) store(o core.CanvasObject, anchor bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.stored[o]; ok {
		return
	}
	if s.stored == nil {
		s.stored = map[core.CanvasObject]struct{}{}
	}
	s.stored[o] = struct{}{}
	overrides.Store(o, s)
	s.objects = append(s.objects, o)
	if anchor {
		s.markers = append(s.markers, anchorMark{obj: o, start: len(s.objects) - 1})
	}
}

// overrideWalk is one walk of a subtree into a scope.
type overrideWalk struct {
	s *overrideScope
	// reset is set once the theme caches were reset for this walk. They are
	// reset before the first widget is stored, once: resetting at every
	// widget cleared them n times for a subtree of n widgets (#1831).
	reset bool
}

func overrideTheme(o core.CanvasObject, s *overrideScope) {
	(&overrideWalk{s: s}).object(o)
}

func (w *overrideWalk) container(c *bellui.Container) {
	// A container has no renderer of its own, so it anchors its scope here.
	// Its part goes with the whole scope when the scope's owner is gone
	// (OverrideThemeFor, #1065), or else when CleanCanvas runs for the window
	// it belongs to.
	w.s.store(c, true)
	for _, o := range c.Objects {
		w.object(o)
	}
}

func (w *overrideWalk) object(o core.CanvasObject) {
	if _, ok := o.(interface{ SetDeviceIsMobile(bool) }); ok { // ThemeOverride without the import loop
		return // do not apply this theme over a new scope
	}

	switch c := o.(type) {
	case core.Widget:
		w.widget(c)
	case *bellui.Container:
		w.container(c)
	default:
		w.s.store(o, false)
	}
}

func (w *overrideWalk) widget(wid core.Widget) {
	if !w.reset {
		ResetThemeCaches()
		w.reset = true
	}
	w.s.store(wid, true)

	r := Renderer(wid)
	if r == nil {
		return
	}

	for _, o := range r.Objects() {
		w.object(o)
	}
}
