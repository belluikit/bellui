// Package core defines the fundamental interfaces of the Bellui toolkit.
//
// These interfaces form the backbone of every Bellui application:
// [CanvasObject] for anything that can be drawn, [Widget] for interactive
// components, [Canvas] for the rendering surface, [Layout] for arranging
// objects, and [Window] for the top-level UI container.
//
// This package depends only on bellui/geo and bellui/event (both leaf packages),
// making it safe to import from anywhere in the framework.
//
//	import "github.com/belluikit/bellui/v2/core"
package core

import (
	"image"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
)

// CanvasObject describes any graphical object that can be added to a canvas.
// Objects have a size and position that can be controlled through this API.
type CanvasObject interface {
	MinSize() geo.Size
	// HeightForWidth is the height the object needs when it is given width.
	// Text that wraps needs more height the narrower it is, and so does what
	// holds it. For most objects the width makes no difference, and it is the
	// height of MinSize. The base types answer that.
	//
	// Asking changes nothing about the object: it keeps its size, and what it
	// shows. A layout asks before it gives an object its width, so that the
	// height is right the first time. MinSize cannot answer that, as it is
	// not told the width.
	//
	// The answer is kept until the object, or something in it, is refreshed,
	// shown, hidden or given other children. A field set without a Refresh
	// does not change it.
	//
	// A type that embeds an object and has a MinSize of its own needs a
	// HeightForWidth of its own too: the embedded one does not know of it.
	//
	// Since: 2.0
	HeightForWidth(width float32) float32
	Move(geo.Position)
	Position() geo.Position
	Resize(geo.Size)
	Size() geo.Size

	Hide()
	Visible() bool
	Show()

	Refresh()
}

// Widget defines the standard behaviours of any widget. This extends
// CanvasObject. A widget behaves in the same basic way but will encapsulate
// many child objects to create the rendered widget.
type Widget interface {
	CanvasObject

	// CreateRenderer returns a new WidgetRenderer for this widget.
	CreateRenderer() WidgetRenderer
}

// WidgetRenderer defines the behaviour of a widget's implementation.
type WidgetRenderer interface {
	Destroy()
	Layout(geo.Size)
	MinSize() geo.Size
	Objects() []CanvasObject
	Refresh()
}

// WidthRenderer is a WidgetRenderer whose height depends on its width, as it
// wraps text or holds an object that may. HeightForWidth answers for the
// widget: see [CanvasObject]. A renderer without it answers with the height of
// its MinSize at every width.
//
// A renderer that lays out others has to have it, even when it wraps nothing
// itself, or what it holds is given the wrong height.
//
// Since: 2.0
type WidthRenderer interface {
	HeightForWidth(width float32) float32
}

// Layout defines how CanvasObjects may be laid out in a specified Size.
type Layout interface {
	Layout([]CanvasObject, geo.Size)
	MinSize(objects []CanvasObject) geo.Size
	// HeightForWidth is the height the layout needs for objects at width: the
	// one at which Layout gives each object at least the HeightForWidth of the
	// width it gives it. It changes nothing about the objects.
	//
	// It is not asked again while nothing changed, so it can't depend on the
	// size of the last Layout. A layout that has other settings needs its
	// container refreshed after a change of one.
	//
	// Since: 2.0
	HeightForWidth(objects []CanvasObject, width float32) float32
}

// OverlayStack is a stack of CanvasObjects used as overlays of a Canvas.
type OverlayStack interface {
	Add(overlay CanvasObject)
	List() []CanvasObject
	Remove(overlay CanvasObject)
	Top() CanvasObject
}

// Disableable describes any CanvasObject that can be disabled.
type Disableable interface {
	Enable()
	Disable()
	Disabled() bool
}

// DisabledLook is implemented by a Disableable that draws its own disabled
// look, such as MD3's disabled colours, itself or through the children it
// disables. Every paint walk draws the subtree of a disabled widget at 38%
// opacity, as a fallback for a widget that would otherwise look no different;
// it leaves alone a widget whose DrawsDisabledLook reports true, so that its
// own look is not dimmed a second time (#1223).
//
// The fallback dims a whole subtree, so a widget inside a disabled widget
// without its own look is dimmed by that ancestor, whatever it reports.
//
// Since: 1.3
type DisabledLook interface {
	DrawsDisabledLook() bool
}

