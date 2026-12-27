package common

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/async"
	"github.com/belluikit/bellui/v2/internal/gpu"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

func TestCanvas_walkTree(t *testing.T) {
	test.NewTempApp(t)

	leftObj1 := canvas.NewRectangle(color.Gray16{Y: 1})
	leftObj2 := canvas.NewRectangle(color.Gray16{Y: 2})
	leftCol := container.NewWithoutLayout(leftObj1, leftObj2)
	rightObj1 := canvas.NewRectangle(color.Gray16{Y: 10})
	rightObj2 := canvas.NewRectangle(color.Gray16{Y: 20})
	rightCol := container.NewWithoutLayout(rightObj1, rightObj2)
	content := container.NewWithoutLayout(leftCol, rightCol)
	content.Move(geo.NewPos(17, 42))
	leftCol.Move(geo.NewPos(300, 400))
	leftObj1.Move(geo.NewPos(1, 2))
	leftObj2.Move(geo.NewPos(20, 30))
	rightObj1.Move(geo.NewPos(500, 600))
	rightObj2.Move(geo.NewPos(60, 70))
	rightCol.Move(geo.NewPos(7, 8))

	tree := &renderCacheTree{root: &RenderCacheNode{obj: content}}
	c := &Canvas{}
	c.Initialize(nil, func() {})
	c.SetContentTreeAndFocusMgr(&canvas.Rectangle{FillColor: theme.Color(theme.ColorNameBackground)})

	type nodeInfo struct {
		obj                                     core.CanvasObject
		lastBeforeCallIndex, lastAfterCallIndex int
	}

	painterData := make(map[*RenderCacheNode]nodeInfo)
	updateInfoBefore := func(node *RenderCacheNode, index int) {
		pd, ok := painterData[node]
		if ok && pd.obj != node.obj {
			panic("node cache does not match node obj - nodes should not be reused for different objects")
		}
		pd.obj = node.obj
		pd.lastBeforeCallIndex = index
		painterData[node] = pd
	}
	updateInfoAfter := func(node *RenderCacheNode, index int) {
		pd := painterData[node]
		if pd.obj != node.obj {
			panic("node cache does not match node obj - nodes should not be reused for different objects")
		}
		pd.lastAfterCallIndex = index
		painterData[node] = pd
	}

	//
	// test that first walk calls the hooks correctly
	//
	type beforeCall struct {
		obj    core.CanvasObject
		parent core.CanvasObject
		pos    geo.Position
	}
	beforeCalls := []beforeCall{}
	type afterCall struct {
		obj    core.CanvasObject
		parent core.CanvasObject
	}
	afterCalls := []afterCall{}

	var i int
	c.walkTree(tree, nil, nil, func(node *RenderCacheNode, pos geo.Position) {
		var parent core.CanvasObject
		if node.parent != nil {
			parent = node.parent.obj
		}
		i++
		updateInfoBefore(node, i)
		beforeCalls = append(beforeCalls, beforeCall{obj: node.obj, parent: parent, pos: pos})
	}, func(node *RenderCacheNode, _ geo.Position) {
		var parent core.CanvasObject
		if node.parent != nil {
			parent = node.parent.obj
		}
		i++
		updateInfoAfter(node, i)
		node.minSize.Height = node.obj.Position().Y
		afterCalls = append(afterCalls, afterCall{obj: node.obj, parent: parent})
	})

	assert.Equal(t, []beforeCall{
		{obj: content, pos: geo.NewPos(17, 42)},
		{obj: leftCol, parent: content, pos: geo.NewPos(317, 442)},
		{obj: leftObj1, parent: leftCol, pos: geo.NewPos(318, 444)},
		{obj: leftObj2, parent: leftCol, pos: geo.NewPos(337, 472)},
		{obj: rightCol, parent: content, pos: geo.NewPos(24, 50)},
		{obj: rightObj1, parent: rightCol, pos: geo.NewPos(524, 650)},
		{obj: rightObj2, parent: rightCol, pos: geo.NewPos(84, 120)},
	}, beforeCalls, "calls before children hook with the correct node and position")
	assert.Equal(t, []afterCall{
		{obj: leftObj1, parent: leftCol},
		{obj: leftObj2, parent: leftCol},
		{obj: leftCol, parent: content},
		{obj: rightObj1, parent: rightCol},
		{obj: rightObj2, parent: rightCol},
		{obj: rightCol, parent: content},
		{obj: content},
	}, afterCalls, "calls after children hook with the correct node")

	//
	// test that second walk gives access to the cache
	//
	secondRunBeforePainterData := []nodeInfo{}
	secondRunAfterPainterData := []nodeInfo{}
	nodes := []*RenderCacheNode{}

	c.walkTree(tree, nil, nil, func(node *RenderCacheNode, pos geo.Position) {
		secondRunBeforePainterData = append(secondRunBeforePainterData, painterData[node])
		nodes = append(nodes, node)
	}, func(node *RenderCacheNode, _ geo.Position) {
		secondRunAfterPainterData = append(secondRunAfterPainterData, painterData[node])
	})

	assert.Equal(t, []nodeInfo{
		{obj: content, lastBeforeCallIndex: 1, lastAfterCallIndex: 14},
		{obj: leftCol, lastBeforeCallIndex: 2, lastAfterCallIndex: 7},
		{obj: leftObj1, lastBeforeCallIndex: 3, lastAfterCallIndex: 4},
		{obj: leftObj2, lastBeforeCallIndex: 5, lastAfterCallIndex: 6},
		{obj: rightCol, lastBeforeCallIndex: 8, lastAfterCallIndex: 13},
		{obj: rightObj1, lastBeforeCallIndex: 9, lastAfterCallIndex: 10},
		{obj: rightObj2, lastBeforeCallIndex: 11, lastAfterCallIndex: 12},
	}, secondRunBeforePainterData, "second run uses cached nodes")
	assert.Equal(t, []nodeInfo{
		{obj: leftObj1, lastBeforeCallIndex: 3, lastAfterCallIndex: 4},
		{obj: leftObj2, lastBeforeCallIndex: 5, lastAfterCallIndex: 6},
		{obj: leftCol, lastBeforeCallIndex: 2, lastAfterCallIndex: 7},
		{obj: rightObj1, lastBeforeCallIndex: 9, lastAfterCallIndex: 10},
		{obj: rightObj2, lastBeforeCallIndex: 11, lastAfterCallIndex: 12},
		{obj: rightCol, lastBeforeCallIndex: 8, lastAfterCallIndex: 13},
		{obj: content, lastBeforeCallIndex: 1, lastAfterCallIndex: 14},
	}, secondRunAfterPainterData, "second run uses cached nodes")
	leftObj1Node := nodes[2]
	leftObj2Node := nodes[3]
	assert.Equal(t, leftObj2Node, leftObj1Node.nextSibling, "correct sibling relation")
	assert.Nil(t, leftObj2Node.nextSibling, "no surplus nodes")
	rightObj1Node := nodes[5]
	rightObj2Node := nodes[6]
	assert.Equal(t, rightObj2Node, rightObj1Node.nextSibling, "correct sibling relation")
	rightColNode := nodes[4]
	assert.Nil(t, rightColNode.nextSibling, "no surplus nodes")

	//
	// test that removal, replacement and adding at the end of a children list works
	//
	deleteAt(leftCol, 1)
	leftNewObj2 := canvas.NewRectangle(color.Gray16{Y: 3})
	leftCol.Add(leftNewObj2)
	deleteAt(rightCol, 1)
	thirdCol := container.NewVBox()
	content.Add(thirdCol)
	thirdRunBeforePainterData := []nodeInfo{}
	thirdRunAfterPainterData := []nodeInfo{}

	i = 0
	c.walkTree(tree, nil, nil, func(node *RenderCacheNode, pos geo.Position) {
		i++
		updateInfoBefore(node, i)
		thirdRunBeforePainterData = append(thirdRunBeforePainterData, painterData[node])
	}, func(node *RenderCacheNode, _ geo.Position) {
		i++
		updateInfoAfter(node, i)
		thirdRunAfterPainterData = append(thirdRunAfterPainterData, painterData[node])
	})

	assert.Equal(t, []nodeInfo{
		{obj: content, lastBeforeCallIndex: 1, lastAfterCallIndex: 14},
		{obj: leftCol, lastBeforeCallIndex: 2, lastAfterCallIndex: 7},
		{obj: leftObj1, lastBeforeCallIndex: 3, lastAfterCallIndex: 4},
		{obj: leftNewObj2, lastBeforeCallIndex: 5, lastAfterCallIndex: 0}, // new node for replaced obj
		{obj: rightCol, lastBeforeCallIndex: 8, lastAfterCallIndex: 13},
		{obj: rightObj1, lastBeforeCallIndex: 9, lastAfterCallIndex: 10},
		{obj: thirdCol, lastBeforeCallIndex: 12, lastAfterCallIndex: 0}, // new node for third column
	}, thirdRunBeforePainterData, "third run uses cached nodes if possible")
	assert.Equal(t, []nodeInfo{
		{obj: leftObj1, lastBeforeCallIndex: 3, lastAfterCallIndex: 4},
		{obj: leftNewObj2, lastBeforeCallIndex: 5, lastAfterCallIndex: 6}, // new node for replaced obj
		{obj: leftCol, lastBeforeCallIndex: 2, lastAfterCallIndex: 7},
		{obj: rightObj1, lastBeforeCallIndex: 9, lastAfterCallIndex: 10},
		{obj: rightCol, lastBeforeCallIndex: 8, lastAfterCallIndex: 11},
		{obj: thirdCol, lastBeforeCallIndex: 12, lastAfterCallIndex: 13}, // new node for third column
		{obj: content, lastBeforeCallIndex: 1, lastAfterCallIndex: 14},
	}, thirdRunAfterPainterData, "third run uses cached nodes if possible")
	assert.NotEqual(t, leftObj2Node, leftObj1Node.nextSibling, "new node for replaced object")
	assert.Nil(t, rightObj1Node.nextSibling, "node for removed object has been removed, too")
	assert.NotNil(t, rightColNode.nextSibling, "new node for new object")

	//
	// test that insertion at the beginning or in the middle of a children list
	// removes all following siblings and their subtrees
	//
	leftNewObj2a := canvas.NewRectangle(color.Gray16{Y: 4})
	insert(leftCol, leftNewObj2a, 1)
	rightNewObj0 := canvas.NewRectangle(color.Gray16{Y: 30})
	Prepend(rightCol, rightNewObj0)
	fourthRunBeforePainterData := []nodeInfo{}
	fourthRunAfterPainterData := []nodeInfo{}
	nodes = []*RenderCacheNode{}

	i = 0
	c.walkTree(tree, nil, nil, func(node *RenderCacheNode, pos geo.Position) {
		i++
		updateInfoBefore(node, i)
		fourthRunBeforePainterData = append(fourthRunBeforePainterData, painterData[node])
		nodes = append(nodes, node)
	}, func(node *RenderCacheNode, _ geo.Position) {
		i++
		updateInfoAfter(node, i)
		fourthRunAfterPainterData = append(fourthRunAfterPainterData, painterData[node])
	})

	assert.Equal(t, []nodeInfo{
		{obj: content, lastBeforeCallIndex: 1, lastAfterCallIndex: 14},
		{obj: leftCol, lastBeforeCallIndex: 2, lastAfterCallIndex: 7},
		{obj: leftObj1, lastBeforeCallIndex: 3, lastAfterCallIndex: 4},
		{obj: leftNewObj2a, lastBeforeCallIndex: 5, lastAfterCallIndex: 0}, // new node for inserted obj
		{obj: leftNewObj2, lastBeforeCallIndex: 7, lastAfterCallIndex: 0},  // new node because of tail cut
		{obj: rightCol, lastBeforeCallIndex: 10, lastAfterCallIndex: 11},
		{obj: rightNewObj0, lastBeforeCallIndex: 11, lastAfterCallIndex: 0}, // new node for inserted obj
		{obj: rightObj1, lastBeforeCallIndex: 13, lastAfterCallIndex: 0},    // new node because of tail cut
		{obj: thirdCol, lastBeforeCallIndex: 16, lastAfterCallIndex: 13},
	}, fourthRunBeforePainterData, "fourth run uses cached nodes if possible")
	assert.Equal(t, []nodeInfo{
		{obj: leftObj1, lastBeforeCallIndex: 3, lastAfterCallIndex: 4},
		{obj: leftNewObj2a, lastBeforeCallIndex: 5, lastAfterCallIndex: 6},
		{obj: leftNewObj2, lastBeforeCallIndex: 7, lastAfterCallIndex: 8},
		{obj: leftCol, lastBeforeCallIndex: 2, lastAfterCallIndex: 9},
		{obj: rightNewObj0, lastBeforeCallIndex: 11, lastAfterCallIndex: 12},
		{obj: rightObj1, lastBeforeCallIndex: 13, lastAfterCallIndex: 14},
		{obj: rightCol, lastBeforeCallIndex: 10, lastAfterCallIndex: 15},
		{obj: thirdCol, lastBeforeCallIndex: 16, lastAfterCallIndex: 17},
		{obj: content, lastBeforeCallIndex: 1, lastAfterCallIndex: 18},
	}, fourthRunAfterPainterData, "fourth run uses cached nodes if possible")
	// check cache tree integrity
	// content node
	assert.Equal(t, content, nodes[0].obj)
	assert.Equal(t, leftCol, nodes[0].firstChild.obj)
	assert.Nil(t, nodes[0].nextSibling)
	// leftCol node
	assert.Equal(t, leftCol, nodes[1].obj)
	assert.Equal(t, leftObj1, nodes[1].firstChild.obj)
	assert.Equal(t, rightCol, nodes[1].nextSibling.obj)
	// leftObj1 node
	assert.Equal(t, leftObj1, nodes[2].obj)
	assert.Nil(t, nodes[2].firstChild)
	assert.Equal(t, leftNewObj2a, nodes[2].nextSibling.obj)
	// leftNewObj2a node
	assert.Equal(t, leftNewObj2a, nodes[3].obj)
	assert.Nil(t, nodes[3].firstChild)
	assert.Equal(t, leftNewObj2, nodes[3].nextSibling.obj)
	// leftNewObj2 node
	assert.Equal(t, leftNewObj2, nodes[4].obj)
	assert.Nil(t, nodes[4].firstChild)
	assert.Nil(t, nodes[4].nextSibling)
	// rightCol node
	assert.Equal(t, rightCol, nodes[5].obj)
	assert.Equal(t, rightNewObj0, nodes[5].firstChild.obj)
	assert.Equal(t, thirdCol, nodes[5].nextSibling.obj)
	// rightNewObj0 node
	assert.Equal(t, rightNewObj0, nodes[6].obj)
	assert.Nil(t, nodes[6].firstChild)
	assert.Equal(t, rightObj1, nodes[6].nextSibling.obj)
	// rightObj1 node
	assert.Equal(t, rightObj1, nodes[7].obj)
	assert.Nil(t, nodes[7].firstChild)
	assert.Nil(t, nodes[7].nextSibling)
	// thirdCol node
	assert.Equal(t, thirdCol, nodes[8].obj)
	assert.Nil(t, nodes[8].firstChild)
	assert.Nil(t, nodes[8].nextSibling)

	//
	// test that removal at the beginning or in the middle of a children list
	// removes all following siblings and their subtrees
	//
	deleteAt(leftCol, 1)
	deleteAt(rightCol, 0)
	fifthRunBeforePainterData := []nodeInfo{}
	fifthRunAfterPainterData := []nodeInfo{}
	nodes = []*RenderCacheNode{}

	i = 0
	c.walkTree(tree, nil, nil, func(node *RenderCacheNode, pos geo.Position) {
		i++
		updateInfoBefore(node, i)
		fifthRunBeforePainterData = append(fifthRunBeforePainterData, painterData[node])
		nodes = append(nodes, node)
	}, func(node *RenderCacheNode, _ geo.Position) {
		i++
		updateInfoAfter(node, i)
		fifthRunAfterPainterData = append(fifthRunAfterPainterData, painterData[node])
	})

	assert.Equal(t, []nodeInfo{
		{obj: content, lastBeforeCallIndex: 1, lastAfterCallIndex: 18},
		{obj: leftCol, lastBeforeCallIndex: 2, lastAfterCallIndex: 9},
		{obj: leftObj1, lastBeforeCallIndex: 3, lastAfterCallIndex: 4},
		{obj: leftNewObj2, lastBeforeCallIndex: 5, lastAfterCallIndex: 0}, // new node because of tail cut
		{obj: rightCol, lastBeforeCallIndex: 8, lastAfterCallIndex: 15},
		{obj: rightObj1, lastBeforeCallIndex: 9, lastAfterCallIndex: 0}, // new node because of tail cut
		{obj: thirdCol, lastBeforeCallIndex: 12, lastAfterCallIndex: 17},
	}, fifthRunBeforePainterData, "fifth run uses cached nodes if possible")
	assert.Equal(t, []nodeInfo{
		{obj: leftObj1, lastBeforeCallIndex: 3, lastAfterCallIndex: 4},
		{obj: leftNewObj2, lastBeforeCallIndex: 5, lastAfterCallIndex: 6},
		{obj: leftCol, lastBeforeCallIndex: 2, lastAfterCallIndex: 7},
		{obj: rightObj1, lastBeforeCallIndex: 9, lastAfterCallIndex: 10},
		{obj: rightCol, lastBeforeCallIndex: 8, lastAfterCallIndex: 11},
		{obj: thirdCol, lastBeforeCallIndex: 12, lastAfterCallIndex: 13},
		{obj: content, lastBeforeCallIndex: 1, lastAfterCallIndex: 14},
	}, fifthRunAfterPainterData, "fifth run uses cached nodes if possible")
	// check cache tree integrity
	// content node
	assert.Equal(t, content, nodes[0].obj)
	assert.Equal(t, leftCol, nodes[0].firstChild.obj)
	assert.Nil(t, nodes[0].nextSibling)
	// leftCol node
	assert.Equal(t, leftCol, nodes[1].obj)
	assert.Equal(t, leftObj1, nodes[1].firstChild.obj)
	assert.Equal(t, rightCol, nodes[1].nextSibling.obj)
	// leftObj1 node
	assert.Equal(t, leftObj1, nodes[2].obj)
	assert.Nil(t, nodes[2].firstChild)
	assert.Equal(t, leftNewObj2, nodes[2].nextSibling.obj)
	// leftNewObj2 node
	assert.Equal(t, leftNewObj2, nodes[3].obj)
	assert.Nil(t, nodes[3].firstChild)
	assert.Nil(t, nodes[3].nextSibling)
	// rightCol node
	assert.Equal(t, rightCol, nodes[4].obj)
	assert.Equal(t, rightObj1, nodes[4].firstChild.obj)
	assert.Equal(t, thirdCol, nodes[4].nextSibling.obj)
	// rightObj1 node
	assert.Equal(t, rightObj1, nodes[5].obj)
	assert.Nil(t, nodes[5].firstChild)
	assert.Nil(t, nodes[5].nextSibling)
	// thirdCol node
	assert.Equal(t, thirdCol, nodes[6].obj)
	assert.Nil(t, nodes[6].firstChild)
	assert.Nil(t, nodes[6].nextSibling)
}

