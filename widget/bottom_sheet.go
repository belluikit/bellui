package widget

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/theme"
)

// BottomSheet is an MD3 bottom sheet that shows content from the bottom of the screen.
type BottomSheet struct {
	BaseWidget

	content   core.CanvasObject
	modal     bool
	direction bellui.Direction

	canvas core.Canvas // the last one it was shown on
	popUp  *PopUp
	layout *bottomSheetLayout
	box    *bellui.Container // the surface: background, handle and content
	slide  *bellui.Animation // the slide in, until it ends or is stopped
	rest   geo.Position      // where the open sheet rests, once it slid in
}

// NewBottomSheet creates a bottom sheet with the given content.
func NewBottomSheet(content core.CanvasObject) *BottomSheet {
	s := &BottomSheet{content: content}
	s.ExtendBaseWidget(s)
	return s
}

// Content is what the sheet shows.
//
// Since: 2.0
func (s *BottomSheet) Content() core.CanvasObject {
	own.Check()
	return s.content
}

// SetContent sets what the sheet shows, also while it is open.
//
// Since: 2.0
func (s *BottomSheet) SetContent(content core.CanvasObject) {
	own.Check()
	if sameObject(s.content, content) {
		return
	}
	s.content = content
	if p := s.popUp; p.showing() {
		s.box.SetObjects(s.layout.bg, s.layout.handle, orEmpty(content))
		p.stateChanged(tree.Layout)
	}
}

// Modal reports whether the sheet keeps the user from what is beneath it.
//
// Since: 2.0
func (s *BottomSheet) Modal() bool {
	own.Check()
	return s.modal
}

// SetModal sets whether the sheet keeps the user from what is beneath it, under a
// scrim. A tap beside one that is not modal closes it.
//
// Since: 2.0
func (s *BottomSheet) SetModal(modal bool) {
	own.Check()
	if s.modal == modal {
		return
	}
	s.modal = modal
	if p := s.popUp; p.showing() {
		p.edgeToEdge = !modal
		p.setModal(modal)
	}
}

// Direction is the direction [BottomSheet.SetDirection] set.
//
// Since: 2.0
func (s *BottomSheet) Direction() bellui.Direction {
	own.Check()
	return s.direction
}

// SetDirection sets the direction the sheet's content takes, as a
// container.DirectionScope given it would apply: DirectionLTR or DirectionRTL
// lays it out in that direction, and bellui.TextDirectionFirstStrong makes its
// text take its direction from its letters. The sheet is shown on a canvas,
// outside any scope around the widget that opens it, so a scope does not reach
// it. The default, DirectionAuto, leaves it in the canvas' direction. Where the
// sheet opens does not change.
//
// Since: 2.0
func (s *BottomSheet) SetDirection(direction bellui.Direction) {
	own.Check()
	if s.direction == direction {
		return
	}
	s.direction = direction
	if p := s.popUp; p.showing() {
		driver.ApplyDirection(p, direction)
		p.Refresh() // text already laid out takes it when refreshed
	}
}

// Show shows the sheet again on the canvas it was shown on last. It does nothing
// when the sheet is open, or before the first [BottomSheet.ShowOn].
func (s *BottomSheet) Show() {
	own.Check()
	if s.canvas != nil && !s.Visible() {
		s.ShowOn(s.canvas)
	}
}

// Visible reports whether the sheet is open.
func (s *BottomSheet) Visible() bool {
	own.Check()
	return s.popUp.showing()
}

// Refresh draws an open sheet again.
func (s *BottomSheet) Refresh() {
	own.Check()
	if s.popUp.showing() {
		s.popUp.Refresh()
	}
}

// CreateRenderer returns a renderer that draws nothing: the sheet is shown over a
// canvas, and not where it is put.
func (s *BottomSheet) CreateRenderer() core.WidgetRenderer {
	s.ExtendBaseWidget(s)
	return &overlayRenderer{}
}

// ShowOn displays the bottom sheet on the given canvas.
//
// Since: 2.0
func (s *BottomSheet) ShowOn(c core.Canvas) {
	own.Check()
	s.show(c, bellui.CurrentApp().Settings().ShowAnimations())
}

