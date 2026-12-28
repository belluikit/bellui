//go:build accessibility

package accessibility_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/accessibility"
)

// a11yBaseObject is a no-op CanvasObject the focus test stubs embed.
type a11yBaseObject struct{}

func (o *a11yBaseObject) MinSize() geo.Size              { return geo.Size{} }
func (o *a11yBaseObject) HeightForWidth(float32) float32 { return o.MinSize().Height }
func (o *a11yBaseObject) Move(geo.Position)              {}
func (o *a11yBaseObject) Position() geo.Position         { return geo.Position{} }
func (o *a11yBaseObject) Resize(geo.Size)                {}
func (o *a11yBaseObject) Size() geo.Size                 { return geo.Size{} }
func (o *a11yBaseObject) Hide()                          {}
func (o *a11yBaseObject) Visible() bool                  { return true }
func (o *a11yBaseObject) Show()                          {}
func (o *a11yBaseObject) Refresh()                       {}

// a11yPlainObject is a CanvasObject that does not implement
// AccessibleActiveDescendant.
type a11yPlainObject struct{ a11yBaseObject }

// a11yFocusObject delegates AT focus to a descendant identity when delegates is
// set (implements core.AccessibleActiveDescendant).
type a11yFocusObject struct {
	a11yBaseObject
	designated any
	delegates  bool
}

func (o *a11yFocusObject) AccessibleActiveDescendant() any {
	if !o.delegates {
		panic("AccessibleActiveDescendant called on non-delegating object")
	}
	return o.designated
}

var (
	_ core.CanvasObject               = (*a11yPlainObject)(nil)
	_ core.AccessibleActiveDescendant = (*a11yFocusObject)(nil)
)

func TestActiveDescendant(t *testing.T) {
	assert.Nil(t, accessibility.ActiveDescendant(nil), "nil object delegates nothing")

	// An object that does not implement AccessibleActiveDescendant → nil.
	assert.Nil(t, accessibility.ActiveDescendant(&a11yPlainObject{}), "non-delegating object")

	// A container with no internal cursor implements the interface but returns nil.
	assert.Nil(t, accessibility.ActiveDescendant(&a11yFocusObject{delegates: true}),
		"container with no internal cursor")

	del := &a11yFocusObject{delegates: true, designated: [2]int{4, 2}}
	assert.Equal(t, [2]int{4, 2}, accessibility.ActiveDescendant(del), "designated descendant key surfaces")
}

func TestNodeFocused(t *testing.T) {
	container := &a11yFocusObject{}
	cellNode := func(id any, state core.AccessibleState) *accessibility.Node {
		n := &accessibility.Node{}
		n.NodeID = id
		n.State = state
		return n
	}

	// No active descendant: focus is by object identity.
	containerNode := &accessibility.Node{}
	containerNode.Object = container
	assert.True(t, accessibility.NodeFocused(containerNode, container, nil), "focused object is focused")
	assert.False(t, accessibility.NodeFocused(&accessibility.Node{}, container, nil), "unfocused object")

	// Active descendant designated: the container hands focus off to the
	// descendant whose NodeID matches, never itself.
	key := [2]int{4, 2}
	assert.False(t, accessibility.NodeFocused(containerNode, container, key),
		"delegating container is no longer focused")
	assert.True(t, accessibility.NodeFocused(cellNode(key, 0), container, key),
		"descendant matched by identity is focused")
	assert.False(t, accessibility.NodeFocused(cellNode([2]int{4, 3}, 0), container, key),
		"a different descendant is not focused")

	// StateFocused makes a node report focus even without an identity match —
	// the node-level flag that keeps HasKeyboardFocus correct for the cursor cell.
	assert.True(t, accessibility.NodeFocused(cellNode([2]int{9, 9}, core.StateFocused), container, key),
		"explicit StateFocused wins")
	assert.True(t, accessibility.NodeFocused(cellNode(nil, core.StateFocused), container, key),
		"StateFocused works without a NodeID")
}
