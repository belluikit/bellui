// Copyright 2015 The Go Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:generate go run gendex/gendex.go -o dex.go

package mobile

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/mobile/binres"
	"github.com/belluikit/bellui/cmd/bellui/v2/internal/toolkit"
	"github.com/belluikit/bellui/cmd/bellui/v2/internal/util"

	"golang.org/x/tools/go/packages"
)

var tmpdir string

var cmdBuild = &command{
	run:  runBuild,
	Name: "build",
}

const (
	minAndroidAPI = 15

	// androidTargetSDK is the targetSdkVersion of every Android build, debug
	// and release alike, so a debug build on a device takes the same paths
	// as the store build (#935). Google Play refuses an app or update that
	// targets less than its current floor, API 36 since 2026-08-31. Raising
	// it is never only a number: read that level's behaviour changes first
	// (36 stopped delivering onBackPressed, which needed BackCallback in
	// GoNativeActivity). Debug builds also need API 30 or more for Play
	// Protect, and goAndroidBuild re-signs them with apksigner so they
	// install on Android 11 and later.
	androidTargetSDK = 36
)

// DefaultAndroidMinSDK is the Android API level a package needs unless
// --android-min-sdk says otherwise: Android 6 (#1086). Google Play Billing 9,
// among others, needs it.
const DefaultAndroidMinSDK = 23

// buildAndroidMinSDK is the package's minSdkVersion, --android-min-sdk. The
// manifest, aapt2's link, d8's dex and the NDK build all use it, so the
// native code can't need a newer Android than the manifest promises.
var buildAndroidMinSDK = DefaultAndroidMinSDK

// SetAndroidMinSDK sets the Android API level the package needs. Below
// binres.MinSDK (21) is refused.
func SetAndroidMinSDK(api int) error {
	if api < binres.MinSDK {
		return fmt.Errorf("--android-min-sdk %d is below %d, the lowest bellui builds for", api, binres.MinSDK)
	}
	buildAndroidMinSDK = api
	return nil
}

// buildVersionNameGiven and buildVersionCodeGiven say whether the version
// and the build number came from -app-version / -app-build or manifest.pxf,
// not from the packager's defaults. Only a given one replaces what an app's
// own AndroidManifest.xml states (#1114), so an app that keeps its numbers
// there alone still packages with them.
var buildVersionNameGiven, buildVersionCodeGiven bool

// SetAndroidVersionGiven says which of the version (name) and the build
// number (code) the packager was given rather than defaulted.
func SetAndroidVersionGiven(name, code bool) {
	buildVersionNameGiven, buildVersionCodeGiven = name, code
}

func runBuild(cmd *command) error {
	_, err := runBuildImpl(cmd)
	return err
}

// AppOutputName provides the name of a build resource for a given os - "ios" or "android".
// The .aab bundle is only produced for distribution builds ("bellui release");
// a plain or --release package is an installable .apk (#144).
func AppOutputName(os, name string, distribution bool) string {
	switch os {
	case "android/arm", "android/arm64", "android/amd64", "android/386", "android":
		if distribution {
			return androidPkgName(name) + ".aab"
		}
		return androidPkgName(name) + ".apk"
	case "ios", "iossimulator":
		return rfc1034Label(name) + ".app"
	}

	return ""
}

