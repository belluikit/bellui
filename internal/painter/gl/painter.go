//go:build gl || (!darwin && !linux && !windows && !wasm)

// Package gl provides a full Bellui render implementation using system OpenGL libraries.
package gl

import (
	"errors"
	"fmt"
	"image/color"
	"log"
	"runtime"
	"strings"
	"sync"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/gpu"
	paint "github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/theme"
)

// Verify painter implements the backend-neutral painter interface.
var _ gpu.Painter = (*painter)(nil)

// NewPainter creates a new GL based renderer for the provided canvas.
// If it is a master painter it will also initialise OpenGL
func NewPainter(c core.Canvas, ctx driver.WithContext) gpu.Painter {
	p := &painter{canvas: c, contextProvider: ctx}
	p.SetFrameBufferScale(1.0)
	return p
}

type painter struct {
	canvas                core.Canvas
	ctx                   context
	contextProvider       driver.WithContext
	program               ProgramState
	lineProgram           ProgramState
	rectangleProgram      ProgramState
	roundRectangleProgram ProgramState
	polygonProgram        ProgramState
	arcProgram            ProgramState
	rippleProgram         ProgramState
	gradientProgram       ProgramState // zero when its shader did not build: gradients keep their CPU texture
	blurHProgram          ProgramState
	blurVProgram          ProgramState
	pathProgram           ProgramState
	scene3dProgram        ProgramState
	texScale              float32
	groupOpacity          float32      // 1.0 = normal; < 1.0 = reduced opacity for disabled subtrees
	pixScale              float32      // pre-calculate scale*texScale for each draw
	currentTransform      geo.Matrix   // current world transform set via SetTransform
	scissorActive         bool         // a StartClipping scissor is currently enabled
	scissor               [4]int32     // the StartClipping scissor rect: x, y, w, h in y-up pixels
	shaderInitFailed      bool         // a shader/program failed to build; logged once, rendering degrades
	baseProgramFailed     bool         // the base textured-quad ("simple") program failed; no GL diagnostic possible
	initFailureText       *canvas.Text // lazily-built "graphics unavailable" diagnostic message

	// boundaries maps RepaintBoundary objects to their cached FBO state.
	boundaries map[core.CanvasObject]*BoundaryFBOState

	// canvasFBO is the persistent full-canvas framebuffer for dirty-region culling.
	canvasFBO *canvasFBOState

	// shadows caches blurred box-shadow textures by what decides their
	// pixels (#444); frame counts frames (beginFrame), to evict the entries a
	// frame did not draw. frameOpen says the canvas FBO's bind began the
	// current frame, so its Clears do not count it again.
	shadows   map[shadowKey]*shadowEntry
	frame     uint64
	frameOpen bool

	// targetStack tracks the active render targets (canvas FBO, nested
	// boundary FBOs). Temporary offscreen work (shadow blur, Scene3D) must
	// restore the top of this stack, NOT framebuffer 0 — mid-frame rendering
	// usually targets the canvas FBO, and binding 0 silently discards every
	// subsequent draw call of the frame.
	targetStack []renderTarget

	// roundClips holds the active rounded clips, innermost last, and
	// clipBases, for each bound boundary FBO, how many were active when it
	// was bound: its stencil starts empty (#1012).
	roundClips []glRoundClip
	clipBases  []int

	// The coordinate functions build their vertices in these, reused from
	// one draw to the next, instead of a new slice each: every backend copies
	// the vertices before BufferData returns (#1831). Each function has its
	// own, so two called for one draw (vecRectCoords for the bounds, then
	// transformedAABBQuad for the points) do not share. rectCoords and
	// transformedRectCoords are alternatives and share rectBuf.
	lineBuf, rectBuf, vecBuf, aabbBuf []float32
	// stencilRect is the rectangle drawStencilRect draws a clip with.
	stencilRect *canvas.Rectangle

	seeThrough bool // see SeeThrough
}

// renderTarget is one entry of the painter's render-target stack.
type renderTarget struct {
	fbo     Framebuffer
	w, h    int      // viewport pixel dimensions
	logical geo.Size // logical size, for the scissor's y flip and clip stamps; zero means the canvas's
}

