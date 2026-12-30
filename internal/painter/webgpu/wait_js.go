//go:build !gl && js

package webgpu

// waitIdle does nothing: in a browser the GPU's work goes on only after the
// program has returned to it.
func (d *Device) waitIdle() bool { return true }
