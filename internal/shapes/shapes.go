// Package shapes lets Bellui's own painters read the lists a canvas shape keeps,
// such as the stops of a gradient. The getters of the shapes return a copy, so an
// app can't change a list where nothing sees it (#2209). A painter reads the list
// in every frame, and a copy each time would be garbage.
package shapes

import "github.com/belluikit/bellui/v2/core"

var list func(core.CanvasObject) any

// Install is called by package canvas, which this one cannot import. f returns a
// pointer to the list of a shape, or nil for a shape without one.
func Install(f func(core.CanvasObject) any) { list = f }

// List returns the list shape keeps, without a copy, or nil when it keeps none of
// this type. Do not change it.
func List[T any](shape core.CanvasObject) []T {
	if p, ok := list(shape).(*[]T); ok {
		return *p
	}
	return nil
}