// beginFrame counts a frame and frees the cached shadows and boundaries no
// paint has reached for a while. It runs once per frame, at the canvas FBO's
// bind: Clear, where it ran before, is skipped by a partial repaint that has
// nothing to redraw, which then never counted, so eviction stalled (#496).
func (p *painter) beginFrame() {
	p.frame++
	p.roundClips = p.roundClips[:0] // a frame never inherits an unpaired clip
	p.clipBases = p.clipBases[:0]
	p.evictShadows()
	p.evictBoundaries()
}

// blendFunc sets the color blend factors for a draw. The alpha channel always
// blends as coverage, (1, 1-a): an opaque target stays opaque, and a
// transparent one, a RepaintBoundary's texture, ends up premultiplied. Blended
// like the color, (a, 1-a), a straight-alpha edge left a² for its coverage:
// the window's alpha fell to 200 of 255 along anti-aliased edges, which
// captures read as a dark fringe, and a boundary's texture stored the wrong
// coverage, so its edges came out up to 58 levels off drawing in place (#580).
func (p *painter) blendFunc(src, dst uint32) {
	p.ctx.BlendFuncSeparate(src, dst, one, oneMinusSrcAlpha)
}

type ProgramState struct {
	ref            Program
	buff           Buffer
	uniforms       map[string]*UniformState
	matrixUniforms map[string]*MatrixUniformState
	mat4Uniforms   map[string]*Mat4UniformState
	attributes     map[string]Attribute
}

type UniformState struct {
	ref  Uniform
	prev [4]float32
}

// MatrixUniformState caches a mat3 uniform value (9 floats).
type MatrixUniformState struct {
	ref  Uniform
	prev [9]float32
}

// Mat4UniformState caches a mat4 uniform value (16 floats).
type Mat4UniformState struct {
	ref  Uniform
	prev [16]float32
}

func (p *painter) SetUniform1f(pState ProgramState, name string, v float32) {
	u := pState.uniforms[name]
	if u.prev[0] == v {
		return
	}
	u.prev[0] = v
	p.ctx.Uniform1f(u.ref, v)
}

func (p *painter) SetUniform2f(pState ProgramState, name string, v0, v1 float32) {
	u := pState.uniforms[name]
	if u.prev[0] == v0 && u.prev[1] == v1 {
		return
	}
	u.prev[0] = v0
	u.prev[1] = v1
	p.ctx.Uniform2f(u.ref, v0, v1)
}

func (p *painter) SetUniform3f(pState ProgramState, name string, v0, v1, v2 float32) {
	u := pState.uniforms[name]
	if u.prev[0] == v0 && u.prev[1] == v1 && u.prev[2] == v2 {
		return
	}
	u.prev[0] = v0
	u.prev[1] = v1
	u.prev[2] = v2
	p.ctx.Uniform3f(u.ref, v0, v1, v2)
}

func (p *painter) SetUniform4f(pState ProgramState, name string, v0, v1, v2, v3 float32) {
	u := pState.uniforms[name]
	if u.prev[0] == v0 && u.prev[1] == v1 && u.prev[2] == v2 && u.prev[3] == v3 {
		return
	}
	u.prev[0] = v0
	u.prev[1] = v1
	u.prev[2] = v2
	u.prev[3] = v3
	p.ctx.Uniform4f(u.ref, v0, v1, v2, v3)
}

func (p *painter) SetUniformMatrix4fv(pState ProgramState, name string, m [16]float32) {
	u := pState.mat4Uniforms[name]
	if u == nil {
		return
	}
	if u.prev == m {
		return
	}
	u.prev = m
	p.ctx.UniformMatrix4fv(u.ref, m)
}

func (p *painter) UpdateVertexArray(pState ProgramState, name string, size, stride, offset int) {
	a := pState.attributes[name]

	p.ctx.VertexAttribPointerWithOffset(a, size, float, false, stride*floatSize, offset*floatSize)
	p.logError()
}

func (p *painter) Clear() {
	if !p.frameOpen {
		p.beginFrame() // no canvas FBO: Clear is the frame's start
	}
	if p.shaderInitFailed {
		p.drawInitFailure()
		return
	}
	if p.seeThrough {
		p.ctx.ClearColor(0, 0, 0, 0)
	} else {
		r, g, b, a := theme.Color(theme.ColorNameBackground).RGBA()
		p.ctx.ClearColor(float32(r)/max16bit, float32(g)/max16bit, float32(b)/max16bit, float32(a)/max16bit)
	}
	p.ctx.Clear(bitColorBuffer | bitDepthBuffer)
	p.logError()
}

