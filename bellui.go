// Package bellui describes the objects and components available to any Bellui app.
// These can all be created, manipulated and tested without rendering (for speed).
// Your main package should use the app package to create an application with
// a default driver that will render your UI.
//
// A simple application may look like this:
//
//	package main
//
//	import "github.com/belluikit/bellui/v2/app"
//	import "github.com/belluikit/bellui/v2/container"
//	import "github.com/belluikit/bellui/v2/widget"
//
//	func main() {
//		a := app.New()
//		w := a.NewWindow("Hello")
//
//		hello := widget.NewLabel("Hello Bellui!")
//		w.SetContent(container.NewVBox(
//			hello,
//			widget.NewButton("Hi!", func() {
//				hello.SetText("Welcome :)")
//			}),
//		))
//
//		bellui.ShowAndRun(w)
//	}
//
// # Package Organization
//
// The root bellui package defines application-level interfaces and types.
// Fundamental types are in sub-packages:
//
//   - [github.com/belluikit/bellui/v2/geo] — Geometry: Size, Position, Delta
//   - [github.com/belluikit/bellui/v2/event] — Input events and behavioral interfaces (Tappable, Draggable, Focusable)
//   - [github.com/belluikit/bellui/v2/core] — Core interfaces: CanvasObject, Widget, Canvas, Layout
//   - [github.com/belluikit/bellui/v2/app] — Application lifecycle and preferences
//   - [github.com/belluikit/bellui/v2/canvas] — Drawing primitives (text, shapes, images)
//   - [github.com/belluikit/bellui/v2/container] — Layout containers (VBox, HBox, Border, Split, Grid)
//   - [github.com/belluikit/bellui/v2/widget] — UI widgets (Button, Entry, Label, List, etc.)
//   - [github.com/belluikit/bellui/v2/dialog] — Modal dialogs
//   - [github.com/belluikit/bellui/v2/layout] — Layout managers
//   - [github.com/belluikit/bellui/v2/theme] — Theming system, colors, icons, typography
//   - [github.com/belluikit/bellui/v2/data/binding] — Type-safe data binding
//   - [github.com/belluikit/bellui/v2/storage] — URI handling and file system access
//   - [github.com/belluikit/bellui/v2/test] — Test utilities and assertions
//
// # This Package
//
// Interfaces: [App], [Window], [Driver], [Theme]
//
// Shortcuts: [Shortcutable], [KeyboardShortcut], [ShortcutHandler]
//
// Text: [TextStyle], [TextAlign], [TextWrap], [TextTruncation]
//
// Threading: [Do], [DoAndWait] — schedule work on the main goroutine.
// Most widget methods (SetText, Enable, etc.) handle this internally.
package bellui