// runBuildImpl builds a package for mobiles based on the given commands.
// runBuildImpl returns a built package information and an error if exists.
func runBuildImpl(cmd *command) (*packages.Package, error) {
	cleanup, err := buildEnvInit()
	if err != nil {
		return nil, err
	}
	defer cleanup()

	args := cmd.Flag.Args()

	targetOS, targetArchs, err := parseBuildTarget(buildTarget)
	if err != nil {
		return nil, fmt.Errorf(`invalid -os=%q: %v`, buildTarget, err)
	}

	var buildPath string
	switch len(args) {
	case 0:
		buildPath = "."
	case 1:
		buildPath = args[0]
	default:
		os.Exit(1)
	}
	pkgs, err := packages.Load(packagesConfig(targetOS, targetArchs[0]), buildPath)
	if err != nil {
		return nil, err
	}
	// len(pkgs) can be more than 1 e.g., when the specified path includes `...`.
	if len(pkgs) != 1 {
		os.Exit(1)
	}

	pkg := pkgs[0]

	if pkg.Name != "main" && buildO != "" {
		return nil, fmt.Errorf("cannot set -o when building non-main package")
	}
	if buildBundleID == "" {
		return nil, fmt.Errorf("value for -appID is required for a mobile package")
	}

	var nmpkgs map[string]bool
	switch targetOS {
	case "android":
		if pkg.Name != "main" {
			for _, arch := range targetArchs {
				if err := goBuild(pkg.PkgPath, androidEnv[arch]); err != nil {
					return nil, err
				}
			}
			return pkg, nil
		}
		nmpkgs, err = goAndroidBuild(pkg, buildBundleID, targetArchs, cmd.IconPath, cmd.AppName, cmd.Version, cmd.Build,
			androidTargetSDK, buildRelease, buildDistribution, cmd.iconFG, cmd.iconBG, cmd.iconMono)
		if err != nil {
			return nil, err
		}
	case "darwin":
		if !xcodeAvailable() {
			return nil, fmt.Errorf("-os=ios requires XCode")
		}
		// Keyed on distribution, not buildRelease: parseBuildTarget rewrites
		// allArchs["ios"] to the host arch for iossimulator, and narrowing it
		// back to device slices under a mere --release would force a device
		// build into a simulator target (#144).
		if buildDistribution {
			targetArchs = []string{"arm64"}
		}

		if pkg.Name != "main" {
			for _, arch := range targetArchs {
				if err := goBuild(pkg.PkgPath, darwinEnv[arch]); err != nil {
					return nil, err
				}
			}
			return pkg, nil
		}
		nmpkgs, err = goIOSBuild(pkg, buildBundleID, targetArchs, cmd.AppName, cmd.Version, cmd.Build, buildRelease, cmd.Cert, cmd.Profile, buildIOSUsageDescriptions, cmd.IconPath)
		if err != nil {
			return nil, err
		}
	}

	if !nmpkgs[mobileAppPkg] {
		return nil, fmt.Errorf("%s does not import bellui's %s", pkg.PkgPath, mobileAppPkg)
	}

	return pkg, nil
}

// Packages of the mobile driver, as extractPkgs names them.
const (
	mobileAppPkg = "internal/driver/mobile/app"
	openALPkg    = "internal/driver/mobile/exp/audio/al"
)

var nmRE = regexp.MustCompile(`[0-9a-f]{8} t _?((?:.*/)?github\.com/belluikit/bellui/(?:v[0-9]+/)?internal/driver/mobile.*/[^.]*)`)

// extractPkgs returns the packages of bellui's mobile driver that the library
// or program at path holds, by their path below bellui's root: an app may be
// built with any major version of bellui.
func extractPkgs(nm string, path string) (map[string]bool, error) {
	if buildN {
		return map[string]bool{mobileAppPkg: true}, nil
	}
	r, w := io.Pipe()
	cmd := exec.Command(nm, path)
	cmd.Stdout = w
	cmd.Stderr = os.Stderr

	nmpkgs := make(map[string]bool)
	errc := make(chan error, 1)
	go func() {
		s := bufio.NewScanner(r)
		for s.Scan() {
			if res := nmRE.FindStringSubmatch(s.Text()); res != nil {
				nmpkgs[toolkit.InternalPackage(res[1])] = true
			}
		}
		errc <- s.Err()
	}()

	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("%s %s: %v", nm, path, err)
	}

	err = w.Close()
	if err != nil {
		return nil, fmt.Errorf("%s %s: %v", nm, path, err)
	}

	if err := <-errc; err != nil {
		return nil, fmt.Errorf("%s %s: %v", nm, path, err)
	}
	return nmpkgs, nil
}

var xout io.Writer = os.Stderr