// SeeThrough makes the painter draw on nothing instead of the theme's
// background, so that what is behind the window shows.
func (p *painter) SeeThrough() { p.seeThrough = true }

// drawInitFailure renders a clear, intentional diagnostic instead of the blank
// or garbled output that program-0 draws produce when shader programs fail to
// build (pre-rebrand tracker #300, follow-up to pre-rebrand tracker #299). It always clears to the theme background
// (glClear needs no shader) and, when the base textured-quad ("simple") program
// survived, centres a "graphics unavailable" message — that program drives both
// image and text drawing, so it is the one most likely to compile when only the
// advanced shaders (ripple/blur/arc/path/scene3d) failed. If even the base
// program failed the message cannot be presented and the clean background is the
// best the GL pipeline can manage (the full software-painter fallback is the
// larger, deferred follow-up).
func (p *painter) drawInitFailure() {
	r, g, b, a := theme.Color(theme.ColorNameBackground).RGBA()
	p.ctx.ClearColor(float32(r)/max16bit, float32(g)/max16bit, float32(b)/max16bit, float32(a)/max16bit)
	p.ctx.Clear(bitColorBuffer | bitDepthBuffer)

	size := p.canvas.Size()
	if p.baseProgramFailed || size.Width <= 0 || size.Height <= 0 {
		p.logError()
		return
	}

	if p.initFailureText == nil {
		t := canvas.NewText("Graphics unavailable — try updating your graphics drivers", theme.Color(theme.ColorNameError))
		t.SetAlignment(bellui.TextAlignCenter)
		t.SetTextSize(theme.Size(theme.SizeNameText))
		p.initFailureText = t
	}
	p.initFailureText.Resize(size)
	p.drawText(p.initFailureText, geo.Position{}, size)
	p.logError()
}

func (p *painter) Free(obj core.CanvasObject) {
	p.freeTexture(obj)
	p.FreeBoundaryFBO(obj)
}

func (p *painter) Paint(obj core.CanvasObject, pos geo.Position, frame geo.Size) {
	if p.shaderInitFailed {
		// Content programs are unavailable; drawInitFailure (from Clear) already
		// presented the diagnostic. Skip per-object draws so program-0 calls don't
		// paint garbage over it.
		return
	}
	if obj.Visible() {
		p.drawObject(obj, pos, frame)
	}
}

// InitFailed reports whether a shader/program could not be built during Init, so
// the paint loop renders a clear diagnostic (see drawInitFailure) rather than the
// blank/garbled output of program-0 draws. Backends may also query it.
func (p *painter) InitFailed() bool {
	return p.shaderInitFailed
}

func (p *painter) SetFrameBufferScale(scale float32) {
	p.texScale = scale
	p.pixScale = p.canvas.Scale() * p.texScale
}

func (p *painter) SetOutputSize(width, height int) {
	p.ctx.Viewport(0, 0, width, height)
	p.logError()
}

func (p *painter) StartClipping(pos geo.Position, size geo.Size) {
	// The edges are scaled, not the origin and the size, so clips sharing an
	// edge in dp share it in pixels (#975; see the WebGPU painter).
	x := p.textureScale(pos.X)
	y := p.textureScale(p.targetHeight() - pos.Y - size.Height)
	w := p.textureScale(pos.X+size.Width) - x
	h := p.textureScale(p.targetHeight()-pos.Y) - y
	p.scissor = [4]int32{int32(x), int32(y), int32(w), int32(h)}
	p.ctx.Scissor(p.scissor[0], p.scissor[1], p.scissor[2], p.scissor[3])
	p.ctx.Enable(scissorTest)
	p.scissorActive = true
	p.logError()
}

// targetHeight returns the logical height of the bound render target, which
// GL's y-up scissor is flipped against. Inside a boundary FBO that is the
// boundary's height, not the canvas's: the paint walk hands StartClipping
// boundary-local rects there (#559).
func (p *painter) targetHeight() float32 {
	return p.targetFrame().Height
}

// targetFrame returns the logical size of the bound render target: a
// boundary FBO's, or the canvas's. Clip stamps take no frame from the walk,
// and stamped against the canvas inside a boundary they came out scaled by
// the boundary's share of it (as the WebGPU painter found in #564).
func (p *painter) targetFrame() geo.Size {
	if n := len(p.targetStack); n > 0 && !p.targetStack[n-1].logical.IsZero() {
		return p.targetStack[n-1].logical
	}
	return p.canvas.Size()
}

