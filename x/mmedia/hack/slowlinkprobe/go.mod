// Separate module so it stays out of x/mmedia's coverage, like the other
// probes here.
module github.com/belluikit/bellui/x/mmedia/v2/hack/slowlinkprobe

go 1.26.2

require github.com/belluikit/bellui/x/mmedia/v2 v2.0.0

require (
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
	github.com/ebitengine/purego v0.11.0 // indirect
)

replace github.com/belluikit/bellui/x/mmedia/v2 => ../..
