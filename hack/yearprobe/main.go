// Command yearprobe live-verifies the calendar's year list and its limits
// (#1963): the month and year above the days opens a list of years, and Min
// and Max bound what can be picked.
//
// It shows a DatePicker, a DateEntry and a DateTimeEntry limited to 1950–2030,
// and a button for ShowDatePickerWithLimits. Each picked date is logged as
//
//	yearprobe picked=<widget> date=<yyyy-mm-dd> value=<RFC 3339>
//
// with the value's zone (#2000), after a first line with Go's local zone:
// "yearprobe zone=<abbreviation> <offset>".
//
// With -open it opens the year list from the keyboard and stays open, for an
// accessibility client such as hack/a11yprobe/darwin/axlist (build with -tags
// accessibility).
//
// With -auto it drives the picker from the keyboard on the real driver, where
// the test driver's answers about canvases and focus do not count: Tab to the
// month and year, Space, 13 rows up and one year left, Enter twice. It prints
// "yearprobe ok <check>" for each check that holds and "yearprobe FAIL
// <check>" for one that does not, writes the open year list left to right and
// right to left, and the days under a Min, as PNGs into -out, and exits 0
// only when every check held.
//
// With -popups (macOS) it does the same in each pop-up, the DateEntry's, the
// DateTimeEntry's and ShowDatePickerWithLimits', with real key events sent to
// its window through AppKit, so the driver's own Tab and Escape handling
// decides where each key goes: Tab to the opener, Space, Tab into the pop-up
// to its month and year, Space, 13 rows up and one year left, Enter twice,
// Tab to OK, Space. It checks that Escape closes the last one, and prints and
// exits as -auto does.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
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
	auto := flag.Bool("auto", false, "drive the picker from the keyboard, check, and exit")
	popups := flag.Bool("popups", false, "drive the three pop-ups with real key events (macOS), check, and exit")
	open := flag.Bool("open", false, "open the year list and stay open, for an accessibility client")
	out := flag.String("out", ".", "where -auto writes its screenshots")
	flag.Parse()

	a := app.NewWithID("io.bellui.yearprobe")
	w := a.NewWindow("yearprobe (#1963)")

	minDate := time.Date(1950, time.January, 1, 0, 0, 0, 0, time.Local)
	maxDate := time.Date(2030, time.December, 31, 0, 0, 0, 0, time.Local)
	logPick := func(name string) func(time.Time) {
		return func(t time.Time) {
			log.Printf("yearprobe picked=%s date=%s value=%s", name, t.Format(time.DateOnly), t.Format(time.RFC3339Nano))
		}
	}
	log.Printf("yearprobe zone=%s", time.Now().Format("MST -0700"))

	picker := widget.NewDatePicker(time.Date(2026, time.June, 15, 0, 0, 0, 0, time.Local), logPick("picker"))
	entry := widget.NewDateEntry()
	entry.SetMin(minDate)
	entry.SetMax(maxDate)
	entry.SetOnChanged(logPick("entry"))
	dtEntry := widget.NewDateTimeEntry()
	dtEntry.SetMin(minDate)
	dtEntry.SetMax(maxDate)
	dtEntry.SetOnChanged(logPick("datetime-entry"))
	var dialogPicked time.Time
	show := widget.NewButton("ShowDatePickerWithLimits", func() {
		widget.ShowDatePickerWithLimits(time.Now(), minDate, maxDate, func(t time.Time) {
			dialogPicked = t
			logPick("dialog")(t)
		}, w.Canvas())
	})

	w.SetContent(container.NewVBox(picker, entry, dtEntry, show))
	w.Resize(geo.NewSize(420, 720))

	if *open {
		go func() {
			time.Sleep(time.Second)
			bellui.DoAndWait(func() { openYears(w.Canvas()) })
			fmt.Println("yearprobe open")
		}()
	}
	if *auto || *popups {
		go func() {
			time.Sleep(time.Second)
			ok := true
			check := func(name string, held bool, detail string) {
				if held {
					fmt.Println("yearprobe ok", name)
				} else {
					ok = false
					fmt.Println("yearprobe FAIL", name, detail)
				}
			}
			if *popups {
				drivePopups(w.Canvas(), []popupTarget{
					{"entry", entry.ActionItem(), func() time.Time { return entry.Selected() }},
					{"datetime-entry", dtEntry.ActionItem(), func() time.Time { return dtEntry.Selected() }},
					{"dialog", show, func() time.Time { return dialogPicked }},
				}, check)
			} else {
				bellui.DoAndWait(func() { drive(w, picker, *out, check) })
			}
			if ok {
				fmt.Println("yearprobe PASS")
			}
			bellui.DoAndWait(a.Quit)
			if !ok {
				os.Exit(1)
			}
		}()
	}
	bellui.ShowAndRun(w)
}

