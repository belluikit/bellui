# About

**Bellui** is an easy-to-use UI toolkit and app API written in Go, for building
applications that run on desktop and mobile devices from a single codebase.

Bellui began as a fork of the [Fyne](https://fyne.io) toolkit and diverges
substantially from it; it is not intended to merge back. Highlights: a Material Design 3 theme system and component set, a
reworked package architecture (`geo`/`event`/`core` as the source of truth for
fundamental types), and WebGPU rendering by default (Metal, Vulkan,
D3D12, browser WebGPU) with a deprecated OpenGL fallback behind the `gl` build tag. See `docs/notes/`
(per-area design detail) and `ROADMAP.md` for details.
Module path: `github.com/belluikit/bellui/v2`

> **This is the `v2` branch. v2 has a release candidate, `v2.0.0-rc.1`,** and its API can
> still change before v2.0.0. The stable toolkit is v1, `github.com/belluikit/bellui`, on
> the `main` branch. The `bellui` command and the `x/` modules here are on v2 too, each
> under its own path that ends in `/v2`. [Moving an app from v1](docs/MIGRATING-V2.md).

Widgets belong to the main goroutine. From any other goroutine, change or read
them inside `bellui.Do` or `bellui.DoAndWait`. A few methods hop there by
themselves, and their documentation says so.

# Why Bellui

Bellui exists to make building apps simpler and more predictable:

- **One stack.** One language from the UI to the tooling, and one standard way
  to encode data and write configuration.
- **Typed data everywhere.** Types are enforced throughout, so mistakes show up
  when you build, not when your users run the app.
- **The same behaviour on every platform**, as far as each platform allows.
- **Real gaps filled**, such as screen-reader accessibility, input methods for
  Chinese, Japanese and Korean, native file dialogs, and an embedded web view.

No company is behind Bellui. It is one person's effort, given back to the
community in the hope of better software.

# Prerequisites

To develop apps using Bellui you will need Go version 1.26.2 or later, a C compiler and your system's development tools.
If you're not sure if that's all installed or you don't know how then check out our
[Getting Started](https://bellui.com/develop/) document.

> **Rendering backend:** Bellui renders with **WebGPU** by default (Metal /
> Vulkan / D3D12 / browser WebGPU). The legacy OpenGL/GLES/WebGL backend, behind
> the `gl` build tag (`go build -tags gl ...`), is deprecated. See
> [docs/webgpu.md](docs/webgpu.md) for build requirements and the platform matrix.

Using the standard go tools you can install Bellui's core library using:

    go get github.com/belluikit/bellui/v2@v2.0.0-rc.1

After importing a new module, run the following command before compiling the code for the first time. Avoid running it before writing code that uses the module to prevent accidental removal of dependencies:

    go mod tidy

# Widget demo

To run a showcase of Bellui's features, build the MD3 gallery from
the sibling repository:

    git clone https://github.com/belluikit/gallery.git
    cd gallery && go run .

And you should see something like this:

<p align="center" markdown="1" style="max-width: 100%">
  <img src="img/gallery-light.png" width="752" alt="The Bellui gallery, light theme" style="max-width: 100%" />
</p>

Or if you are using the dark theme:

<p align="center" markdown="1" style="max-width: 100%">
  <img src="img/gallery-dark.png" width="752" alt="The Bellui gallery, dark theme" style="max-width: 100%" />
</p>

# Getting Started

Bellui is designed to be really easy to code with.
If you have followed the prerequisite steps above then all you need is a
Go IDE (or a text editor).

Open a new file and you're ready to write your first app!

```go
package main

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/app"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Hello")

	hello := widget.NewLabel("Hello Bellui!")
	w.SetContent(container.NewVBox(
		hello,
		widget.NewButton("Hi!", func() {
			hello.SetText("Welcome :)")
		}),
	))

	bellui.ShowAndRun(w)
}
```

And you can run that simply as:

    go run main.go

> [!NOTE]  
> The first compilation of Bellui on Windows _can_ take up to 10 minutes, depending on your hardware. Subsequent builds will be fast.

It should look like this:

<div align="center">
  <table cellpadding="0" cellspacing="0" style="margin: auto; border-collapse: collapse;">
    <tr style="border: none;"><td style="border: none;">
      <img src="img/hello-light.png" width="207" alt="Bellui Hello, light theme" />
    </td><td style="border: none;">
      <img src="img/hello-dark.png" width="207" alt="Bellui Hello, dark theme" />
    </td></tr>
  </table>
</div>

## Run in mobile simulation

There is a helpful mobile simulation mode that gives a hint of how your app would work on a mobile device:

    go run -tags mobile main.go

Another option is to use `bellui` command, see [Packaging for mobile](#packaging-for-mobile).

# Installing

Using `go install` will copy the executable into your go `bin` dir.
To install the application with icons etc into your operating system's standard
application location you can use the bellui utility and the "install" subcommand.

    go install github.com/belluikit/bellui/cmd/bellui/v2@latest
    bellui install

# Packaging for mobile

To run on a mobile device it is necessary to package up the application.
To do this we can use the bellui utility "package" subcommand.
You will need to add appropriate parameters as prompted, but the basic command is shown below.
Once packaged you can install using the platform development tools or the bellui "install" subcommand.

    bellui package -os android -appID my.domain.appname
    bellui install -os android

The built Android application can run either in a real device or an Android emulator.
However, building for iOS is slightly different.
If the "-os" argument is "ios", it is build only for a real iOS device.
Specify "-os" to "iossimulator" allows the application be able to run in an iOS simulator:

    bellui package -os ios -appID my.domain.appname
    bellui package -os iossimulator -appID my.domain.appname

> **Go 1.27.4 and Swift code on iOS.** Since Go 1.27.4, the go command refuses
> a library in a directory that a `#cgo LDFLAGS: -L<dir>` line names if any of
> its objects has an `__LLVM` segment, which it takes for LTO bitcode. The
> Swift compiler in Xcode 27.2 and later writes a small `__LLVM,__swift_modhash`
> section into every object it builds, so an app that links Swift code this way
> fails to build with `disallowed LTO section __LLVM,__swift_modhash in #cgo
> LDFLAGS`. Put the library in the app's `ios/Frameworks/` folder instead, as a
> plain static library (`.a`) or an `.xcframework`: `bellui package` links it
> without going through a `#cgo` line, where the check does not run. Needs the
> bellui CLI v1.3.0-rc.2 or later for a plain `.a`. Details are in
> [cmd/bellui/README.md](cmd/bellui/README.md) under *ios/Frameworks*
> ([#1240](https://github.com/belluikit/bellui/issues/1240)).

# Preparing a release

Using the bellui utility "release" subcommand you can package up your app for release
to app stores and market places. Make sure you have the standard build tools installed
and have followed the platform documentation for setting up accounts and signing.
Then you can execute something like the following, notice the `-os ios` parameter allows
building an iOS app from macOS computer. Other combinations work as well :)

    $ bellui release -os ios -certificate "Apple Distribution" -profile "My App Distribution" -appID "com.example.myapp"

The above command will create a '.ipa' file that can then be uploaded to the iOS App Store.

# Documentation

More documentation is available at the [Bellui website](https://bellui.com/) or on [pkg.go.dev](https://pkg.go.dev/github.com/belluikit/bellui/v2?tab=doc).

To make a shipped app smaller, see [docs/binary-size.md](docs/binary-size.md):
three build tags remove most of the fixed size every app carries.

# Examples

The [Bellui gallery](https://github.com/belluikit/gallery) is a Material Design 3
showcase covering every widget, theme and rendering feature in the toolkit — use it
to explore the API and to manually verify changes.

# Shipping the Bellui Toolkit

All Bellui apps will work without pre-installed libraries, this is one reason the apps are so portable.
However, if looking to support Bellui in a bigger way on your operating system then you can install some utilities that help to make a more complete experience.

## Additional apps

It is recommended that you install the following additional apps:

| app           | go install                          | description                                                            |
| ------------- | ----------------------------------- | ---------------------------------------------------------------------- |
| bellui_settings | `github.com/belluikit/bellui/v2/cmd/bellui_settings` | A GUI for managing your global Bellui settings like theme and scaling    |

These are optional applications but can help to create a more complete desktop experience.

# License

Bellui is released under the BSD 3-Clause license; see [`LICENSE`](LICENSE).

Bellui is a derivative work of the [Fyne](https://github.com/fyne-io/fyne)
toolkit. Fyne's copyright notice and license conditions are retained in full in
`LICENSE`, as the BSD 3-Clause license requires, and Fyne's contributors are
listed in [`AUTHORS`](AUTHORS). Modifications made for Bellui are Copyright (C)
2026 the Bellui authors and are released under the same terms. Third-party code,
fonts and icons are listed in [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
