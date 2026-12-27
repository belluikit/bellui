// sizeprobe is the minimal app the binary sizes in docs/binary-size.md are
// measured on: one window showing one line of text. Build it with the tags
// being compared, stripped as a release would be:
//
//	go build -trimpath -ldflags='-s -w' -tags 'gl bundled_emoji' -o /tmp/sizeprobe ./hack/sizeprobe
//
// Unused widgets cost nothing (the linker drops what the app does not reach),
// so this app's size is Bellui's fixed cost (#1801).
package main

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/theme"
)

func main() {
	a := app.New()
	w := a.NewWindow("sizeprobe")
	w.SetContent(canvas.NewText("Hello", theme.Color(theme.ColorNameForeground)))
	bellui.ShowAndRun(w)
}
