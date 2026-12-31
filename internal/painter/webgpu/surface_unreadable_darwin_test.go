//go:build !gl && darwin && !ios && !wasm

package webgpu

import (
	"image"
	"testing"

	"github.com/belluikit/webgpu/wgpu"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUnreadableSurface draws on a Metal surface configured as OpenGL's are,
// without leave to copy from it (#2144). A capture and what a backdrop blur
// copies must be the same as on a surface that has it, and the picture must
// reach the surface.
func TestUnreadableSurface(t *testing.T) {
	if instanceBackendsOverride != 0 {
		noGPU(t, "no WebGPU adapter available: %s=1", noAdapterEnv)
	}
	quad := []float32{ // the top-left quarter
		-1, 0, 1,
		0, 0, 1,
		-1, 1, 1,
		0, 0, 1,
		0, 1, 1,
		-1, 1, 1,
	}
	red := PathUniforms{FillColor: [4]float32{1, 0, 0, 1}}

	frame := func(t *testing.T, d *Device) (shown, copied *image.RGBA) {
		d.EnableCapture()
		require.NoError(t, d.BeginFrame(wgpu.Color{B: 1, A: 1}))
		require.NoError(t, d.Record(DrawCall{
			Key:      PipelineKey{Shader: "path", Fragment: FragmentEntry, Blend: BlendReplace, Format: d.Format()},
			Vertices: quad, VertexCount: 6, Uniform: uniformBytes(&red),
		}))
		region, w, h, err := d.CopyActiveTargetRegion(16, 16, 32, 32)
		require.NoError(t, err)
		defer region.Release()
		// Seen through a target of the frame's own, as region can't be read back.
		seen, err := d.CreateRenderTexture(w, h)
		require.NoError(t, err)
		defer seen.Release()
		d.PushTarget(seen, w, h)
		u := SimpleUniforms{Alpha: 1, Inset: [4]float32{0, 0, 1, 1}}
		require.NoError(t, d.Record(DrawCall{
			Key:      PipelineKey{Shader: "simple", Fragment: FragmentEntry, Blend: BlendReplace, Format: d.Format()},
			Vertices: fullScreenTexQuad, VertexCount: 4, Uniform: uniformBytes(&u), TexView: region.View(),
		}))
		d.PopTarget()
		require.NoError(t, d.EndFrame())
		return d.CaptureImage(), d.CaptureTexture(seen.tex, w, h)
	}
	open := func(t *testing.T) *Device {
		d, err := NewDevice(bareMetalLayerSurfaceDescriptor(), 64, 64)
		if err != nil {
			noGPU(t, "no WebGPU device available: %v", err)
		}
		t.Cleanup(d.Destroy)
		return d
	}

	readable := open(t)
	require.True(t, readable.surfaceReadable())
	wantShown, wantCopied := frame(t, readable)
	require.Nil(t, readable.rootTex, "a surface that can be read is drawn on directly")
	require.NotNil(t, wantShown)
	require.NotNil(t, wantCopied)
	require.Equal(t, []uint8{255, 0, 0, 255}, wantShown.Pix[:4])

	d := open(t)
	d.config.Usage = wgpu.TextureUsageRenderAttachment
	d.surface.Configure(d.device, d.config)
	for range 2 { // the second frame uses the texture again
		shown, copied := frame(t, d)
		assert.Equal(t, wantShown, shown)
		assert.Equal(t, wantCopied, copied)
	}
	require.NotNil(t, d.rootTex)

	d.Resize(32, 48)
	assert.Nil(t, d.rootTex, "the old size's texture is kept")
	require.NoError(t, d.BeginFrame(wgpu.Color{A: 1}))
	assert.Equal(t, 32, d.rootTex.w)
	assert.Equal(t, 48, d.rootTex.h)
	require.NoError(t, d.EndFrame())
}

// TestUnreadableSurface_FrameReachesTheWindow puts a texture that can be read
// in the place of the surface's, to see what EndFrame draws there.
func TestUnreadableSurface_FrameReachesTheWindow(t *testing.T) {
	if instanceBackendsOverride != 0 {
		noGPU(t, "no WebGPU adapter available: %s=1", noAdapterEnv)
	}
	d, err := NewDevice(bareMetalLayerSurfaceDescriptor(), 8, 8)
	if err != nil {
		noGPU(t, "no WebGPU device available: %v", err)
	}
	defer d.Destroy()
	d.config.Usage = wgpu.TextureUsageRenderAttachment
	d.surface.Configure(d.device, d.config)
	window, err := d.CreateRenderTexture(8, 8)
	require.NoError(t, err)
	defer window.Release()

	require.NoError(t, d.BeginFrame(wgpu.Color{B: 1, A: 1}))
	d.frameView.Release()
	d.frameView, err = window.tex.TryCreateView(nil)
	require.NoError(t, err)
	green := PathUniforms{FillColor: [4]float32{0, 1, 0, 1}}
	top := []float32{-1, 0, 1, 1, 0, 1, -1, 1, 1, 1, 0, 1, 1, 1, 1, -1, 1, 1}
	require.NoError(t, d.Record(DrawCall{
		Key:      PipelineKey{Shader: "path", Fragment: FragmentEntry, Blend: BlendReplace, Format: d.Format()},
		Vertices: top, VertexCount: 6, Uniform: uniformBytes(&green),
	}))
	require.NoError(t, d.EndFrame())

	got := d.CaptureTexture(window.tex, 8, 8)
	require.NotNil(t, got)
	assert.Equal(t, []uint8{0, 255, 0, 255}, got.Pix[:4], "the top half")
	assert.Equal(t, []uint8{0, 0, 255, 255}, got.Pix[7*got.Stride:7*got.Stride+4], "the bottom half")
}
