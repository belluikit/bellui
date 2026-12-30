package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ core.Widget      = (*SelectEntry)(nil)
	_ core.Disableable = (*SelectEntry)(nil)
)

// SelectEntry is an input field which supports selecting from a fixed set of options.
type SelectEntry struct {
	Entry

	onOptionSelected        func(string)
	optionSelectedListeners listen.List[func(string)]

	dropDown *bellui.Menu
	popUp    *PopUpMenu
	options  []string
}

// NewSelectEntry creates a SelectEntry.
func NewSelectEntry(options []string) *SelectEntry {
	e := &SelectEntry{}
	e.ExtendBaseWidget(e)
	e.wrapping = bellui.TextWrap(bellui.TextTruncateClip)
	e.SetOptions(options)
	return e
}

// CreateRenderer returns a new renderer for this select entry.
func (e *SelectEntry) CreateRenderer() core.WidgetRenderer {
	e.ExtendBaseWidget(e)
	e.makeAction = func() core.CanvasObject { return e.setupDropDown() }
	return e.Entry.CreateRenderer()
}

// MinSize returns the minimal size of the select entry.
func (e *SelectEntry) MinSize() geo.Size {
	e.ExtendBaseWidget(e)
	return e.Entry.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (e *SelectEntry) HeightForWidth(width float32) float32 {
	e.ExtendBaseWidget(e)
	return e.Entry.HeightForWidth(width)
}

// Move changes the relative position of the select entry.
func (e *SelectEntry) Move(pos geo.Position) {
	e.Entry.Move(pos)
	if e.popUp != nil {
		e.popUp.Move(e.popUpPos())
	}
}

// Resize changes the size of the select entry.
func (e *SelectEntry) Resize(size geo.Size) {
	e.Entry.Resize(size)
	if e.popUp != nil {
		e.popUp.Resize(geo.NewSize(size.Width, e.popUp.Size().Height))
	}
}

// SetOptions sets the options of the menu. The entry keeps a copy of the list. A menu
// that is open keeps the options it has.
func (e *SelectEntry) SetOptions(options []string) {
	own.Check()
	if e.dropDown != nil && slices.Equal(e.options, options) {
		return
	}
	e.options = slices.Clone(options)
	items := make([]*bellui.MenuItem, len(e.options))
	for i, option := range e.options {
		items[i] = bellui.NewMenuItem(option, func() {
			if e.isReadOnly() { // it may have become read-only under the open menu
				return
			}
			e.SetText(option)
			e.fireOptionSelected(option)
		})
	}
	e.dropDown = bellui.NewMenu("", items...)
}

func (e *SelectEntry) popUpPos() geo.Position {
	return bellui.AbsolutePositionForPoint(e.super(), geo.NewPos(0, e.Size().Height-e.Theme().Size(theme.SizeNameInputBorder)))
}

func (e *SelectEntry) setupDropDown() *entryActionButton {
	return newEntryActionButton(e.Theme().Icon(theme.IconNameArrowDropDown), lang.L("Show options"), func() {
		if e.isReadOnly() {
			return
		}
		c := bellui.CurrentApp().Driver().CanvasForObject(e.super())
		if c == nil {
			return
		}
		if e.dropDown == nil {
			e.SetOptions(e.options)
		}
		e.popUp = NewPopUpMenu(e.dropDown, c)
		InheritDirection(e.popUp, e.super()) // #749
		e.popUp.ShowAtPosition(e.popUpPos())
		e.popUp.Resize(geo.NewSize(e.Size().Width, e.popUp.MinSize().Height))
	}) // icon only, named for a screen reader (#1956)
}
