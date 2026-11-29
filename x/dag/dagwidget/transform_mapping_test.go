package dagwidget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/test"

	"github.com/belluikit/bellui/x/dag/dag"
)

// A DAG canvas moved by a transform: a pointer's position maps into it
// through the transform, and the point a keyboard menu anchors on is where it
// is drawn (#1010).
func TestDAGCanvas_PointsFollowTransform(t *testing.T) {
	test.NewTempApp(t)
	c := NewDAGCanvas(dag.NewGraph("test", "Test"))
	box := newShiftBox(geo.NewTranslation(40, 30), c)
	w := test.NewTempWindow(t, &bellui.Container{Objects: []core.CanvasObject{box}})
	w.Resize(geo.NewSize(400, 400))
	box.Resize(geo.NewSize(300, 300))
	c.Resize(geo.NewSize(200, 200))
	c.Move(geo.NewPos(10, 5))
	laidOut := bellui.CurrentApp().Driver().AbsolutePositionForObject(c)

	anchor := geo.NewPos(20, 15)
	ev := c.keyboardPointEvent(anchor, geo.Position{})
	assert.Equal(t, laidOut.AddXY(40, 30).Add(anchor), ev.AbsolutePosition, "the keyboard's point is where the canvas draws it")

	c.pendingNodeLink = &pendingNodeLink{}
	c.updatePendingLinkEdge(laidOut.AddXY(40, 30).Add(anchor))
	assert.Equal(t, anchor, c.pendingNodeLink.currentPos, "a pointer drawn over the canvas maps to its own point")
}
