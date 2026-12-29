package main

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// fitTab holds two things that must be measured again after they are first
// laid out: a window's content when the theme's padding changes (#2030), and a
// bottom sheet whose text wraps (#2055).
func fitTab(w bellui.Window) core.CanvasObject {
	wide := widget.NewCheck("Use a theme with wide padding", func(on bool) {
		s := bellui.CurrentApp().Settings()
		if on {
			s.SetTheme(paddedTheme{Theme: theme.DefaultTheme(), padding: widePadding})
		} else {
			s.SetTheme(theme.DefaultTheme())
		}
	})
	open := widget.NewButton("Open a bottom sheet", func() { wrappedSheet().ShowOn(w.Canvas()) })
	edge := widget.NewCard("The window's edges", "This card and the tab bar reach the padding on every side", nil)
	return container.NewBorder(container.NewVBox(wide, open), nil, nil, nil, edge)
}

// wrappedSheet is a bottom sheet with a label that takes several lines above
// its last button.
func wrappedSheet() *widget.BottomSheet {
	why := widget.NewLabel("Everyone in the party hears the same song at the same moment, and anyone can skip it. " +
		"The party ends when the person who started it leaves, or an hour after the last song. " +
		"Songs you add stay in your own list too, so nothing is lost when it ends.")
	why.SetWrapping(bellui.TextWrapWord)
	var sheet *widget.BottomSheet
	last := widget.NewButton("Close the sheet", func() { sheet.Hide() })
	sheet = widget.NewBottomSheet(container.NewVBox(widget.NewLabel("Listen together?"), why, last))
	sheet.SetModal(true)
	return sheet
}

// widePadding is far from the default theme's, so content left at its old
// size is easy to see.
const widePadding = 24

// paddedTheme is a theme with a padding of its own.
type paddedTheme struct {
	bellui.Theme
	padding float32
}

func (p paddedTheme) Size(n bellui.ThemeSizeName) float32 {
	if n == theme.SizeNamePadding {
		return p.padding
	}
	return p.Theme.Size(n)
}
