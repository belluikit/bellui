//go:build !gl && !wasm

package webgpu

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestReleaseWhileHidden: a hidden window's full-screen textures go, the next
// frame clears the new canvas FBO in full, and draws what it did before
// (#1949).
func TestReleaseWhileHidden(t *testing.T) {
	b := newBatchPainter(t)
	before := b.frame(t, true, b.drawShapes)
	require.Greater(t, ink(before), 100, "the shapes drew nothing")

	b.EnsureCanvasFBO(batchDim, batchDim)
	require.True(t, b.HasCanvasFBO())
	b.canvasFBO.initialClear = true // as after its first frame
	require.False(t, b.CanvasFBONeedsFullClear())
	require.NotNil(t, b.dev.ensureDepthStencil(batchDim, batchDim))
	fbo := b.canvasFBO.tex

	b.ReleaseWhileHidden()
	assert.False(t, b.HasCanvasFBO(), "the canvas FBO is kept")
	assert.Nil(t, fbo.tex, "the canvas FBO's texture is not released")
	assert.Empty(t, b.dev.depthStencils, "the depth and stencil are kept")
	b.ReleaseWhileHidden() // hidden again without a frame between

	b.EnsureCanvasFBO(batchDim, batchDim)
	require.True(t, b.HasCanvasFBO())
	assert.True(t, b.CanvasFBONeedsFullClear(), "a partial repaint would load an empty canvas")
	assert.Equal(t, before.Pix, b.frame(t, true, b.drawShapes).Pix, "the frame after differs")
}

// A window that was never painted has no device yet.
func TestReleaseWhileHidden_NoDevice(t *testing.T) {
	assert.NotPanics(t, (&painter{}).ReleaseWhileHidden)
}
