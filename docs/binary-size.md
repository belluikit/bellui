# Making an app smaller

Most of a Bellui app's size is a fixed cost that every app pays, whatever it
uses. Unused widgets cost nothing: the Go linker drops code an app never
reaches. An app with fourteen heavy widgets (RichEntry, Table, Tree,
DatePicker, FileTree, Carousel and more) is only 1 MB larger than one with a
single line of text (#1801).

Three build tags remove most of the fixed cost. Each one changes what the app
looks like or how it draws, so read what it costs before you use it.

| Tags | Size | Saved |
| --- | ---: | ---: |
| (none) | 34.3 MiB | |
| `no_symbols` | 33.9 MiB | 0.4 MiB |
| `no_emoji` | 30.2 MiB | 4.1 MiB |
| `no_emoji no_symbols` | 29.9 MiB | 4.5 MiB |
| `gl` | 25.9 MiB | 8.4 MiB |
| `gl no_emoji no_symbols` | 21.5 MiB | 12.8 MiB |

Measured on macOS arm64 with Go 1.27.4, at commit `9a1c3fe4` (v1.14.0), on
[`hack/sizeprobe`](../hack/sizeprobe/main.go): one window with one line of
text, built with `go build -trimpath -ldflags='-s -w' -tags '…'`. The savings
are fixed amounts, not percentages: they are the same in a larger app. Sizes
on other platforms differ; measure there before quoting them.

## `no_emoji`: drop the bundled emoji font (4.1 MiB)

Bellui bundles a colour emoji font (EmojiOne, 4.2 MB), so emoji look the same
on every platform. With `no_emoji` it is left out, and emoji are drawn with
whatever emoji font the system has. They then look different on each
platform, and lines with emoji may measure differently. A system with no emoji
font at all cannot draw them.

## `no_symbols`: drop the bundled symbol fonts (0.4 MiB)

Bellui bundles small subsets of four Noto fonts for common symbols the main
fonts lack: ✓ ✗ ☐ ★ ⌘ ⌥ ⇧, arrows, shapes, maths operators and similar. They
keep text with these symbols the same size and look on every platform. With
`no_symbols` they are left out, and those glyphs come from the system's fonts
instead, as emoji do with `no_emoji`. See the bundled symbol fallbacks in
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
go build -trimpath -ldflags='-s -w' -tags 'no_emoji' -o app-no-emoji .
```

To see what a binary holds, build it without `-s -w` and list its largest
symbols with `go tool nm -size -sort size app | head`. Count only symbols of
types `T`, `R` and `D`: the `B` and `b` ones are zero-filled memory, which
takes no space in the file.
