// Command hwkeyprobe checks a phone's or tablet's hardware keyboard where no
// text field has the native focus (#1935), and an app's own shortcut (#1933).
//
// Every event is logged as "hwkeyprobe <what>" (logcat tag Bellui on Android,
// the console on iOS) and shown in the list at the bottom of the window, so a
// run is read from the screen or the log.
//
//	bellui package -os ios -app-id com.trendvidia.hwkeyprobe -src hack/hwkeyprobe
//	bellui package -os android/arm64 -app-id com.trendvidia.hwkeyprobe -src hack/hwkeyprobe
//
// With a hardware keyboard:
//
//   - Menu opens a pop-up menu. Down, Up and Return pick an item ("menu
//     picked"), Escape closes it ("menu closed" with nothing picked).
//   - Dialog opens a dialog in which nothing has the focus. Escape closes it
//     ("dialog closed").
//   - In the multi-line Entry, Escape and then Tab moves the focus on (the
//     next "focus" line names something else).
//   - Ctrl+K, and Cmd+K on iOS, fires the app's shortcut ("shortcut Ctrl+K")
//     with no field focused.
package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/dialog"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

type probe struct {
	lines []string
	shown *widget.Label
}

func (p *probe) log(format string, args ...any) {
	s := fmt.Sprintf(format, args...)
	log.Printf("hwkeyprobe %s", s)
	p.lines = append(p.lines, s)
	if len(p.lines) > 10 {
		p.lines = p.lines[len(p.lines)-10:]
	}
	p.shown.SetText(strings.Join(p.lines, "\n"))
}

func main() {
	a := app.NewWithID("com.trendvidia.hwkeyprobe")
	w := a.NewWindow("hwkeyprobe (#1935)")
	p := &probe{shown: widget.NewLabel("")}

	menuButton := widget.NewButton("Menu", nil)
	menuButton.SetOnTapped(func() {
		picked := false
		item := func(name string) *bellui.MenuItem {
			return bellui.NewMenuItem(name, func() { picked = true; p.log("menu picked %s", name) })
		}
		m := widget.NewPopUpMenu(bellui.NewMenu("", item("One"), item("Two"), item("Three")), w.Canvas())
		m.OnDismiss = func() {
			if !picked {
				p.log("menu closed")
			}
			m.Hide()
		}
		pos := bellui.CurrentApp().Driver().AbsolutePositionForObject(menuButton)
		m.ShowAtPosition(pos.Add(geo.NewPos(0, menuButton.Size().Height)))
		p.log("menu opened")
	})

	dialogButton := widget.NewButton("Dialog", func() {
		d := dialog.NewInformation("hwkeyprobe", "Nothing here has the focus. Press Escape.", w)
		d.SetOnClosed(func() { p.log("dialog closed") })
		d.Show()
		p.log("dialog opened")
	})

	single := widget.NewEntry()
	single.SetPlaceHolder("Entry")
	multi := widget.NewMultiLineEntry()
	multi.SetPlaceHolder("Multi-line Entry: Escape, then Tab")
	multi.SetMinRowsVisible(3)
	after := widget.NewButton("After the multi-line Entry", func() { p.log("after tapped") })

	for _, sc := range []*desktop.CustomShortcut{
		{KeyName: event.KeyK, Modifier: event.KeyModifierControl},
		{KeyName: event.KeyK, Modifier: event.KeyModifierSuper},
	} {
		w.Canvas().AddShortcut(sc, func(s core.Shortcut) { p.log("shortcut %s", s.ShortcutName()) })
		single.AddShortcut(sc, func(s core.Shortcut) { p.log("entry shortcut %s", s.ShortcutName()) })
	}
	w.Canvas().SetOnTypedKey(func(e *event.KeyEvent) { p.log("canvas key %s mod=%d", e.Name, e.Modifier) })
	w.Canvas().SetOnTypedRune(func(r rune) { p.log("canvas rune %q", r) })

	names := map[event.Focusable]string{single: "Entry", multi: "multi-line Entry"}
	go func() {
		var last event.Focusable
		for range time.Tick(200 * time.Millisecond) {
			bellui.Do(func() {
				f := w.Canvas().Focused()
				if f == last {
					return
				}
				last = f
				name, ok := names[f]
				if !ok {
					name = fmt.Sprintf("%T", f)
				}
				p.log("focus %s", name)
			})
		}
	}()

	w.SetContent(container.NewBorder(
		container.NewVBox(
			widget.NewLabel("hwkeyprobe (#1935): use a hardware keyboard"),
			container.NewGridWithColumns(2, menuButton, dialogButton),
			single, multi, after,
		),
		nil, nil, nil,
		container.NewVScroll(p.shown),
	))
	log.Print("hwkeyprobe ready")
	bellui.ShowAndRun(w)
}
