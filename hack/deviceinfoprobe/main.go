// Command deviceinfoprobe live-verifies device configuration plumbing on a
// real device or emulator: the canvas scale derived from the reported density
// (#272), the raw locale strings the system hands go-locale (#271), and the
// locale the lang package actually settled on (#282 — on Android the init-time
// lookup runs before the JVM attaches, so without the app-creation re-resolve
// the active locale stays the bare English fallback "en").
//
// It shows the values in labels and prints one machine-greppable line to
// stdout (logcat tag Bellui on Android) two seconds after launch, once the
// first size event has landed:
//
//	deviceinfo trigger=timer scale=2.6250 sizePt=411x891 locales=["en-US"] localesErr=<nil> system=en-US current=en-US rtl=false first.x=0
//
// current is lang.CurrentLocale — the tag driving translations, CLDR
// formatting, collation and direction. On a healthy start it matches the
// device's first parseable locale entry (region included); "en" on a non-en-US
// device is the #282 stuck-fallback state. A fresh line is also printed on
// every foregrounding — the driver re-resolves the system locale just before
// the foreground hook (#282), so backgrounding the app, switching the system
// language and returning captures the pickup without a tap — and on every
// locale change (lang.AddLocaleChangeListener). The latter is the #288
// in-place check: with the packaged manifest declaring locale|layoutDirection
// (#287), a per-app language change on a *foregrounded* app
// (`adb shell cmd locale set-app-locales <id> --user 0 --locales pt-BR`)
// must print a trigger=localechange line with the new current= and no
// trigger=foreground line around it — the change arrived as an in-place
// onConfigurationChanged, not a recreation or foregrounding. The "report
// again" button re-reads on demand.
//
// rtl is lang.IsRTLDirection and first.x where the first label of a row sits.
// With the "Force RTL layout direction" developer option on (#1912), rtl is
// true for an English device and first.x is near the right edge. Toggling the
// option and returning must print a trigger=settings line with the new values.
//
// Android: package with `bellui package --target android/arm64` from this
// directory, install, launch, then `adb logcat -d -s Bellui | grep deviceinfo`.
package main

import (
	"fmt"
	"log"
	"time"

	locale "github.com/jeandeaual/go-locale"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("deviceinfoprobe")

	scaleLabel := widget.NewLabel("scale: collecting…")
	localeLabel := widget.NewLabel("locales: collecting…")
	localeLabel.SetWrapping(bellui.TextWrapWord)
	var report func(trigger string)
	// Mirrored, "first" is at the right edge (#1912).
	first := widget.NewLabel("first")
	w.SetContent(container.NewVBox(scaleLabel, localeLabel,
		container.NewHBox(first, widget.NewLabel("second")), widget.NewLabel("Hello!"),
		widget.NewButton("report again", func() { report("button") }),
		widget.NewButton("SetLocale fr", func() { lang.SetLocale("fr") }),
		widget.NewButton("SetLayoutDirection LTR", func() {
			bellui.SetLayoutDirection(bellui.DirectionLTR)
			report("ltr")
		})))

	report = func(trigger string) {
		c := w.Canvas()
		// GetLocales is what lang.updateLocalizer consults; log it with %q so
		// an empty or vendor-form entry is visible verbatim (#271).
		locs, err := locale.GetLocales()
		line := fmt.Sprintf("deviceinfo trigger=%s scale=%.4f sizePt=%.0fx%.0f locales=%q localesErr=%v system=%s current=%s rtl=%v first.x=%.0f",
			trigger, c.Scale(), c.Size().Width, c.Size().Height, locs, err, lang.SystemLocale(), lang.CurrentLocale(),
			lang.IsRTLDirection(), first.Position().X)
		log.Println(line)
		scaleLabel.SetText(fmt.Sprintf("scale: %.4f (size %.0fx%.0f pt)", c.Scale(), c.Size().Width, c.Size().Height))
		localeLabel.SetText(fmt.Sprintf("locales: %q (err %v)\nsystem: %s\ncurrent: %s", locs, err, lang.SystemLocale(), lang.CurrentLocale()))
	}

	// The scale is settled by the first size event; report shortly after the
	// window is up, and again on demand via the button.
	go func() {
		time.Sleep(2 * time.Second)
		bellui.Do(func() { report("timer") })
	}()

	// Report on every foregrounding: the mobile driver re-resolves the system
	// locale immediately before this hook fires (#282), so this line shows
	// whether a language switched while backgrounded was picked up.
	a.Lifecycle().SetOnEnteredForeground(func() { report("foreground") })

	// Report on every locale change. The #288 in-place path: a per-app
	// language change on a foregrounded app arrives as an in-place
	// onConfigurationChanged (manifest declares locale|layoutDirection, #287)
	// and the driver re-resolves the locale from the config-change event — so
	// this line must appear with the new current= and no foreground line.
	lang.AddLocaleChangeListener(func() { report("localechange") })

	// Report after every relayout of the windows. Toggling the "Force RTL layout
	// direction" developer option (#1912) relays out with no locale change, so
	// this is the line that shows it. Queued, so that the relayout is done.
	a.Settings().AddListener(func(bellui.Settings) {
		go bellui.Do(func() { report("settings") })
	})

	bellui.ShowAndRun(w)
}
