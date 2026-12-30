// The gallery walker: captures every page of the gallery in light, dark, dense
// and right-to-left, then quits (#2068).
//
// This file is not part of bellui. `releasecheck compare` copies it into the
// main package of a throwaway copy of the gallery, where it can use the
// gallery's own page list, and builds that copy against each bellui under
// comparison. The directory's underscore keeps it out of bellui's packages.
//
// It uses no mouse or keyboard, so it can run on a machine in use, as long as
// nothing covers its window: macOS gives a covered window no frames (#631).

package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/hack/releasecheck/settle"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/gallery/pages"
)

// walkSkip are the pages the walker does not open, and why. The report lists
// them for a person.
var walkSkip = map[string]string{
	"Audio Player": "it plays a clip aloud when opened, and its clock never stops",
}

// init takes over from the gallery's main when the walker is asked for. Every
// package main imports is initialised by now, and init runs on the main
// goroutine, which the driver needs.
func init() {
	dir := os.Getenv("RELEASECHECK_WALK")
	if dir == "" {
		return
	}
	a := app.NewWithID("io.bellui.releasecheck.gallery") // not the gallery's own preferences
	w := a.NewWindow("Release check: gallery")
	slot := container.NewStack()
	w.SetContent(slot)
	w.Resize(geo.NewSize(900, 650)) // the gallery's own size
	w.Show()
	go func() {
		if err := walk(a, w, slot, dir); err != nil {
			fmt.Fprintln(os.Stderr, "gallery walker:", err)
			os.Exit(2)
		}
		os.Exit(0)
	}()
	a.Run()
	os.Exit(2) // the window was closed before the walk ended
}

func walk(a bellui.App, w bellui.Window, slot *bellui.Container, dir string) error {
	time.Sleep(1500 * time.Millisecond) // first frames
	report, err := os.Create(filepath.Join(dir, "report.md"))
	if err != nil {
		return err
	}
	defer report.Close()
	fmt.Fprintf(report, "# Gallery walk\n\n")
	for name, why := range walkSkip {
		fmt.Fprintf(report, "- SKIPPED %s: %s\n", name, why)
	}

	for _, mode := range []struct {
		name  string
		theme bellui.Theme
		v     bellui.ThemeVariant
		dir   bellui.Direction
	}{
		{"light", theme.DefaultTheme(), theme.VariantLight, bellui.DirectionLTR},
		{"dark", theme.DefaultTheme(), theme.VariantDark, bellui.DirectionLTR},
		{"dense", theme.DenseTheme(), theme.VariantLight, bellui.DirectionLTR},
		{"rtl", theme.DefaultTheme(), theme.VariantLight, bellui.DirectionRTL},
	} {
		bellui.DoAndWait(func() {
			a.Settings().SetTheme(mode.theme)
			a.Settings().SetThemeVariant(mode.v)
			bellui.SetLayoutDirection(mode.dir)
		})
		for _, page := range pageRegistry() {
			if walkSkip[page.Name] != "" {
				continue
			}
			name := mode.name + "-" + strings.ReplaceAll(strings.ToLower(page.Name), " ", "-")
			start := time.Now()
			n, err := walkPage(w, slot, page, dir, name, report)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			fmt.Fprintf(report, "- %s: %d capture(s) in %s\n", name, n, time.Since(start).Round(10*time.Millisecond))
		}
	}
	return nil
}

// walkPage opens one page the way the gallery does, and captures it a
// window's height at a time.
func walkPage(w bellui.Window, slot *bellui.Container, page pages.PageDef, dir, name string, report *os.File) (int, error) {
	var scroll *container.Scroll
	bellui.DoAndWait(func() {
		pages.LeavePage()
		for _, o := range w.Canvas().Overlays().List() {
			w.Canvas().Overlays().Remove(o)
		}
		w.Canvas().Unfocus()
		obj := page.New(w)
		if !page.Fill {
			scroll = container.NewVScroll(container.NewPadded(obj))
			obj = scroll
		}
		pages.Show(slot, obj)
	})
	for n := 1; ; n++ {
		img, moving := settle.Frame(func() (img image.Image) {
			bellui.DoAndWait(func() { img = w.Canvas().Capture() })
			return img
		})
		if img == nil {
			return n, fmt.Errorf("the window gave no frame; is something covering it?")
		}
		file := fmt.Sprintf("%s-%02d", name, n)
		if moving > 0 {
			fmt.Fprintf(report, "- STILL MOVING `%s.png`: %.1f%% of it never stops and is painted grey\n", file, 100*moving)
		}
		f, err := os.Create(filepath.Join(dir, file+".png"))
		if err != nil {
			return n, err
		}
		err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(f, img)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return n, err
		}
		more := false
		bellui.DoAndWait(func() {
			if scroll == nil {
				return
			}
			end := scroll.Content().Size().Height - scroll.Size().Height
			if scroll.Offset().Y < end-0.5 {
				more = true
				scroll.ScrollToOffset(geo.NewPos(scroll.Offset().X, min(end, scroll.Offset().Y+scroll.Size().Height)))
			}
		})
		if !more {
			return n, nil
		}
	}
}