func printcmd(format string, args ...any) {
	cmd := fmt.Sprintf(format+"\n", args...)
	if tmpdir != "" {
		cmd = strings.Replace(cmd, tmpdir, "$WORK", -1)
	}
	if androidHome := os.Getenv("ANDROID_HOME"); androidHome != "" {
		cmd = strings.Replace(cmd, androidHome, "$ANDROID_HOME", -1)
	}
	if gomobilepath != "" {
		cmd = strings.Replace(cmd, gomobilepath, "$GOMOBILE", -1)
	}
	if gopath := goEnv("GOPATH"); gopath != "" {
		cmd = strings.Replace(cmd, gopath, "$GOPATH", -1)
	}
	if env := os.Getenv("HOMEPATH"); env != "" {
		cmd = strings.Replace(cmd, env, "$HOMEPATH", -1)
	}
	fmt.Fprint(xout, cmd)
}

// "Build flags", used by multiple commands.
var (
	buildA            bool        // -a
	buildI            bool        // -i
	buildN            bool        // -n
	buildV            bool        // -v
	buildX            bool        // -x
	buildO            string      // -o
	buildGcflags      string      // -gcflags
	buildLdflags      string      // -ldflags
	buildRelease      bool        // -release: optimized, non-debuggable build (see BuildOptions)
	buildDistribution bool        // store-distribution artifact: .aab, distribution cert, external signing
	buildTarget       string      // -os
	buildTrimpath     bool        // -trimpath
	buildWork         bool        // -work
	buildBundleID     string      // -bundleid
	buildIOSVersion   string      // -iosversion
	buildAndroidAPI   int         // -androidapi
	buildTags         stringsFlag // -tags

	// buildURLSchemes and buildFileMimeTypes carry the file-type / URL-scheme
	// handler declarations from manifest.pxf into the generated AndroidManifest.xml
	// as ACTION_VIEW intent-filters. They have no command-line flag.
	buildURLSchemes    []string
	buildFileMimeTypes []string

	// buildIOSUsageDescriptions carries the iOS Info.plist usage-description
	// entries (NSCameraUsageDescription, …) from manifest.pxf into the generated
	// Info.plist for -os=ios. Ignored for Android. No command-line flag.
	buildIOSUsageDescriptions map[string]string

	// buildIOSLocalizedUsageDescriptions are those entries in other
	// languages, written as <lang>.lproj/InfoPlist.strings for -os=ios
	// (bellui#2048). No command-line flag.
	buildIOSLocalizedUsageDescriptions map[string]map[string]string

	// buildAssociatedDomains carries the Universal-Link domains from manifest.pxf
	// into the generated iOS Associated Domains entitlement (applinks:<domain>).
	// Ignored for Android for now. No command-line flag.
	buildAssociatedDomains []string

	// buildIconCredit is the attribution the app's icon needs, or "" (#362):
	// set when the package uses the default gopher icon. It goes into the
	// generated AndroidManifest.xml and iOS Info.plist. No command-line flag.
	buildIconCredit string
)

// BuildOptions are the settings of one mobile build. Each is named where it is
// set: most are strings, and a swapped pair of positional ones still compiled
// (#433).
type BuildOptions struct {
	// Target is the -os value: android, android/arm64, ios, iossimulator, ...
	Target string

	AppID   string
	Name    string
	Version string
	Build   int

	// Release is an optimized, non-debuggable build ("bellui package
	// --release"): stripped ldflags, trimpath, the release build tag, a
	// non-debuggable manifest and current targetSdk. It still produces a
	// locally installable artifact (.apk, debug-key-signed).
	Release bool
	// Distribution is the store artifact ("bellui release", which sets both):
	// .aab via bundletool, distribution certificate on iOS, signing left to
	// the caller's keystore. The two used to be one setting, which made
	// "package --release" ship a debug-manifested APK (#144).
	Distribution bool

	// Certificate and Profile sign an iOS build.
	Certificate string
	Profile     string

	Tags []string

	// Icon is the app icon. The IconX layers are Android's adaptive icon.
	Icon           string
	IconForeground string
	IconBackground string
	IconMonochrome string
	// IconCredit is the attribution the icon needs, or "".
	IconCredit string

	// URLSchemes and FileMimeTypes are what the app opens, from manifest.pxf.
	URLSchemes    []string
	FileMimeTypes []string

	// IOSUsageDescriptions and AssociatedDomains go into an iOS build's
	// Info.plist and entitlements.
	IOSUsageDescriptions map[string]string
	AssociatedDomains    []string
	// IOSLocalizedUsageDescriptions are the usage descriptions in other
	// languages: language, then Info.plist key, then text.
	IOSLocalizedUsageDescriptions map[string]map[string]string
}

