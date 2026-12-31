//go:build !gl && !wasm

package glfw

func showMessage(title, text string) { messageBoxError(text, title) }
