# Making an app smaller

Most of a Bellui app's size is a fixed cost that every app pays, whatever it
uses. Unused widgets cost nothing: the Go linker drops code an app never
reaches. An app with fourteen heavy widgets (RichEntry, Table, Tree,
DatePicker, FileTree, Carousel and more) is only 1 MB larger than one with a
single line of text (#1801).

Since #1806 a native app no longer bundles an emoji font: it draws emoji with
the platform's own. The tags below change the rest of the fixed cost, or bring
the bundled emoji font back. Each one changes what the app looks like or how
it draws, so read what it costs before you use it.

| Tags | Size | Change |
| --- | ---: | ---: |
| (none) | 30.3 MiB | |
| `no_symbols` | 29.9 MiB | −0.4 MiB |
| `bundled_emoji` | 34.4 MiB | +4.1 MiB |
| `gl` | 21.9 MiB | −8.4 MiB |
| `gl no_symbols` | 21.6 MiB | −8.8 MiB |

Measured on macOS arm64 with Go 1.27.4, at commit `94347a97`, on
[`hack/sizeprobe`](../hack/sizeprobe/main.go): one window with one line of
text, built with `go build -trimpath -ldflags='-s -w' -tags '…'`. The changes
are fixed amounts, not percentages: they are the same in a larger app. Sizes
on other platforms differ; measure there before quoting them.

## Emoji: the platform's font, or `bundled_emoji` (4.1 MiB)

On macOS, Windows, Linux, iOS and Android, emoji are drawn with the system's
colour emoji font: Apple Color Emoji, Segoe UI Emoji, Noto Color Emoji. They look
native and stay current with the OS, but they look different on each
platform, and lines with emoji may measure differently. A system with no
emoji font at all (a minimal Linux install, say) cannot draw them.

`bundled_emoji` embeds Bellui's own colour emoji font (EmojiOne, 4.2 MB), so
emoji look the same everywhere, as they did before #1806. An app that wants
a newer emoji font than EmojiOne can instead register one with
`RegisterFontFallback`: a registered colour font wins over the system's.

WebAssembly builds still embed EmojiOne by default, because WebAssembly has
no system fonts to scan. There, the `no_emoji` tag leaves the font out
(4.1 MiB), and emoji then have no font to draw from unless the app registers
one. Elsewhere `no_emoji` changes nothing. Test builds with the `ci` tag embed
EmojiOne too, so golden images do not depend on the host.

A web app built with `no_emoji` can bring its own emoji font: a smaller or
newer one it embeds, or one it downloads at startup. Register it before
building the UI:

```go
//go:embed NotoColorEmoji.ttf
var emojiFont []byte

func main() {
	bellui.RegisterFontFallback(bellui.NewStaticResource("NotoColorEmoji.ttf", emojiFont))
	// ... build and show the UI
}
```

Emoji then draw in colour from that font, as they do from EmojiOne.

## `no_symbols`: drop the bundled symbol fonts (0.4 MiB)

Bellui bundles small subsets of four Noto fonts for common symbols the main
fonts lack: ✓ ✗ ☐ ★ ⌘ ⌥ ⇧, arrows, shapes, maths operators and similar. They
keep text with these symbols the same size and look on every platform. With
`no_symbols` they are left out, and those glyphs come from the system's fonts
instead, as emoji do by default. See the bundled symbol fallbacks in
[`docs/notes/text.md`](notes/text.md).

## `gl`: draw with OpenGL instead of WebGPU (8.4 MiB)

`gl` builds the OpenGL painter instead of the default WebGPU one, and leaves
out the native WebGPU library. **The GL painter is deprecated**: it is still
maintained and tested alongside WebGPU, but WebGPU is the default on every
platform. Read [`docs/webgpu.md`](webgpu.md) before choosing it.

## Measuring your own app

Build it the way you ship it, stripped, and compare sizes with and without a
tag:

```sh
go build -trimpath -ldflags='-s -w' -o app-default .
go build -trimpath -ldflags='-s -w' -tags 'bundled_emoji' -o app-bundled-emoji .
```

To see what a binary holds, build it without `-s -w` and list its largest
symbols with `go tool nm -size -sort size app | head`. Count only symbols of
types `T`, `R` and `D`: the `B` and `b` ones are zero-filled memory, which
takes no space in the file.