// RunNewBuild executes a new mobile build for the specified configuration.
func RunNewBuild(o BuildOptions) error {
	// The output name is the build's own default, which the Android and iOS
	// builds store here: cleared, so a second build in one process does not
	// write to the first one's file.
	buildO = ""
	buildTarget = o.Target
	buildBundleID = o.AppID
	buildRelease = o.Release || o.Distribution
	buildDistribution = o.Distribution
	buildTags = o.Tags
	buildURLSchemes = o.URLSchemes
	buildFileMimeTypes = o.FileMimeTypes
	buildIOSUsageDescriptions = o.IOSUsageDescriptions
	buildIOSLocalizedUsageDescriptions = o.IOSLocalizedUsageDescriptions
	buildAssociatedDomains = o.AssociatedDomains
	buildIconCredit = o.IconCredit
	if buildAndroidAPI < buildAndroidMinSDK {
		buildAndroidAPI = buildAndroidMinSDK
	}
	if o.Release {
		buildLdflags = "-w"
		buildTrimpath = true
	}

	cmd := cmdBuild
	cmd.Flag = flag.FlagSet{}
	cmd.IconPath = o.Icon
	cmd.AppName = o.Name
	cmd.Version = o.Version
	cmd.Build = o.Build
	cmd.Cert = o.Certificate
	cmd.Profile = o.Profile

	cmd.iconFG = o.IconForeground
	cmd.iconBG = o.IconBackground
	cmd.iconMono = o.IconMonochrome
	return runBuild(cmd)
}

// MinIOSVersion is the lowest iOS version bellui apps support, the default of
// -iosversion. Xcode 27 builds for nothing older than iOS 15 (#410).
const MinIOSVersion = "15.0"

// IOSDeploymentTarget is the iOS version this build targets: -iosversion,
// which RunNewBuild never parses, so bellui package always gets MinIOSVersion.
// The Xcode project, the clang version-min flags and actool all read it here,
// so a build cannot state two different minimums.
func IOSDeploymentTarget() string {
	return buildIOSVersion
}

func addBuildFlags(cmd *command) {
	cmd.Flag.StringVar(&buildO, "o", "", "")
	cmd.Flag.StringVar(&buildGcflags, "gcflags", "", "")
	cmd.Flag.StringVar(&buildLdflags, "ldflags", "", "")
	cmd.Flag.StringVar(&buildTarget, "os", "android", "")
	cmd.Flag.StringVar(&buildBundleID, "bundleid", "", "")
	cmd.Flag.StringVar(&buildIOSVersion, "iosversion", MinIOSVersion, "")
	cmd.Flag.IntVar(&buildAndroidAPI, "androidapi", minAndroidAPI, "")

	cmd.Flag.BoolVar(&buildA, "a", false, "")
	cmd.Flag.BoolVar(&buildI, "i", false, "")
	cmd.Flag.BoolVar(&buildTrimpath, "trimpath", false, "")
	cmd.Flag.Var(&buildTags, "tags", "")
}

func addBuildFlagsNVXWork(cmd *command) {
	cmd.Flag.BoolVar(&buildN, "n", false, "")
	cmd.Flag.BoolVar(&buildV, "v", false, "")
	cmd.Flag.BoolVar(&buildX, "x", false, "")
	cmd.Flag.BoolVar(&buildWork, "work", false, "")
}

func init() {
	addBuildFlags(cmdBuild)
	addBuildFlagsNVXWork(cmdBuild)
}

func goBuild(src string, env []string, args ...string) error {
	return goCmd("build", []string{src}, env, args...)
}

func goCmd(subcmd string, srcs []string, env []string, args ...string) error {
	return goCmdAt("", subcmd, srcs, env, args...)
}

