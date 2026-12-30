package widget

// TwoStateToolbarAction follows the API of the fyne-x project's widget of the
// same name (fyne.io/x/fyne, widget/twostatetoolbaraction.go, Copyright (C)
// 2020 Fyne.io developers and community, BSD-3-Clause license), written fresh
// against this fork's Toolbar.

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
)

var _ ToolbarItem = (*TwoStateToolbarAction)(nil)

// TwoStateToolbarAction is a push button style of ToolbarItem that displays a
// different icon depending on its state, e.g. play/pause for a media player
// or show/hide for a side panel. Tapping toggles the state.
//
// Since: 1.0
type TwoStateToolbarAction struct {
	on      bool
	offIcon bellui.Resource
	onIcon  bellui.Resource

	onActivated        func(on bool)
	activatedListeners listen.List[func(on bool)]

	button Button
}

// NewTwoStateToolbarAction returns a new two-state ToolbarItem showing
// offIcon while the state is false and onIcon while it is true.
//
// Since: 1.0
func NewTwoStateToolbarAction(offIcon, onIcon bellui.Resource, onActivated func(on bool)) *TwoStateToolbarAction {
	t := &TwoStateToolbarAction{onActivated: onActivated, offIcon: offIcon, onIcon: onIcon}
	t.syncIcon()
	return t
}

// btn returns the button, extended first: it is held by value, and a method
// called on it before ExtendBaseWidget logs a warning (#1425).
func (t *TwoStateToolbarAction) btn() *Button {
	t.button.ExtendBaseWidget(&t.button)
	t.button.importance = LowImportance
	t.button.onTapped = t.activated
	return &t.button
}

// On returns the current state.
func (t *TwoStateToolbarAction) On() bool {
	own.Check()
	return t.on
}

// SetOn updates the state, the icon shown, and tells the handler and the listeners
// when the state actually changed.
func (t *TwoStateToolbarAction) SetOn(on bool) {
	own.Check()
	if t.on == on {
		return
	}
	t.on = on
	t.syncIcon()
	t.fireActivated(t.on)
}

// OffIcon is the icon that is displayed when the state is false.
//
// Since: 2.0
func (t *TwoStateToolbarAction) OffIcon() bellui.Resource {
	own.Check()
	return t.offIcon
}

// SetOffIcon sets the icon that is displayed when the state is false.
func (t *TwoStateToolbarAction) SetOffIcon(icon bellui.Resource) {
	own.Check()
	t.offIcon = icon
	t.syncIcon()
}

// OnIcon is the icon that is displayed when the state is true.
//
// Since: 2.0
func (t *TwoStateToolbarAction) OnIcon() bellui.Resource {
	own.Check()
	return t.onIcon
}

// SetOnIcon sets the icon that is displayed when the state is true.
func (t *TwoStateToolbarAction) SetOnIcon(icon bellui.Resource) {
	own.Check()
	t.onIcon = icon
	t.syncIcon()
}

// OnActivated is the handler [TwoStateToolbarAction.SetOnActivated] set, or nil.
//
// Since: 2.0
func (t *TwoStateToolbarAction) OnActivated() func(on bool) {
	own.Check()
	return t.onActivated
}

// SetOnActivated sets the one function to call with the new state when it
// changed, by a press or by SetOn, in place of the one it had. It belongs to
// whoever makes the widget; other code uses
// [TwoStateToolbarAction.AddActivatedListener].
//
// Since: 2.0
func (t *TwoStateToolbarAction) SetOnActivated(activated func(on bool)) {
	own.Check()
	t.onActivated = activated
}

// AddActivatedListener adds a function to call with the new state when it
// changed, by a press or by SetOn, after the handler and the listeners added
// before. The function it returns removes it.
//
// Since: 2.0
func (t *TwoStateToolbarAction) AddActivatedListener(activated func(on bool)) (remove func()) {
	own.Check()
	return t.activatedListeners.Add(activated)
}

// fireActivated tells the handler and then the listeners.
func (t *TwoStateToolbarAction) fireActivated(on bool) {
	if f := t.onActivated; f != nil {
		f(on)
	}
	t.activatedListeners.Each(func(activated func(on bool)) { activated(on) })
}

// ToolbarObject gets a button to render this ToolbarAction.
func (t *TwoStateToolbarAction) ToolbarObject() core.CanvasObject {
	t.syncIcon()
	return t.btn()
}

func (t *TwoStateToolbarAction) activated() {
	t.SetOn(!t.on)
}

func (t *TwoStateToolbarAction) syncIcon() {
	if t.on {
		t.btn().SetIcon(t.onIcon)
	} else {
		t.btn().SetIcon(t.offIcon)
	}
}
