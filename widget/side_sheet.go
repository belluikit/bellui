package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/layout"
)

// SideSheet is an MD3 side-anchored supplementary panel.
type SideSheet struct {
	BaseWidget

	content   core.CanvasObject
	modal     bool
	direction bellui.Direction

	canvas core.Canvas // the last one it was shown on
	popUp  *PopUp
	box    *bellui.Container // holds the content, with a padding
	inset  *bellui.Container // holds the box, and keeps it clear of the system insets
	slide  *bellui.Animation // the slide in, until the sheet is hidden

	placedFor placement // what the open sheet's geometry was worked out from
}

// NewSideSheet creates a side sheet with the given content.
func NewSideSheet(content core.CanvasObject) *SideSheet {
	s := &SideSheet{content: content}
	s.ExtendBaseWidget(s)
	return s
}

// Content is what the sheet shows.
//
// Since: 2.0
func (s *SideSheet) Content() core.CanvasObject {
	own.Check()
	return s.content
}

// SetContent sets what the sheet shows, also while it is open.
//
// Since: 2.0
func (s *SideSheet) SetContent(content core.CanvasObject) {
	own.Check()
	if sameObject(s.content, content) {
		return
	}
	s.content = content
	if p := s.popUp; p.showing() {
		s.box.SetObjects(orEmpty(content))
		p.stateChanged(tree.Layout)
	}
}

// Modal reports whether the sheet keeps the user from what is beneath it.
//
// Since: 2.0
func (s *SideSheet) Modal() bool {
	own.Check()
	return s.modal
}

// SetModal sets whether the sheet keeps the user from what is beneath it, under a
// scrim. A tap beside one that is not modal closes it.
//
// Since: 2.0
func (s *SideSheet) SetModal(modal bool) {
	own.Check()
	if s.modal == modal {
		return
	}
	s.modal = modal
	if p := s.popUp; p.showing() {
		p.noPadding = !modal
		p.setModal(modal)
	}
}

// Direction is the direction [SideSheet.SetDirection] set.
//
// Since: 2.0
func (s *SideSheet) Direction() bellui.Direction {
	own.Check()
	return s.direction
}

// SetDirection sets the direction the sheet's content takes, as a
// container.DirectionScope given it would apply: DirectionLTR or DirectionRTL
// lays it out in that direction, and bellui.TextDirectionFirstStrong makes its
// text take its direction from its letters. The sheet is shown on a canvas,
// outside any scope around the widget that opens it, so a scope does not reach
// it. The default, DirectionAuto, leaves it in the canvas' direction. The sheet
// opens at the same edge whatever this is.
//
// Since: 2.0
func (s *SideSheet) SetDirection(direction bellui.Direction) {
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
// when the sheet is open, or before the first [SideSheet.ShowOn].
func (s *SideSheet) Show() {
	own.Check()
	if s.canvas != nil && !s.Visible() {
		s.ShowOn(s.canvas)
	}
}

// Visible reports whether the sheet is open.
func (s *SideSheet) Visible() bool {
	own.Check()
	return s.popUp.showing()
}

// Refresh draws an open sheet again.
func (s *SideSheet) Refresh() {
	own.Check()
	if s.popUp.showing() {
		s.popUp.Refresh()
	}
}

// CreateRenderer returns a renderer that draws nothing: the sheet is shown over a
// canvas, and not where it is put.
func (s *SideSheet) CreateRenderer() core.WidgetRenderer {
	s.ExtendBaseWidget(s)
	return &overlayRenderer{}
}

// ShowOn displays the side sheet on the right side of the canvas.
//
// Since: 2.0
func (s *SideSheet) ShowOn(c core.Canvas) {
	own.Check()
	s.show(c, bellui.CurrentApp().Settings().ShowAnimations())
}

// ShowInPlace displays the sheet at once where it rests, without the slide in
// or a fade. Use it to replace an open one, as when an app builds its screen
// again and shows the new screen's sheet over the old: hide the old one, then
// show the new one in place, in the same turn. ShowOn slides in again.
//
// Since: 1.19
func (s *SideSheet) ShowInPlace(c core.Canvas) {
	own.Check()
	s.show(c, false)
}

func (s *SideSheet) show(c core.Canvas, slide bool) {
	s.canvas = c
	s.Hide()

	s.box = bellui.NewContainer(layout.NewPaddedLayout(), orEmpty(s.content))
	s.inset = bellui.NewContainer(nil, s.box)
	s.popUp = NewPopUp(s.inset, c)
	s.popUp.modal = s.modal
	s.popUp.noPadding = !s.modal
	s.popUp.edgeToEdge = true                   // it rests on the right edge of the canvas (#2224)
	driver.ApplyDirection(s.popUp, s.direction) // the canvas forgets it when the sheet closes (#1746)

	p := s.popUp // the slide moves this one, whatever the sheet shows next (#2088)
	end, size := s.place()
	p.Resize(size)

	if slide {
		startX := end.X + size.Width // off-screen right
		p.ShowAtPosition(geo.NewPos(startX, end.Y))
		s.slide = bellui.NewAnimation(canvas.DurationMedium2, func(done float32) {
			p.Move(geo.NewPos(startX+(end.X-startX)*done, end.Y))
		})
		s.slide.Curve = bellui.AnimationEaseStandardDecelerate
		s.slide.Start()
	} else {
		p.showInPlace(end)
	}
	// Set last: the calls above refresh the pop-up, and the sheet is already
	// placed for this canvas.
	p.onRefresh = func() { s.placeAgain(p) }
}

// place works out where the sheet rests, against the right edge, and its size.
// The surface runs to the edges, and the content keeps clear of the system
// insets: the status bar, the gesture bar, an on-screen keyboard, a notch. It
// sets the layout that does so.
func (s *SideSheet) place() (geo.Position, geo.Size) {
	s.placedFor = placementOf(s.canvas)
	room, areaPos, areaSize := s.placedFor.room, s.placedFor.areaPos, s.placedFor.areaSize
	right, bottom := room.Pos.X+room.Size.Width, room.Pos.Y+room.Size.Height
	insetTop := max(areaPos.Y-room.Pos.Y, 0)
	insetBottom := max(bottom-areaPos.Y-areaSize.Height, 0)
	insetRight := max(right-areaPos.X-areaSize.Width, 0)
	kids.SetLayout(s.inset, layout.NewCustomPaddedLayout(insetTop, insetBottom, 0, insetRight))

	width := min(400+insetRight, room.Size.Width*0.8)
	return geo.NewPos(right-width, room.Pos.Y), geo.NewSize(width, room.Size.Height)
}

// placeAgain places the open sheet again when its canvas changed size, as
// BottomSheet.placeAgain does.
func (s *SideSheet) placeAgain(p *PopUp) {
	if p != s.popUp || placementOf(p.canvas) == s.placedFor {
		return
	}
	if s.slide != nil {
		s.slide.Stop()
		s.slide = nil
	}
	p.innerPos, p.innerSize = s.place()
	p.innerPosMoved = true
}

// Hide dismisses the side sheet.
func (s *SideSheet) Hide() {
	own.Check()
	if s.slide != nil {
		s.slide.Stop()
		s.slide = nil
	}
	if s.popUp != nil {
		s.popUp.Hide()
		s.popUp = nil
	}
}

// ShowSideSheet is a convenience function.
func ShowSideSheet(content core.CanvasObject, c core.Canvas) {
	s := NewSideSheet(content)
	s.ShowOn(c)
}
