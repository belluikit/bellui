//go:build !wasm

package mobile

import (
	"github.com/belluikit/bellui/v2"
	belluicanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

type menuButton struct {
	widget.BaseWidget
	win  *window
	menu *bellui.MainMenu
}

func (w *window) newMenuButton(menu *bellui.MainMenu) *menuButton {
	b := &menuButton{win: w, menu: menu}
	b.ExtendBaseWidget(b)
	return b
}

func (m *menuButton) CreateRenderer() core.WidgetRenderer {
	return &menuButtonRenderer{btn: widget.NewButtonWithIcon("", theme.MenuIcon(), func() {
		m.win.canvas.showMenu(m.menu)
	}), bg: belluicanvas.NewRectangle(theme.Color(theme.ColorNameBackground))}
}

type menuButtonRenderer struct {
	btn *widget.Button
	bg  *belluicanvas.Rectangle
}

func (m *menuButtonRenderer) Destroy() {
}

func (m *menuButtonRenderer) Layout(size geo.Size) {
	m.bg.Move(geo.NewPos(theme.Padding()/2, theme.Padding()/2))
	m.bg.Resize(size.Subtract(geo.NewSize(theme.Padding(), theme.Padding())))
	m.btn.Resize(size)
}

func (m *menuButtonRenderer) MinSize() geo.Size {
	return m.btn.MinSize()
}

func (m *menuButtonRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{m.bg, m.btn}
}

func (m *menuButtonRenderer) Refresh() {
	m.bg.SetFillColor(theme.Color(theme.ColorNameBackground))
}
