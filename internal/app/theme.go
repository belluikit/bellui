package app

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/theme"
	"github.com/belluikit/bellui/v2/internal/uidir"
)

// ApplyThemeTo ensures that the specified canvasobject and all widgets and themeable objects will
// be updated for the current theme.
//
// The re-layout runs outside the canvas' layout walk, so it pushes the
// directions that walk would: the canvas' own (Canvas.SetDirection) around the
// whole content, and each container.DirectionScope's around its subtree.
// Without them a theme change lays scoped content out in the global direction
// (#342).
func ApplyThemeTo(content core.CanvasObject, canv core.Canvas) {
	if dc, ok := canv.(interface{ Direction() bellui.Direction }); ok {
		d := dc.Direction()
		defer uidir.Restore(uidir.Mark())
		uidir.Push(d)
		defer uidir.Pop(d)
	}
	if th := cache.CanvasTheme(canv); th != nil {
		theme.PushRenderingTheme(th)
		defer theme.PopRenderingTheme()
	}
	applyThemeTo(content, canv)
}

func applyThemeTo(content core.CanvasObject, canv core.Canvas) {
	if content == nil {
		return
	}
	driver.PushDirectionScope(content) // a no-op unless content is a direction scope
	defer driver.PopDirectionScope(content)

	switch o := content.(type) {
	case core.Widget:
		renderer := cache.Renderer(o)
		for _, co := range renderer.Objects() {
			applyThemeTo(co, canv)
		}
		renderer.Layout(content.Size()) // theme can cause sizing changes
	case *bellui.Container:
		for _, co := range kids.Of(o) {
			applyThemeTo(co, canv)
		}
		if l := o.Layout(); l != nil {
			l.Layout(kids.Of(o), o.Size()) // theme can cause sizing changes
		}
	}
	content.Refresh()
}

// ApplySettings ensures that all widgets and themeable objects in an application will be updated for the current theme.
// It also checks that scale changes are reflected if required
func ApplySettings(set bellui.Settings, app bellui.App) {
	ApplySettingsWithCallback(set, app, nil)
}

// ApplySettingsWithCallback ensures that all widgets and themeable objects in an application will be updated for the current theme.
// It also checks that scale changes are reflected if required. Also it will call `onEveryWindow` on every window
// interaction
func ApplySettingsWithCallback(set bellui.Settings, app bellui.App, onEveryWindow func(w bellui.Window)) {
	for _, window := range app.Driver().AllWindows() {
		ApplyThemeTo(window.Content(), window.Canvas())
		for _, overlay := range window.Canvas().Overlays().List() {
			ApplyThemeTo(overlay, window.Canvas())
		}
		if onEveryWindow != nil {
			onEveryWindow(window)
		}
	}
}