func goCmdAt(at string, subcmd string, srcs []string, env []string, args ...string) error {
	cmd := exec.Command("go", subcmd)
	tags, err := goBuildTags(env)
	if err != nil {
		return err
	}
	if len(tags) > 0 {
		cmd.Args = append(cmd.Args, "-tags", strings.Join(tags, " "))
	}
	if buildV {
		cmd.Args = append(cmd.Args, "-v")
	}
	if subcmd != "install" && buildI {
		cmd.Args = append(cmd.Args, "-i")
	}
	if buildX {
		cmd.Args = append(cmd.Args, "-x")
	}
	if buildGcflags != "" {
		cmd.Args = append(cmd.Args, "-gcflags", buildGcflags)
	}
	if buildLdflags != "" {
		cmd.Args = append(cmd.Args, "-ldflags", buildLdflags)
	}
	if buildTrimpath {
		cmd.Args = append(cmd.Args, "-trimpath")
	}
	if buildWork {
		cmd.Args = append(cmd.Args, "-work")
	}
	cmd.Args = append(cmd.Args, args...)
	cmd.Args = append(cmd.Args, srcs...)
	cmd.Env = append([]string{}, env...)
	cmd.Dir = at
	return runCmd(cmd)
}

// goBuildTags returns the -tags for a go command run with env: the user's
// tags, "ios" for an Apple mobile target, "iossimulator" when env builds
// against the iOS Simulator SDK, and "release".
//
// Go builds the device and the Simulator both as GOOS=ios GOARCH=arm64, but
// their Mach-O platforms differ, so the wgpu-native libraries select their
// archive on the iossimulator tag. Without it a Simulator build linked the
// device archive and failed (#10). The tag follows the SDK env.go chose for
// this arch, read from its compiler flags.
func goBuildTags(env []string) ([]string, error) {
	tags := append([]string{}, buildTags...) // never append into the flag's slice
	targetOS, _, err := parseBuildTarget(buildTarget)
	if err != nil {
		return nil, err
	}
	if targetOS == "darwin" {
		tags = append(tags, "ios")
		if simulatorEnv(env) {
			tags = append(tags, "iossimulator")
		}
	}
	if buildRelease {
		tags = append(tags, "release")
	}
	return tags, nil
}

// simulatorEnv reports whether env builds C code for the iOS Simulator.
func simulatorEnv(env []string) bool {
	for _, kv := range env {
		if strings.HasPrefix(kv, "CGO_CFLAGS=") && strings.Contains(kv, "-mios-simulator-version-min=") {
			return true
		}
	}
	return false
}

func parseBuildTarget(buildTarget string) (os string, archs []string, _ error) {
	if buildTarget == "" {
		return "", nil, fmt.Errorf(`invalid target ""`)
	}

	all := false
	archNames := []string{}
	for i, p := range strings.Split(buildTarget, ",") {
		osarch := strings.SplitN(p, "/", 2) // len(osarch) > 0
		if !util.IsAndroid(osarch[0]) && !util.IsIOS(osarch[0]) {
			return "", nil, fmt.Errorf(`unsupported os`)
		}
		if osarch[0] == "iossimulator" {
			osarch[0] = "ios"
		}

		if i == 0 {
			os = osarch[0]
		}

		if os != osarch[0] {
			return "", nil, fmt.Errorf(`cannot target different OSes`)
		}

		if len(osarch) == 1 {
			all = true
		} else {
			archNames = append(archNames, osarch[1])
		}
	}

	// verify all archs are supported one while deduping.
	isSupported := func(os, arch string) bool {
		for _, a := range allArchs[os] {
			if a == arch {
				return true
			}
		}
		return false
	}

	seen := map[string]bool{}
	for _, arch := range archNames {
		if _, ok := seen[arch]; ok {
			continue
		}
		if !isSupported(os, arch) {
			return "", nil, fmt.Errorf(`unsupported arch: %q`, arch)
		}

		seen[arch] = true
		archs = append(archs, arch)
	}

	targetOS := os
	if os == "ios" {
		targetOS = "darwin"
	}

	if buildTarget == "iossimulator" {
		// The simulator runs the host's architecture.
		allArchs[os] = []string{runtime.GOARCH}
	}

	if all {
		return targetOS, allArchs[os], nil
	}
	return targetOS, archs, nil
}
