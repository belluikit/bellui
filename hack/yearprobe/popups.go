package main

import (
	"fmt"
	"regexp"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
)

// monthYear matches the month button's label, "December 2026".
var monthYear = regexp.MustCompile(`^[A-Z][a-z]+ [0-9]{4}$`)

// popupTarget is a widget whose calendar opens in a pop-up.
type popupTarget struct {
	name   string
	opener core.CanvasObject // what Tab reaches and Space presses
	picked func() time.Time  // the date the widget holds after OK
}

// drivePopups picks a date forty years back in each pop-up with real key
// events: Tab to the opener, Space, Tab into the pop-up to its month and year,
// Space, 13 rows up and one year left, Enter twice, Tab to OK, Space. The keys
// reach the window as AppKit events, so the driver's own key handling, Tab
// and Escape included, decides where they go. It runs off the main goroutine.
func drivePopups(c core.Canvas, targets []popupTarget, check func(string, bool, string)) {
	press := func(k osKey) {
		if err := sendKey(k); err != nil {
			check("send-key", false, err.Error())
		}
		time.Sleep(150 * time.Millisecond)
	}
	read := func(f func()) { bellui.DoAndWait(f) }
	focused := func() (o event.Focusable) {
		read(func() { o = c.Focused() })
		return o
	}
	popUpOpen := func() (open bool) {
		read(func() { open = c.Overlays().Top() != nil })
		return open
	}
	// tabTo presses Tab until done says the focus is where it should be.
	tabTo := func(done func(event.Focusable) bool) bool {
		for range 30 {
			if done(focused()) {
				return true
			}
			press(osTab)
		}
		return done(focused())
	}
	is := func(o core.CanvasObject) func(event.Focusable) bool {
		return func(f event.Focusable) bool { fo, ok := f.(core.CanvasObject); return ok && fo == o }
	}
	labelled := func(re *regexp.Regexp) func(event.Focusable) bool {
		return func(f event.Focusable) bool { return f != nil && re.MatchString(label(f)) }
	}
	ok := regexp.MustCompile(`^OK$`)

	now := time.Now()
	want := time.Date(now.Year()-40, now.Month(), now.Day(), 0, 0, 0, 0, time.Local).Format(time.DateOnly)

	for i, t := range targets {
		read(func() { c.Focus(nil) })
		check(t.name+"-tab-reaches-opener", tabTo(is(t.opener)), fmt.Sprintf("focused %T %q", focused(), label(focused())))
		press(osSpace)
		check(t.name+"-space-opens-pop-up", popUpOpen(), "no overlay")
		if i == len(targets)-1 {
			// Escape closes a pop-up, by the driver's own handling.
			press(osEscape)
			check(t.name+"-escape-closes-pop-up", !popUpOpen(), "overlay still shown")
			check(t.name+"-tab-reaches-opener-again", tabTo(is(t.opener)), fmt.Sprintf("focused %T %q", focused(), label(focused())))
			press(osSpace)
			check(t.name+"-space-opens-pop-up-again", popUpOpen(), "no overlay")
		}
		check(t.name+"-tab-into-pop-up", tabTo(labelled(monthYear)), fmt.Sprintf("focused %T %q", focused(), label(focused())))
		press(osSpace)
		check(t.name+"-space-opens-year-list", focused() != nil && !monthYear.MatchString(label(focused())), fmt.Sprintf("focused %T %q", focused(), label(focused())))
		for range 13 {
			press(osUp)
		}
		press(osLeft)
		press(osReturn) // the year
		press(osReturn) // the day
		check(t.name+"-tab-to-ok", tabTo(labelled(ok)), fmt.Sprintf("focused %T %q", focused(), label(focused())))
		press(osSpace)
		check(t.name+"-ok-closes-pop-up", !popUpOpen(), "overlay still shown")
		var got time.Time
		read(func() { got = t.picked() })
		check(t.name+"-forty-years-back", got.Format(time.DateOnly) == want, "picked "+got.Format(time.DateOnly)+", want "+want)
	}
}
