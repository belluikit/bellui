//go:build (gl || (!darwin && !linux && !windows && !wasm)) && !wasm

package gl

// testFramebuffer returns a framebuffer handle for a test that only compares
// handles, distinct for each n > 0. A desktop handle is the GL object name.
func testFramebuffer(n int) Framebuffer { return Framebuffer(n) }