func (p *painter) StopClipping() {
	p.ctx.Disable(scissorTest)
	p.scissorActive = false
	p.logError()
}

// suspendScissor temporarily disables an active scissor clip and returns a
// func that re-enables it (the scissor rect itself persists in GL state).
// Scissor state is global and expressed in window coordinates, so it must be
// suspended while rendering into offscreen FBOs (Scene3D, shadow blur) —
// otherwise the FBO draw is clipped against an unrelated window region.
func (p *painter) suspendScissor() func() {
	if !p.scissorActive {
		return func() {}
	}
	p.ctx.Disable(scissorTest)
	return func() { p.ctx.Enable(scissorTest) }
}

// blurTexture performs a separable Gaussian blur of sigma texels on a
// width×height texture using FBOs, and returns the blurred texture, which the
// caller must delete. As paint.PlanBlur says, a wide blur first halves the
// texture, so the result can be smaller than width×height: draw it stretched.
func (p *painter) blurTexture(srcTex Texture, width, height int, sigma float32) Texture {
	halvings, step := paint.PlanBlur(sigma)
	var halvedFBO Framebuffer
	halvedTex, halved := noTexture, false
	for range halvings {
		if width == 1 && height == 1 {
			break
		}
		width, height = paint.HalveTexels(width), paint.HalveTexels(height)
		fbo, tex := p.newBlurTarget(width, height)
		// A blur of no width samples each target texel's centre, between
		// four source texels: linear filtering averages them.
		p.blurPass(p.blurHProgram, fbo, width, height, srcTex, 0)
		if halved {
			p.ctx.DeleteFramebuffer(halvedFBO)
			p.ctx.DeleteTexture(halvedTex)
		}
		halvedFBO, halvedTex, halved, srcTex = fbo, tex, true, tex
	}

	// Horizontal then vertical, paint.BlurPasses times: src → texA → texB →
	// texA → texB.
	fboA, texA := p.newBlurTarget(width, height)
	fboB, texB := p.newBlurTarget(width, height)
	for range paint.BlurPasses {
		p.blurPass(p.blurHProgram, fboA, width, height, srcTex, step)
		p.blurPass(p.blurVProgram, fboB, width, height, texA, step)
		srcTex = texB
	}

	// Restore the active render target (canvas/boundary FBO or screen).
	// The caller restores its own viewport if the stack is empty.
	p.rebindRenderTarget(0, 0)

	// Cleanup intermediate resources
	if halved {
		p.ctx.DeleteFramebuffer(halvedFBO)
		p.ctx.DeleteTexture(halvedTex)
	}
	p.ctx.DeleteFramebuffer(fboA)
	p.ctx.DeleteTexture(texA)
	p.ctx.DeleteFramebuffer(fboB)

	// Return the blurred texture (caller owns texB)
	return texB
}

// newBlurTarget creates a width×height texture, linearly filtered and clamped
// to its edges, and an FBO that renders into it.
func (p *painter) newBlurTarget(width, height int) (Framebuffer, Texture) {
	fbo := p.ctx.CreateFramebuffer()
	tex := p.ctx.CreateTexture()
	p.ctx.ActiveTexture(texture0)
	p.ctx.BindTexture(texture2D, tex)
	p.ctx.TexImage2D(texture2D, 0, width, height, colorFormatRGBA, unsignedByte, nil)
	p.ctx.TexParameteri(texture2D, textureMinFilter, textureFilterToGL[0])
	p.ctx.TexParameteri(texture2D, textureMagFilter, textureFilterToGL[0])
	p.ctx.TexParameteri(texture2D, textureWrapS, clampToEdge)
	p.ctx.TexParameteri(texture2D, textureWrapT, clampToEdge)
	p.ctx.BindFramebuffer(glFramebuffer, fbo)
	p.ctx.FramebufferTexture2D(glFramebuffer, colorAttachment0, tex, 0)
	p.checkFBOComplete()
	p.logError()
	return fbo, tex
}

