package widget

import (
	"slices"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
)

// ButtonGroup is an MD3 connected group of buttons sharing borders.
//
// Disabling the group disables each of its buttons, including one added
// while it is disabled, and enabling it enables again only the
// buttons the group disabled: a button the app disabled on its own stays
// disabled (#1212).
type ButtonGroup struct {
	DisableableWidget
	buttons []*Button

	// disabledByGroup holds the buttons Disable switched off, for Enable to
	// switch back on.
	disabledByGroup []*Button
}

var _ core.Disableable = (*ButtonGroup)(nil)

// Disable disables the group and each of its buttons.
func (g *ButtonGroup) Disable() {
	g.DisableableWidget.Disable()
	g.disableButtons()
}

// Enable enables the group and the buttons its Disable switched off.
func (g *ButtonGroup) Enable() {
	g.DisableableWidget.Enable()
	for _, btn := range g.disabledByGroup {
		btn.Enable()
	}
	g.disabledByGroup = nil
}

// disableButtons disables each enabled button of a disabled group and
// records it, so that Enable switches on only what the group switched off.
func (g *ButtonGroup) disableButtons() {
	if !g.Disabled() {
		return
	}
	for _, btn := range g.buttons {
		if btn == nil || btn.Disabled() {
			continue
		}
		btn.Disable()
		g.disabledByGroup = append(g.disabledByGroup, btn)
	}
}

// NewButtonGroup creates a connected button group.
func NewButtonGroup(buttons ...*Button) *ButtonGroup {
	for _, btn := range buttons {
		btn.ExtendBaseWidget(btn)
	}
	g := &ButtonGroup{buttons: slices.Clone(buttons)}
	g.ExtendBaseWidget(g)
	return g
}

// Buttons is the list of buttons in the group. It is a copy.
//
// Since: 2.0
func (g *ButtonGroup) Buttons() []*Button {
	own.Check()
	return slices.Clone(g.buttons)
}

// SetButtons replaces the buttons in the group. In a disabled group the new ones
// are disabled too, and those that leave it are enabled again if the group had
// disabled them.
//
// Since: 2.0
func (g *ButtonGroup) SetButtons(buttons []*Button) {
	own.Check()
	if slices.Equal(g.buttons, buttons) {
		return
	}
	g.buttons = slices.Clone(buttons)
	for _, btn := range g.buttons {
		btn.ExtendBaseWidget(btn)
	}
	g.disabledByGroup = slices.DeleteFunc(g.disabledByGroup, func(btn *Button) bool {
		left := !slices.Contains(g.buttons, btn)
		if left {
			btn.Enable()
		}
		return left
	})
	g.disableButtons()
	g.stateChanged(tree.Layout)
}

func (g *ButtonGroup) MinSize() geo.Size {
	g.ExtendBaseWidget(g)
	return g.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (g *ButtonGroup) HeightForWidth(width float32) float32 {
	g.ExtendBaseWidget(g)
	return g.BaseWidget.HeightForWidth(width)
}

func (g *ButtonGroup) CreateRenderer() core.WidgetRenderer {
	g.ExtendBaseWidget(g)
	r := &buttonGroupRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer(nil),
		group:        g,
	}
	r.Refresh() // populates the objects from Buttons
	return r
}

type buttonGroupRenderer struct {
	internalWidget.BaseRenderer
	group *ButtonGroup
}

func (r *buttonGroupRenderer) MinSize() geo.Size {
	w := float32(0)
	h := float32(0)
	for _, btn := range r.group.buttons {
		min := btn.MinSize()
		w += min.Width
		if min.Height > h {
			h = min.Height
		}
	}
	return geo.NewSize(w, h)
}

func (r *buttonGroupRenderer) Layout(size geo.Size) {
	n := len(r.group.buttons)
	if n == 0 {
		return
	}
	btnW := size.Width / float32(n)
	for i, btn := range r.group.buttons {
		btn.Move(geo.NewPos(float32(i)*btnW, 0))
		btn.Resize(geo.NewSize(btnW, size.Height))
	}

	// Under RTL reflect the button row so the first button sits on the right.
	mirrorIfRTL(r.Objects(), size.Width)
}

func (r *buttonGroupRenderer) Refresh() {
	r.updateButtons()
	r.group.disableButtons() // one the app enabled meanwhile
	for _, btn := range r.group.buttons {
		btn.Refresh()
	}
	r.Layout(r.group.Size())
	canvas.Refresh(r.group.super())
}

// updateButtons draws the buttons the group has now (#203).
func (r *buttonGroupRenderer) updateButtons() {
	objects := make([]core.CanvasObject, 0, len(r.group.buttons))
	for _, btn := range r.group.buttons {
		objects = append(objects, btn)
	}
	r.SetObjects(objects)
}