func TestCanvas_OverlayStack(t *testing.T) {
	o := &overlayStack{}
	a := canvas.NewRectangle(color.Black)
	b := canvas.NewCircle(color.Black)
	c := canvas.NewRectangle(color.White)
	o.Add(a)
	o.Add(b)
	o.Add(c)
	assert.Equal(t, 3, len(o.List()))
	o.Remove(c)
	assert.Equal(t, 2, len(o.List()))
	o.Remove(a)
	assert.Equal(t, 0, len(o.List()))
}

func deleteAt(c *bellui.Container, index int) {
	if index < len(c.Objects())-1 {
		kids.Set(c, append(c.Objects()[:index], c.Objects()[index+1:]...))
	} else {
		kids.Set(c, c.Objects()[:index])
	}
	c.Refresh()
}

func insert(c *bellui.Container, object core.CanvasObject, index int) {
	tail := append([]core.CanvasObject{object}, c.Objects()[index:]...)
	kids.Set(c, append(c.Objects()[:index], tail...))
	c.Refresh()
}

func Prepend(c *bellui.Container, object core.CanvasObject) {
	kids.Set(c, append([]core.CanvasObject{object}, c.Objects()...))
	c.Refresh()
}

// stubPainter is a no-op gpu.Painter used to exercise the backend-neutral
// canvas bookkeeping (refresh queue, dirty-texture freeing) without depending
// on a concrete graphics backend. Using a stub keeps these tests running under
// every backend tag combo — the GL painter only compiles under the `gl` build
// constraint, so it cannot be referenced here unconditionally.
type stubPainter struct{}

