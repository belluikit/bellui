//go:build gl

package glfw

// popUp is empty in a WebGL build, see popup_other.go.
type popUp struct{}

func (w *window) dropPopUp() {}
