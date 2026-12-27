package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

// SideSheet is an MD3 side-anchored supplementary panel.
type SideSheet struct {
	Content core.CanvasObject
	Modal   bool

	// Direction sets the direction the sheet's content takes, as a
	// container.DirectionScope given it would apply: DirectionLTR or
	// DirectionRTL lays it out in that direction, and
	// bellui.TextDirectionFirstStrong makes its text take its direction from
	// its letters. The sheet is shown on a canvas, outside any scope around
	// the widget that opens it, so a scope does not reach it. The default,
	// DirectionAuto, leaves it in the canvas' direction. The sheet opens at the
	// same edge whatever this is. Set it
	// before Show.
	//
	// Since: 1.11
	Direction bellui.Direction

	canvas core.Canvas
	popUp  *PopUp
	slide  *bellui.Animation // the slide in, until the sheet is hidden
}

// NewSideSheet creates a side sheet with the given content.
func NewSideSheet(content core.CanvasObject) *SideSheet {
	return &SideSheet{Content: content}
}

// Show displays the side sheet on the right side of the canvas.
func (s *SideSheet) Show(c core.Canvas) {
	s.show(c, bellui.CurrentApp().Settings().ShowAnimations())
}

// ShowInPlace displays the sheet at once where it rests, without the slide in
// or a fade. Use it to replace an open one, as when an app builds its screen
// again and shows the new screen's sheet over the old: hide the old one, then
// show the new one in place, in the same turn. Show slides in again.
//
// Since: 1.19
func (s *SideSheet) ShowInPlace(c core.Canvas) {
	s.show(c, false)
}

func (s *SideSheet) show(c core.Canvas, slide bool) {
	s.canvas = c
	s.Hide()

	th := theme.Current()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	// Handle with title area.
	handle := canvas.NewRectangle(th.Color(theme.ColorNameOnSurfaceVariant, v))
	handle.CornerRadius = 2
	handle.Resize(geo.NewSize(4, 32))

	bgColor := th.Color(theme.ColorNameSurfaceContainerLow, v)
	padded := &bellui.Container{Layout: layout.NewPaddedLayout(), Objects: []core.CanvasObject{s.Content}}

	if s.Modal {
		s.popUp = NewModalPopUp(padded, c)
	} else {
		s.popUp = newPopUpWithBgColor(padded, c, bgColor)
	}
	driver.ApplyDirection(s.popUp, s.Direction) // the canvas forgets it when the sheet closes (#1746)

	canvasSize := c.Size()
	sheetWidth := float32(400)
	if sheetWidth > canvasSize.Width*0.8 {
		sheetWidth = canvasSize.Width * 0.8
	}

	endX := canvasSize.Width - sheetWidth
	s.popUp.Resize(geo.NewSize(sheetWidth, canvasSize.Height))

	if slide {
		startX := canvasSize.Width // off-screen right
		p := s.popUp               // the slide moves this one, whatever the sheet shows next (#2088)
		p.ShowAtPosition(geo.NewPos(startX, 0))
		s.slide = bellui.NewAnimation(canvas.DurationMedium2, func(done float32) {
			p.Move(geo.NewPos(startX+(endX-startX)*done, 0))
		})
		s.slide.Curve = bellui.AnimationEaseStandardDecelerate
		s.slide.Start()
	} else {
		s.popUp.showInPlace(geo.NewPos(endX, 0))
	}
}

// Hide dismisses the side sheet.
func (s *SideSheet) Hide() {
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
	s.Show(c)
}
