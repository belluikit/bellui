// Package canvas contains all of the primitive CanvasObjects that make up a Bellui GUI.
//
// The types implemented in this package are used as building blocks in order
// to build higher order functionality. These types are designed to be
// non-interactive, by design. If additional functionality is required,
// it's usually a sign that this type should be used as part of a custom
// widget.
package canvas // import "github.com/belluikit/bellui/canvas"

import (
	"github.com/belluikit/bellui/internal/tree"
	"sync"

	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/layoutgen"
	"github.com/belluikit/bellui/internal/paintgen"
	"github.com/belluikit/bellui/internal/v2mode"
)

type baseObject struct {
	v2node      tree.Node
	size        geo.Size     // The current size of the canvas object
	position    geo.Position // The current position of the object
	Hidden      bool         // Is this object currently hidden
	min         geo.Size     // The minimum size this object can be
	propMu      sync.RWMutex // protects size, position, Hidden, min
	transform   geo.Matrix   // Local affine transform (zero value = identity)
	transformMu sync.RWMutex
}

// Hide will set this object to not be visible.
func (o *baseObject) Hide() {
	o.lock()
	changed := !o.Hidden
	o.Hidden = true
	o.unlock()
	if changed {
		layoutgen.Changed()
	}
}

// MinSize returns the specified minimum size, if set, or {1, 1} otherwise.
func (o *baseObject) MinSize() geo.Size {
	o.rlock()
	min := o.min
	o.runlock()
	if min.IsZero() {
		return geo.Size{Width: 1, Height: 1}
	}
	return min
}

// Move the object to a new position, relative to its parent.
func (o *baseObject) Move(pos geo.Position) {
	o.lock()
	o.position = pos
	o.unlock()
}

// Position gets the current position of this canvas object, relative to its parent.
func (o *baseObject) Position() geo.Position {
	o.rlock()
	pos := o.position
	o.runlock()
	return pos
}

// Resize sets a new size for the canvas object.
func (o *baseObject) Resize(size geo.Size) {
	o.lock()
	o.size = size
	o.unlock()
}

// SetMinSize specifies the smallest size this object should be.
func (o *baseObject) SetMinSize(size geo.Size) {
	o.lock()
	changed := o.min != size
	o.min = size
	o.unlock()
	if changed {
		layoutgen.Changed()
	}
}

// Show will set this object to be visible.
func (o *baseObject) Show() {
	// Renderers call Show on every layout; only a change counts (#487).
	o.lock()
	changed := o.Hidden
	o.Hidden = false
	o.unlock()
	if changed {
		layoutgen.Changed()
		paintgen.Changed()
	}
}

// Size returns the current size of this canvas object.
func (o *baseObject) Size() geo.Size {
	o.rlock()
	s := o.size
	o.runlock()
	return s
}

// Visible returns true if this object is visible, false otherwise.
func (o *baseObject) Visible() bool {
	o.rlock()
	h := o.Hidden
	o.runlock()
	return !h
}

// Transform returns the local affine transform of this object.
// If no transform has been set, it returns the identity matrix.
// Transform is safe for concurrent use.
func (o *baseObject) Transform() geo.Matrix {
	o.trlock()
	t := o.transform
	o.trunlock()
	if t == (geo.Matrix{}) {
		return geo.Identity()
	}
	return t
}

// SetTransform sets the local affine transform for this object.
// Use [geo.Identity] to clear the transform.
// SetTransform is safe for concurrent use.
func (o *baseObject) SetTransform(m geo.Matrix) {
	o.tlock()
	changed := !sameTransform(o.transform, m)
	o.transform = m
	o.tunlock()
	if changed {
		paintgen.Changed()
	}
}

// sameTransform reports whether a and b transform alike: the zero Matrix is
// the identity, as Transform returns it, so setting the identity on an object
// that never had a transform changes nothing.
func sameTransform(a, b geo.Matrix) bool {
	if a == (geo.Matrix{}) {
		a = geo.Identity()
	}
	if b == (geo.Matrix{}) {
		b = geo.Identity()
	}
	return a == b
}

func (o *baseObject) lock() {
	if v2mode.Own {
		v2mode.Check()
	}
	if v2mode.CanvasLocks {
		o.propMu.Lock()
	}
}

func (o *baseObject) unlock() {
	if v2mode.CanvasLocks {
		o.propMu.Unlock()
	}
}

func (o *baseObject) rlock() {
	if v2mode.Own {
		v2mode.Check()
	}
	if v2mode.CanvasLocks {
		o.propMu.RLock()
	}
}

func (o *baseObject) runlock() {
	if v2mode.CanvasLocks {
		o.propMu.RUnlock()
	}
}

func (o *baseObject) tlock() {
	if v2mode.Own {
		v2mode.Check()
	}
	if v2mode.CanvasLocks {
		o.transformMu.Lock()
	}
}

func (o *baseObject) tunlock() {
	if v2mode.CanvasLocks {
		o.transformMu.Unlock()
	}
}

func (o *baseObject) trlock() {
	if v2mode.Own {
		v2mode.Check()
	}
	if v2mode.CanvasLocks {
		o.transformMu.RLock()
	}
}

func (o *baseObject) trunlock() {
	if v2mode.CanvasLocks {
		o.transformMu.RUnlock()
	}
}

// TreeNode is the object's place in the v2 prototype's tree.
func (o *baseObject) TreeNode() *tree.Node { return &o.v2node }
