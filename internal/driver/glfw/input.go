//go:build !wasm

package glfw

import (
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/scale"
)

// What dev/drive uses (#2226, a prototype): input of a program, which goes the
// way of GLFW's callbacks from there on. The real pointer stays where it is.

// InputFrame reports false: the draw loop draws the frames.
func (w *window) InputFrame() bool { return false }

// InputPointer moves the pointer to pos on the canvas.
func (w *window) InputPointer(pos geo.Position) {
	w.processMouseMoved(float64(scale.ToScreenCoordinate(w.canvas, pos.X)), float64(scale.ToScreenCoordinate(w.canvas, pos.Y)))
}

// InputScroll scrolls by a distance on the canvas where the pointer is.
func (w *window) InputScroll(dx, dy float32) {
	w.dispatchScroll(w.mousePos, geo.NewDelta(dx, dy), event.ScrollSourceMouseWheel)
}

// InputButton presses or releases a button where the pointer is.
func (w *window) InputButton(b desktop.MouseButton, down bool, mods event.KeyModifier) {
	w.programInput = true
	defer func() { w.programInput = false }()
	a := release
	if down {
		a = press
	}
	w.processMouseClicked(b, a, mods)
}

// InputKey presses and releases a key.
func (w *window) InputKey(key event.KeyName, mods event.KeyModifier) {
	w.processKeyPressed(key, key, 0, press, mods)
	w.processKeyPressed(key, key, 0, release, mods)
}

// InputRune types a letter.
func (w *window) InputRune(r rune) { w.processCharInput(r) }
