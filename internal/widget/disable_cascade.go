package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/kids"
)

// DisableCascade disables the widgets inside a disabled container, as HTML's
// <fieldset disabled> does (owner, belluikit/player#641, 2026-11-15), and
// remembers which ones it disabled, so that enabling the container brings
// back only those: a widget the app disabled itself stays disabled. It
// follows ButtonGroup and BottomAppBar's FAB.
//
// Sync is run whenever the container's state or its content may have changed:
// on Disable and Enable, when its items or content are set, and each time its
// renderer refreshes. So a widget added while the container is disabled is
// disabled, one taken out is released, and one the app enabled again while
// the container is disabled is disabled again. A change deep inside the app's
// content (a widget appended to a box inside a tab) is seen at the
// container's next refresh, not at once: the toolkit has no notice of it.
type DisableCascade struct {
	// disabled holds what Sync switched off, for it to switch back on.
	disabled map[core.Disableable]struct{}
}

// Sync brings the widgets inside roots to the container's state: when on, it
// disables each enabled one and records it; it enables again the recorded
// ones no longer inside, and, when off, all the recorded ones.
func (c *DisableCascade) Sync(on bool, roots ...core.CanvasObject) {
	if !on {
		for d := range c.disabled {
			d.Enable()
		}
		c.disabled = nil
		return
	}

	found := map[core.Disableable]struct{}{}
	var inside []core.Disableable
	for _, root := range roots {
		eachDisableable(root, func(d core.Disableable) {
			if _, seen := found[d]; !seen {
				found[d] = struct{}{}
				inside = append(inside, d)
			}
		})
	}
	for d := range c.disabled {
		if _, ok := found[d]; !ok {
			delete(c.disabled, d) // taken out while disabled: released
			d.Enable()
		}
	}
	for _, d := range inside {
		if d.Disabled() {
			continue // the app's own, or ours already
		}
		if c.disabled == nil {
			c.disabled = map[core.Disableable]struct{}{}
		}
		c.disabled[d] = struct{}{}
		d.Disable()
	}
}

// eachDisableable calls fn for each core.Disableable in the tree at o, and
// does not look inside one: a disableable widget disables its own parts, and
// the parts' state is its business (a date picker's month button disabled at
// the last month must not be enabled by the container).
//
// It descends through containers and through other widgets' renderers,
// building a renderer not built yet, as the first paint would: a container
// can be disabled before it is drawn (Player disables while it builds the
// tree), and a button inside a card would otherwise be missed.
func eachDisableable(o core.CanvasObject, fn func(core.Disableable)) {
	switch t := o.(type) {
	case nil:
		return
	case core.Disableable:
		fn(t)
	case *bellui.Container:
		for _, child := range kids.Of(t) {
			eachDisableable(child, fn)
		}
	case core.Widget:
		if r := cache.Renderer(t); r != nil {
			for _, child := range r.Objects() {
				eachDisableable(child, fn)
			}
		}
	}
}