func (stubPainter) Init()                                                  {}
func (stubPainter) Capture(core.Canvas) image.Image                        { return nil }
func (stubPainter) Clear()                                                 {}
func (stubPainter) Free(core.CanvasObject)                                 {}
func (stubPainter) Paint(core.CanvasObject, geo.Position, geo.Size)        {}
func (stubPainter) SetFrameBufferScale(float32)                            {}
func (stubPainter) SetOutputSize(int, int)                                 {}
func (stubPainter) StartClipping(geo.Position, geo.Size)                   {}
func (stubPainter) StopClipping()                                          {}
func (stubPainter) StartRoundedClipping(geo.Position, geo.Size, float32)   {}
func (stubPainter) StopRoundedClipping()                                   {}
func (stubPainter) StartPathClipping(*canvas.Path, geo.Position, geo.Size) {}
func (stubPainter) StopPathClipping()                                      {}
func (stubPainter) SetGroupOpacity(float32)                                {}
func (stubPainter) ClearGroupOpacity()                                     {}
func (stubPainter) SetTransform(geo.Matrix)                                {}

var _ gpu.Painter = stubPainter{}

func TestRefreshCount(t *testing.T) { // Issue 2548.
	c := &Canvas{}
	c.Initialize(nil, func() {})

	freed := c.FreeDirtyTextures()
	assert.Zero(t, freed)

	c.SetPainter(stubPainter{})

	const refresh = uint64(1000)
	for i := uint64(0); i < refresh; i++ {
		c.Refresh(canvas.NewRectangle(color.Gray16{Y: 1}))
	}

	freed = c.FreeDirtyTextures()
	assert.Equal(t, refresh, freed)
}

