// Command readonlyprobe live-verifies read-only text inputs on a phone or
// tablet (#1922): focusing one opens no soft keyboard, and selecting, copying
// and moving the caret still work, by touch, from a hardware keyboard and with
// a screen reader.
//
// It shows a read-only Entry, a read-only RichEntry and an editable Entry.
// "Editable" makes the first two editable, and "Read-only" puts them back.
// Below them are a password field and a multi-line Entry, which keeps Tab as
// text, for the Tab key of a hardware keyboard (#1928).
// Every change of state is logged (Android: logcat tag Bellui) as
//
//	readonlyprobe focus=<field> ro=<bool> text=<...> sel=<...> caret=<n> clip=<...> menu=<bool> bottom=<inset>
//
// bottom is the space the keyboard covers, in dp, so a run is read from the
// log and not the screen. The centre of each target is logged once in native
// pixels, for `adb shell input tap`. On Android,
// `adb shell dumpsys input_method | grep mInputShown` gives the system's own
// answer, and keyboard.sh in this directory plugs in a virtual USB keyboard
// and presses the keys that matter. On an iOS simulator, simtest/run.sh does the
// same with a hardware keyboard's keys (#1927). iOS asks before an app reads
// what another one copied, and the app waits for the answer, so run with
// READONLYPROBE_NOCLIP=1 when the clipboard holds that: clip then stays empty. An emulator's Gboard drops hardware typing
// and arrows in an editable field, so compare those on a real device.
//
// Package with -tags accessibility for the TalkBack and VoiceOver legs.
// hack/a11yprobe/android/driver moves the caret as TalkBack does, over adb.
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

func main() {
	a := app.NewWithID("io.bellui.readonlyprobe")
	w := a.NewWindow("readonlyprobe (#1922)")

	entry := widget.NewEntry()
	entry.SetText("alpha beta gamma")
	rich := widget.NewRichEntry()
	rich.SetSegments([]widget.RichTextSegment{
		&widget.TextSegment{Style: widget.RichTextStyleInline, Text: "delta epsilon zeta"},
	})
	other := widget.NewEntry()
	other.SetPlaceHolder("Always editable")
	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("Password")
	multi := widget.NewMultiLineEntry()
	multi.SetPlaceHolder("Multi-line")
	setReadOnly := func(on bool) {
		entry.ReadOnly, rich.ReadOnly = on, on
		entry.Refresh()
		rich.Refresh()
	}
	setReadOnly(true)
	editable := widget.NewButton("Editable", func() { setReadOnly(false) })
	readOnly := widget.NewButton("Read-only", func() { setReadOnly(true) })

	w.SetContent(container.NewVBox(
		widget.NewLabel("readonlyprobe (#1922)"),
		entry, rich, other,
		container.NewGridWithColumns(2, editable, readOnly),
		password, multi,
	))

	fields := map[any]string{
		entry: "entry", rich: "rich", other: "other",
		password: "password", multi: "multi", editable: "editable", readOnly: "readonly",
	}
	noClip := os.Getenv("READONLYPROBE_NOCLIP") != ""
	last := ""
	report := func() {
		name, text, sel, caret := "none", "", "", 0
		if f := w.Canvas().Focused(); f != nil {
			name = fmt.Sprintf("%T", f)
			if n, ok := fields[f]; ok {
				name = n
			}
			if t, ok := f.(core.AccessibleTexter); ok {
				text, caret = t.AccessibleText(), t.AccessibleCaret()
				start, end := t.AccessibleSelection()
				sel = string([]rune(text)[start:end])
			}
		}
		clip := ""
		if !noClip {
			clip = a.Clipboard().Content()
		}
		pos, size := w.Canvas().InteractiveArea()
		s := fmt.Sprintf("readonlyprobe focus=%s ro=%v text=%q sel=%q caret=%d clip=%q menu=%v bottom=%.0f",
			name, entry.ReadOnly, text, sel, caret, clip, w.Canvas().Overlays().Top() != nil,
			w.Canvas().Size().Height-pos.Y-size.Height)
		if s != last {
			last = s
			log.Print(s)
		}
	}
	where := func() {
		scale := w.Canvas().Scale()
		for _, o := range []struct {
			name string
			obj  core.CanvasObject
		}{
			{"entry", entry},
			{"rich", rich},
			{"other", other},
			{"editable", editable},
			{"readonly", readOnly},
			{"password", password},
			{"multi", multi},
		} {
			p := a.Driver().AbsolutePositionForObject(o.obj)
			c := geo.NewPos(p.X+o.obj.Size().Width/2, p.Y+o.obj.Size().Height/2)
			log.Printf("readonlyprobe target %s left=%.0f x=%.0f y=%.0f", o.name, p.X*scale, c.X*scale, c.Y*scale)
		}
	}
	go func() {
		time.Sleep(2 * time.Second)
		bellui.Do(where)
		for range time.Tick(200 * time.Millisecond) {
			bellui.Do(report)
		}
	}()
	// READONLYPROBE_FOCUS names the field to focus at the start. A tap on a slow
	// simulator counts as a long press and opens the field's menu instead.
	if want := os.Getenv("READONLYPROBE_FOCUS"); want != "" {
		go func() {
			time.Sleep(3 * time.Second)
			bellui.Do(func() {
				setReadOnly(os.Getenv("READONLYPROBE_EDITABLE") == "")
				for f, name := range fields {
					if name == want {
						w.Canvas().Focus(f.(event.Focusable))
					}
				}
			})
		}()
	}
	if os.Getenv("READONLYPROBE_AUTO") != "" {
		go func() {
			auto(w.Canvas(), entry, rich, other, setReadOnly)
			menus(w.Canvas())
			log.Print("readonlyprobe auto done")
		}()
	}
	bellui.ShowAndRun(w)
}

