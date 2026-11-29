//go:build (gl || (!darwin && !linux && !windows && !wasm)) && wasm

package gl

import (
	"syscall/js"

	"github.com/belluikit/gl-js"
)

// testFramebuffer returns a framebuffer handle for a test that only compares
// handles, distinct for each n > 0. A WebGL handle wraps a js.Value, so this
// one wraps the number n: no WebGL context is needed to make or compare it
// (#557).
func testFramebuffer(n int) Framebuffer { return Framebuffer(gl.Framebuffer{Value: js.ValueOf(n)}) }
