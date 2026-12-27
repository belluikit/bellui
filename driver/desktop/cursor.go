package desktop

import "image"

// Cursor interface is used for objects that desire a specific cursor.
//
// Since: 1.0
type Cursor interface {
	// Image returns the image for the given cursor, or nil if none should be shown.
	// It also returns the x and y pixels that should act as the hot-spot (measured from top left corner).
	Image() (image.Image, int, int)
}

// StandardCursor represents a standard Bellui cursor.
// These values were previously of type `bellui.Cursor`.
//
// Since: 1.0
type StandardCursor int

// Image is not used for any of the StandardCursor types.
//
// Since: 1.0
func (d StandardCursor) Image() (image.Image, int, int) {
	return nil, 0, 0
}

const (
	// DefaultCursor is the default cursor typically an arrow
	DefaultCursor StandardCursor = iota
	// TextCursor is the cursor often used to indicate text selection
	TextCursor
	// CrosshairCursor is the cursor often used to indicate bitmaps
	CrosshairCursor
	// PointerCursor is the cursor often used to indicate a link
	PointerCursor
	// HResizeCursor is the cursor often used to indicate horizontal resize
	HResizeCursor
	// VResizeCursor is the cursor often used to indicate vertical resize
	VResizeCursor
	// HiddenCursor will cause the cursor to not be shown
	HiddenCursor
	// GrabCursor indicates an item that can be grabbed to drag (open-hand style).
	//
	// Since: 1.0
	GrabCursor
	// GrabbingCursor indicates an item currently being dragged (closed-hand /
	// move style); the driver applies it for the duration of a Draggable drag.
	//
	// Since: 1.0
	GrabbingCursor
	// NWSEResizeCursor is the cursor often used to indicate diagonal resize
	// from the top-left or bottom-right corner (northwest–southeast), such as
	// the bottom-right resize corner of an [github.com/belluikit/bellui/v2/container.InnerWindow].
	//
	// Since: 1.0
	NWSEResizeCursor
	// NESWResizeCursor is the cursor often used to indicate diagonal resize
	// from the bottom-left or top-right corner (northeast–southwest).
	//
	// Since: 1.0
	NESWResizeCursor
)

// Cursorable describes any CanvasObject that needs a cursor change
type Cursorable interface {
	Cursor() Cursor
}
