# bellui command-line tool

The `bellui` CLI packages, bundles, installs and manages Bellui applications.

This is a **nested Go module** (`github.com/belluikit/bellui/cmd/bellui/v2`) inside
the toolkit repo. It keeps its packaging-only dependencies (icns, goversioninfo,
rsrc, image codecs, …) out of the `github.com/belluikit/bellui/v2` library module,
while living in the same repo as the toolkit so the embedded Android dex is
regenerated from the toolkit's own Java sources — no cross-repo drift.

## Install

```sh
go install github.com/belluikit/bellui/cmd/bellui/v2@latest
```

Without the `/v2` this installs the newest v1 command.

One command builds apps of both major versions of bellui: the app's `go.mod`
says which (`github.com/belluikit/bellui` or `github.com/belluikit/bellui/v2`),
and the source the command writes into the app imports that one. With no
`go.mod`, `bellui init` starts a v2 app.

Releases are tagged `cmd/bellui/vX.Y.Z` on this repo (nested-module tag prefix).

## Android dex

`internal/mobile/dex.go` embeds a compiled dex extending `NativeActivity`
(`internal/driver/mobile/app/GoNativeActivity.java` in the toolkit). It is
checked in and regenerated with the Android SDK on the `PATH`:

```sh
cd internal/mobile && go generate    # go run gendex/gendex.go -o dex.go
```

Because the CLI now lives beside the toolkit, `gendex` reads the toolkit's Java
directly (`../../../../internal/driver/mobile/app/*.java`). **Any change to that
Java must land with a matching dex regen in the same commit** — CI verifies the
committed dex matches a fresh regen.

## Linux: the web engine's languages

A Linux app that uses the `webview` package ships the web engine (CEF), with a
pack for each of its 55 languages: about 50 MB installed, 8 MB of the
compressed archive. List the ones to keep in `manifest.pxf`, by Chromium's
names (#151):

```
linux_and_bsd {
  cef_locales = ["de", "pt-BR"]
}
```

- Without the list every language ships. en-US always does: it is what Chromium
  falls back to, and with no pack at all the engine aborts.
- A user of a language left out gets the engine's own text (form messages,
  menus) in English, and **web pages see en-US as the user's language**
  (`navigator.language`). An app that shows sites in the user's language should
  list every language it expects.
- A name without a pack is an error that lists the names there are. Region
  names need their own pack: `de` serves Austria, and there is no `de-AT`.

## iOS: permission texts in other languages

