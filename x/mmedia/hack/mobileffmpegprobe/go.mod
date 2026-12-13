// Separate module so x/mmedia's own go.mod stays free of the app/GUI
// dependency tree this probe pulls in, like hack/playprobe. Unlike the other
// probes it builds against the checkout's bellui (replace ../../../..), not the
// pinned release: v1.3.0-rc.1 declares no iOS scene life cycle, so it does not
// launch on iOS 27 (#1117).
module github.com/belluikit/bellui/x/mmedia/hack/mobileffmpegprobe

go 1.26.2

require (
	github.com/belluikit/bellui v1.16.0
	github.com/belluikit/bellui/x/mmedia v0.0.0
)

require (
	github.com/Microsoft/go-winio v0.6.2 // indirect
	github.com/belluikit/fsnotify v1.10.2 // indirect
	github.com/belluikit/gl-js v0.2.1 // indirect
	github.com/belluikit/glfw v1.13.0 // indirect
	github.com/belluikit/glfw-js v1.0.4 // indirect
	github.com/belluikit/goffmpeg v0.15.0 // indirect
	github.com/belluikit/goffmpeg-libs/android_amd64 v0.11.0 // indirect
	github.com/belluikit/goffmpeg-libs/android_arm v0.11.0 // indirect
	github.com/belluikit/goffmpeg-libs/android_arm64 v0.11.0 // indirect
	github.com/belluikit/goffmpeg-libs/darwin_amd64 v0.11.0 // indirect
	github.com/belluikit/goffmpeg-libs/darwin_arm64 v0.11.0 // indirect
	github.com/belluikit/goffmpeg-libs/ios_arm64 v0.11.0 // indirect
	github.com/belluikit/goffmpeg-libs/iossimulator_arm64 v0.11.0 // indirect
	github.com/belluikit/goffmpeg-libs/linux_amd64 v0.11.0 // indirect
	github.com/belluikit/goffmpeg-libs/linux_arm64 v0.11.0 // indirect
	github.com/belluikit/goffmpeg-libs/windows_amd64 v0.11.0 // indirect
	github.com/belluikit/goffmpeg-libs/windows_arm64 v0.11.0 // indirect
	github.com/belluikit/oto/v3 v3.6.0-bellui.1 // indirect
	github.com/belluikit/systray v1.12.2 // indirect
	github.com/belluikit/typesetting v0.5.0 // indirect
	github.com/belluikit/webgpu v1.2.5-0.20261213033322-5b8834484f72 // indirect
	github.com/belluikit/webgpu/libs-android v0.0.0-20261213033234-95c5194a77d8 // indirect
	github.com/belluikit/webgpu/libs-darwin v0.0.0-20261111082641-092cb90d718e // indirect
	github.com/belluikit/webgpu/libs-ios v0.0.0-20261111082643-f4adf07a4281 // indirect
	github.com/belluikit/webgpu/libs-linux v0.0.0-20261111082701-57a52ab65675 // indirect
	github.com/belluikit/webgpu/libs-windows v0.0.0-20261111091809-343dda80becd // indirect
	github.com/ebitengine/purego v0.11.0 // indirect
	github.com/fredbi/uri v1.1.1 // indirect
	github.com/go-gl/gl v0.0.0-20231021071112-07e5d0ea2e71 // indirect
	github.com/go-gl/glfw/v3.4/glfw v0.1.0-pre.1.0.20260628091122-0bd588dc30cf // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/hack-pad/go-indexeddb v0.3.2 // indirect
	github.com/hack-pad/safejs v0.1.0 // indirect
	github.com/jeandeaual/go-locale v0.0.0-20250612000132-0ef82f21eade // indirect
	github.com/jfreymuth/pulse v0.1.3 // indirect
	github.com/jsummers/gobmp v0.0.0-20230614200233-a9de23ed2e25 // indirect
	github.com/nfnt/resize v0.0.0-20180221191011-83c6a9932646 // indirect
	github.com/nicksnyder/go-i18n/v2 v2.5.1 // indirect
	github.com/rymdport/portal v0.4.2 // indirect
	github.com/stretchr/testify v1.12.1 // indirect
	github.com/trendvidia/protowire-go v1.19.0 // indirect
	github.com/yuin/goldmark v1.8.5 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/image v0.44.0 // indirect
	golang.org/x/net v0.57.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.40.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace github.com/belluikit/bellui/x/mmedia => ../..

replace github.com/belluikit/bellui => ../../../..