// blurQuad is the full-screen quad a blur pass draws: position (x, y, z),
// then texture coordinate (u, v). Made once, not per pass (#1831).
var blurQuad = [...]float32{
	-1, -1, 0, 0, 0,
	-1, 1, 0, 0, 1,
	1, -1, 0, 1, 0,
	1, 1, 0, 1, 1,
}

// blurPass draws src through one of the blur programs into fbo, which is
// width×height, with taps step texels apart.
func (p *painter) blurPass(program ProgramState, fbo Framebuffer, width, height int, src Texture, step float32) {
	p.ctx.BindFramebuffer(glFramebuffer, fbo)
	p.ctx.Viewport(0, 0, width, height)
	p.ctx.ClearColor(0, 0, 0, 0)
	p.ctx.Clear(bitColorBuffer)

	p.ctx.UseProgram(program.ref)
	p.updateBuffer(program.buff, blurQuad[:]) // every backend only reads it
	p.UpdateVertexArray(program, "vert", 3, 5, 0)
	p.UpdateVertexArray(program, "vertTexCoord", 2, 5, 3)
	p.SetUniform2f(program, "resolution", float32(width), float32(height))
	p.SetUniform1f(program, "blur_radius", step)
	p.ctx.ActiveTexture(texture0)
	p.ctx.BindTexture(texture2D, src)
	p.blendFunc(one, oneMinusSrcAlpha)
	p.ctx.DrawArrays(triangleStrip, 0, 4)
	p.logError()
}

// glRoundClip is an active rounded clip, kept so its Stop can erase it.
//
// Clips nest by depth (#1012), kept in the stencil's depth bits (#1015, see
// paint.StencilDepthMask): a clip at depth d stamps d only where its enclosing
// clip left d-1, and draws test for d. So an inner clip narrows the outer one,
// and Stop returns its area to d-1, which is the outer clip again.
type glRoundClip struct {
	pos       geo.Position
	size      geo.Size
	radius    float32
	transform geo.Matrix
	depth     int
	// shared is a clip deeper than paint.MaxClipDepth: it stamps nothing and
	// its content is cut by the clip around it only.
	shared bool
	// path is a path clip's level: its stamp is where the path's winding was
	// counted, and it is erased over the whole target (#1015).
	path bool
}

// StartRoundedClipping enables stencil-based rounded-corner clipping, inside
// any rounded clip already active.
func (p *painter) StartRoundedClipping(pos geo.Position, size geo.Size, cornerRadius float32) {
	clip := glRoundClip{pos: pos, size: size, radius: cornerRadius, transform: p.currentTransform, depth: 1}
	top := p.topRoundClip()
	if top != nil {
		clip.depth = top.depth + 1
	}
	if clip.depth > paint.MaxClipDepth {
		warnClipDepth()
		clip.depth = top.depth
		clip.shared = true
		p.roundClips = append(p.roundClips, clip)
		return
	}
	if top == nil {
		p.clearDepthBits()
	}
	p.roundClips = append(p.roundClips, clip)
	p.stampRoundClip(&clip)
	p.applyRoundClip()
}

// warnClipDepth reports, once, a clip nested deeper than the stencil holds.
var warnClipDepth = sync.OnceFunc(func() {
	bellui.LogError(fmt.Sprintf("gl: clips nest deeper than %d; deeper ones are cut by the clip around them only", paint.MaxClipDepth), nil)
})

// clearDepthBits zeroes the stencil's depth bits, keeping the winding bits.
func (p *painter) clearDepthBits() {
	p.ctx.Enable(stencilTest)
	p.ctx.StencilMask(paint.StencilDepthMask)
	p.ctx.ClearStencil(0)
	p.ctx.Clear(bitStencilBuffer)
}

// stampRoundClip draws clip's rounded rect into the stencil, raising it from
// the enclosing clip's depth to clip's, color writes off.
func (p *painter) stampRoundClip(clip *glRoundClip) {
	p.ctx.StencilFunc(glEqual, int32(paint.ClipDepthCode(clip.depth)), paint.ClipStampMask(clip.depth))
	p.ctx.StencilOp(glKeep, glKeep, glReplace)
	p.drawStencilRect(clip.pos, clip.size, clip.radius, clip.transform)
}