// Transformable describes a CanvasObject that supports a 2D affine transform.
// The transform is applied in addition to the object's position and size.
// When objects in a tree implement Transformable, their transforms compose:
// a child's world transform is parent.worldTransform * Translate(child.Position()) * child.Transform().
type Transformable interface {
	Transform() geo.Matrix
	SetTransform(geo.Matrix)
}

// Attacher is an object that is told when it joins a canvas.
//
// Attached is called on the main goroutine once the change that brought the
// object in is complete, before the object is drawn there. One that moves
// within its canvas hears nothing, and one that moves to another canvas gets
// Detached and then Attached. Being hidden, or in a tab that is not selected,
// is still being on the canvas.
//
// A widget has a renderer for as long as it is attached. Work that runs for
// that time, such as a timer or a subscription, starts here and ends in
// Detached.
type Attacher interface {
	Attached(Canvas)
}

// Detacher is an object that is told when it leaves its canvas: taken out of
// it, replaced with the rest of a screen, or left when the window closes. An
// app that quits with its windows open makes no such call. See [Attacher].
//
// A row a list keeps to use again is still attached. It is detached when the
// list is.
type Detacher interface {
	Detached()
}

// Appearer is an object that is told when it comes on screen, as
// bellui.IsOnScreen has it: it is on a canvas, it and everything above it are
// visible, and its window can be seen. So it is told when it is first shown,
// when its tab is selected, when what holds it is shown again, and when its
// window is restored or its app comes back from the background.
//
// Appeared is called on the main goroutine once the change is complete, and
// after Attached. One that moves within its canvas and stays on screen hears
// nothing, and one that moves to another canvas gets Disappeared, Detached,
// Attached and Appeared.
//
// An object scrolled out of view is still on screen. On Wayland the system
// does not tell a window that it was minimized, so its objects are not told
// either.
type Appearer interface {
	Appeared()
}

// Disappearer is an object that is told when it goes off screen, for any of
// the reasons that [Appearer] has, or because it leaves its canvas. It is
// called before Detached then. An app that quits with its windows open makes no
// such call.
//
// It says what happened, not what to do about it: a video may keep its sound
// and decode no frames, a page may ask its server less often.
type Disappearer interface {
	Disappeared()
}

// Shortcut describes a keyboard shortcut (e.g. Ctrl+C).
type Shortcut interface {
	ShortcutName() string
}

// Canvas defines a graphical canvas to which a CanvasObject can be added.
// Each canvas has a scale which is automatically applied during the render process.
type Canvas interface {
	Content() CanvasObject
	SetContent(CanvasObject)
	Refresh(CanvasObject)

	Focus(event.Focusable)
	FocusNext()
	FocusPrevious()
	Unfocus()
	Focused() event.Focusable

	Size() geo.Size
	Scale() float32

	Overlays() OverlayStack

	OnTypedRune() func(rune)
	SetOnTypedRune(func(rune))
	OnTypedKey() func(*event.KeyEvent)
	SetOnTypedKey(func(*event.KeyEvent))
	AddShortcut(shortcut Shortcut, handler func(shortcut Shortcut))
	RemoveShortcut(shortcut Shortcut)

	// Capture returns an image of the canvas as it is drawn now, or nil when
	// it cannot be drawn: on macOS the system gives a window it reports
	// occluded (covered, minimised, or not yet on screen after Show) nothing
	// to draw into, and a capture then shows nothing of the canvas.
	Capture() image.Image

	PixelCoordinateForPosition(geo.Position) (int, int)
	// InteractiveArea returns the part of the canvas clear of system bars, a
	// notch or a displacing window head, as a position from the canvas's
	// top-left corner and a size. Positions on the canvas, from events,
	// Driver.AbsolutePositionForObject and the pop-ups and menus placed with
	// them, count from that same corner (#1555); something that must stay
	// clear of the bars keeps itself inside this area. On a desktop it is the
	// whole canvas.
	InteractiveArea() (geo.Position, geo.Size)
}