// openYears opens the year list from the keyboard.
func openYears(c core.Canvas) {
	for i := 0; i < 10 && label(c.Focused()) != "June 2026"; i++ {
		c.FocusNext()
	}
	if f := c.Focused(); f != nil {
		f.TypedKey(&event.KeyEvent{Name: event.KeySpace})
	}
}

// label is o's accessible label, if it has one.
func label(o any) string {
	if l, ok := o.(interface{ AccessibleLabel() string }); ok {
		return l.AccessibleLabel()
	}
	return ""
}

// drive runs the keyboard path on the main goroutine.
func drive(w bellui.Window, picker *widget.DatePicker, out string, check func(string, bool, string)) {
	c := w.Canvas()
	key := func(name event.KeyName) {
		if f := c.Focused(); f != nil {
			f.TypedKey(&event.KeyEvent{Name: name})
		}
	}

	for i := 0; i < 10 && label(c.Focused()) != "June 2026"; i++ {
		c.FocusNext()
	}
	check("tab-reaches-month-year", label(c.Focused()) == "June 2026", fmt.Sprintf("focused %T %q", c.Focused(), label(c.Focused())))
	key(event.KeySpace)
	check("space-hands-focus-to-list", c.Focused() == event.Focusable(picker), fmt.Sprintf("focused %T", c.Focused()))
	capture(c, filepath.Join(out, "yearprobe-ltr.png"), check)

	for range 13 {
		key(event.KeyUp)
	}
	key(event.KeyLeft)
	key(event.KeyReturn)
	key(event.KeyReturn)
	want := time.Date(1986, time.June, 15, 0, 0, 0, 0, time.Local)
	check("forty-years-back", picker.Selected().Equal(want), "selected "+picker.Selected().Format(time.DateOnly))

	bellui.SetLayoutDirection(bellui.DirectionRTL)
	picker.Refresh()
	c.Focus(nil)
	for i := 0; i < 10 && label(c.Focused()) != "June 1986"; i++ {
		c.FocusNext()
	}
	key(event.KeySpace)
	check("rtl-space-hands-focus-to-list", c.Focused() == event.Focusable(picker), fmt.Sprintf("focused %T", c.Focused()))
	capture(c, filepath.Join(out, "yearprobe-rtl.png"), check)
	key(event.KeyEscape)
	bellui.SetLayoutDirection(bellui.DirectionAuto)

	// The days, with an earliest day in the month shown.
	picker.SetMin(time.Date(1986, time.June, 10, 0, 0, 0, 0, time.Local))
	picker.Refresh()
	c.Focus(nil)
	capture(c, filepath.Join(out, "yearprobe-limits.png"), check)
}

func capture(c core.Canvas, path string, check func(string, bool, string)) {
	f, err := os.Create(path)
	if err == nil {
		err = png.Encode(f, c.Capture())
		_ = f.Close()
	}
	check("capture "+filepath.Base(path), err == nil, fmt.Sprint(err))
}
