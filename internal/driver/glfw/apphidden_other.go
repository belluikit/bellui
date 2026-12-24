//go:build !darwin && !wasm

package glfw

// nativeAppHidden is false off macOS: the other platforms hide windows, not
// apps.
func nativeAppHidden() bool { return false }

func watchAppHidden() {}
