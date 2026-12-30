package common

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/gpu"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// noteReplaced records that a Set*Tree call is replacing old with a tree
// rooted at next, for the next full walk to free the GPU memory of what old
// held (#1075).
// ReleaseDropped records the same for content the app dropped (#1083).
func (c *Canvas) noteReplaced(old *renderCacheTree, next core.CanvasObject) {
	if old != nil && old.root != nil && old.root.obj != nil && old.root.obj != next {
		c.replaced = true
	}
}

// replaceRoot tells the object tree that next takes the place of old's root.
func (c *Canvas) replaceRoot(old *renderCacheTree, next core.CanvasObject) {
	if old != nil && old.root != nil && old.root.obj != next {
		tree.ClearRoot(old.root.obj, c.impl)
	}
	tree.SetRoot(next, c.impl)
}

// ReleaseDropped asks the next frame's walk to free the GPU memory of content
// the app took out of the canvas, as it does for replaced content
// (bellui.Release, #1083). It marks the canvas dirty so that frame comes. Call it on the main goroutine.
func (c *Canvas) ReleaseDropped() {
	c.replaced = true
	c.minSizeFull.Store(true)
	c.SetDirty()
}

// releaseReplaced runs after a full walk. If a tree was replaced since the last
// one, it frees the GPU memory of what is no longer in the trees. The textures
// are otherwise freed by a paint a minute later, and an idle app makes no such
// paint (#1075). The renderers went when their widgets left the canvas.
func (c *Canvas) releaseReplaced() {
	if !c.replaced {
		return
	}
	c.replaced = false
	if c.painter == nil {
		return
	}
	if p, ok := c.painter.(gpu.BetweenFramesPainter); !ok || !p.CanFreeNow() {
		c.freeUnkept = true
		return
	}
	c.freeGPU()
}

// unfocusLeft unfocuses the content's focused object if the walk left it out
// of the trees. The focus manager kept it, and with it the content it was
// dropped with, and sent it the keys typed after (#1083, #1089). A replaced
// tree gets a new focus manager, but content dropped from a container does
// not. Every full walk runs it, and a walk of changed paths that dropped the
// focused object's node (forgetNodes). An object moved elsewhere in the trees
// has a node again by then, and keeps the focus.
func (c *Canvas) unfocusLeft() {
	mgr := c.contentFocusMgr
	if mgr == nil {
		return
	}
	obj, ok := mgr.Focused().(core.CanvasObject)
	if !ok || c.inTrees(obj) {
		return
	}
	if mgr.Focus(nil) && mgr == c.focusManager() && c.OnUnfocus != nil {
		c.OnUnfocus()
	}
}

// freeGPU frees the textures and RepaintBoundary targets of every object that
// is no longer in the trees. The texture cache otherwise frees a texture at the
// first frame a minute after it was last drawn, and keeps the object, an
// image's decoded pixels with it, until then; an idle app draws no such frame
// (#1082).
//
// A painter that can free outside a frame, as WebGPU can, is asked in the
// walk. Otherwise the next FreeDirtyTextures, at the start of a frame, where
// GL has its context, frees them.
func (c *Canvas) freeGPU() {
	cache.RangeTexturesFor(c.impl, func(obj core.CanvasObject) {
		if !c.inTrees(obj) {
			c.painter.Free(obj)
		}
	})
	if bp, ok := c.painter.(gpu.BoundaryPainter); ok {
		bp.KeepBoundaryFBOs(c.inTrees)
	}
}

// freeUnkeptTextures frees, at the start of a frame, the textures replaced
// content left to a painter that could not free them in the walk (freeGPU).
func (c *Canvas) freeUnkeptTextures() {
	if !c.freeUnkept {
		return
	}
	c.freeUnkept = false
	c.freeGPU()
}

// inTrees reports whether obj is in this canvas' trees, hidden or not.
func (c *Canvas) inTrees(obj core.CanvasObject) bool {
	return tree.Canvas(obj) == c.impl
}
