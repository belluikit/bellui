# Changelog

> **Note on naming.** This project was renamed to **Bellui**
> (`github.com/belluikit/bellui`) in July 2026. Entries below predate the rename
> and are left verbatim — they refer to the toolkit by its former names (`fyne`,
> `github.com/trendvidia/fyne`, `fyne.io/fyne`) and to files and flags by the
> identifiers actually in use at the time (e.g. `FyneApp.toml`, `fyneDo`).
> Rewriting them would falsify the record.

This file lists the main changes with each version of the Fyne tools project.
More detailed release notes can be found on the [releases page](https://github.com/fyne-io/tools/releases).

## Unreleased

Entries for the next release are files in [`changelog.d/`](changelog.d/README.md),
one per change, so that open pull requests do not conflict here. Run
`go run ./hack/changelog preview -C cmd/bellui` to see them assembled; the release folds them
into a section below.

## v2.0.0-rc.2 — 2027-01-02

Cut with toolkit v2.0.0-rc.2, and built against it. The Android code that the command
puts into an app is this release's, so package an Android app again with it. It has the
fixes for the status bar's icons
([#2366](https://github.com/belluikit/bellui/issues/2366)), for web views
([#2279](https://github.com/belluikit/bellui/issues/2279),
[#2280](https://github.com/belluikit/bellui/issues/2280)) and for phones without a
graphics driver ([#2144](https://github.com/belluikit/bellui/issues/2144)).

## v2.0.0-rc.1 — 2026-12-31

Cut with toolkit v2.0.0-rc.1, and built against it. The command has its own v2
path now, and builds both v1 and v2 apps.

### Added

* **The command builds bellui v2 apps**
  ([#2151](https://github.com/belluikit/bellui/issues/2151)). An app that
  requires `github.com/belluikit/bellui/v2` used to build with an error in the
  log and without its ID, version, build number and icon. Packaging it for a
  phone failed, because the command did not find the mobile driver in it.
  `build`, `package`, `release`, `bundle`, `env` and `version` now follow the
  bellui named in the app's `go.mod`. `init` in a directory with no `go.mod`
  starts a v2 app.

### Changed

* **The command is on v2**, as `github.com/belluikit/bellui/cmd/bellui/v2`
  ([#2127](https://github.com/belluikit/bellui/issues/2127)). Install it with
  `go install github.com/belluikit/bellui/cmd/bellui/v2@latest`. The line without
  `/v2` keeps installing the newest v1 command. Both build v1 apps, and `init` in
  a directory with no `go.mod` now starts a v2 app.

## v1.20.0 — 2026-12-26

Cut with toolkit v1.20.0. An Android release build shrinks its Java with R8,
since Google Play limits apps with more than 10 MB of unshrunk DEX from
15 February 2027. `bellui
release` for Windows keeps the certificate's password off signtool's command
line, and a macOS bundle carries its permission texts in each language. Built
against bellui v1.20.0.

### Added

* **A macOS app shows its permission reasons in the user's language**
  ([#2049](https://github.com/belluikit/bellui/issues/2049)).
  `bellui package -os darwin` now writes `ios_localized_usage_descriptions`
  into the bundle, as `-os ios` does. The macOS bundle took only
  `ios_usage_descriptions`, one language for everyone.

### Changed

* **An Android release build shrinks its Java with R8**
  ([#2099](https://github.com/belluikit/bellui/issues/2099)). From 2027-02-15,
  Google Play limits apps with more than 10 MB of DEX that isn't shrunk,
  optimized and renamed. `bellui package --release` and `bellui release` now
  run R8 over the app's `android/*.java`, its `android/libs` and bellui's
  activity, where they used to dex everything with d8. DaySong's DEX went from
  20.7 MB to 5.1 MB. The app's own Java, bellui's activity, what each library's
  rules keep and what the manifest and resources name are kept by name. Rules
  of the app's own go in `android/proguard-rules.pro`. R8 needs `java` on
  `PATH`. The mapping file is left beside the package as `<name>.mapping.txt`,
  and a `.aab` carries it for Play. Debug builds still use d8.
* **`bellui release` for Windows keeps the certificate's password off
  signtool's command line** ([#1860](https://github.com/belluikit/bellui/issues/1860)).
  Other programs of the same user, and logs that record started programs,
  could read it there. If the password or a file's path has a character that
  signtool cannot read another way, signing works as before and prints a
  warning.

## v1.19.0 — 2026-12-24

Cut with toolkit v1.19.0. No changes of its own. Built against bellui
v1.19.0.

## v1.18.0 — 2026-12-21

### Security

* **Linux web views bundle Chromium 158**
  ([#1986](https://github.com/belluikit/bellui/issues/1986)). `bellui package`
  now lays out CEF 158.0.7 (Chromium 158.0.8127.108) beside a Linux app,
  replacing CEF 156, which had fallen three major versions behind Chrome
  stable. It is one major behind now: CEF has published no stable 159 build.
  The payload comes from gocef-libs v0.4.1, and its checksums are verified as
  before. Its helper runs on x86_64 CPUs without AVX2 again: the CEF 156
  payload's needed x86-64-v3, so a Linux web view aborted on pre-Haswell
  machines ([gocef-libs#7](https://github.com/belluikit/gocef-libs/issues/7)).

### Added

* **iOS permission prompts in the phone's language**
  ([#2048](https://github.com/belluikit/bellui/issues/2048)). `manifest.pxf`
  takes `details.ios_localized_usage_descriptions`: the usage descriptions in
  other languages, a block per language tag. `bellui package -os ios` writes
  each as `<lang>.lproj/InfoPlist.strings` in the app, so a German phone shows
  the app's German reason under Apple's German buttons, where it showed the
  Info.plist text in one language. A key the Info.plist lacks, a language that
  is not a tag, or two languages differing only in case stop packaging. The
  macOS bundle does not take the translations yet
  ([#2049](https://github.com/belluikit/bellui/issues/2049)).

### Fixed

* **Android packaging refuses a library that lacks the activity's natives**
  ([#1992](https://github.com/belluikit/bellui/issues/1992)). On Android,
  `bellui package` refuses an app whose bellui library lacks a function the
  command's activity calls, and names the functions and the library version
  to move to. An app built with this command on an older library (such as
  cmd/bellui v1.17.1 on bellui v1.17.0) would otherwise fail when Android
  calls into it: onTrimMemory runs each time the app leaves the screen on
  Android 14. Functions of packages an app may leave out (sign-in, web views)
  aren't required. The activity also catches a missing `trimMemory` instead of
  crashing, for an APK made another way.

## v1.17.1 — 2026-12-14

### Fixed

* **An Android app hears `onTrimMemory`**
  ([#1980](https://github.com/belluikit/bellui/issues/1980)). The activity the
  command builds into every APK passes Android's memory-pressure levels to the
  app, which gives Go's memory back once it is in the cached list or short of
  memory. A test now fails when the activity's Java changes and the compiled
  activity isn't regenerated.

## v1.17.0 — 2026-12-13

Cut with toolkit v1.17.0. Release builds for iOS are smaller, because they no
longer carry the app's symbol table. Built against bellui v1.17.0.

### Fixed

* **`bellui package --release` and `bellui release` strip iOS binaries**
  The app's symbol table no longer ships, as on Android since #895. A real
  app's executable gets about 9% smaller. A panic's stack trace still names its
  functions (#1958)

## v1.16.0 — 2026-12-10

Cut with toolkit v1.16.0. No changes of its own. Built against bellui
v1.16.0.

## v1.15.0 — 2026-12-08

Cut with toolkit v1.15.0. `bellui install` now reports a failed mobile
build instead of claiming success, works on Windows for any app name, and
refuses app names and IDs that cannot name a file.

### Fixed

* **bellui CLI: `install` reports a failed mobile build, and Windows installs
  work for any app name**
  ([#1821](https://github.com/belluikit/bellui/issues/1821)).
  - `bellui install --target android|ios|iossimulator` returns the build's
    error. It reported success with nothing installed. Android always
    rebuilds, instead of installing an APK left from an earlier build.
  - On Windows, the steps `install` runs as administrator no longer go
    through `cmd`. An app name with a `'` ("Bob's App") failed the
    install, and a `%VAR%` in a name was expanded. The steps now wait for
    the elevated copy to finish and report its error.
  - `package`, `release` and `install` refuse an app name or ID that
    cannot name a file (a `/`, a `\`, `..`, a control character), an app
    ID with characters outside letters, digits, `.`, `-` and `_`, and on
    Linux and BSD a `$` or backtick in what the generated Makefile
    expands.

## v1.14.0 — 2026-12-08

Cut with toolkit v1.14.0. Android apps get the message-channel JS bridge
that the toolkit's web view now requires, so rebuild apps that embed a web
view with this command. Android apps can also sign in with Apple and return
from sign-in to an https URL, and a link back into a running app no longer
re-creates it.

### Security

* **Android apps get a web-view JS bridge that can't be reached under another
  origin** ([GHSA-gc7q-cwxp-c96h](https://github.com/belluikit/bellui/security/advisories/GHSA-gc7q-cwxp-c96h)). The Java support
  embedded in every Android app no longer adds a JavaScript interface, which
  every frame could call claiming any origin; the bridge runs over a WebView
  message channel instead. The toolkit's web view refuses to start a bridge in
  an app packaged by an older `bellui` command, so rebuild apps that embed
  a web view with this one.

### Added

* **Android apps can sign in with an https redirect**
  ([#1792](https://github.com/belluikit/bellui/issues/1792)). The embedded
  Android support opens Chrome's Auth Tab for an `auth.Authenticate` whose
  `RedirectURI` is https. The generated manifest gains a `<queries>` block,
  so the app can find the default browser and check that it has an Auth Tab.

### Changed

* **Android apps built with this release can sign in with Apple**
  ([#1776](https://github.com/belluikit/bellui/issues/1776)). The embedded
  Android support (`GoNativeActivity`) opens Apple's sign-in page in a Custom
  Tab for `auth.Authenticate` and takes the answer when the return page sends
  it back to the app. An app built with an older `bellui` reports that it must
  be rebuilt.

### Fixed

* **A link back into a running Android app no longer re-creates it**
  ([#1786](https://github.com/belluikit/bellui/issues/1786)). Chrome hands a
  link from a Custom Tab back to the app with `FLAG_ACTIVITY_CLEAR_TOP`. The
  generated manifest gave `GoNativeActivity` the default launch mode, so
  Android destroyed the running activity and created a new one: the window and
  its surfaces were rebuilt, and `OnStarted` fired again. The manifest now
  declares `android:launchMode="singleTop"`, so the running activity gets the
  link through `onNewIntent`. The embedded Android support also stops
  handing a re-created activity's last link, or notification action, to the
  app a second time. Rebuild the app with this release's `bellui` command.

## v1.13.0 — 2026-12-06

Cut with toolkit v1.13.0. Two Windows fixes: apps built with llvm-mingw
start on machines without it, and `bellui release` works when `--name`
differs from the module's name.

### Fixed

* **`bellui release -os windows --name X` works when the module has another
  name** ([#1770](https://github.com/belluikit/bellui/issues/1770)). Packaging
  renamed the executable to `X.exe`, but the `.appx` step still copied it by
  its old name and failed with "copying … into the package". The `.appx` now
  holds `X.exe`, and its manifest names it. A failed rename is now an error.
  Before, it was silently ignored.
* **A Windows app built with llvm-mingw starts on machines without it**
  ([#1723](https://github.com/belluikit/bellui/issues/1723)). With llvm-mingw
  as the C compiler, the usual one on Windows on ARM, an app with the default
  WebGPU painter imported the toolchain's `libunwind.dll`. Nothing shipped
  that DLL, so the packaged `.exe` or `.appx` stopped at launch with
  "libunwind.dll was not found" on any machine without llvm-mingw; amd64
  builds with llvm-mingw too. `bellui build`, `package` and `release` now link
  the C runtime statically on Windows (`-static`), which takes the import
  out. FFmpeg's libraries, which x/mmedia links by file path, stay DLLs and
  are still bundled. A plain `go build` is unchanged; `docs/webgpu.md` gives
  the flag to add.

## v1.12.0 — 2026-12-05

Cut with toolkit v1.12.0. No changes of its own. Built against bellui
v1.12.0.

## v1.11.1 — 2026-12-05

Cut with toolkit v1.11.1. No changes of its own. Built against bellui
v1.11.1.

## v1.11.0 — 2026-12-05

Cut with toolkit v1.11.0. No changes of its own. Built against bellui
v1.11.0.

## v1.10.0 — 2026-12-05

Cut with toolkit v1.10.0. `bellui release` makes a signed Android `.apk`,
refuses an iOS icon that App Store Connect would refuse before it builds, and
makes a Windows `.appx` that installs and starts. Built against bellui
v1.10.0.

### Added

* **`bellui release -os android --android-format apk` makes a signed release
  `.apk`** ([#738](https://github.com/belluikit/bellui/issues/738)), for
  sideloading, F-Droid or enterprise distribution. It is zipaligned (native
  libraries on a 16 KB boundary) and signed by apksigner with the key
  `--key-name` names from `--keystore`. Before, `bellui release -os android`
  could only make a Google Play `.aab`, which is still the default
  (`--android-format aab`). A bundle is no longer zipaligned: bundletool aligns
  the APKs it makes from it.

### Fixed

* **An iOS store build no longer fails at upload because of its icon**
  ([#1725](https://github.com/belluikit/bellui/issues/1725)). App Store
  Connect refuses an app icon with an alpha channel (error 90717), and it
  used to say so only after the whole build. `bellui release -os ios` now
  refuses such an `Icon.png` before it builds anything, and names it. Give an
  icon without alpha, on the background it should show. An app without an
  icon of its own uploads: bellui's default icon is drawn onto black for iOS.
  Other builds keep the app's icon as it is and say that a store build will
  refuse it. Other platforms keep the icon's transparency.
* **`bellui release -os windows` makes an `.appx` that installs and starts**
  ([#1662](https://github.com/belluikit/bellui/issues/1662)). The package
  carried no executable and declared no application, so there was nothing to
  start. It now holds the app's `.exe` and the DLLs `bellui package` put beside
  it, and its manifest is a Windows 10 one: a full-trust desktop app with
  Start menu logos drawn from the icon, built for the architecture of the
  `.exe`, that opens the `file_associations` and `url_schemes` in
  `manifest.pxf`. An app ID that cannot name a Windows package is refused
  before the build.

## v1.9.0 — 2026-12-02

Cut with toolkit v1.9.0. Packaging names the file associations it leaves out
of a platform. Built against bellui v1.9.0.

### Fixed

* **Packaging says which file associations it leaves out**
  ([#1661](https://github.com/belluikit/bellui/issues/1661)). Linux, BSD,
  Android and iOS route files by MIME type, so an association in `manifest.pxf`
  with extensions and no `mime_type` was left out of those packages without a
  word. It still is, and packaging now names it. An app with its own
  `AndroidManifest.xml`, or with `CFBundleDocumentTypes` in its `ios/Info.plist`,
  is not warned for that platform.

## v1.8.0 — 2026-11-30

Cut with toolkit v1.8.0. A Linux app can list the web engine languages it
ships, and two such apps no longer share one copy of the engine. Built against
bellui v1.8.0.

### Added

* **A Linux app can ship only the web engine languages it needs**
  ([#151](https://github.com/belluikit/bellui/issues/151)). List them in
  `manifest.pxf` as `cef_locales` under `linux_and_bsd`, by Chromium's names
  (`["de", "pt-BR"]`). The full set is about 50 MB installed (8 MB of the
  compressed archive), and it still ships when there is no list. en-US always
  ships. A user of a language left out gets the engine's own text in English,
  and web pages see en-US as their language. A name the engine has no pack for
  stops the packaging with the list of names.

### Fixed

* **An Android app built with accessibility no longer crashes at start on a
  phone whose accessibility is off**
  ([#1653](https://github.com/belluikit/bellui/issues/1653)). The first
  snapshot sent the screen reader an event at every start. Android throws for
  an event while no service is on ("Accessibility off"), so the app closed
  before it showed. The activity now sends events only while accessibility is
  on.
* **Two Linux apps that bundle the web engine no longer share one copy of it
  when installed** ([#151](https://github.com/belluikit/bellui/issues/151)).
  `make install` put every such app's CEF payload in the same `bin/cef`, so a
  second app overwrote the first one's and uninstalling either removed both.
  Each app now installs its binary and payload in `lib/<AppID>`, with a link
  to the binary in `bin`, and uninstalls only its own. An install made by an
  earlier package leaves its `bin/cef` behind: remove it once no app
  installed before this release uses it.
* **`bellui package` bundles FFmpeg again when the app replaces goffmpeg-libs
  with a local directory**
  ([#1167](https://github.com/belluikit/bellui/issues/1167)). Such an app was
  packaged with no FFmpeg libraries and no error, and then failed to load. The
  libraries now come from the local directory, the way a versioned module's
  come from the module cache. This is how an unreleased goffmpeg build is
  tested on a phone.

## v1.7.0 — 2026-11-29

Cut with toolkit v1.7.0. iOS push notifications: the `aps-environment`
entitlement follows the build kind, and simulator builds keep their
entitlements. Built against bellui v1.7.0.

### Added

* **`aps-environment` follows the build kind**
  ([#1517](https://github.com/belluikit/bellui/issues/1517)). Write
  `$(APS_ENVIRONMENT)` in `ios/Entitlements.plist` and `bellui package`
  signs in `development`, `bellui release` `production`. `bellui release`
  refuses any other literal value, since a store build with development push
  gets sandbox tokens that production pushes never reach.

### Fixed

* **iOS simulator builds keep their entitlements**
  ([#1517](https://github.com/belluikit/bellui/issues/1517)). A
  `-os iossimulator` package was re-signed ad hoc, which dropped every
  entitlement, so registering for push failed with "no valid
  aps-environment entitlement string". The entitlements are now linked into
  the binary's `__TEXT,__entitlements` section, where the simulator reads
  them, as Xcode does.

## v1.6.0 — 2026-11-26

Cut with toolkit v1.6.0. No changes of its own. Built against bellui
v1.6.0.

## v1.5.1 — 2026-11-26

Cut with toolkit v1.5.1. No changes of its own. Built against bellui
v1.5.1.

## v1.5.0 — 2026-11-25

Cut with toolkit v1.5.0. No changes of its own. Built against bellui
v1.5.0. From this release the command is tagged with every toolkit
release, so `go install github.com/belluikit/bellui/cmd/bellui@<version>`
works for each one
([#1464](https://github.com/belluikit/bellui/issues/1464)). There is no
v1.4.0 of the command.

## v1.3.0 — 2026-11-24

Cut with toolkit v1.3.0. `bellui install --help` describes `--app-id` for
the targets `install` takes. Built against bellui v1.3.0.

### Fixed

* **`bellui install --help` describes `--app-id` for the targets it takes**
  ([#1390](https://github.com/belluikit/bellui/issues/1390)). `install`
  shared `package`'s text, which says the id is in reversed domain notation
  for android, darwin and windows targets, but `install` takes neither darwin
  nor windows. Its help now names android and iossimulator for the reversed
  domain id, and ios for a provisioning profile. `init`'s help says the id is
  written to `manifest.pxf` and made from the module path when not given.
  `package` and `release` are unchanged.

## v1.3.0-rc.5 — 2026-11-23

Cut with toolkit v1.3.0-rc.5. `--help` names the targets each command
really takes, and `bellui translate` creates a missing catalog folder.
Built against bellui v1.3.0-rc.5.

### Fixed

* **`--help` lists the targets each command takes**
  ([#1369](https://github.com/belluikit/bellui/issues/1369)). The
  `--target`/`--os` help was one list shared by `build`, `package`,
  `release` and `install`, and it was right for none of them: `package` and
  `release` take `web`, `wasm` and `iossimulator`, which it left out, and
  `install` takes only a device (`android…`, `ios`, `iossimulator`) and
  refuses the desktop targets it named. Each command's help now names its
  own. `build` names the bellui targets and says it passes any other GOOS to
  Go.
* **`bellui translate` creates the catalog's folder when it is missing**
  ([#1368](https://github.com/belluikit/bellui/issues/1368)). In an app with
  no `translations/` folder, `bellui translate translations/en.pxf` failed
  with an error naming a temporary file (`translations/en.pxf-1146338075`).
  It now creates the folder, as `bellui init` does, and an error that
  remains names the catalog. The catalog is also written readable by
  everyone (`0644`), or with the mode of the file it replaces, where it used
  to come out owner-only (`0600`).

## v1.3.0-rc.4 — 2026-11-21

Cut with toolkit v1.3.0-rc.4, so that the command and the toolkit keep one
version. The command itself has no changes since v1.3.0-rc.3. Built against
bellui v1.3.0-rc.4.

## v1.3.0-rc.3 — 2026-11-21

Cut with toolkit v1.3.0-rc.3. `bellui serve --https` and `--tunnel` let a
phone open a served WebGPU app, which browsers allow only on a secure page,
and the page served over plain http now says that is why WebGPU is missing.
Linux web views bundle Chromium 156, an iOS release signs when two
certificates share a name, and Android packages compress their text assets.
Built against bellui v1.3.0-rc.3.

### Security

* **Linux web views bundle Chromium 156**
  ([#1112](https://github.com/belluikit/bellui/issues/1112)). `bellui package`
  now lays out CEF 156.0.30 (Chromium 156.0.8078.96) beside a Linux app,
  replacing CEF 154, which had fallen three major versions behind Chrome
  stable. It is one major behind now: CEF has published no stable 157 build.
  The payload comes from gocef-libs v0.3.0, and its checksums are verified as
  before.

### Added

* **`bellui serve` can give a phone a secure page**
  ([#1359](https://github.com/belluikit/bellui/issues/1359)). Browsers offer
  WebGPU only over https or at `localhost`, so a served app could not start on
  another device. `--https` serves with a self-signed certificate made for
  this machine's addresses, and prints each network address and the
  certificate's SHA-256 fingerprint. The browser warns once per run before
  opening the page. `--tunnel` also opens a Cloudflare quick tunnel and prints
  its public `trycloudflare.com` address, whose certificate browsers trust. It
  needs `cloudflared` on the PATH and no Cloudflare account, and anyone with
  the address can open the app while `serve` runs. `serve` now stops on
  SIGTERM as well as Ctrl-C, and takes the tunnel down with it.

### Fixed

* **A web app opened over plain http says why WebGPU is missing**
  ([#1358](https://github.com/belluikit/bellui/issues/1358)). Browsers offer
  WebGPU only to a secure page: https, or `localhost`. So an app from
  `bellui serve` opened at a network address, such as from a phone on the
  LAN, said "This browser does not support WebGPU" in every browser, and
  advised trying another one. Its page now says "WebGPU needs a secure page:
  open this app over https, or at localhost on this computer." A browser
  that really lacks WebGPU gets the old message.
* **Text assets in an Android package are compressed**
  ([#1285](https://github.com/belluikit/bellui/issues/1285)). `bellui package`
  stored every file of `assets/` uncompressed, so DaySong's 4.4 MB
  `THIRD_PARTY_NOTICES.txt` added 4.4 MB to its APK. Assets are now deflated
  (391 KB for that file), except the media and image types the Android Gradle
  plugin also leaves stored (`.png`, `.jpg`, `.webp`, `.mp3`, `.ogg`, `.mp4`
  and the rest of its default list, plus `.tflite`), so `AssetManager.openFd`
  still works on those. A deflated asset reads through `AssetManager.open` and
  `AAsset_read` as before; only `openFd` refuses it. Library assets from
  `android/libs` follow the same rule. Native libraries, `classes.dex`,
  `resources.arsc` and `res/` are stored as before.
* **An iOS release signs when two certificates share a name**
  ([#1249](https://github.com/belluikit/bellui/issues/1249)). Apple allows
  several "Apple Distribution" certificates, and they all have the same name,
  so `bellui release -os ios` failed with `codesign`'s "ambiguous" error. With
  `-profile`, the release now signs with the one identity in the keychain that
  the provisioning profile allows, and says which. `-certificate` also takes a
  certificate's SHA-1, for `bellui package` as well as a release.

## v1.3.0-rc.2 — 2026-11-14

Cut with toolkit v1.3.0-rc.2. Android and iOS packages now carry the FFmpeg
libraries an x/mmedia app loads, and desktop packages their shared libraries.
On iOS, a plain static library in `ios/Frameworks/` is linked, which is how to
link Swift code with Go 1.27.4 (whose check refuses swiftc's objects in a
`#cgo LDFLAGS` directory), and every app ships a privacy manifest. On Android,
apps can ship their own resources and remove an element a library's manifest
brings, Google Play accepts the uploads again with Back working on Android 16,
and packages need Android 6 unless `--android-min-sdk` says otherwise. The
command needs Go 1.26.2 or newer to build. Built against bellui v1.3.0-rc.2.

### Added

* **`bellui package -os ios` links a plain static library from
  `ios/Frameworks/`** ([#1240](https://github.com/belluikit/bellui/issues/1240)).
  A `*.a` there, such as Swift built with `swiftc -emit-library -static`, is
  linked into each architecture it holds, with no xcframework needed. It is
  the way to link Swift code with Go 1.27.4 and Xcode 27.2, where a `#cgo
  LDFLAGS: -L` naming the library fails with `disallowed LTO section
  __LLVM,__swift_modhash`. Anything else in `ios/Frameworks/` other than dot
  files is now an error; before, it was skipped without a word.
* **Android: an app can remove an element a library's manifest brings, with
  `tools:node="remove"`** ([#1168](https://github.com/belluikit/bellui/issues/1168)).
  An element in the app's own `AndroidManifest.xml` marked that way keeps
  every `android/libs` library's element of the same name and
  `android:name` out of the package, as Gradle's manifest merger does, and
  is left out itself. For example, an app with the ads SDK that does not ask
  for tracking removes `com.google.android.gms.permission.AD_ID`. Before,
  the mark was dropped and the line declared the very permission it meant
  to remove, with or without a library. Other `tools:` attributes are still
  dropped.
* **Android and iOS packages carry the FFmpeg libraries their app loads**
  ([#1122](https://github.com/belluikit/bellui/issues/1122)). Built against
  x/mmedia with goffmpeg v0.8.0 or later, an app packaged by `bellui package
  -os android` stopped at launch (`dlopen failed: library
  "libavformat-goffmpeg.so" not found`), and one for `-os ios` stopped in dyld.
  An APK now carries the libraries in each ABI's `lib/<abi>/`, stored and
  16 KB-aligned like the app's own library, and so do the APKs bundletool
  generates from a `bellui release` bundle. An iOS app embeds them in
  `Frameworks/`, signed with the app, and its binary finds them through
  `@executable_path/Frameworks`. With `-tags goffmpeg_novideo` only the audio
  set goes in. An AAR in `android/libs` or a framework in `ios/Frameworks` of
  the same name is an error.
* **Desktop packages carry the shared libraries their app loads, such as FFmpeg's**
  ([#1101](https://github.com/belluikit/bellui/issues/1101)). With goffmpeg
  v0.8.0 and later, an app links FFmpeg as shared libraries and wouldn't start
  without them. `bellui package` now copies the ones the executable imports
  from goffmpeg-libs into the package: `Contents/Frameworks` in a macOS app,
  `lib/<app id>/` in a Linux package (which its Makefile installs), and beside
  the `.exe` on Windows. The executable is pointed at them, and the rpath into
  the build machine's module cache is removed. `bellui release` signs the
  macOS libraries with the app's certificate and puts the Windows DLLs in the
  MSIX. Android and iOS packages carry them too, from
  [#1122](https://github.com/belluikit/bellui/issues/1122).
* **Android: an app can ship its own resources in `android/res/`**
  ([#928](https://github.com/belluikit/bellui/issues/928)). `bellui package`
  compiled only the resources of the libraries in `android/libs/` and the icon
  it writes itself, so an app's manifest could not point at a resource of its
  own. Android 12's `android:dataExtractionRules="@xml/…"`, which blocks a
  device-to-device transfer of app data, is one that needs it. `android/res/`
  is laid out like a Gradle module's `res/`. It is linked after the libraries'
  resources and the generated icon, so the app's resource wins a name clash.
  An app with `android/res/` now goes through aapt2 like an app with an AAR;
  without one, packaging is unchanged.

### Changed

* **Android packages now need Android 6 (API 23) unless `--android-min-sdk` says otherwise**
  ([#1086](https://github.com/belluikit/bellui/issues/1086)). Packages used to
  say Android 5 (API 21) from a fixed constant, and nothing could raise it, so
  apps shipping libraries that need Android 6, such as Google Play Billing 9,
  installed on phones those libraries don't support. `bellui package` and
  `bellui release` take `--android-min-sdk N` (21 or more); the manifest,
  `aapt2 link`, `d8` and the NDK build all use it, so the native code never
  needs a newer Android than the manifest promises.
* **The `bellui` command now needs Go 1.26.2 or newer to build**
  ([#948](https://github.com/belluikit/bellui/pull/948)), because its PXF
  library, `trendvidia/protowire-go`, moves to v1.16.0.

### Fixed

* **iOS apps built with the iOS 27 SDK launch on iOS 27**
  ([#1117](https://github.com/belluikit/bellui/issues/1117)). The generated
  Info.plist now declares the scene life cycle (`UIApplicationSceneManifest`),
  which iOS 27 requires of apps built with its SDK. It needs the app to use a
  bellui with the scene delegate; for an app on an older bellui, `bellui
  package` writes no scene manifest and warns, because one naming a missing
  delegate leaves the app black on every iOS. An `ios/Info.plist` fragment can
  no longer set `UIApplicationSceneManifest`.
* **The Android store bundle asks for 16 KB alignment of its native libraries**
  ([#1115](https://github.com/belluikit/bellui/issues/1115)). The `.aab`
  that `bellui release -os android` writes had an empty bundle config, so the
  alignment of the uncompressed libraries in the APKs the store generates was
  left to the store's bundletool default. Devices with 16 KB memory pages
  need 16 KB. The bundle now sets `PAGE_ALIGNMENT_16K`, which
  `bundletool dump config` shows.
* **`--app-build` and `--app-version` now reach an Android app that ships its own `AndroidManifest.xml`**
  ([#1114](https://github.com/belluikit/bellui/issues/1114)). When that
  manifest set `android:versionCode` or `android:versionName`, the package
  kept those numbers and ignored the flags (and `manifest.pxf`) without a
  word, so every Google Play upload after the first was refused for reusing a
  version code. The given numbers now replace the manifest's, with a warning
  when they differ. A version that was not given anywhere still leaves the
  manifest's own value in place.
* **Android apps can be uploaded to Google Play again, and Back still works on Android 16**
  ([#935](https://github.com/belluikit/bellui/issues/935)). Play refuses an
  app or update that targets less than API 36, and `bellui package` targeted
  35 for release builds and 34 for debug builds. Both now target 36, and the
  manifest is built against the android-36 resource table. At 36, Android 16
  stops sending Back the way bellui received it, so Back would have left the
  app instead of closing a dialog, a pop-up or the keyboard. The app's
  activity now receives Back through `OnBackInvokedCallback` as well, and
  older Android keeps the old path.
* **iOS: every app now ships a privacy manifest, so App Store Connect accepts
  the upload** ([#932](https://github.com/belluikit/bellui/issues/932)). Since
  May 2024 App Store Connect refuses an app that calls a "required reason" API
  without saying why in a `PrivacyInfo.xcprivacy` (ITMS-91053). Every Go
  program calls two of them, file timestamps (`stat`) and system boot time
  (`mach_absolute_time`), and `bellui package` wrote no manifest, so no bellui
  app could be uploaded. The packaged app now carries one declaring those two,
  for files in the app's own container (`C617.1`) and for measuring elapsed
  time (`35F9.1`). An app adds its own declarations in
  `ios/PrivacyInfo.xcprivacy`: its API reasons are merged with the toolkit's
  per category, and tracking and collected data, which the toolkit never
  declares, are taken from it as written.
* **Android: manifest attributes are no longer silently ignored because of
  their order** ([#930](https://github.com/belluikit/bellui/issues/930)).
  Android reads an element's attributes in ascending resource-ID order and
  misses any that come after one with a higher ID. `bellui package` sorted
  them by value type instead, so an `activity-alias` with `exported`,
  `targetActivity` and `permission` failed to install on Android 12+ with
  "requires that an explicit value for android:exported be defined", although
  the attribute was in the APK. Attributes are now written in resource-ID
  order, as aapt writes them. The fix applies to every element, the generated
  manifest's own included.
* **Android: an app with its own AndroidManifest.xml and adaptive icon layers shows its icon**
  ([#920](https://github.com/belluikit/bellui/issues/920)). `bellui package`
  wrote the adaptive icon (`Icon-foreground.png` and the other layers) but did
  not name it in an app's own manifest, so the launcher showed Android's
  default icon unless the app added `android:icon` itself. It now adds
  `android:icon="@mipmap/ic_launcher"` and
  `android:roundIcon="@mipmap/ic_launcher_round"`, keeping either one the
  manifest already sets, as it already did for a plain `Icon.png`. The adaptive
  icon also gets a plain PNG for Android 5.0 to 7.1 (API 21–25), which cannot
  read the adaptive form: `Icon.png` when the app has one, else the foreground
  layer.
* **Android: an app with an adaptive icon packaged on Windows finds its icon**
  ([#920](https://github.com/belluikit/bellui/issues/920)). On Windows,
  `bellui package` stored the adaptive icon's files in the APK under names
  with backslashes (`res/mipmap-anydpi-v26\ic_launcher.xml`), which Android
  does not read as folders, so the icon the manifest named was missing. They
  now use forward slashes, as the build with Android libraries already did.
* **`bellui package --release` strips the Android library**
  ([#895](https://github.com/belluikit/bellui/issues/895)). Release builds kept
  their symbol tables, which were over a tenth of the library: a real app's went
  from 94.3 MB to 81.6 MB. Stack traces from a panic still name their functions.
* **Android apps no longer keep a second copy of their native library**
  ([#889](https://github.com/belluikit/bellui/issues/889)). The generated
  manifest now sets `android:extractNativeLibs="false"`. The library was
  already stored uncompressed and 16 KB aligned, so Android runs it from the
  APK, but without the attribute it also unpacked a copy at install. On a
  Pixel 9a a probe app went from 90,299 KiB installed to 53,247 KiB. An app
  with its own `AndroidManifest.xml` that leaves the attribute out gets a
  warning. A bundled library that needs its `.so` as a file on disk needs the
  attribute set to `"true"` (see the README).
* **Android: plugging in a hardware keyboard no longer restarts the app's activity**
  ([#793](https://github.com/belluikit/bellui/issues/793)). The manifest
  `bellui package` writes declared `keyboardHidden` but not `keyboard` in
  `configChanges`, and attaching a USB or Bluetooth keyboard changes both, so
  Android relaunched the activity. Both are declared now, and the change
  reaches the app in place, like a rotation.

## v1.3.0-rc.1 — 2026-10-27

A release candidate of the command, cut with toolkit v1.3.0-rc.1 so that apps
can be packaged against it; it takes the toolkit's version number from here on.
iOS apps can now declare Info.plist keys (such as background audio),
entitlements and frameworks, and Android apps can bundle jars and AARs.
`bellui translate` writes PXF catalogs, which only toolkit v1.3.0-rc.1 and
later read. The rest is fixes, most of them to Android and iOS packaging and
signing, several on Windows. Built against bellui v1.3.0-rc.1.

### Added

* **iOS apps can declare Info.plist values, entitlements and frameworks the
  manifest has no field for**
  ([#672](https://github.com/belluikit/bellui/issues/672)). `bellui package
  -os ios` merges `ios/Info.plist` into the generated Info.plist (any value
  type, so `UIBackgroundModes = [audio]` works) and `ios/Entitlements.plist`
  into the signing entitlements (HealthKit and others), and links each
  `ios/Frameworks/*.xcframework` or `*.framework` slice for the build's
  architecture, embedding and signing dynamic ones. A key that the manifest
  owns or also produces is an error rather than silently overridden. Swift
  ships as an xcframework built in Xcode; the packager does not compile it.
* **Android apps can bundle library dependencies: jars and AARs in
  `android/libs`** ([#672](https://github.com/belluikit/bellui/issues/672)).
  `bellui package -os android` dexes `android/libs/*.jar`, and for each
  `android/libs/*.aar` also packages its native libraries, assets and
  resources (with an `R` class per library) and merges its manifest's
  permissions, features, queries and application components into the app's.
  AndroidX and Play Services libraries can now be used from `android/*.java`.
  There is no Maven resolution: the directory must hold the library's whole
  dependency closure. See `cmd/bellui/README.md` for the merge's limits.

### Changed

* **`bellui translate` writes PXF catalogs**
  ([#522](https://github.com/belluikit/bellui/issues/522)). The translations
  file is a `.pxf` catalog, the format the toolkit reads, such as
  `translations/en.pxf`; a `.json` file is refused, since the toolkit no longer
  reads JSON catalogs. Extracted messages are written with `{Name}`
  placeholders, also for source strings that use the Go template form
  `{{.Name}}`; the message ID is kept as the source wrote it. `bellui init`
  creates `translations/en.pxf`, and the `main.go` it writes embeds
  `translations/*.pxf`. The toolkit reads PXF catalogs from the first release after bellui v1.2.0;
  against v1.2.0 and earlier, `lang.AddTranslationsFS` fails on them with
  `no unmarshaler registered for pxf`.

### Fixed

* **`bellui release -os android` no longer puts the keystore passwords on
  `jarsigner`'s command line**
  ([#729](https://github.com/belluikit/bellui/issues/729)), where any user on
  the machine could read them from the process list while it ran. `jarsigner`
  now reads them with `-storepass:env` and `-keypass:env` from variables set
  on its process alone, as `apksigner` already did.
* **`bellui release -os android` no longer loses the package when `zipalign`
  fails** ([#728](https://github.com/belluikit/bellui/issues/728)). A failed
  `zipalign` used to leave its partial output in place of the package, with
  the good copy stranded as `unaligned.apk`. The package now stays where it
  was, and the error carries `zipalign`'s output. A package that could not be
  moved aside for aligning used to be signed unaligned without a word; that
  is now an error too.
* **`bellui serve` names the app it is serving when the app has no app ID**
  ([#703](https://github.com/belluikit/bellui/issues/703)). With no manifest,
  or one that sets no ID, it printed `Serving  at: http://localhost:8080`, with
  the name missing. It now falls back to the app's name, which without a
  manifest is the module's last path element. An app with an ID is still named
  by its ID.
* **`bellui serve` and `bellui package -os wasm` work for an app whose module
  is named `wasm`** ([#683](https://github.com/belluikit/bellui/issues/683)).
  They failed with `open …/wasm/index.html: not a directory`: packaging built
  the binary into the source directory under the module's last path element,
  the same path as the `wasm/` output folder. A module named `tmp-pkg` broke
  `-os linux` (and the BSDs) the same way. Except on Windows, packaging now
  builds the binary in a temporary directory, so its name cannot collide with
  anything beside the sources. The outputs are where they were (`wasm/`,
  `<name>.app`, `<name>.tar.xz`), and on Windows the `.exe` is still built
  beside the sources, since there it is the package. One side effect: a file
  in the source directory named like the app's binary is no longer deleted as
  a stale build when packaging for a target other than Windows.
* **`bellui package -os ios` produces a validly signed app**
  ([#677](https://github.com/belluikit/bellui/issues/677)). The app icon was
  compiled into the `.app` after Xcode had signed it, so `codesign --verify`
  reported the icon files as added and installs that check the seal could
  refuse it. Xcode now compiles the icon while it builds and signs the app.
  `bellui release` was not affected: it re-signs the whole bundle.
* **`bellui package -os android` and `bellui release -os android` run the
  Android build tools correctly on Windows**
  ([#674](https://github.com/belluikit/bellui/issues/674)). The tools were
  looked up by their Unix names, but Windows ships `apksigner.bat`, `d8.bat`
  and `zipalign.exe`. So on Windows the debug APK was never re-signed: it
  carried only a v1 signature and would not install on Android 11 and later.
  And an Android SDK installed under a path with a space (such as a user
  folder named `Jane Doe`) could not run `d8.bat` at all, so apps with
  `android/*.java` or `android/libs` failed to package. The `.bat` tools now
  run through `cmd.exe` with every argument quoted. An argument `cmd.exe`
  would alter (one holding `%`, `!`, `^`, `"` or a line break) is refused with
  an error instead of being passed on changed. d8 reads its arguments from a
  file, so an app with many classes stays under `cmd.exe`'s command-line
  limit. `bellui release` hands apksigner the keystore and key passwords
  through the environment, so a password may hold any character.
* **`bellui package -os android` builds against a minor SDK platform such as
  `android-36.1`** ([#674](https://github.com/belluikit/bellui/issues/674)).
  The newest installed platform was picked by whole API level only, so a
  minor release (`android-36.1` is Android 16 QPR2, a stable platform) ranked
  behind every numbered one, and a machine with `android-35` and
  `android-36.1` built against `android-35`. A minor release now ranks just
  after its API level. Extension SDKs (`android-36-ext4`) and previews still
  rank behind every numbered release.
* **`bellui release -os ios` keeps the app's entitlements**
  ([#672](https://github.com/belluikit/bellui/issues/672)). The store build
  was re-signed with only the application identifier, so Associated Domains
  (Universal Links) never reached it. It is now signed with the same
  entitlements as `bellui package`, and embedded frameworks are re-signed
  with the release certificate.
* **An `&` or `<` in an app's name, usage strings or file-type descriptions
  no longer breaks the iOS and macOS Info.plist**
  ([#672](https://github.com/belluikit/bellui/issues/672)). The text was
  written into the plist unescaped, which made it unparseable.
* **Android packaging uses the newest installed build-tools**
  ([#672](https://github.com/belluikit/bellui/issues/672)). With several
  versions installed, `bellui package` ran the oldest one's d8 and aapt2; an
  old d8 cannot read a new platform's `android.jar`.
* **The generated AndroidManifest.xml escapes manifest text**
  ([#672](https://github.com/belluikit/bellui/issues/672)). An app name,
  version, URL scheme or MIME type containing `&`, `<` or a quote produced a
  manifest that did not parse; it is now escaped as the Info.plist is.
* **App Java in `android/` can use lambdas**
  ([#672](https://github.com/belluikit/bellui/issues/672)). `bellui package`
  compiled it against `android.jar` alone, which lacks the classes javac needs
  for a lambda ("Unable to find method metafactory"). The build-tools'
  `core-lambda-stubs.jar` is now on the boot classpath, as in a Gradle build.
* **A macOS app with no category no longer gets an invalid
  `LSApplicationCategoryType`**
  ([#361](https://github.com/belluikit/bellui/issues/361)). `bellui package -os
  darwin` wrote the key for every app, so an app with no category got the value
  `public.app-category.`. The key is now left out when there is no category;
  `bellui release`, which requires `--category` for macOS, is unchanged.

## v1.1.0 — 2026-10-21

The default icon becomes the Bellui logo and the web splash screen is
refreshed. macOS and iOS apps are about 3 MB smaller, and iOS apps now need
iOS 15 or later, which is why this is a minor release. Linux packages that
bundle a web view lay out CEF 154. Built against bellui v1.2.0.

### Changed

* **The default icon is the Bellui logo, and the web splash screen has a new
  gopher and readable text**
  ([#634](https://github.com/belluikit/bellui/pull/634)). An app packaged
  without an `Icon.png` now gets the logo bellui.com shows. The web splash
  spinner is a 3D gopher skipping rope, and the splash text uses Roboto, the
  app's own font, where the device has it and the system's UI font elsewhere,
  instead of the browser's default serif. No font file is added to the page.
* **macOS and iOS apps are about 3 MB smaller**
  ([#521](https://github.com/belluikit/bellui/issues/521)). `bellui build`
  and `bellui package` now pass `-dead_strip` to Apple's linker, which Go's
  link leaves out, so native code nothing calls is no longer linked in. A
  stripped macOS arm64 build of the frame benchmark goes from 35.80 MB to
  32.66 MB; nearly all of the saving is in wgpu-native.
* **iOS apps now need iOS 15 or later**
  ([#410](https://github.com/belluikit/bellui/issues/410)). Xcode 27 builds
  for nothing older, and every `bellui package -os ios` or `-os iossimulator`
  failed with "The iOS deployment target … is set to 14.0, but the range of
  supported deployment target versions is 15.0 to 27.1.x". The generated
  Xcode project, the compiler flags and the app icon's asset catalog now all
  target 15.0; they said 14.0, 14.0 and 9.0.

### Fixed

* A web app in a browser without WebGPU now says so instead of showing a
  blank page ([#384](https://github.com/belluikit/bellui/issues/384)). The
  page `bellui package -os web` and `bellui serve` write checked only for
  WebGL, so where WebGPU was missing (older iOS, Firefox, Lockdown Mode, some
  Android GPUs) the app loaded, failed to start and left the page blank. A
  WebGPU build's page now asks the browser for a WebGPU adapter first and
  shows "This browser does not support WebGPU, which this application needs"
  when there is none. A `-tags gl` build keeps its WebGL check.
* The web page `bellui package -os web` and `bellui serve` write now has a
  viewport meta tag. Without it, phone browsers laid the app out 980 CSS px
  wide, so it showed as a shrunken desktop page with a canvas of about six
  times the pixels it needed (2940×6393 instead of 1206×2622 on a 402×874
  @3x iPhone).
* Packages now credit the gopher artwork they ship
  ([#362](https://github.com/belluikit/bellui/issues/362)). The default icon
  (used when an app has no `Icon.png`) and the web splash spinner are based on
  the Go gopher, which is CC BY 4.0 and must be credited wherever it is
  shared, but no package said so. The web splash screen now shows "Gopher
  artwork based on the Go gopher by Renée French, CC BY 4.0" under the spinner. A package that uses the default
  icon carries the credit in its macOS or iOS Info.plist (shown in About), its
  Windows version resource (shown in Properties), its Android manifest, or a
  `share/doc/<app>/CREDITS` file in Linux and BSD archives. `bellui package`
  also says so when it falls back to the default icon, and warns when an
  Android app's own `AndroidManifest.xml` leaves the credit out.
* A `manifest.pxf` that does not parse now stops `bellui build` and
  `bellui package` with an error naming the file
  ([#360](https://github.com/belluikit/bellui/issues/360)). It used to be
  treated as no manifest: `build` succeeded and silently left out the app's
  ID, name, version and migrations, and `package` wrote a bundle with a
  placeholder identity (`com.example.…`, build 1) before failing with an
  error such as `7:1: expected '}', got EOF` that did not say which file was
  wrong. A missing `manifest.pxf` is still optional.
* `bellui package -os iossimulator` links again
  ([#10](https://github.com/belluikit/bellui/issues/10)). Go builds the device
  and the Simulator alike, so the WebGPU libraries pick their archive by the
  `iossimulator` build tag, which the CLI never set: Simulator builds linked
  the device archive and failed with "building for 'iOS-simulator', but
  linking in object file … built for 'iOS'". The tag is now added for every
  build against the Simulator SDK.

## v1.0.1 — 2026-10-16

### Fixed

* The page `bellui package -os web` and `bellui serve` write now reports a
  failed download of the app's `.wasm` (a 404, a network error) as
  "Could not load the application: …" instead of showing
  "Downloading web assembly file" forever.

## v1.0.0 — 2026-10-16

Version numbers restart at 1.0.0 with the first public release of the
`github.com/belluikit/bellui/cmd/bellui` module; the 3.x entries below are
the history of the tools project it grew from. Built against bellui v1.1.0.

### Fixed

* `bellui build` passed `go build` the original `GOFLAGS` even after moving
  its `-ldflags` onto the command line, because it copied the environment
  before cleaning `GOFLAGS`
  ([#371](https://github.com/belluikit/bellui/issues/371)).
* `bellui build` and `bellui package` embedded no app metadata for any bellui
  release. Injection was gated on Fyne's version numbers (`>=2.2`, and
  `>=2.3` / `>=2.6` for Release, Custom and Migrations), which no bellui
  version matches, so an app relying on `manifest.pxf` for its ID ran with an
  empty ID and its preferences were not saved. The file is now written
  whenever the app requires bellui (#337).
* `bellui init` wrote `w.ShowAndRun()`, which does not compile against
  bellui; it now writes `bellui.ShowAndRun(w)` (#337).
* `bellui release -os windows` failed to find `makeappx.exe` and
  `signtool.exe` when the Windows SDK's bin directory was on `PATH` (#337).
* On Linux and BSD, the generated Makefile installed `$(AppID).desktop` even
  when the app has no ID and the `.desktop` file is named after the app (#337).

## 3.4.2 - 18 Jul 2026

### Changed

* Regenerated the embedded Android dex for hardware-keyboard support in the
  toolkit: `GoNativeActivity`'s `FyneInputConnection` forwards Ctrl/Alt/Meta
  shortcut combinations (Ctrl+A/C/V/X/Z/Y) into fyne via the new
  `keyboardShortcut(keyCode, metaState)` native, so they reach the editor
  instead of the inert host EditText (pre-rebrand tracker #1077); and
  `keyboardArrow` now takes a `metaState` argument so Shift+Arrow extends an
  editor's selection from a hardware keyboard (pre-rebrand tracker #1083). Also
  consolidates the trendvidia dex line's IME session-restart at field
  boundaries (pre-rebrand tracker #966) and the bounded per-frame text-layout
  sidecar that feeds TalkBack character/line geometry on the focused editor
  (pre-rebrand tracker #995/#1009). Requires a fyne at or after pre-rebrand tracker #1083 (the
  `keyboardArrow` native signature changed).


## 3.4.1 - 16 Jul 2026

### Fixed

* Regenerated the embedded Android dex with two composition-safety fixes to
  the 3.4.0 IME transport: `setSelection` commits an active fyne preedit
  before forwarding, so Select All during composition marks the whole
  document instead of coming up short by the preedit length
  (pre-rebrand tracker #1032); and the fyne→IME state push now distinguishes
  per-keystroke composing echoes from genuine out-of-band document changes
  (undo/redo from the accessibility actions menu), converging via
  restartInput instead of silently skipping — fixing the stale display and
  the orphaned preedit landing at the start of the document after an undo
  mid-composition (pre-rebrand tracker #1034).


## 3.4.0 - 16 Jul 2026

### Changed

* Regenerated the embedded Android dex with the custom-accessibility-action
  and IME-transport work from the toolkit (pre-rebrand tools tracker #31):
  `GoNativeActivity` gains `addAccessibilityNodeV4` carrying declared widget
  actions with no standard Android semantic — Entry/RichEntry Undo/Redo —
  registered as custom `AccessibilityAction`s in TalkBack's actions menu and
  dispatched through the existing action up-call (pre-rebrand tracker #1025);
  the `keyboardArrow` native, so the soft keyboard's editing-panel arrow keys
  move the fyne caret instead of being swallowed by the hidden IME-host
  EditText (pre-rebrand tracker #1029); and the `keyboardSetSelection` native plus
  the `updateSelection` acknowledgement, so an IME-driven Select All is
  visible, offers Copy/Cut to assistive technology, and typing commits over
  the selection (pre-rebrand tracker #1030). Also drops the pre-rebrand tracker #974 epic's debug
  instrumentation from the shipped dex (pre-rebrand tracker #1010). Additive
  protocol: the native library's V4 lookup falls back to V3 against an older
  dex, and apps built against an older fyne simply don't use the new node
  variant.


## 3.3.1 - 14 Jul 2026

### Changed

* Removed the `google.golang.org/protobuf => github.com/trendvidia/protobuf-go`
  replace directive. Since protowire-go v1.2.2 the forked protobuf runtime is
  no longer required, so the module now resolves upstream
  `google.golang.org/protobuf` (v1.36.11) directly.


## 3.3.0 - 14 Jul 2026

### Changed

* Regenerated the embedded Android dex with the editable-text accessibility
  protocol (pre-rebrand tracker #974): `GoNativeActivity` gains
  `addAccessibilityNodeV3` carrying the document text + selection,
  granularity/selection/clipboard accessibility-action handling with event
  synthesis, and the `accessibilityTextAction` native up-call — the Java half
  of TalkBack cursor movement, selection and clipboard actions on text
  fields (pre-rebrand tracker #965). Also includes the shadow-EditText
  accessibility-event swallowing + touch-exploration re-query stopgaps
  (pre-rebrand tracker #968) and the UI-thread `hideKeyboard` discipline that
  fixes the second-text-field deadlock under TalkBack (pre-rebrand tracker #973).
  Additive protocol: apps built against an older fyne simply don't use the
  new node variant (pre-rebrand tools tracker #29).
* Bumped `github.com/trendvidia/protowire-go` to v1.2.2, matching the
  toolkit (pre-rebrand tracker #979).


## 3.2.1 - 14 Jul 2026

### Fixed

* **Regression in 3.2.0:** the embedded Android dex was regenerated from a
  fyne branch that predated the pre-rebrand tracker #817 virtualized-grid accessibility work, so
  3.2.0 silently dropped `accessibilityActionScrollTo` and
  `addAccessibilityNodeV2` (TalkBack data-table support shipped in 3.1.0).
  Regenerated from the correct combined `GoNativeActivity.java` (the pre-rebrand tracker #817
  grid support **and** the 3.2.0 CJK/announce fixes). Upgrade from 3.2.0.


## 3.2.0 - 14 Jul 2026

### Fixed

* `fyne package` injected a `fyne_metadata_init.go` (and the `hello_world`
  template) that still imported `github.com/trendvidia/fyne/v2` after the v3
  migration, so packaging a fyne/v3 app failed to build. Both templates now
  import /v3 (pre-rebrand tools tracker #27, pre-rebrand tracker #28).

### Changed

* Regenerated the embedded Android dex from fyne's updated
  `GoNativeActivity.java` for two on-device fixes (pre-rebrand tracker #945): the
  shadow `EditText` inputType now advertises a real text class
  (`TYPE_CLASS_TEXT`) so input methods engage inline composition — a
  class-less inputType previously read as `TYPE_NULL` and disabled CJK
  composition; and `setKeyboardState` is now a strict no-op on unchanged
  state, ending the TalkBack announce-loop caused by redundant selection
  events (pre-rebrand tracker #28).


## 3.1.0 - 13 Jul 2026

### Changed

* Regenerated the embedded Android dex from fyne's updated
  `GoNativeActivity.java` to carry the TalkBack virtualized-collection
  support (pre-rebrand tracker #948, pre-rebrand tracker #817): `addAccessibilityNodeV2` with grid
  association, a ViewGroup grid proxy exposing `CollectionInfo` and nested
  `CollectionItemInfo` cells, and `ACTION_SCROLL_TO_POSITION` routed to the
  new `accessibilityActionScrollTo` native method (pre-rebrand tracker #26). Backward compatible
  both ways: the V1 `addAccessibilityNode` wrapper remains for older native
  libraries, and fyne's C shim falls back to V1 when packaged with an older
  dex.


## 3.0.0 - 13 Jul 2026

### Changed

* **Breaking:** the tools now build apps against Fyne v3
  (`github.com/trendvidia/fyne/v3`, currently v3.0.0-rc.2), following the
  v2 → v3 import-path move and the removal of all deprecated public API (pre-rebrand tracker #24).
  Projects packaged with these tools must themselves be on fyne/v3.

### Security

* Bumped `golang.org/x/image` to v0.44.0 to clear the high-severity
  dependabot alert for excessive resource consumption in the tiff package's
  PackBits decoding (pre-rebrand tracker #25). The moderate `golang.org/x/net` HTML-parser alert
  is also cleared: fyne/v3 no longer pulls x/net into the module graph at all.


## 2.9.0 - 13 Jul 2026

### Added

* The web package now serves a notification service worker (`fyne-sw.js`) so
  rich notifications can render action buttons on the web target
  (pre-rebrand tracker #724). The page-context browser `Notification` cannot render
  actions — only a service worker's `registration.showNotification` can, and
  action clicks are delivered to the worker rather than the page. Fyne's wasm
  runtime registers the worker lazily and only for notifications carrying
  actions; apps whose bundle predates this file degrade to the basic
  notification path (body click only).


## 2.8.0 - 12 Jul 2026

### Added

* `fyne translate` now recognizes the grammatical-select localization seams
  `lang.LSelect` and `lang.LSelectPlural` (pre-rebrand tracker #505). Because the
  selector is usually a runtime variable, the scanner seeds the mandatory
  `<prefix>.other` key (and any literal selector variant), never the bare prefix,
  so an existing key is never clobbered; `LSelectPlural` seeds a `{"other": …}`
  plural object like `N`/`XN`.


## 2.7.0 - 10 Jul 2026

### Changed

* Regenerated the embedded Android dex from `GoNativeActivity.java` to carry the
  Android IME / TalkBack fixes: correct caret advance during IME composition,
  word-backspace via `setComposingRegion`, and the TalkBack text mirror
  (`setKeyboardState`, replacing the one-space sentinel so the screen reader
  announces real content and backspace deletes real characters;
  pre-rebrand tracker #760), plus the explore-by-touch tap gate that gives
  single-vs-double-tap semantics under TalkBack (`setTouchExploration`;
  pre-rebrand tracker #761). Both were verified end-to-end on a physical device
  (OnePlus Pad 2, Adreno 750, Android 15).


## 2.6.0 - 10 Jul 2026

### Added

* `fyne package -os darwin` now injects the app's `NS*UsageDescription` strings
  from `manifest.pxf` `details.ios_usage_descriptions` into the macOS bundle's
  `Info.plist` (sorted for deterministic output). macOS only delivers
  CoreLocation (and camera/microphone) access to a bundled `.app` whose
  `Info.plist` declares the matching usage string — the iOS path already sourced
  these, the darwin desktop path did not, so a packaged app using desktop GPS
  never prompted and never got a fix. The same `NS*` keys work for both platforms
  (pre-rebrand appviewer tracker #157). Enables desktop CoreLocation GPS on a packaged
  macOS app (pre-rebrand appviewer tracker #159).


## 2.5.0 - 10 Jul 2026

### Added

* The generated Android manifest now declares `android.permission.POST_NOTIFICATIONS`.
  Without it, on Android 13+ (targetSdk 33+) the OS silently drops every
  notification an app posts (`POST_NOTIFICATION` app-op stays `ignore`), so the
  Fyne notification API — plain and rich — never appeared. Found while verifying
  rich-notification callbacks on a real device (pre-rebrand tracker #723). Runtime
  requesting of the permission is a separate Fyne-side follow-up
  (pre-rebrand tracker #756).

### Changed

* Regenerated the embedded Android dex from `GoNativeActivity.java` to carry the
  new native bridges for two Fyne features: rich-notification click/action
  callbacks (`notificationActivated`; pre-rebrand tracker #723) and image clipboard
  (`doSetClipboardImage`/`doGetClipboardImage`; pre-rebrand tracker #580). Both were
  verified end-to-end on a physical device (OnePlus Pad 2, Adreno 750, Android 15).


## 2.4.0 - 10 Jul 2026

### Added

* `fyne package -os ios` now emits an **Associated Domains** entitlement from
  `manifest.pxf` `details.associated_domains` (each entry becomes
  `applinks:<domain>`), wired in via `CODE_SIGN_ENTITLEMENTS`. This is the
  packaging half of iOS Universal Links — `xcodebuild -allowProvisioningUpdates`
  registers the capability with the App ID under automatic signing
  (pre-rebrand tracker #622). Verified on device: the app installs with the
  entitlement and Apple's AASA CDN validates a matching
  `apple-app-site-association`.

### Fixed

* `fyne package -os ios` now emits UTI `LSItemContentTypes` (derived from the
  declared file-association MIME types) alongside the legacy
  `CFBundleTypeMIMETypes`. iOS 14+ routes "Open in…" / share-sheet document
  targets by UTI, so without this the app never surfaced as a file handler
  (pre-rebrand tracker #622). Verified on device: a shared `.txt`/`.md` now opens the
  app.


## 2.3.1 - 10 Jul 2026

### Fixed

* `fyne package` no longer rewrites the whole `manifest.pxf` when it bumps
  `details.build`. The build number is now updated with a format-preserving edit
  (via the pxf Rewriter), so the author's comments, key ordering and spacing
  round-trip byte-for-byte instead of being stripped/normalized on every
  package. `fyne init` still writes fresh manifests through the full marshal.


## 2.3.0 - 10 Jul 2026

### Fixed

* `fyne package -os ios` against the **Xcode 26 / iOS 26 SDK** (Go 1.26). Three
  changes let the produced app link, install, and launch on a real device:
  * Link `-framework CoreGraphics` — the iOS 26 SDK no longer re-exports the
    CGGeometry symbols (e.g. `CGRectIsEmpty`, used by the mobile driver's
    `GoInputView`) through UIKit.
  * Compile and link a no-op `pthread_jit_write_protect_np` stub into **device**
    builds. The Go darwin runtime / GoVM jit references this macOS-only symbol
    (`__API_UNAVAILABLE(ios)`); left undefined the app crashed at launch with
    dyld "symbol not found in flat namespace". Shipped as a static archive so
    on-demand extraction avoids a duplicate symbol, and only for the device
    (the simulator's genuine macOS symbol must not be shadowed).
  * Default `-iosversion` 7.0 → 14.0 (and the generated pbxproj
    `IPHONEOS_DEPLOYMENT_TARGET` 9.0 → 14.0), which predated current Go iOS
    support and the prebuilt arm64 frameworks.


## 2.2.0 - 9 Jul 2026

### Added

* Mobile file-share and open-with packaging — the OS side of `fyne.SharerApp` and
  `fyne.OpenHandlerApp` on mobile (fyne pre-rebrand tracker #711 / pre-rebrand tracker #622). `fyne package`:
  * **Android** — declares a `<provider>` for the bundled `FyneFileProvider`
    (authority `<appId>.fileprovider`), so `ShareFile` can hand a file to the system
    chooser as a `content://` URI. The regenerated dex ships that provider plus the
    `GoNativeActivity` launch / `onNewIntent` open-with hooks. The `ACTION_VIEW`
    intent-filters were already emitted from `manifest.pxf`.
  * **iOS** — emits `CFBundleURLTypes` (from `Details.URLSchemes`) and
    `CFBundleDocumentTypes` (from `[[Details.FileAssociations]]` MIME types) into the
    generated `Info.plist`, so iOS routes custom-scheme deep links and document
    "Open in…" to the app.


## 2.1.0 - 9 Jul 2026

### Added

* iOS `Info.plist` usage strings via `Details.IOSUsageDescriptions` in the application
  manifest (`manifest.pxf`). `fyne package -os ios` injects each entry
  (`NSCameraUsageDescription`, `NSLocationWhenInUseUsageDescription`, …) into the
  generated `Info.plist` — iOS refuses to prompt for, and App Review rejects, any
  permission whose usage string is missing. A raw-key `map<string, string>` keeps the
  schema future-proof as Apple adds keys; entries render sorted for reproducible builds.

### Changed

* Bumped `protowire-go` to v1.2.0 for better comment and inline-update preservation in
  the PXF codec, so editing a `manifest.pxf` keeps its comments.


## 2.0.0 - 7 Jul 2026

### Added

* File-type and URL-scheme handler metadata via `[[Details.FileAssociations]]` and
  `Details.URLSchemes` in the application manifest. `fyne package`/`install` now emit the
  per-platform handler declarations (macOS `CFBundleDocumentTypes`/`CFBundleURLTypes`,
  Android `ACTION_VIEW` intent-filters, Linux desktop `MimeType`/`x-scheme-handler`,
  Windows registry keys) that route matching files and URLs to the app — the OS side
  of `fyne.OpenHandlerApp` (fyne pre-rebrand tracker #510).

### Changed

* Application metadata is now stored in `manifest.pxf` (textual PXF format) instead
  of `FyneApp.toml`. `fyne init` writes `manifest.pxf`, and `package`/`install`/`build`
  read it. This is a hard replacement: `FyneApp.toml` is no longer recognized — rename
  and convert existing projects. The schema is defined in
  `cmd/fyne/internal/metadata/fyneapppb/fyneapp.proto` (regenerate with `go generate`).


## 1.7.2 - 29 May 2026

### Changed

* Compatibility mode for fyne-cross-images (fyne-io/tools#130)

### Fixed

* Pass flag to compiler instead of preprocessor directly (fyne-io/tools#129)
* Build with compilers missing support flow-control protection (fyne-io/tools#133)


## 1.7.1 - 12 Apr 2026

### Added

* Start support for open with in metadata (fyne-io/tools#104)
* Support for adaptive and themed android icons (fyne-io/tools#115)
* Parsing of concatenated strings with fyne translate (fyne-io/tools#117)

### Changed

* Apply hardening C/LD-FLAGS and optimize (fyne-io/tools#100)
* Improve help to show that at least one file is needed (fyne-io/tools#102)
* Set StartupWMClass in Unix/Linux .desktop files (fyne-io/tools#112)
* gendex: Sort directory names in findLast (fyne-io/tools#123)

### Fixed

* Update Fyne version (fyne-io/tools#97)
* Don't generate Migration code for pre-2.6 library usage (fyne-io/tools#98)
* Support remote install with icons that are simply Icon.png (fyne-io/tools#99)
* Fix release flags not being set for WASM (fyne-io/tools#101)
* Don't make tarbombs (fyne-io/tools#105)
* Fallback to app name if AppID is not present for package_unix (fyne-io/tools#114)
* Update Android to API 21 in to keep the builds for Play Store happy (fyne-io/tools#119)
* Make sure that CGO is not enabled when building in WASM mode (fyne-io/tools#121)
* fyne serve: fix blank wasm loading screen while app is starting (fyne-io/tools#122)

### New Contributors

Code in v1.7.1 contains work from the following first time contributors:

* @dweymouth
* @gezb
* @MaxGyver83
* @ncw
* @typenoob


## 1.7.0 - 16 Oct 2025

### Added

* Support Description metadata
* Allow more than one bundle argument
* Full support for semver 2.0 spec
* Translation setup for newly generated apps

### Changed

* Use embed instead of generated []byte for bundle command
* Make library version output deterministic and more forgiving
* Better error messages when trying to install remote apps without FyneApp.toml
* Replace dashes with underscores in generated app ids
* Renamed release flag --key-store and --key-store-pass to --keystore and --keystore-pass
* Create 16k aligned files for Google Play

### Fixed

* Remove legacy usage and files
* toml file should not be indented
* Correct lookup path for tools repo alongside fyne
* Fix up some keyboard issues on Android (fyne-io/fyne#5806)
* Entry with mobile.NumberKeyboard does not Type comma and separators (fyne-io/fyne#5101)
* Support d8 instead of dx for generating dex
* Make sure translation files end with a newline to prevent warnings from git and other tools
* Fix missing Migrations in compiled metadata
* Support installing Fyne apps in subdirectories

### New Contributors

Code in v1.7.0 contains work from the following first time contributors:

* @ErikKalkoken


## 1.6.2 - 22 August 2025

### Fixed

* Resolve compile issue with Go 1.25.0 caused by golang.org/x/tools conflict


## 1.6.1 - 15 April 2025

### Changed

 * New apps from "fyne init" will have the fyneDo migration turned on by default


## 1.6.0 - 11 April 2025

This is the beginning of the Fyne tools releases having migrated the `fyne` command line
tool from the [fyne-io/fyne](/fyne-io/fyne) repository.

### Added

 * Added new "fyne init" command to set up new apps
 * Update to support all new features of Fyne v2.6.0
 * Show the Fyne library version number next to the tool info in "fyne version"

