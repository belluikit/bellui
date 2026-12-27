// Command emojiprobe draws emoji through the toolkit's font chain, as text
// draws them in a window, and reports the font each one came from and
// whether it came out in colour. It needs no window or GPU, so it runs over
// SSH on a desktop VM.
//
// A default build shows the platform's own emoji, which native builds draw
// since #1806; build with -tags bundled_emoji to see the bundled face
// instead (#1801, #1803):
//
//	GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build ./hack/emojiprobe
//	emojiprobe -o emoji.png
//
// Each emoji prints as "U+1FAE0 🫠 face=Segoe UI Emoji chroma=212". Chroma is
// the largest spread between a pixel's red, green and blue: 0 for a plain
// glyph drawn in black, high for a colour emoji. A blank emoji prints
// "drew nothing". The exit status is 1 when an emoji expected in colour is
// not.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strings"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/test"
)

func main() {
	out := flag.String("o", "emoji.png", "PNG of every emoji, one row")
	text := flag.String("text", "😀 🫠 🦀 ⭐ ❤️", "space-separated emoji, each expected in colour")
	plain := flag.String("plain", "❤ ⭐︎", "space-separated symbols expected as plain glyphs")
	size := flag.Float64("size", 48, "text size, pixels")
	flag.Parse()

	test.NewApp()
	faces := painter.CachedFontFace(bellui.TextStyle{}, nil, nil).Fonts

	colour, mono := strings.Fields(*text), strings.Fields(*plain)
	all := append(append([]string{}, colour...), mono...)
	cell := int(*size * 1.5)
	sheet := image.NewNRGBA(image.Rect(0, 0, cell*len(all), cell))
	draw.Draw(sheet, sheet.Bounds(), image.White, image.Point{}, draw.Src)

	failed := false
	for i, s := range all {
		img := image.NewNRGBA(image.Rect(0, 0, cell, cell))
		painter.DrawString(img, s, color.Black, faces, float32(*size), 1, bellui.TextStyle{})
		chroma, inked := measure(img)
		draw.Draw(sheet, image.Rect(i*cell, 0, (i+1)*cell, cell), img, image.Point{}, draw.Over)

		r := []rune(s)[0]
		family := "?"
		if f := faces.ResolveFace(r); f != nil {
			family = f.Font.Describe().Family
		}
		wantColour := i < len(colour)
		verdict := "ok"
		switch {
		case !inked:
			verdict = "DREW NOTHING"
		case wantColour && chroma < 60:
			verdict = "NOT COLOUR"
		case !wantColour && chroma > 0:
			verdict = "NOT PLAIN"
		}
		if verdict != "ok" {
			failed = true
		}
		// The face named is the one for the rune alone; a selector after it
		// (❤️) can pick another, which the chroma shows.
		fmt.Printf("%U %s face=%s chroma=%d %s\n", r, s, family, chroma, verdict)
	}

	f, err := os.Create(*out)
	if err == nil {
		err = png.Encode(f, sheet)
		f.Close()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if failed {
		os.Exit(1)
	}
}

// measure returns the largest spread between the colour channels of a drawn
// pixel, and whether anything was drawn.
func measure(img *image.NRGBA) (chroma int, inked bool) {
	for i := 0; i < len(img.Pix); i += 4 {
		p := img.Pix[i : i+4]
		if p[3] == 0 {
			continue
		}
		inked = true
		chroma = max(chroma, int(max(p[0], p[1], p[2]))-int(min(p[0], p[1], p[2])))
	}
	return chroma, inked
}