// ShowInPlace displays the sheet at once where it rests, without the slide in
// or a fade. Use it to replace an open one, as when an app builds its screen
// again and shows the new screen's sheet over the old: hide the old one, then
// show the new one in place, in the same turn. ShowOn slides in again.
//
// Since: 1.19
func (s *BottomSheet) ShowInPlace(c core.Canvas) {
	own.Check()
	s.show(c, false)
}

func (s *BottomSheet) show(c core.Canvas, slide bool) {
	s.canvas = c
	s.Hide()

	// Drag handle.
	handle := canvas.NewRectangle(color.Transparent)
	handle.CornerRadius = 2
	handle.Resize(geo.NewSize(32, 4))

	// Sheet background with content.
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 28 // MD3: extra-large top corners

	s.layout = &bottomSheetLayout{handle: handle, bg: bg}
	s.box = bellui.NewContainer(s.layout, bg, handle, orEmpty(s.content))
	s.look()

	s.popUp = NewPopUp(s.box, c)
	s.popUp.modal = s.modal
	s.popUp.edgeToEdge = !s.modal               // it rests on the bottom edge of the canvas
	driver.ApplyDirection(s.popUp, s.direction) // the canvas forgets it when the sheet closes (#1746)

	p := s.popUp
	pos, size := s.place()
	s.rest = pos
	p.Resize(size)

	// Animate slide up from bottom.
	if slide {
		startY := pos.Y + size.Height // the bottom edge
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
	p.onRefresh = func() { s.look(); s.placeAgain(p) }
}

// place works out where the sheet rests on its canvas, and its size. The
// surface runs to the bottom edge, and the content keeps clear of the system
// insets: the gesture bar or home indicator, an on-screen keyboard, a notch
// (#2016). It sets the layout's insets.
func (s *BottomSheet) place() (geo.Position, geo.Size) {
	at := placementOf(s.popUp.canvas)
	room, areaPos, areaSize := at.room, at.areaPos, at.areaSize
	bottom := room.Pos.Y + room.Size.Height

	width := min(room.Size.Width, 640) // max width per MD3
	x := room.Pos.X + (room.Size.Width-width)/2
	s.layout.insetBottom = max(bottom-areaPos.Y-areaSize.Height, 0)
	s.layout.insetLeft = max(areaPos.X-x, 0)
	s.layout.insetRight = max(x+width-areaPos.X-areaSize.Width, 0)

	// The height at the width it gets, which includes the pop-up's padding: one
	// taken from MinSize left a sheet with a wrapped text too low, and the rows
	// below the text under the gesture bar (#2055).
	height := min(s.popUp.HeightForWidth(width), room.Size.Height)
	return geo.NewPos(x, bottom-height), geo.NewSize(width, height)
}

// look gives the open sheet the colors of the theme.
func (s *BottomSheet) look() {
	th := themeOn(s.canvas)
	v := bellui.CurrentApp().Settings().ThemeVariant()
	s.layout.handle.FillColor = th.Color(theme.ColorNameOnSurfaceVariant, v)
	s.layout.bg.FillColor = th.Color(theme.ColorNameSurfaceContainerLow, v)
}

// placeAgain places the open sheet again when it rests elsewhere by now: its canvas
// changed size or insets, as a rotation or a keyboard does, or its content needs
// another height. A slide in still running ends where the sheet now rests. The
// pop-up calls it from its Refresh, so it sets the geometry without refreshing the
// pop-up again, as NavigationDrawer.placeAgain does.
func (s *BottomSheet) placeAgain(p *PopUp) {
	if p != s.popUp {
		return // a sheet that is closing
	}
	pos, size := s.place()
	if pos == s.rest && size == p.innerSize {
		return
	}
	if s.slide != nil {
		s.slide.Stop()
		s.slide = nil
	}
	s.rest = pos
	p.innerPos, p.innerSize = pos, size
	p.innerPosMoved = true
}

// Hide dismisses the bottom sheet.
func (s *BottomSheet) Hide() {
	own.Check()
	if s.popUp != nil {
		s.popUp.Hide()
		s.popUp = nil
	}
}

// ShowBottomSheet is a convenience function.
func ShowBottomSheet(content core.CanvasObject, c core.Canvas) {
	s := NewBottomSheet(content)
	s.ShowOn(c)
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