// drawStencilRect draws a rounded rect into the stencil's depth bits with the
// stencil function and op already set, color writes off, under transform.
func (p *painter) drawStencilRect(pos geo.Position, size geo.Size, radius float32, transform geo.Matrix) {
	p.ctx.StencilMask(paint.StencilDepthMask)
	p.ctx.ColorMask(false, false, false, false)
	prev := p.currentTransform
	p.currentTransform = transform
	if p.stencilRect == nil {
		p.stencilRect = canvas.NewRectangle(color.White) // the color doesn't matter, color writes are off
	}
	r := p.stencilRect // reused: drawRectangle reads only its geometry (#1831)
	r.Resize(size)
	r.Move(pos)
	r.SetCornerRadius(radius)
	p.drawRectangle(r, pos, p.targetFrame())
	p.currentTransform = prev
	p.ctx.ColorMask(true, true, true, true)
	p.logError()
}

// topRoundClip returns the innermost rounded clip active in the bound target,
// or nil.
func (p *painter) topRoundClip() *glRoundClip {
	base := 0
	if n := len(p.clipBases); n > 0 {
		base = p.clipBases[n-1]
	}
	if n := len(p.roundClips); n > base {
		return &p.roundClips[n-1]
	}
	return nil
}

// applyRoundClip sets the stencil test for the innermost active rounded clip
// in the bound target, or disables it when there is none.
func (p *painter) applyRoundClip() {
	top := p.topRoundClip()
	if top == nil {
		p.ctx.Disable(stencilTest)
		p.logError()
		return
	}
	p.ctx.Enable(stencilTest)
	p.ctx.StencilFunc(glEqual, int32(paint.ClipDepthCode(top.depth)), paint.StencilDepthMask)
	p.ctx.StencilMask(0x00) // don't write to stencil anymore
	p.logError()
}

// startWinding prepares a path op's winding pass: the winding bits zeroed, and
// the count kept to the innermost rounded clip of the bound target, so the path
// is cut by it (#1015). Color writes are off; the caller sets the stencil ops.
func (p *painter) startWinding() {
	p.ctx.Enable(stencilTest)
	p.ctx.StencilMask(paint.StencilWindingMask)
	p.ctx.ClearStencil(0)
	p.ctx.Clear(bitStencilBuffer)
	p.ctx.ColorMask(false, false, false, false)
	if top := p.topRoundClip(); top != nil {
		p.ctx.StencilFunc(glEqual, int32(paint.ClipDepthCode(top.depth)), paint.StencilDepthMask)
	} else {
		p.ctx.StencilFunc(glAlways, 0, 0xFF)
	}
}

// StopRoundedClipping ends the innermost rounded clip: it erases its stamp
// back to the enclosing clip's depth and restores that clip's test, or
// disables the test when no clip encloses it.
func (p *painter) StopRoundedClipping() {
	top := p.topRoundClip()
	if top == nil {
		p.ctx.Disable(stencilTest)
		p.logError()
		return
	}
	clip := *top
	p.roundClips = p.roundClips[:len(p.roundClips)-1]
	p.popClip(clip)
}

// popClip erases the stamp of clip, just taken off roundClips, and restores
// the enclosing clip's test.
func (p *painter) popClip(clip glRoundClip) {
	if !clip.shared {
		p.ctx.StencilFunc(glEqual, int32(paint.ClipDepthCode(clip.depth-1)), paint.ClipStampMask(clip.depth))
		p.ctx.StencilOp(glKeep, glKeep, glReplace)
		if clip.path {
			// The stamp's area is wherever the depth bits hold the clip's depth.
			p.drawStencilRect(geo.Position{}, p.targetFrame(), 0, geo.Identity())
		} else {
			p.drawStencilRect(clip.pos, clip.size, 0, clip.transform)
		}
	}
	p.applyRoundClip()
}

