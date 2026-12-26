//go:build !darwin && !wasm

package glfw

// watchCtrlTab is for macOS, which keeps Ctrl+Tab from the window.
func (d *gLDriver) watchCtrlTab() {}
