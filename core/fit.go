package core

// FitWidther is implemented by an object whose minimum width is far below the
// width it would like, as text that wraps or truncates is: its MinSize is one
// character or an ellipsis wide. FitWidth is the width it would like, such as
// its text on one line.
//
// A horizontal box gives a child it does not stretch its FitWidth, and takes
// width back toward the child's MinSize only when the row runs out of room
// (#1195). CenterLayout and a FlexVBoxLayout that does not stretch its
// children give it its FitWidth up to their own width (#1198), and so does
// RowWrapLayout (#1199). FormLayout widens its label column toward a label's
// FitWidth, to no more than half its width (#1202). A FitWidth at or below the MinSize width asks for
// nothing more.
// Editable text does not implement it: an entry would grow as it is typed in.
//
// Since: 1.3
type FitWidther interface {
	FitWidth() float32
}

// WidthForHeighter is implemented by an object that would like a width that
// follows from the height it is given, as one that keeps a shape does: a square
// in a row 200 high would like to be 200 wide. WidthForHeight is that width. An
// answer at or below the width of the MinSize asks for nothing.
//
// It is a wish, unlike [CanvasObject].HeightForWidth, which is a need. A
// horizontal box, a FlexHBoxLayout for a child without flex that it stretches, the left and the
// right of a border layout, and what scrolls horizontally grant it as far as
// they have room, and as far as nothing beside it then needs more height than
// there is, gets less than its MinSize, or has its text cut. The MinSize and the
// HeightForWidth of a row take no account of the wish.
//
// Bellui's containers and widgets pass the question on. A renderer that gives
// what it holds its full height can have the method, and its widget answers with
// it. Asking changes nothing about the object.
//
// Since: 2.0
type WidthForHeighter interface {
	WidthForHeight(height float32) float32
}

// WidthForHeightLayout is a [Layout] that answers for its objects what
// [WidthForHeighter] asks. A container whose layout doesn't have it asks for
// nothing.
//
// Since: 2.0
type WidthForHeightLayout interface {
	WidthForHeight(objects []CanvasObject, height float32) float32
}
