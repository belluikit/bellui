//go:build !gl && js

package webgpu

// In a browser the GPU's work goes on only after the program has returned to it,
// so there is nothing to wait for here.

func (d *Device) waitUntil(done func() bool) bool { return done() }

func (d *Device) waitIdle() bool { return true }