// auto focuses each field from code and logs a step line before each, for a
// simulator nobody taps:
//
//	SIMCTL_CHILD_READONLYPROBE_AUTO=1 xcrun simctl launch --console-pty booted io.bellui.readonlyprobe
func auto(c core.Canvas, entry, rich, other event.Focusable, setReadOnly func(bool)) {
	time.Sleep(3 * time.Second)
	for _, step := range []struct {
		name string
		run  func()
	}{
		{"focus the read-only entry", func() { c.Focus(entry) }},
		{"focus the editable entry", func() { c.Focus(other) }},
		{"focus the read-only rich entry", func() { c.Focus(rich) }},
		{"make them editable, focus the entry", func() { setReadOnly(false); c.Focus(entry) }},
		{"make them read-only, focus the rich entry", func() { setReadOnly(true); c.Focus(rich) }},
		{"unfocus", c.Unfocus},
	} {
		log.Printf("readonlyprobe step: %s", step.name)
		bellui.Do(step.run)
		time.Sleep(3 * time.Second)
	}
}

// menus opens and closes a menu 20 times. Each one replaces the list of
// elements a screen reader sees, which crashed iOS builds with -tags
// accessibility (#1929). NSZombieEnabled=YES in the app's environment names a
// freed object it touches.
func menus(c core.Canvas) {
	for i := 1; i <= 20; i++ {
		log.Printf("readonlyprobe step: menu %d", i)
		var menu *widget.PopUpMenu
		bellui.DoAndWait(func() {
			menu = widget.NewPopUpMenu(bellui.NewMenu("",
				bellui.NewMenuItem("Copy", func() {}),
				bellui.NewMenuItem("Select all", func() {})), c)
			menu.ShowAtPosition(geo.NewPos(60, 120))
		})
		time.Sleep(400 * time.Millisecond)
		bellui.DoAndWait(menu.Hide)
		time.Sleep(400 * time.Millisecond)
	}
}
