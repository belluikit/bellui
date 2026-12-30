package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2/internal/listen"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/layout"
)

// ToolbarItem represents any interface element that can be added to a toolbar
type ToolbarItem interface {
	ToolbarObject() core.CanvasObject
}

// ToolbarAction is push button style of ToolbarItem
type ToolbarAction struct {
	icon   bellui.Resource
	button Button

	onActivated        func()
	activatedListeners listen.List[func()]
}

// ToolbarObject gets a button to render this ToolbarAction
func (t *ToolbarAction) ToolbarObject() core.CanvasObject {
	t.button.icon = t.icon
	return t.btn()
}

// btn returns the button, extended first: it is held by value, and SetIcon or
// Disable called before the toolbar renders would otherwise log the
// ExtendBaseWidget warning (#1425).
func (t *ToolbarAction) btn() *Button {
	t.button.ExtendBaseWidget(&t.button)
	t.button.importance = LowImportance
	t.button.onTapped = t.fireActivated
	return &t.button
}

// Icon is the icon the button shows.
//
// Since: 2.0
func (t *ToolbarAction) Icon() bellui.Resource {
	own.Check()
	return t.icon
}

// SetIcon updates the icon on a ToolbarItem
//
// Since: 1.0
func (t *ToolbarAction) SetIcon(icon bellui.Resource) {
	own.Check()
	t.icon = icon
	t.btn().SetIcon(icon)
}

// OnActivated is the handler [ToolbarAction.SetOnActivated] set, or nil.
//
// Since: 2.0
func (t *ToolbarAction) OnActivated() func() {
	own.Check()
	return t.onActivated
}

// SetOnActivated sets the one function to call when the user presses the button,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [ToolbarAction.AddActivatedListener].
//
// Since: 2.0
func (t *ToolbarAction) SetOnActivated(activated func()) {
	own.Check()
	t.onActivated = activated
}

// AddActivatedListener adds a function to call when the user presses the button,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (t *ToolbarAction) AddActivatedListener(activated func()) (remove func()) {
	own.Check()
	return t.activatedListeners.Add(activated)
}

// fireActivated tells the handler and then the listeners.
func (t *ToolbarAction) fireActivated() {
	if f := t.onActivated; f != nil {
		f()
	}
	t.activatedListeners.Each(func(activated func()) { activated() })
}

// Enable this ToolbarAction, updating any style or features appropriately.
//
// Since: 1.0
func (t *ToolbarAction) Enable() {
	t.btn().Enable()
}

// Disable this ToolbarAction so that it cannot be interacted with, updating any style appropriately.
//
// Since: 1.0
func (t *ToolbarAction) Disable() {
	t.btn().Disable()
}

// Disabled returns true if this ToolbarAction is currently disabled or false if it can currently be interacted with.
//
// Since: 1.0
func (t *ToolbarAction) Disabled() bool {
	return t.btn().Disabled()
}

// NewToolbarAction returns a new push button style ToolbarItem
func NewToolbarAction(icon bellui.Resource, onActivated func()) *ToolbarAction {
	return &ToolbarAction{icon: icon, onActivated: onActivated}
}

// ToolbarSpacer is a blank, stretchable space for a toolbar.
// This is typically used to assist layout if you wish some left and some right aligned items.
// Space will be split evebly amongst all the spacers on a toolbar.
type ToolbarSpacer struct{}

// ToolbarObject gets the actual spacer object for this ToolbarSpacer
func (t *ToolbarSpacer) ToolbarObject() core.CanvasObject {
	return layout.NewSpacer()
}

// NewToolbarSpacer returns a new spacer item for a Toolbar to assist with ToolbarItem alignment
func NewToolbarSpacer() *ToolbarSpacer {
	return &ToolbarSpacer{}
}

// ToolbarSeparator is a thin, visible divide that can be added to a Toolbar.
// This is typically used to assist visual grouping of ToolbarItems.
type ToolbarSeparator struct{}

// ToolbarObject gets the visible line object for this ToolbarSeparator
func (t *ToolbarSeparator) ToolbarObject() core.CanvasObject {
	return &Separator{invert: true}
}

// NewToolbarSeparator returns a new separator item for a Toolbar to assist with ToolbarItem grouping
func NewToolbarSeparator() *ToolbarSeparator {
	return &ToolbarSeparator{}
}

// Toolbar widget creates a horizontal list of tool buttons
var _ core.Accessible = (*Toolbar)(nil)

type Toolbar struct {
	BaseWidget
	items []ToolbarItem
}

// AccessibleRole returns [core.RoleToolbar].
func (t *Toolbar) AccessibleRole() core.AccessibleRole { return core.RoleToolbar }

// AccessibleLabel returns an empty string; toolbars have no intrinsic label.
func (t *Toolbar) AccessibleLabel() string { return "" }

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (t *Toolbar) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)
	r := &toolbarRenderer{toolbar: t, layout: layout.NewHBoxLayout()}
	r.resetObjects()
	return r
}

// Append a new ToolbarItem to the end of this Toolbar
func (t *Toolbar) Append(item ToolbarItem) {
	own.Check()
	t.items = append(t.items, item)
	t.stateChanged(tree.Layout)
}

// Prepend a new ToolbarItem to the start of this Toolbar
func (t *Toolbar) Prepend(item ToolbarItem) {
	own.Check()
	t.items = append([]ToolbarItem{item}, t.items...)
	t.stateChanged(tree.Layout)
}

// MinSize returns the size that this widget should not shrink below
func (t *Toolbar) MinSize() geo.Size {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (t *Toolbar) HeightForWidth(width float32) float32 {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.HeightForWidth(width)
}

// NewToolbar creates a new toolbar widget.
func NewToolbar(items ...ToolbarItem) *Toolbar {
	t := &Toolbar{items: slices.Clone(items)}
	t.ExtendBaseWidget(t)
	return t
}

// Items is the list of items in the toolbar. It is a copy.
//
// Since: 2.0
func (t *Toolbar) Items() []ToolbarItem {
	own.Check()
	return slices.Clone(t.items)
}

// SetItems replaces the items in the toolbar.
//
// Since: 2.0
func (t *Toolbar) SetItems(items []ToolbarItem) {
	own.Check()
	if slices.EqualFunc(t.items, items, func(a, b ToolbarItem) bool { return same.Value(a, b) }) {
		return
	}
	t.items = slices.Clone(items)
	t.stateChanged(tree.Layout)
}

type toolbarRenderer struct {
	widget.BaseRenderer
	layout  core.Layout
	items   []core.CanvasObject
	toolbar *Toolbar
}

func (r *toolbarRenderer) MinSize() geo.Size {
	return r.layout.MinSize(r.items)
}

func (r *toolbarRenderer) Layout(size geo.Size) {
	r.layout.Layout(r.items, size)
}

func (r *toolbarRenderer) Refresh() {
	r.resetObjects()
	r.Layout(r.toolbar.Size())
	canvas.Refresh(r.toolbar.super())
}

func (r *toolbarRenderer) resetObjects() {
	r.items = make([]core.CanvasObject, 0, len(r.toolbar.items))
	for _, item := range r.toolbar.items {
		r.items = append(r.items, item.ToolbarObject())
	}
	r.SetObjects(r.items)
}
