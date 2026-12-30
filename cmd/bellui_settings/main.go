package main

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/cmd/bellui_settings/settings"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
)

func main() {
	s := settings.NewSettings()

	a := app.New()
	w := a.NewWindow("Bellui Settings")

	appearance := s.LoadAppearanceScreen(w)
	tabs := container.NewAppTabs(
		&container.TabItem{Text: "Appearance", Icon: s.AppearanceIcon(), Content: appearance},
	)
	tabs.SetTabLocation(container.TabLocationLeading)
	w.SetContent(tabs)

	w.Resize(geo.NewSize(520, 520))
	bellui.ShowAndRun(w)
}