func BenchmarkRefresh(b *testing.B) {
	c := &Canvas{}
	c.Initialize(nil, func() {})
	c.SetPainter(stubPainter{})

	for i := uint64(1); i < 1<<15; i *= 2 {
		b.Run(fmt.Sprintf("#%d", i), func(b *testing.B) {
			// Each sub-benchmark runs on a goroutine of its own. Make it the
			// main goroutine, as a driver's event loop is, or every Refresh
			// takes the wrong-thread path: it logs a warning and its caller,
			// and the benchmark measures that (two log lines per Refresh, a
			// 340 MB CI log that ran the nightly job out of time, #439).
			async.SetMainGoroutine()
			b.ReportAllocs()

			for j := 0; j < b.N; j++ {
				for n := uint64(0); n < i; n++ {
					c.Refresh(canvas.NewRectangle(color.Black))
				}
				c.FreeDirtyTextures()
			}
		})
	}
}

func TestCanvas_walkTree_WorldTransform_PureTranslation(t *testing.T) {
	test.NewTempApp(t)

	child := canvas.NewRectangle(color.White)
	child.Move(geo.NewPos(10, 20))
	child.Resize(geo.NewSize(50, 50))

	content := container.NewWithoutLayout(child)
	content.Move(geo.NewPos(5, 5))
	content.Resize(geo.NewSize(100, 100))

	tree := &renderCacheTree{root: &RenderCacheNode{obj: content}}
	c := &Canvas{}
	c.Initialize(nil, func() {})

	var childWT geo.Matrix
	c.walkTree(tree, nil, nil, func(node *RenderCacheNode, pos geo.Position) {
		if node.Obj() == core.CanvasObject(child) {
			childWT = node.WorldTransform()
		}
	}, nil)

	// content at (5,5), child at (10,20) → world translation = (15, 25)
	assert.InDelta(t, float32(15), childWT.TX, 0.001)
	assert.InDelta(t, float32(25), childWT.TY, 0.001)
	assert.InDelta(t, float32(1), childWT.A, 0.001)
	assert.InDelta(t, float32(1), childWT.D, 0.001)
	assert.InDelta(t, float32(0), childWT.B, 0.001)
	assert.InDelta(t, float32(0), childWT.C, 0.001)
}

