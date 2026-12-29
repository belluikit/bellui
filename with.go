package bellui

import "github.com/belluikit/bellui/v2/core"

// With calls set with obj and returns obj, so a widget can be made and set up in
// one expression:
//
//	bellui.With(widget.NewButton("Load", load), func(b *widget.Button) {
//		b.SetImportance(widget.HighImportance)
//		b.SetIcon(theme.DownloadIcon())
//	})
//
// Since: 2.0
func With[T core.CanvasObject](obj T, set func(T)) T {
	set(obj)
	return obj
}