// StartPathClipping enables stencil-based clipping to an arbitrary path shape.
// Content drawn after this call will only appear inside the path's filled
// region, and inside the clips around it. The path's area becomes a clip level
// of its own in the depth bits, so what is drawn inside it, rounded clips and
// paths included, is cut by it (#1015).
func (p *painter) StartPathClipping(path *canvas.Path, pos geo.Position, size geo.Size) {
	// Every Start pushes a level, so its Stop pops its own.
	clip := glRoundClip{path: true}
	top := p.topRoundClip()
	if top != nil {
		clip.depth = top.depth
	}
	var fanTris []float32
	if path != nil {
		if subpaths := paint.FlattenPath(path.Elements(), p.pixScale); len(subpaths) > 0 {
			fanTris = paint.FanTriangulate(subpaths)
		}
	}
	if len(fanTris) < 6 {
		// Nothing to clip to: the content is drawn as without the clip.
		clip.shared = true
		p.roundClips = append(p.roundClips, clip)
		return
	}

	frame := p.targetFrame()
	program := p.pathProgram
	p.ctx.UseProgram(program.ref)

	// Render path fill to the stencil's winding bits using winding rule.
	p.startWinding()
	p.ctx.StencilOpSeparate(glFront, glKeep, glKeep, glIncrWrap)
	p.ctx.StencilOpSeparate(glBack, glKeep, glKeep, glDecrWrap)

	ndcVerts := p.pathVertsToNDC(fanTris, pos, frame)
	p.ctx.BindBuffer(arrayBuffer, program.buff)
	p.ctx.BufferData(arrayBuffer, ndcVerts, staticDraw)
	p.UpdateVertexArray(program, "vert", 2, 2, 0)
	p.ctx.VertexAttribPointerWithOffset(program.attributes["alpha"], 1, float, false, 0, 0)
	p.SetUniform4f(program, "fill_color", 0, 0, 0, 0)
	p.ctx.DrawArrays(triangles, 0, len(ndcVerts)/2)
	p.ctx.ColorMask(true, true, true, true)
	p.logError()

	clip.depth++
	if clip.depth > paint.MaxClipDepth {
		// Too deep for a level: the content is tested against the winding,
		// so it is cut by the path and the clips around it, but what is
		// nested inside it is not.
		warnClipDepth()
		clip.depth--
		clip.shared = true
		p.roundClips = append(p.roundClips, clip)
		p.ctx.StencilFunc(glNotEqual, 0, paint.StencilWindingMask)
		p.ctx.StencilMask(0x00)
		p.logError()
		return
	}
	if top == nil {
		p.clearDepthBits()
	}
	// The depth bits take the level's code where the winding is not zero: the
	// reference's winding bits are zero.
	p.ctx.StencilFunc(glNotEqual, int32(paint.ClipDepthCode(clip.depth)), paint.StencilWindingMask)
	p.ctx.StencilOp(glKeep, glKeep, glReplace)
	p.drawStencilRect(geo.Position{}, frame, 0, geo.Identity())
	p.roundClips = append(p.roundClips, clip)
	p.applyRoundClip()
}

// StopPathClipping ends a path clip: its level is erased, and the clips
// around it apply again.
func (p *painter) StopPathClipping() {
	if p.topRoundClip() == nil {
		p.applyRoundClip()
		return
	}
	clip := p.roundClips[len(p.roundClips)-1]
	p.roundClips = p.roundClips[:len(p.roundClips)-1]
	p.popClip(clip)
}

func (p *painter) SetGroupOpacity(opacity float32) {
	p.groupOpacity = opacity
}

func (p *painter) ClearGroupOpacity() {
	p.groupOpacity = 1
}

func (p *painter) SetTransform(m geo.Matrix) {
	p.currentTransform = m
}

func (p *painter) SetUniformMatrix3fv(pState ProgramState, name string, m [9]float32) {
	u := pState.matrixUniforms[name]
	if u == nil {
		return
	}
	if u.prev == m {
		return
	}
	u.prev = m
	p.ctx.UniformMatrix3fv(u.ref, m)
}

// effectiveAlpha returns the alpha value multiplied by group opacity if active.
func (p *painter) effectiveAlpha(alpha float32) float32 {
	if p.groupOpacity > 0 && p.groupOpacity < 1 {
		return alpha * p.groupOpacity
	}
	return alpha
}

func (p *painter) compileShader(source string, shaderType uint32) (Shader, error) {
	shader := p.ctx.CreateShader(shaderType)

	p.ctx.ShaderSource(shader, source)
	p.logError()
	p.ctx.CompileShader(shader)
	p.logError()

	info := p.ctx.GetShaderInfoLog(shader)
	if p.ctx.GetShaderi(shader, compileStatus) == glFalse {
		return noShader, fmt.Errorf("failed to compile OpenGL shader:\n%s\n>>> SHADER SOURCE\n%s\n<<< SHADER SOURCE", info, source)
	}

	// The info is probably a null terminated string.
	// An empty info has been seen as "\x00" or "\x00\x00".
	if len(info) > 0 && info != "\x00" && info != "\x00\x00" {
		fmt.Printf("OpenGL shader compilation output:\n%s\n>>> SHADER SOURCE\n%s\n<<< SHADER SOURCE\n", info, source)
	}

	return shader, nil
}