func TestCanvas_walkTree_WorldTransform_WithChildRotation(t *testing.T) {
	test.NewTempApp(t)

	child := canvas.NewRectangle(color.White)
	child.Move(geo.NewPos(10, 0))
	child.Resize(geo.NewSize(50, 50))
	child.SetTransform(geo.NewRotation(math.Pi / 2)) // 90° CCW

	content := container.NewWithoutLayout(child)
	content.Resize(geo.NewSize(100, 100))

	tree := &renderCacheTree{root: &RenderCacheNode{obj: content}}
	c := &Canvas{}
	c.Initialize(nil, func() {})

	var childWT geo.Matrix
	c.walkTree(tree, nil, nil, func(node *RenderCacheNode, pos geo.Position) {
		if node.Obj() == core.CanvasObject(child) {
			childWT = node.WorldTransform()
		}
	}, nil)

	// worldTransform = Translate(0,0) * Translate(10,0) * Rotate(90°)
	// Point (1,0) in child local → (10, 1) in world.
	x, y := childWT.TransformPoint(1, 0)
	assert.InDelta(t, float32(10), x, 0.01)
	assert.InDelta(t, float32(1), y, 0.01)

	// Point (0,0) in child local → (10, 0) in world.
	x, y = childWT.TransformPoint(0, 0)
	assert.InDelta(t, float32(10), x, 0.01)
	assert.InDelta(t, float32(0), y, 0.01)
}

func TestCanvas_walkTree_WorldTransform_NoTransformIsTranslationOnly(t *testing.T) {
	test.NewTempApp(t)

	child := canvas.NewRectangle(color.White)
	child.Move(geo.NewPos(5, 5))
	child.Resize(geo.NewSize(10, 10))

	content := container.NewWithoutLayout(child)
	content.Resize(geo.NewSize(100, 100))

	tree := &renderCacheTree{root: &RenderCacheNode{obj: content}}
	c := &Canvas{}
	c.Initialize(nil, func() {})

	var childWT geo.Matrix
	c.walkTree(tree, nil, nil, func(node *RenderCacheNode, pos geo.Position) {
		if node.Obj() == core.CanvasObject(child) {
			childWT = node.WorldTransform()
		}
	}, nil)

	// No transform set → pure translation with identity linear part.
	assert.Equal(t, float32(1), childWT.A)
	assert.Equal(t, float32(1), childWT.D)
	assert.Equal(t, float32(0), childWT.B)
	assert.Equal(t, float32(0), childWT.C)
}
