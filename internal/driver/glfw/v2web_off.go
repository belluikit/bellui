//go:build wasm && !v2web

package glfw

import "github.com/belluikit/bellui/event"

const v2InputTabIndex = 0

func (w *window) v2BeforeCreate()             {}
func (w *window) v2Created()                  {}
func (w *window) v2Focused(bool)              {}
func (w *window) v2Cursor(string) bool        { return false }
func (w *window) v2Origin() (x, y float64)    { return 0, 0 }
func v2FrameEnd()                             {}
func v2Drew(*window)                          {}
func v2OwnsKeyboard(obj event.Focusable) bool { return true }
func v2HideKeyboard() bool                    { return false }
func (w *window) v2Mounted() bool             { return false }

type Mounted struct{}
