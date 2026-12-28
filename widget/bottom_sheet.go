package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/theme"
)

// BottomSheet is an MD3 bottom sheet that shows content from the bottom of the screen.
type BottomSheet struct {
	Content core.CanvasObject
	Modal   bool

	// Direction sets the direction the sheet's content takes, as a
	// container.DirectionScope given it would apply: DirectionLTR or
	// DirectionRTL lays it out in that direction, and
	// bellui.TextDirectionFirstStrong makes its text take its direction from
	// its letters. The sheet is shown on a canvas, outside any scope around
	// the widget that opens it, so a scope does not reach it. The default,
	// DirectionAuto, leaves it in the canvas' direction. Where the sheet opens
	// does not change. Set it
	// before Show.
	//
	// Since: 1.11
	Direction bellui.Direction

	canvas core.Canvas
	popUp  *PopUp
	layout *bottomSheetLayout
	box    *bellui.Container // the surface: background, handle and content
	slide  *bellui.Animation // the slide in, until it ends or is stopped
	// placedFor is the canvas geometry the open sheet was placed for (#2016).
	placedFor drawerPlacement
}

// NewBottomSheet creates a bottom sheet with the given content.
func NewBottomSheet(content core.CanvasObject) *BottomSheet {
	return &BottomSheet{Content: content}
}

// Show displays the bottom sheet on the given canvas.
func (s *BottomSheet) Show(c core.Canvas) {
	s.show(c, bellui.CurrentApp().Settings().ShowAnimations())
}

// ShowInPlace displays the sheet at once where it rests, without the slide in
// or a fade. Use it to replace an open one, as when an app builds its screen
// again and shows the new screen's sheet over the old: hide the old one, then
// show the new one in place, in the same turn. Show slides in again.
//
// Since: 1.19
func (s *BottomSheet) ShowInPlace(c core.Canvas) {
	s.show(c, false)
}

func (s *BottomSheet) show(c core.Canvas, slide bool) {
	s.canvas = c
	s.Hide()

	th := theme.Current()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	// Drag handle.
	handle := canvas.NewRectangle(th.Color(theme.ColorNameOnSurfaceVariant, v))
	handle.CornerRadius = 2
	handle.Resize(geo.NewSize(32, 4))

	// Sheet background with content.
	bg := canvas.NewRectangle(th.Color(theme.ColorNameSurfaceContainerLow, v))
	bg.CornerRadius = 28 // MD3: extra-large top corners

	s.layout = &bottomSheetLayout{handle: handle, bg: bg}
	sheetContent := bellui.NewContainer(s.layout, bg, handle, s.Content)
	s.box = sheetContent

	if s.Modal {
		s.popUp = NewModalPopUp(sheetContent, c)
	} else {
		s.popUp = NewPopUp(sheetContent, c)
		s.popUp.edgeToEdge = true // it rests on the bottom edge of the canvas
	}
	driver.ApplyDirection(s.popUp, s.Direction) // the canvas forgets it when the sheet closes (#1746)

	p := s.popUp
	pos, size := s.place()
	p.Resize(size)

	// Animate slide up from bottom.
	if slide {
		startY := c.Size().Height // off-screen bottom
		p.ShowAtPosition(geo.NewPos(pos.X, startY))
		s.slide = bellui.NewAnimation(canvas.DurationMedium2, func(done float32) {
			p.Move(geo.NewPos(pos.X, startY+(pos.Y-startY)*done))
		})
		s.slide.Curve = bellui.AnimationEaseStandardDecelerate
		s.slide.Start()
	} else {
		p.showInPlace(pos)
	}
	// Set last: the calls above refresh the pop-up, and the sheet is already
	// placed for this canvas.
	p.onRefresh = func() { s.canvasChanged(p) }
}

// place works out where the sheet rests on its canvas, and its size. The
// surface runs to the bottom edge, and the content keeps clear of the system
// insets: the gesture bar or home indicator, an on-screen keyboard, a notch
// (#2016). It sets the layout's insets, and records what the geometry was
// worked out from.
func (s *BottomSheet) place() (geo.Position, geo.Size) {
	s.placedFor = placementOf(s.popUp.Canvas)
	canvasSize, areaPos, areaSize := s.placedFor.size, s.placedFor.areaPos, s.placedFor.areaSize

	width := min(canvasSize.Width, 640) // max width per MD3
	x := (canvasSize.Width - width) / 2
	s.layout.insetBottom = max(canvasSize.Height-areaPos.Y-areaSize.Height, 0)
	s.layout.insetLeft = max(areaPos.X-x, 0)
	s.layout.insetRight = max(x+width-areaPos.X-areaSize.Width, 0)

	// Lay the content out at the width it gets before taking its height: a
	// word-wrapped label reports one line until it has a width, and a sheet
	// sized for one line pushes the rows below it under the gesture bar
	// (#2055).
	pad := s.popUp.MinSize().Subtract(s.box.MinSize())
	s.box.Resize(geo.NewSize(width-pad.Width, s.box.MinSize().Height))

	// The pop-up's height includes its padding.
	height := min(s.popUp.MinSize().Height, canvasSize.Height)
	return geo.NewPos(x, canvasSize.Height-height), geo.NewSize(width, height)
}

// canvasChanged places the open sheet again when its canvas changed size or
// insets since it was placed, as a rotation or a keyboard does. A slide in
// still running ends where the sheet now rests. The pop-up calls it from its
// Refresh, so it sets the geometry without refreshing the pop-up again, as
// NavigationDrawer.canvasChanged does.
func (s *BottomSheet) canvasChanged(p *PopUp) {
	if p != s.popUp || placementOf(p.Canvas) == s.placedFor {
		return // a sheet that is closing, or nothing changed
	}
	if s.slide != nil {
		s.slide.Stop()
		s.slide = nil
	}
	p.innerPos, p.innerSize = s.place()
	p.innerPosMoved = true
}

// Hide dismisses the bottom sheet.
func (s *BottomSheet) Hide() {
	if s.popUp != nil {
		s.popUp.Hide()
		s.popUp = nil
	}
}

// ShowBottomSheet is a convenience function.
func ShowBottomSheet(content core.CanvasObject, c core.Canvas) {
	s := NewBottomSheet(content)
	s.Show(c)
}

// --- layout for sheet content ---

type bottomSheetLayout struct {
	handle *canvas.Rectangle
	bg     *canvas.Rectangle

	// What the content keeps clear of; the background fills it (#2016).
	insetBottom, insetLeft, insetRight float32
}

func (l *bottomSheetLayout) MinSize(objects []core.CanvasObject) geo.Size {
	if len(objects) < 3 {
		return geo.NewSize(0, 0)
	}
	contentMin := objects[2].MinSize()
	// padding + handle + insets
	return geo.NewSize(contentMin.Width+32+l.insetLeft+l.insetRight, contentMin.Height+28+l.insetBottom)
}

func (l *bottomSheetLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	if len(objects) < 3 {
		return 0
	}
	return objects[2].HeightForWidth(width-(32+l.insetLeft+l.insetRight)) + 28 + l.insetBottom
}

func (l *bottomSheetLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	l.bg.Resize(size)
	l.bg.Move(geo.NewPos(0, 0))

	l.handle.Move(geo.NewPos((size.Width-32)/2, 12))

	if len(objects) >= 3 {
		objects[2].Move(geo.NewPos(16+l.insetLeft, 24))
		objects[2].Resize(size.SubtractWidthHeight(32+l.insetLeft+l.insetRight, 28+l.insetBottom))
	}
}