func (p *painter) createProgram(shaderFilename string) Program {
	prog, reason, err := p.buildProgram(shaderFilename)
	if err != nil {
		return p.shaderInitFailure(reason, shaderFilename, err)
	}
	return prog
}

// buildProgram compiles and links the named program. On failure it returns
// why, for the caller to report: createProgram degrades the painter, and an
// optional program (initGradientProgram) falls back instead.
func (p *painter) buildProgram(shaderFilename string) (Program, string, error) {
	var zero Program
	// Why a switch over a filename?
	// Because this allows for a minimal change, once we reach Go 1.16 and use go:embed instead of
	// bellui bundle.
	vertexSrc, fragmentSrc := shaderSourceNamed(shaderFilename)
	if vertexSrc == nil {
		return zero, "shader not found", errors.New("no shader named " + shaderFilename)
	}

	vertShader, err := p.compileShader(string(vertexSrc), vertexShader)
	if err != nil {
		return zero, "vertex shader compile failed", err
	}
	fragShader, err := p.compileShader(string(fragmentSrc), fragmentShader)
	if err != nil {
		return zero, "fragment shader compile failed", err
	}

	prog := p.ctx.CreateProgram()
	p.ctx.AttachShader(prog, vertShader)
	p.ctx.AttachShader(prog, fragShader)
	p.ctx.LinkProgram(prog)

	info := p.ctx.GetProgramInfoLog(prog)
	if p.ctx.GetProgrami(prog, linkStatus) == glFalse {
		return zero, "program link failed", fmt.Errorf("link log:\n%s", info)
	}

	// The info is probably a null terminated string.
	// An empty info has been seen as "\x00" or "\x00\x00".
	if len(info) > 0 && info != "\x00" && info != "\x00\x00" {
		fmt.Printf("OpenGL program linking output:\n%s\n", info)
	}

	if glErr := p.ctx.GetError(); glErr != 0 {
		return zero, "program link reported a GL error", fmt.Errorf("GL error code: %x", glErr)
	}

	p.ctx.UseProgram(prog)

	return prog, "", nil
}

// shaderInitFailure records that a shader/program could not be built (e.g. on an
// old GLES stack or a driver with a compiler quirk) and returns the zero Program
// so init continues. The whole app must not panic for a single broken shader;
// rendering degrades to whatever GL produces for program 0. The first failure is
// logged with the offending shader name so the cause is diagnosable; subsequent
// failures in the same init pass are suppressed to avoid a log flood across all
// of the programs built in Init.
func (p *painter) shaderInitFailure(reason, shaderFilename string, err error) Program {
	// The base textured-quad program is named "simple" ("simple_es" on GLES/wasm)
	// and drives all image/text drawing. If it fails the diagnostic message in
	// drawInitFailure cannot be presented either, so record that separately.
	if strings.HasPrefix(shaderFilename, "simple") {
		p.baseProgramFailed = true
	}
	if !p.shaderInitFailed {
		p.shaderInitFailed = true
		bellui.LogError(fmt.Sprintf("GL shader init failed (%s: %s); rendering may be degraded",
			shaderFilename, reason), err)
	}
	var zero Program
	return zero
}

func (p *painter) logError() {
	logGLError(p.ctx.GetError)
}

// checkFBOComplete verifies that the currently bound FBO is complete.
// Logs a warning if the FBO status indicates an error (missing attachment,
// unsupported format, insufficient VRAM, etc.).
func (p *painter) checkFBOComplete() {
	status := p.ctx.CheckFramebufferStatus(glFramebuffer)
	if status != framebufferComplete && status != 0 {
		log.Printf("GL FBO incomplete: status 0x%x", status)
		_, file, line, ok := runtime.Caller(1)
		if ok {
			log.Printf("  At: %s:%d", file, line)
		}
	}
}

// FramesBegun counts the frames the painter has begun. A frame for a window
// the system reports occluded never begins on WebGPU, so Canvas.Capture can
// tell a frame it painted from one it could not (#631).
func (p *painter) FramesBegun() uint64 { return p.frame }
