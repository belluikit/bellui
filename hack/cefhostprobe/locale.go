//go:build linux && cgo

package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/webview"
)

// runLocaleStep reads a string Chromium takes from its locale pack, to show
// what a payload with some packs removed falls back to (#151). Chromium picks
// the pack from the environment, so a run is one locale against one payload:
//
//	LANGUAGE=de BELLUI_CEF_DIR=/full     cefhostprobe -locale-text "Fülle dieses Feld aus"
//	LANGUAGE=de BELLUI_CEF_DIR=/en-only  cefhostprobe -locale-text "Please fill out this field"
func runLocaleStep() {
	fmt.Printf("== #151: the locale pack in use, want %q ==\n", *localeText)
	host, view := webview.NewHost(`data:text/html,<input id="f" required>`)
	loaded := false
	view.SetOnLoadChanged(func(ev webview.LoadEvent) {
		loaded = loaded || ev.State == webview.LoadStateComplete
	})
	win := test.NewApp().NewWindow("cefhostprobe-locale")
	win.SetContent(container.NewWithoutLayout(host))
	win.Resize(geo.NewSize(400, 300))
	host.Resize(geo.NewSize(400, 300))
	if !pump(30*time.Second, func() bool { return loaded }) {
		check(false, "the probe page loaded")
		return
	}
	lang, _ := evalString(view, "navigator.language")
	text, err := evalString(view, "document.getElementById('f').validationMessage")
	fmt.Println("  navigator.language", lang)
	check(err == nil && strings.Contains(text, *localeText),
		fmt.Sprintf("the pack's text is the wanted one (got %q, err %v)", text, err))
	view.Destroy()
	pump(2*time.Second, nil)
}
