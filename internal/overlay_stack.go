package internal

import (
	"slices"
	"sync"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/app"
	"github.com/belluikit/bellui/v2/internal/dirhook"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/internal/widget"
)

// OverlayStack allows stacking overlays on top of each other.
// Removing an overlay will also remove all overlays above it.
// All methods are safe for concurrent use.
type OverlayStack struct {
	OnChange      func()
	Canvas        core.Canvas
	mu            sync.Mutex
	focusManagers []*app.FocusManager
	overlays      []core.CanvasObject
}

// Add puts an overlay on the stack.
func (s *OverlayStack) Add(overlay core.CanvasObject) {
	if overlay == nil {
		return
	}

	s.mu.Lock()

	s.overlays = append(s.overlays, overlay)
	s.focusManagers = append(s.focusManagers, app.NewFocusManager(overlay))

	s.mu.Unlock()
	tree.SetRoot(overlay, s.Canvas)
	dirhook.Changed() // the direction cache must see the new tree (#749)

	// A menu or completion overlay covers the whole canvas from its top-left,
	// so what it places counts from there, as events and
	// Driver.AbsolutePositionForObject do (#1555). It keeps itself inside the
	// interactive area. Sized after the lock is released: the layout asks for
	// the overlay's direction, which lists this stack (#749).
	if _, ok := overlay.(*widget.OverlayContainer); ok {
		overlay.Resize(s.Canvas.Size())
		overlay.Move(geo.Position{})
	}

	if s.OnChange != nil {
		s.OnChange()
	}
}

// List returns all overlays on the stack from bottom to top.
func (s *OverlayStack) List() []core.CanvasObject {
	s.mu.Lock()
	defer s.mu.Unlock()
	ret := make([]core.CanvasObject, len(s.overlays))
	copy(ret, s.overlays)
	return ret
}

// ListFocusManagers returns all focus managers on the stack from bottom to top.
func (s *OverlayStack) ListFocusManagers() []*app.FocusManager {
	s.mu.Lock()
	defer s.mu.Unlock()
	ret := make([]*app.FocusManager, len(s.focusManagers))
	copy(ret, s.focusManagers)
	return ret
}

// Remove deletes an overlay and all overlays above it from the stack.
func (s *OverlayStack) Remove(overlay core.CanvasObject) {
	s.mu.Lock()

	overlayIdx := s.indexLocked(overlay)
	if overlayIdx == -1 {
		s.mu.Unlock()
		return
	}
	// set removed elements in backing array to nil to release memory references
	removed := make([]core.CanvasObject, 0, len(s.overlays)-overlayIdx)
	managers := slices.Clone(s.focusManagers[overlayIdx:])
	for i := overlayIdx; i < len(s.overlays); i++ {
		removed = append(removed, s.overlays[i])
		s.overlays[i] = nil
		s.focusManagers[i] = nil
	}
	s.overlays = s.overlays[:overlayIdx]
	s.focusManagers = s.focusManagers[:overlayIdx]

	s.mu.Unlock()
	s.removed(removed, managers)
}

// RemoveOnly deletes one overlay from the stack and keeps the overlays above
// it. A pop-up whose fade-out ends uses it, so that an overlay added during
// the fade, which the pop-up did not open, is not removed with it (#1038).
func (s *OverlayStack) RemoveOnly(overlay core.CanvasObject) {
	s.mu.Lock()
	i := s.indexLocked(overlay)
	if i == -1 {
		s.mu.Unlock()
		return
	}
	s.overlays = slices.Delete(s.overlays, i, i+1)
	managers := []*app.FocusManager{s.focusManagers[i]}
	s.focusManagers = slices.Delete(s.focusManagers, i, i+1)
	s.mu.Unlock()
	s.removed([]core.CanvasObject{overlay}, managers)
}

// Index returns where overlay sits in the stack, counted from the bottom, or
// -1 when it is not on the stack.
func (s *OverlayStack) Index(overlay core.CanvasObject) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.indexLocked(overlay)
}

func (s *OverlayStack) indexLocked(overlay core.CanvasObject) int {
	for i, o := range s.overlays {
		if o == overlay {
			return i
		}
	}
	return -1
}

// removed finishes a removal once the lock is released.
func (s *OverlayStack) removed(removed []core.CanvasObject, managers []*app.FocusManager) {
	// The focused widget went with its overlay and isn't told. A password it
	// shows must not show when the app opens the overlay again (#1952).
	for _, mgr := range managers {
		widget.HideRevealedIn(mgr.Focused())
	}
	// A removed overlay no longer takes its opener's direction (#749).
	for _, o := range removed {
		tree.ClearRoot(o, s.Canvas)
		uidir.ForgetInherited(o)
		if oc, ok := o.(*widget.OverlayContainer); ok {
			uidir.ForgetInherited(oc.Content) // a PopUpMenu inherits as the content
		}
	}
	dirhook.Changed()

	if s.OnChange != nil {
		s.OnChange()
	}
}

// Top returns the top-most overlay of the stack.
func (s *OverlayStack) Top() core.CanvasObject {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.overlays) == 0 {
		return nil
	}
	return s.overlays[len(s.overlays)-1]
}

// TopFocusManager returns the app.FocusManager assigned to the top-most
// overlay of the stack that takes part in focus routing. Focus-transparent
// overlays (see widget.OverlayContainer.FocusTransparent) are skipped, so the
// layer beneath them keeps keyboard focus; nil is returned when no overlay
// participates, letting the canvas fall back to its menu/content manager.
func (s *OverlayStack) TopFocusManager() *app.FocusManager {
	_, mgr := s.TopFocus()
	return mgr
}

// TopFocus returns the overlay that owns the keyboard and its focus manager,
// as TopFocusManager does, or nils when no overlay does.
func (s *OverlayStack) TopFocus() (core.CanvasObject, *app.FocusManager) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.focusManagers) - 1; i >= 0; i-- {
		if pt, ok := s.overlays[i].(interface{ PassesInputThrough() bool }); ok && pt.PassesInputThrough() {
			// Input-pass-through overlays (Toast, Snackbar, tooltips) never
			// own the keyboard either (pre-rebrand tracker #569).
			continue
		}
		if oc, ok := s.overlays[i].(*widget.OverlayContainer); ok && oc.FocusTransparent {
			continue
		}
		return s.overlays[i], s.focusManagers[i]
	}
	return nil, nil
}
