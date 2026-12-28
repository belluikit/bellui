package layout

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/layoutgen"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// SpacerObject is any object that can be used to space out child objects
type SpacerObject interface {
	ExpandVertical() bool
	ExpandHorizontal() bool
}

// Spacer is any simple object that can be used in a box layout to space
// out child objects
type Spacer struct {
	node tree.Node

	FixHorizontal bool
	FixVertical   bool

	size   geo.Size
	pos    geo.Position
	hidden bool
}

// NewSpacer returns a spacer object which can fill vertical and horizontal
// space. This is primarily used with a box layout.
func NewSpacer() core.CanvasObject {
	return &Spacer{}
}

// ExpandVertical returns whether or not this spacer expands on the vertical axis
func (s *Spacer) ExpandVertical() bool {
	return !s.FixVertical
}

// ExpandHorizontal returns whether or not this spacer expands on the horizontal axis
func (s *Spacer) ExpandHorizontal() bool {
	return !s.FixHorizontal
}

// Size returns the current size of this Spacer
func (s *Spacer) Size() geo.Size {
	return s.size
}

// Resize sets a new size for the Spacer - this will be called by the layout
func (s *Spacer) Resize(size geo.Size) {
	s.size = size
}

// Position returns the current position of this Spacer
func (s *Spacer) Position() geo.Position {
	return s.pos
}

// Move sets a new position for the Spacer - this will be called by the layout
func (s *Spacer) Move(pos geo.Position) {
	s.pos = pos
}

// MinSize returns a 0 size as a Spacer can shrink to no actual size
func (s *Spacer) MinSize() geo.Size {
	return geo.NewSize(0, 0)
}

// HeightForWidth returns 0, as MinSize does.
//
// Since: 2.0
func (s *Spacer) HeightForWidth(float32) float32 { return 0 }

// Visible returns true if this spacer should affect the layout
func (s *Spacer) Visible() bool {
	return !s.hidden
}

// Show sets the Spacer to be part of the layout calculations
func (s *Spacer) Show() {
	if s.hidden {
		layoutgen.Changed() // a spacer refreshes nothing (#487)
		s.node.Changed()
	}
	s.hidden = false
}

// Hide removes this Spacer from layout calculations
func (s *Spacer) Hide() {
	if !s.hidden {
		layoutgen.Changed()
		s.node.Changed()
	}
	s.hidden = true
}

// Refresh does nothing for a spacer but is part of the CanvasObject definition
func (s *Spacer) Refresh() {
}

// TreeNode is the spacer's place in the object tree, for Bellui's own use.
func (s *Spacer) TreeNode() *tree.Node { return &s.node }
