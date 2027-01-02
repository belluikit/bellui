# WebGPU rendering backend

As of the Phase 5 migration (pre-rebrand tracker #204), **WebGPU is the default GPU rendering backend**
on every platform this fork targets. The legacy OpenGL / OpenGL&nbsp;ES / WebGL
backend is selected with the **`gl`** build tag and is **deprecated**: see
[The GL backend is deprecated](#the-gl-backend-is-deprecated).

WebGPU is implemented on top of [`oliverbestmann/webgpu`](https://github.com/oliverbestmann/webgpu)
(forked as `github.com/belluikit/webgpu`), which binds the native
[`wgpu-native`](https://github.com/gfx-rs/wgpu-native) on desktop/mobile and the
browser's WebGPU via `syscall/js` on the web. The fork was rebased onto that base
in v1.1.0, from the frozen `cogentcore/webgpu` it started on; our fork now carries
only two platform slices upstream does not ship (iOS Simulator and windows/arm64)
— see the [webgpu fork's NOTICE](https://github.com/belluikit/webgpu/blob/main/NOTICE).

## Why

- Apple has deprecated OpenGL/GLES, and the **iOS Simulator's GLES path is broken
  on Apple&nbsp;Silicon** (renders magenta and crashes). WebGPU is Metal-backed on
  Apple platforms, which restores rendering — and visual verification — in the
  simulator.
- WebGL is being superseded by WebGPU in browsers.
- A single backend now drives Metal, Vulkan, D3D12 and browser WebGPU from one
  set of WGSL shaders and one painter.

## Backend selection

| Build | Backend | How |
| --- | --- | --- |
| default (no tag) | **WebGPU** | `go build ./...` |
| fallback (deprecated) | OpenGL / GLES / WebGL | `go build -tags gl ./...` |

The selection is purely a compile-time build tag; there is no runtime switch.

### The GL backend is deprecated

Build without the `gl` tag, for WebGPU, unless a target needs GL. The GL backend
is deprecated but stays: it is maintained and tested alongside WebGPU, and its
removal isn't planned
([#1625](https://github.com/belluikit/bellui/issues/1625)).

- There is no GL-only API. v2 removed `canvas.GLView`, `canvas.GLContext` and
  their types and constants
  ([#2145](https://github.com/belluikit/bellui/issues/2145)). `canvas.Scene3D`
  and a streaming `canvas.Raster` draw under every backend.
- **The BSDs** have no WebGPU backend, so they build the GL one with no tag.
- **Targets with no usable WebGPU** (an old driver, a VM, a browser without it)
  can keep using `-tags gl`.

## Platform support matrix

| Platform | WebGPU API | Status |
| --- | --- | --- |
| macOS (desktop) | Metal | Verified live |
| Linux (X11 + Wayland) | Vulkan | Verified live (Wayland), compile + headless readback (X11) |
| Windows | D3D12 | Verified live |
| Web (WebAssembly) | Browser WebGPU | Verified live (headless Chromium/Dawn) |
| Android | Vulkan (wgpu-native via NDK) | Verified live (device) |
| iOS Simulator | Metal | Verified live |
| iOS device | Metal | Verified live (iPad) |

**Without Vulkan**, on Android, wgpu-native picks its OpenGL ES backend
by itself, in the default build. Checked on two Android devices with Vulkan left
out ([#2144](https://github.com/belluikit/bellui/issues/2144)), not on a phone that
has none, and not on Linux. Its surfaces can't be copied from, so each frame is drawn
on a texture first (`Device.rootTex`), which `Capture` and backdrop blur read.

**With no usable GPU at all** the window stays blank, and two seconds later the
system tells the user why (`webgpu.OnNoGPU`): a dialog on Android, Windows and
macOS, and on Linux zenity, kdialog, xmessage or a desktop notification. iOS has
no such message, as each of its devices has Metal.

The GL fallback (`-tags gl`) supports the same desktop/mobile/web platforms as
before the migration.

## Build requirements

### Desktop (macOS, Linux, Windows)

The default build links the native `wgpu-native` library through cgo. **The
prebuilt libraries ship inside the `github.com/belluikit/webgpu` Go module** —
there is no system package to install; a normal `go build` downloads them with the
module.

Requirements:

- **cgo enabled** with a working C toolchain (clang or gcc; MinGW on Windows).
- A **clean cgo environment** for the link: build with empty `CGO_LDFLAGS` and
  `CGO_CFLAGS` (a host `-fuse-ld=lld` or stray flags can break the wgpu-native
  link). For example:

  ```sh
  CGO_LDFLAGS='' CGO_CFLAGS='' go build ./...
  ```

- A working GPU / driver at **run time** (Metal, a Vulkan ICD such as a real GPU
  or lavapipe, or D3D12). Building does not require a GPU.

On macOS, Go's link does not ask Apple's linker to drop native code nothing
calls, so a plain `go build` keeps about 3 MB of unused wgpu-native code.
`bellui build` and `bellui package` pass `-dead_strip` for you; with plain
`go build`, add it yourself:

```sh
go build -ldflags=-extldflags=-Wl,-dead_strip ./...
```

On Windows with llvm-mingw as the C compiler (the usual choice on Windows on
ARM), wgpu-native's unwinder makes the app import the toolchain's
`libunwind.dll`, which no Windows machine has. The app then doesn't start
anywhere llvm-mingw isn't on the PATH: "libunwind.dll was not found".
`bellui build`, `bellui package` and `bellui release` link the C runtime
statically on Windows, which takes the import out (#1723); FFmpeg and other
libraries linked by file path stay DLLs. With plain `go build`, add it
yourself:

```sh
CGO_LDFLAGS=-static go build ./...
```

A target that needs the deprecated GL backend (see
[The GL backend is deprecated](#the-gl-backend-is-deprecated)) builds it,
with no wgpu-native, by adding `-tags gl`:

```sh
go build -tags gl ./...
```

### Web (WebAssembly)

The browser provides WebGPU directly, so there is **no native library and no cgo**.
Build with `GOOS=js GOARCH=wasm`. The default produces the browser-WebGPU backend;
`-tags gl` produces the deprecated WebGL (`gl-js`) backend, for a browser without
WebGPU.

```sh
GOOS=js GOARCH=wasm go build -tags osusergo ./...   # WebGPU (default)
GOOS=js GOARCH=wasm go build -tags gl ./...          # WebGL (deprecated)
```

Notes:

- `osusergo` avoids the wasm `os/user` cgo dependency on the default build.
- The page must serve over a secure context and the browser must support WebGPU.
- The wasm loader HTML must set `window.wasm = result` **before** `go.run(...)`
  (the zero-copy JS bridge reads `globalThis.wasm.instance.exports.mem.buffer`;
  the stock `wasm_exec.js` does not set it).
- The painter's tests run on the browser's WebGPU too, under `wasmbrowsertest`.
  Its page does not set `window.wasm`, so `glue_wasm_test.go` does.

### Android

`wgpu-native` renders via **Vulkan** on the `ANativeWindow`; gomobile keeps
driving lifecycle and input but its EGL/GLES path is bypassed. Package with the
Bellui CLI:

```sh
bellui package -os android/arm64 --appID com.example.app --icon Icon.png
```

(This packages the default WebGPU build. `--tags gl` packages the deprecated
GLES one, for a device with no usable Vulkan.)

Gotchas:

- Set `ANDROID_HOME` / `ANDROID_NDK_HOME`, and use a clean `CGO_LDFLAGS` /
  `CGO_CFLAGS`.
- API&nbsp;30+ requires `resources.arsc` stored **and** 4-byte aligned, and a v2
  signature. The CLI handles both: its APK writer stores every entry uncompressed
  and 4-byte aligned, and `bellui package` then runs `zipalign` (when present)
  and re-signs with `apksigner` (v1+v2, debug key) from the Android build-tools;
  `bellui release` zipaligns and signs with your keystore (`apksigner` for an
  APK, `jarsigner` for a distribution bundle). Install the build-tools: without `apksigner`
  the package step only warns, and the APK will not install on API&nbsp;30+.

### iOS / iOS Simulator

`wgpu-native` renders via **Metal** on a `CAMetalLayer`; the gomobile GLKView/GLES
draw path is compiled out (it is the broken-on-simulator path, pre-rebrand tracker #195). The
simulator needs a simulator slice of `wgpu-native`, selected with the
**`iossimulator`** tag:

```sh
bellui package -os iossimulator --tags iossimulator
```

For a device build, omit `iossimulator`. (Adding `gl` to either builds the
deprecated GLES app.)

## Testing

The WebGPU painter has headless, GPU-backed readback tests under
`internal/painter/webgpu/` (gated by the default build; they skip automatically
when no WebGPU adapter is available):

```sh
CGO_LDFLAGS='' CGO_CFLAGS='' go test ./internal/painter/webgpu/...
```

CI runs every suite in **both** builds (see `.github/workflows/`):

- the **default build** first, WebGPU on Metal (macOS), Vulkan/lavapipe (Linux)
  and D3D12 (Windows). It holds the coverage gate, and
  `BELLUI_REQUIRE_WEBGPU=1` makes a test that finds no adapter fail rather
  than skip;
- then the **GL fallback** (`-tags gl`), to keep it working.

`.github/scripts/painter-linked` checks that each run links the painter it is
meant to. The x/ modules' tests run with `-tags gl`.

## Visual baselines

`internal/painter/webgpu/baseline_test.go` renders a fixed multi-primitive scene
offscreen and compares it pixel-for-pixel (within a small tolerance for GPU
anti-aliasing differences) against a committed golden image in `testdata/`. It
runs on the WebGPU CI legs and guards against shader/pipeline regressions across
Metal, Vulkan and D3D12. Regenerate the golden with:

```sh
CGO_LDFLAGS='' CGO_CFLAGS='' BELLUI_WEBGPU_UPDATE_BASELINE=1 \
  go test ./internal/painter/webgpu/ -run TestVisualBaseline
```