iOS shows an app's permission prompt with its own buttons in the phone's
language, and the app's reason in whatever the app gives for that language.
`ios_usage_descriptions` is the text in the Info.plist, shown when the app has
nothing in the phone's language. The same texts in other languages go in
`ios_localized_usage_descriptions`, a block per language tag (#2048):

```
details {
  ios_usage_descriptions = {
    NSCameraUsageDescription: "The camera scans your documents."
  }
  ios_localized_usage_descriptions = {
    de: { texts = { NSCameraUsageDescription: "Die Kamera scannt deine Dokumente." } }
    "pt-BR": { texts = { NSCameraUsageDescription: "A câmera digitaliza seus documentos." } }
  }
}
```

- `bellui package -os ios` writes each language's texts to
  `<lang>.lproj/InfoPlist.strings`, which Xcode compiles into the app and signs
  with it. A language left out, or a key left out of a language, shows the
  Info.plist text.
- Every key must be in the Info.plist, from `ios_usage_descriptions` or from
  `ios/Info.plist` (below), or packaging stops: iOS asks for a permission only
  when its key is in the Info.plist, and ends an app that asks without one.
- A language is a tag such as `de`, `pt-BR` or `zh-Hans`, quoted when it has
  a hyphen. Two that differ only in case are an error.
- `bellui package -os darwin` puts both in the macOS bundle, the translations
  under `Contents/Resources/<lang>.lproj/` (#2049). A key that only
  `ios/Info.plist` has is left out there. Write `ios_usage_descriptions` in
  English: both bundles say that is its language, and a Mac or an iPhone in a
  language the app has nothing in shows it.

## iOS: the `ios/` directory

`bellui package -os ios` reads three optional things from an `ios/` directory
next to the app's main package, for what `manifest.pxf` has no field for
(#672):

- **`ios/Info.plist`** — a plist `<dict>` merged into the generated
  Info.plist. Any value type works, so arrays such as
  `UIBackgroundModes = [audio]` can be declared. Keys the packager owns
  (`CFBundleIdentifier`, `CFBundleExecutable`, `CFBundleName`,
  `CFBundleShortVersionString`, `CFBundleVersion`) are an error, as is a key
  the manifest also produces (a usage string from `IOSUsageDescriptions`,
  `CFBundleURLTypes` from `URLSchemes`, `CFBundleDocumentTypes` from file
  associations, the default icon's `NSHumanReadableCopyright`). Any other
  generated key, such as `UISupportedInterfaceOrientations`, is replaced by
  the fragment's value.
- **`ios/Entitlements.plist`** — a plist `<dict>` signed in alongside the
  Associated Domains from the manifest (setting
  `com.apple.developer.associated-domains` in both is an error), as is
  `application-identifier`, which signing sets. Xcode expands
  `$(AppIdentifierPrefix)`; `bellui release` expands the same build settings
  (`AppIdentifierPrefix`, `TeamIdentifierPrefix`, `DEVELOPMENT_TEAM`,
  `PRODUCT_BUNDLE_IDENTIFIER`) itself and fails on any other `$(…)`. With
  automatic signing,
  `-allowProvisioningUpdates` registers the capabilities an entitlement needs
  (HealthKit, …) on an explicit App ID for the bundle ID. `bellui release`
  signs the store build with the same entitlements. For push notifications,
  write `<key>aps-environment</key><string>$(APS_ENVIRONMENT)</string>`: the
  packager fills in `development` for `bellui package`, whose certificate is a
  development one, and `production` for `bellui release`. `bellui release`
  fails on any other `aps-environment` value, since a store build with
  development push gets sandbox tokens that production pushes never reach.
- **`ios/PrivacyInfo.xcprivacy`** — a plist `<dict>` merged into the privacy
  manifest every iOS app now ships. The toolkit declares the required-reason
  APIs every Go program calls: file timestamps for files in the app's container
  (`C617.1`) and system boot time for measuring elapsed time (`35F9.1`). Your
  `NSPrivacyAccessedAPITypes` are merged with those per category, so declare
  what your own code and libraries call, for example `3B52.1` when you read the
  dates of files the user picked, or `CA92.1` for `NSUserDefaults`. Tracking
  (`NSPrivacyTracking`, `NSPrivacyTrackingDomains`) and collected data
  (`NSPrivacyCollectedDataTypes`) are yours alone to declare; the toolkit never
  sets them. Without the manifest App Store Connect refuses the upload
  (ITMS-91053).
- **`ios/Frameworks/*.xcframework`, `*.framework`** — for each build
  architecture the matching slice is linked into the app: the packager adds
  `-F<slice> -framework <Name>` (or the static `.a` and its headers) to that
  architecture's cgo flags, so the app's cgo code only needs the `#include`.
  Dynamic frameworks are embedded in `Frameworks/` and signed by the Xcode
  project, with `@executable_path/Frameworks` on the binary's rpath; static
  ones are linked only. Swift is not compiled by the packager: build Swift
  code into an xcframework in Xcode, exposing a C or `@objc` API.
- **`ios/Frameworks/*.a`** — a plain static library, linked into every
  architecture it holds; a build for one it lacks is an error. This is how
  to link Swift built with `swiftc -emit-library -static`, or anything from
  `ar`, without an xcframework. Don't link such a library from a `#cgo
  LDFLAGS: -L<dir>` line: since Go 1.27.4 the go command refuses an object
  with an `__LLVM` segment in a directory a `#cgo` line names, and swiftc
  (Xcode 27.2 and later) writes `__LLVM,__swift_modhash` into every object
  (`disallowed LTO section`). The packager passes these libraries outside
  `#cgo` lines, where that check does not run. An archive does not say
  whether it was built for a device or the simulator, so the linker reports
  a mismatch; an app built for both ships an xcframework instead.

Anything else in `ios/Frameworks/` is an error, apart from dot files.

`hack/iosframeworkprobe` exercises all three on a device.

## Android: app Java and library dependencies

`bellui package -os android` picks up native extras from the app's main
package directory. All of them need `ANDROID_HOME` (javac, `android.jar`,
build-tools).

- `android/*.java` is compiled against `android.jar` and dexed into the APK,
  for small JNI shims without a Gradle project.
- `android/libs/*.jar` is on the classpath for that Java and is dexed into
  the APK.
- `android/libs/*.aar` adds an Android library: its `classes.jar` (and any
  `libs/*.jar` inside), its `jni/<abi>/*.so` for each ABI being built, its
  `assets/`, and its `res/`. Resources are linked with aapt2 and every
  library package gets its `R` class. The library manifest's
  `uses-permission`, `uses-permission-sdk-23`, `uses-feature` and `queries`
  elements, and the children of its `<application>`, are merged into the app
  manifest (the generated one or the app's own `AndroidManifest.xml`), with
  `${applicationId}` resolved.
- `android/res/` holds the app's own resources, laid out like a Gradle
  module's `res/` (for example `android/res/xml/rules.xml`, for
  `android:dataExtractionRules="@xml/rules"` in your own
  `AndroidManifest.xml`). They are linked after the libraries' resources and
  the generated icon, so the app's resource wins a name clash.
- A release build (`bellui package --release`, and `bellui release`) runs
  R8 on that Java, the libraries and bellui's activity, as a Gradle release
  build does. Code nothing uses is removed, and the rest is optimized and
  renamed. Google Play limits an app with more than 10 MB of DEX that isn't
  shrunk this way, from 2027-02-15. Other builds dex with d8, which is
  quicker. Kept by name: every class of your `android/*.java`, because Go
  calls them by name; bellui's activity and the classes it loads by
  reflection; what each library's own rules keep (an AAR's `proguard.txt`,
  a jar's `META-INF` rules); and what aapt2 finds named in the manifest and
  the resources. Anything else your code reaches only by reflection needs
  a rule in `android/proguard-rules.pro`, in ProGuard syntax. So does a
  missing class that R8 stops on, with `-dontwarn`. R8 needs `java` on
  `PATH`. It writes its mapping of old names to new beside the package, as
  `<name>.mapping.txt`, for reading a stack trace with `retrace`. A `.aab`
  also carries it in its metadata, which is how Play decodes crash reports.

Limits:

- There is no Maven resolution. `android/libs` must hold the library's whole
  dependency closure, read from its POM. `hack/androidlibprobe/fetch.sh` is a
  worked example for `androidx.core`.
- The manifest merge is simplified. Relative class names (`.Foo`, `Foo`) are
  qualified with the library's package. An entry whose `android:name` the app
  already declares is left out (the app wins). One that two libraries declare
  (such as androidx.startup's `InitializationProvider`) is kept once, with the
  children of both. One merge directive is read: an element in your own
  `AndroidManifest.xml` marked `tools:node="remove"` keeps every library's
  element of that name and `android:name` out, and is itself left out of the
  APK. For example, an app that bundles the ads SDK but does not ask for
  tracking removes the advertising ID permission:
  `<uses-permission android:name="com.google.android.gms.permission.AD_ID" tools:node="remove" />`
  (with `xmlns:tools="http://schemas.android.com/tools"` on `<manifest>`).
  Other `tools:*` attributes and directives are dropped, and a library's
  `<application>` attributes (such as `appComponentFactory`) are not merged.
  Put anything else in your own `AndroidManifest.xml`.
- An AAR with native libraries for some ABIs but not for one being built
  fails the build. Build only the targets it supports (`-target
  android/arm64`).
- An AAR that ships `libopenal.so` fails the build of an app using
  `exp/audio/al`, which bundles its own.
- An app asset wins over a library asset at the same path, with a warning.
- The generated manifest sets `android:extractNativeLibs="false"`, so every
  `.so`, a library's included, is loaded straight from the APK and none is
  unpacked to disk (#889). A library loaded with `System.loadLibrary` works.
  One that needs its `.so` as a file, for example one that reads
  `nativeLibraryDir` or runs a bundled executable, does not. For such a
  library, use your own `AndroidManifest.xml` with the attribute set to
  `"true"`.
- Without an AAR, resources are packaged exactly as before; jars only change
  the dex.

## History

Migrated from `github.com/trendvidia/tools` (which mirrored `fyne.io/tools`);
that repo is archived. The move eliminated the cross-repo coupling where a dex
regen could ship ahead of the toolkit's native signatures.
