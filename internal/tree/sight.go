package tree

import "github.com/belluikit/bellui/v2/core"

// sighted is an attached object to tell when it appears or disappears.
type sighted struct {
	obj  core.CanvasObject
	seen bool // what it was last told
	gone bool // it was detached
}

var (
	watching []*sighted // in the order they were attached
	watched  = map[core.CanvasObject]*sighted{}

	telling bool
)

// InSight reports whether obj is on screen: on a canvas whose window can be
// seen, with it and everything above it visible (bellui.IsOnScreen). One
// scrolled out of view is.
//
// A canvas says whether its window can be seen with an OnScreen method. One
// without the method always counts as seen.
func InSight(obj core.CanvasObject) bool {
	c, shown := Shown(obj)
	if c == nil || !shown {
		return false
	}
	w, ok := c.(interface{ OnScreen() bool })
	return !ok || w.OnScreen()
}

// watch has o told from now on, when it asks for that.
func watch(o core.CanvasObject) {
	switch o.(type) {
	case core.Appearer, core.Disappearer:
		s := &sighted{obj: o}
		watched[o] = s
		watching = append(watching, s)
	}
}

// unwatch is told that o is being detached.
func unwatch(o core.CanvasObject) {
	if s := watched[o]; s != nil {
		delete(watched, o)
		s.gone = true
		s.tell(false)
	}
}

func (s *sighted) tell(seen bool) {
	if s.seen == seen {
		return
	}
	s.seen = seen
	if seen {
		if a, ok := s.obj.(core.Appearer); ok {
			a.Appeared()
		}
	} else if d, ok := s.obj.(core.Disappearer); ok {
		d.Disappeared()
	}
}

// TellSight tells the objects that appeared or disappeared since they were
// last told. Settle does it too. A driver calls it when a window can be seen
// or no longer can, as no frame may follow that. It reports whether it told
// any.
func TellSight() (told bool) {
	if telling || len(watching) == 0 {
		return false // called by one of those told, or there are none
	}
	telling = true
	defer func() { telling = false }()
	all, left := watching, false
	for _, s := range all {
		if s.gone {
			left = true
			continue
		}
		if seen := InSight(s.obj); seen != s.seen {
			told = true
			s.tell(seen)
		}
	}
	if !told && !left {
		return false // nothing was called, so none came or went: no garbage for it
	}
	// What a call attached was added behind all, and stays.
	kept := make([]*sighted, 0, len(watching))
	for _, s := range watching {
		if !s.gone {
			kept = append(kept, s)
		}
	}
	watching = kept
	return told
}

// Watching is how many objects TellSight looks at.
func Watching() int { return len(watching) }
