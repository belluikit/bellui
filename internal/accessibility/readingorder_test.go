//go:build accessibility

package accessibility_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/accessibility"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// A border is read top, leading side, centre, trailing side, bottom, though
// container.NewBorder lists the centre objects first (#592): a header read
// after the content cannot lead into it with a swipe.
func TestBuildTree_BorderReadsInReadingOrder(t *testing.T) {
	test.NewTempApp(t)

	b := container.NewBorder(
		widget.NewButton("Top", nil), widget.NewButton("Bottom", nil),
		widget.NewButton("Left", nil), widget.NewButton("Right", nil),
		widget.NewButton("Centre 1", nil), widget.NewButton("Centre 2", nil))
	b.Resize(geo.NewSize(400, 300))

	flat := accessibility.Flatten(accessibility.BuildTree(b))
	assert.Equal(t, []string{"Top", "Left", "Centre 1", "Centre 2", "Right", "Bottom"}, labels(flat))
	require.Equal(t, "Centre 1", b.Objects()[0].(*widget.Button).Text(), "Objects order (painting order) must not change")
}

// Each side keeps all the nodes it holds together, in their own order, and
// a border nested in another is ordered too.
func TestBuildTree_BorderMovesWholeSubtrees(t *testing.T) {
	test.NewTempApp(t)

	inner := container.NewBorder(widget.NewButton("Inner top", nil), nil, nil, nil,
		widget.NewButton("Inner centre", nil))
	header := container.NewHBox(widget.NewButton("Back", nil), widget.NewButton("Title", nil))
	outer := container.NewBorder(header, widget.NewButton("Footer", nil), nil, nil, inner)
	outer.Resize(geo.NewSize(400, 300))

	flat := accessibility.Flatten(accessibility.BuildTree(container.NewVBox(widget.NewButton("Before", nil), outer)))
	assert.Equal(t, []string{"Before", "Back", "Title", "Inner top", "Inner centre", "Footer"}, labels(flat))
}

// When the border is inside an accessible node, it is that node's children
// that are put in order.
func TestBuildTree_BorderInsideAccessibleNode(t *testing.T) {
	test.NewTempApp(t)

	b := container.NewBorder(widget.NewButton("Top", nil), nil, nil, nil, widget.NewButton("Centre", nil))
	group := newAccWidget("Group", core.RoleGroup, b)
	group.Resize(geo.NewSize(400, 300))

	tree := accessibility.BuildTree(group)
	require.Len(t, tree, 1)
	assert.Equal(t, []string{"Top", "Centre"}, labels(tree[0].Children))
}

// Under right-to-left the left object is drawn on the right but is still the
// leading side, so the reading order does not change.
func TestBuildTree_BorderRTLReadingOrder(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionRTL)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	b := container.NewBorder(nil, nil, widget.NewButton("Left", nil), widget.NewButton("Right", nil),
		widget.NewButton("Centre", nil))
	b.Resize(geo.NewSize(400, 300))

	flat := accessibility.Flatten(accessibility.BuildTree(b))
	require.Equal(t, []string{"Left", "Centre", "Right"}, labels(flat))
	assert.Greater(t, flat[0].Pos.X, flat[2].Pos.X, "the leading side is drawn on the right")
}

// A hidden side contributes no node and does not disturb the others.
func TestBuildTree_BorderHiddenSide(t *testing.T) {
	test.NewTempApp(t)

	top := widget.NewButton("Top", nil)
	top.Hide()
	b := container.NewBorder(top, widget.NewButton("Bottom", nil), nil, nil, widget.NewButton("Centre", nil))
	b.Resize(geo.NewSize(400, 300))

	assert.Equal(t, []string{"Centre", "Bottom"}, labels(accessibility.Flatten(accessibility.BuildTree(b))))
}
