// Package canvas contains all of the primitive CanvasObjects that make up a Bellui GUI.
//
// The types implemented in this package are used as building blocks in order
// to build higher order functionality. These types are designed to be
// non-interactive, by design. If additional functionality is required,
// it's usually a sign that this type should be used as part of a custom
// widget.
package canvas // import "github.com/belluikit/bellui/v2/canvas"

import (
	"image/color"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/paintgen"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/internal/shapes"
	"github.com/belluikit/bellui/v2/internal/tree"
)

type baseObject struct {
	node      tree.Node
	size      geo.Size     // The current size of the canvas object
	position  geo.Position // The current position of the object
	hidden    bool         // Is this object currently hidden
	min       geo.Size     // The minimum size this object can be
	transform geo.Matrix   // Local affine transform (zero value = identity)
}

// Hide will set this object to not be visible.
func (o *baseObject) Hide() {
	own.Check()
	changed := !o.hidden
	o.hidden = true
	if changed {
		o.node.Remeasure()
	}
}

// MinSize returns the specified minimum size, if set, or {1, 1} otherwise.
func (o *baseObject) MinSize() geo.Size {
	own.Check()
	if o.min.IsZero() {
		return geo.Size{Width: 1, Height: 1}
	}
	return o.min
}

// HeightForWidth is the height of the minimum size, at every width.
//
// Since: 2.0
func (o *baseObject) HeightForWidth(float32) float32 { return o.MinSize().Height }

// Move the object to a new position, relative to its parent.
func (o *baseObject) Move(pos geo.Position) {
	own.Check()
	o.node.Place()
	o.position = pos
}

// Position gets the current position of this canvas object, relative to its parent.
func (o *baseObject) Position() geo.Position {
	own.Check()
	o.node.Place()
	return o.position
}

// Resize sets a new size for the canvas object.
func (o *baseObject) Resize(size geo.Size) {
	own.Check()
	o.node.Place()
	o.size = size
}

// SetMinSize specifies the smallest size this object should be.
func (o *baseObject) SetMinSize(size geo.Size) {
	own.Check()
	changed := o.min != size
	o.min = size
	if changed {
		o.node.Remeasure()
	}
}

// Show will set this object to be visible.
func (o *baseObject) Show() {
	own.Check()
	// Renderers call Show on every layout; only a change counts (#487).
	changed := o.hidden
	o.hidden = false
	if changed {
		o.node.Remeasure()
		paintgen.Changed()
	}
}

// Size returns the current size of this canvas object.
func (o *baseObject) Size() geo.Size {
	own.Check()
	o.node.Place()
	return o.size
}

// Visible returns true if this object is visible, false otherwise.
func (o *baseObject) Visible() bool {
	own.Check()
	o.node.Place()
	return !o.hidden
}

// Transform returns the local affine transform of this object.
// If no transform has been set, it returns the identity matrix.
func (o *baseObject) Transform() geo.Matrix {
	own.Check()
	if o.transform == (geo.Matrix{}) {
		return geo.Identity()
	}
	return o.transform
}

// SetTransform sets the local affine transform for this object.
// Use [geo.Identity] to clear the transform. It asks for a frame.
func (o *baseObject) SetTransform(m geo.Matrix) {
	own.Check()
	changed := !sameTransform(o.transform, m)
	o.transform = m
	if changed {
		paintgen.Changed()
		o.node.WantFrame()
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

// TreeNode is the object's place in the object tree, for Bellui's own use.
func (o *baseObject) TreeNode() *tree.Node { return &o.node }

func (o *baseObject) noteDrawn(obj core.CanvasObject) { o.node.Drawn(obj) }

// changed draws a shape again after a setter changed it, and reports whether it
// had to. n is its node. The canvas knows a type that embeds a shape, and not the
// shape in it.
func changed(n *tree.Node, shape core.CanvasObject) bool {
	obj := n.Object()
	if obj == nil || shapes.Held() {
		return false // nothing has drawn or measured it, or its widget draws it
	}
	if obj != shape {
		shape = obj
	}
	Refresh(shape)
	return true
}

// sameColor reports whether a and b are the same colour. Two pointers are when
// they point at the same one, as a theme may make a new one at each call. So a
// setter keeps the value it got also when this is true.
func sameColor(a, b color.Color) bool {
	switch a := a.(type) {
	case nil:
		return b == nil
	case color.NRGBA:
		b, ok := b.(color.NRGBA)
		return ok && a == b
	case color.RGBA:
		b, ok := b.(color.RGBA)
		return ok && a == b
	case *color.NRGBA:
		b, ok := b.(*color.NRGBA)
		return ok && (a == b || a != nil && b != nil && *a == *b)
	case *color.RGBA:
		b, ok := b.(*color.RGBA)
		return ok && (a == b || a != nil && b != nil && *a == *b)
	}
	return same.Value(a, b)
}

func init() {
	shapes.Install(func(o core.CanvasObject) any {
		switch o := o.(type) {
		case *LinearGradient:
			return &o.stops
		case *RadialGradient:
			return &o.stops
		case *StyledText:
			return &o.runs
		case *Path:
			return &o.dashPattern
		case *Scene3D:
			return &o.meshes
		case *Raster:
			return &o.stream
		}
		return nil
	}, func(o core.CanvasObject) {
		if o, ok := o.(interface{ taken() }); ok { // a type that embeds a path, too
			o.taken()
		}
	})
}
