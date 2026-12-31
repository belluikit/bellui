// Copyright 2015 The Go Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mobile

import (
	"bytes"
	"crypto/x509"
	"debug/macho"
	"encoding/pem"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"text/template"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/templates"
	"golang.org/x/tools/go/packages"
)

func goIOSBuild(pkg *packages.Package, bundleID string, archs []string,
	appName, version string, build int, release bool, cert, profile string,
	usageDescriptions map[string]string, iconPath string,
) (map[string]bool, error) {
	src := pkg.PkgPath
	buildO = rfc1034Label(appName) + ".app"
	// Detect the team ID
	teamID, err := DetectIOSTeamID(cert)
	if err != nil {
		return nil, fmt.Errorf("failed to look up certificate %s: %s", cert, err.Error())
	}

	// The app's ios/ directory adds what the manifest cannot express (#672):
	// Info.plist and entitlement fragments, and frameworks to link and embed.
	appDir := filepath.Dir(pkg.GoFiles[0])
	entitlements, err := iosPackageEntitlements(appDir, buildAssociatedDomains, buildDistribution)
	if err != nil {
		return nil, err
	}
	perArch, embed, err := resolveIOSFrameworks(appDir, archs, buildTarget == "iossimulator")
	if err != nil {
		return nil, err
	}

	infoData := iosInfoPlistData(bundleID, appName, version, build, usageDescriptions)
	infoplistBytes, err := iosInfoPlist(appDir, infoData)
	if err != nil {
		return nil, err
	}

	privacyInfo, err := iosPrivacyInfo(appDir)
	if err != nil {
		return nil, err
	}

	localizations, err := writeIOSLocalizations(tmpdir+"/main", infoplistBytes, buildIOSLocalizedUsageDescriptions)
	if err != nil {
		return nil, err
	}

	files := []projectFile{
		{tmpdir + "/main/Info.plist", infoplistBytes},
		{tmpdir + "/main/" + iosPrivacyManifest, privacyInfo},
	}
	if err := writeIOSAppIcon(iconPath, tmpdir+"/main/Images.xcassets/AppIcon.appiconset"); err != nil {
		return nil, err
	}

	// Signed in via CODE_SIGN_ENTITLEMENTS: Associated Domains for Universal
	// Links (pre-rebrand tracker #622) and the app's ios/Entitlements.plist,
	// its $(APS_ENVIRONMENT) already filled in for the build kind (#1517).
	// xcodebuild -allowProvisioningUpdates registers the capabilities with the
	// App ID under automatic signing.
	if entitlements != nil {
		files = append(files, projectFile{tmpdir + "/main/main.entitlements", encodePlist(entitlements)})
	}
	if err := writeProjectFiles(files); err != nil {
		return nil, err
	}

	// We are using lipo tool to build multiarchitecture binaries.
	cmd := exec.Command(
		"xcrun", "lipo",
		"-o", filepath.Join(tmpdir, "main/main"),
		"-create",
	)
	bins, nmpkgs, err := buildIOSArchBinaries(src, archs, perArch, entitlements != nil)
	if err != nil {
		return nil, err
	}
	cmd.Args = append(cmd.Args, bins...)

	// The project is written after the build: what the binaries load from
	// their Go modules is embedded too, and only the build tells.
	embed, err = goModuleFrameworks(embed, bins)
	if err != nil {
		return nil, err
	}
	projData := iosProjectData(bundleID, cert, profile, teamID, release)
	projData.Entitlements = entitlements != nil
	projData.Localizations = localizations
	if err := writeIOSProject(projData, embed); err != nil {
		return nil, err
	}

	if err := dropUnlinkedSceneManifest(appDir, infoData, filepath.Join(tmpdir, archs[0])); err != nil {
		return nil, err
	}

	// Only now: extractPkgs and dropUnlinkedSceneManifest read the symbols, and
	// xcodebuild signs the result below.
	if release {
		if err := stripIOSBinaries(bins); err != nil {
			return nil, err
		}
	}

	if err := runCmd(cmd); err != nil {
		return nil, err
	}

	// TODO(jbd): Set the launcher icon.
	if err := iosCopyAssets(pkg, tmpdir); err != nil {
		return nil, err
	}

	if err := copyIOSEmbeds(embed); err != nil {
		return nil, err
	}

	// Build and move the release build to the output directory.
	cmdStrings := []string{
		"xcodebuild",
		"-configuration", "Release",
		"-project", tmpdir + "/main.xcodeproj",
		"-allowProvisioningUpdates",
		"DEVELOPMENT_TEAM=" + teamID,
	}

	cmd = exec.Command("xcrun", cmdStrings...)
	if err := runCmd(cmd); err != nil {
		return nil, err
	}

	// TODO(jbd): Fallback to copying if renaming fails.
	if buildO == "" {
		n := pkg.PkgPath
		if n == "." {
			// use cwd name
			cwd, err := os.Getwd()
			if err != nil {
				return nil, fmt.Errorf("cannot create .app; cannot get the current working dir: %v", err)
			}
			n = cwd
		}
		n = path.Base(n)
		buildO = n + ".app"
	}
	if buildX {
		printcmd("mv %s %s", tmpdir+"/build/Release-iphoneos/main.app", buildO)
	}
	if !buildN {
		// if output already exists, remove.
		if err := os.RemoveAll(buildO); err != nil {
			return nil, err
		}
		if err := os.Rename(tmpdir+"/build/Release-iphoneos/main.app", buildO); err != nil {
			return nil, err
		}
	}

	// Use codesign to remove the codesign certificate for the built application
	// so that it can run in iOS simulator.
	if buildTarget == "iossimulator" {
		if out, err := exec.Command("codesign", "--force", "--sign", "-", buildO).CombinedOutput(); err != nil {
			printcmd("codesign --force --sign --keychain %s\n%s", buildO, out)
			return nil, err
		}
	}

	return nmpkgs, nil
}

// buildIOSArchBinaries builds the app once per architecture in archs, each
// into tmpdir/<arch> with that architecture's frameworks linked, and returns
// the binaries in archs' order. The packages the app links are read from the
// first binary's symbols, before anything strips them.
func buildIOSArchBinaries(src string, archs []string, perArch map[string][]iosFramework, entitled bool) ([]string, map[string]bool, error) {
	var nmpkgs map[string]bool
	var bins []string
	for _, arch := range archs {
		path := filepath.Join(tmpdir, arch)
		cflags, ldflags := iosLinkFlags(perArch[arch])
		env, err := withIOSFlags(darwinEnv[arch], cflags, ldflags)
		if err != nil {
			return nil, nil, err
		}
		// Disable DWARF; see golang.org/issues/25148.
		if err := goBuild(src, env, "-ldflags="+iosGoLdflags(entitled), "-o="+path); err != nil {
			return nil, nil, err
		}
		if nmpkgs == nil {
			nmpkgs, err = extractPkgs(darwinArmNM, path)
			if err != nil {
				return nil, nil, err
			}
		}
		bins = append(bins, path)
	}
	return bins, nmpkgs, nil
}

// stripIOSBinaries removes the symbol tables of the per-architecture binaries,
// as Xcode does for an app it archives (STRIP_STYLE = all). The symbols dyld
// binds stay, and so does the Go function table, so a panic's stack trace
// still names its functions. Android's is stripLibrary.
func stripIOSBinaries(bins []string) error {
	for _, bin := range bins {
		if err := runCmd(exec.Command("xcrun", "strip", bin)); err != nil {
			return err
		}
	}
	return nil
}

// dropUnlinkedSceneManifest rewrites the Info.plist without the scene manifest
// when the app binary bin does not define iosSceneDelegateClass. A manifest
// naming a class the app does not link makes UIKit create no window, so the
// app is black on every iOS; an app on a bellui older than the scene delegate
// keeps the app-delegate life cycle instead (#1117).
func dropUnlinkedSceneManifest(appDir string, data infoplistTmplData, bin string) error {
	if buildN {
		return nil
	}
	linked, err := objcClassLinked(bin, iosSceneDelegateClass)
	if err != nil || linked {
		return err
	}
	log.Printf("The app's bellui has no %s, so the Info.plist declares no scene life cycle; "+
		"apps built with the iOS 27 SDK then do not launch on iOS 27. Update the bellui in the app's go.mod.",
		iosSceneDelegateClass)
	data.SceneDelegate = false
	info, err := iosInfoPlist(appDir, data)
	if err != nil {
		return err
	}
	return writeProjectFiles([]projectFile{{tmpdir + "/main/Info.plist", info}})
}

// objcClassLinked reports whether the Mach-O binary bin defines the
// Objective-C class name, rather than only referring to it.
func objcClassLinked(bin, name string) (bool, error) {
	f, err := macho.Open(bin)
	if err != nil {
		return false, err
	}
	defer f.Close()
	if f.Symtab == nil {
		return false, nil
	}
	want := "_OBJC_CLASS_$_" + name
	for _, s := range f.Symtab.Syms {
		if s.Name == want && s.Sect != 0 {
			return true, nil
		}
	}
	return false, nil
}

// iosInfoPlist renders the generated Info.plist and merges the app's
// ios/Info.plist fragment into it.
func iosInfoPlist(appDir string, data infoplistTmplData) ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := infoplistTmpl.Execute(buf, data); err != nil {
		return nil, err
	}
	fragment, err := readIOSFragment(appDir, iosInfoPlistFragment)
	if err != nil {
		return nil, err
	}
	return mergeInfoPlist(buf.Bytes(), fragment, data)
}

// writeIOSProject writes the Xcode project, which embeds embed.
func writeIOSProject(data projPbxprojTmplData, embed []iosFramework) error {
	data.Embeds = pbxEmbeds(embed)
	var buf bytes.Buffer
	if err := projPbxprojTmpl.Execute(&buf, data); err != nil {
		return err
	}
	return writeProjectFiles([]projectFile{{tmpdir + "/main.xcodeproj/project.pbxproj", buf.Bytes()}})
}

// copyIOSEmbeds puts the dynamic frameworks next to the Xcode project, whose
// Embed Frameworks phase copies them into the app and signs them with the
// app's identity. The copies are made writable: one from the module cache
// (goffmpeg's) arrives read-only, and the work directory could not be removed
// after.
func copyIOSEmbeds(embed []iosFramework) error {
	for _, f := range embed {
		dst := filepath.Join(tmpdir, "main", iosFrameworksDir, filepath.Base(f.Path))
		if err := mkdir(filepath.Dir(dst)); err != nil {
			return err
		}
		if err := runCmd(exec.Command("cp", "-R", f.Path, dst)); err != nil {
			return err
		}
		if err := runCmd(exec.Command("chmod", "-R", "u+w", dst)); err != nil {
			return err
		}
	}
	return nil
}

// projectFile is one file of the generated Xcode project.
type projectFile struct {
	name     string
	contents []byte
}

// writeProjectFiles writes the generated Xcode project's files, creating
// their directories; -x prints them and -n only prints.
func writeProjectFiles(files []projectFile) error {
	for _, file := range files {
		if err := mkdir(filepath.Dir(file.name)); err != nil {
			return err
		}
		if buildX {
			printcmd("echo \"%s\" > %s", file.contents, file.name)
		}
		if !buildN {
			if err := os.WriteFile(file.name, file.contents, 0o600); err != nil {
				return err
			}
		}
	}
	return nil
}

// DetectIOSTeamID finds the team ID used by the app certificates.
// The optional parameter specifies the certificate name to use.
// If none is specified the code will check standard names
func DetectIOSTeamID(optCert string) (string, error) {
	pemString, err := lookupCert(optCert)
	if err != nil {
		return "", err
	}

	block, _ := pem.Decode(pemString)
	if block == nil {
		err = fmt.Errorf("failed to decode the PEM to determine your team ID: %s", pemString)
		return "", err
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		err = fmt.Errorf("failed to parse your signing certificate to determine your team ID: %v", err)
		return "", err
	}

	if len(cert.Subject.OrganizationalUnit) == 0 {
		err = fmt.Errorf("the signing certificate has no organizational unit (team ID)")
		return "", err
	}

	return cert.Subject.OrganizationalUnit[0], nil
}

func iosCopyAssets(pkg *packages.Package, xcodeProjDir string) error {
	dstAssets := xcodeProjDir + "/main/assets"
	if err := mkdir(dstAssets); err != nil {
		return err
	}

	// TODO(hajimehoshi): This works only with Go tools that assume all source files are in one directory.
	// Fix this to work with other Go tools.
	srcAssets := filepath.Join(filepath.Dir(pkg.GoFiles[0]), "assets")
	fi, err := os.Stat(srcAssets)
	if err != nil {
		if os.IsNotExist(err) {
			// skip walking through the directory to deep copy.
			return nil
		}
		return err
	}
	if !fi.IsDir() {
		// skip walking through to deep copy.
		return nil
	}
	// if assets is a symlink, follow the symlink.
	srcAssets, err = filepath.EvalSymlinks(srcAssets)
	if err != nil {
		return err
	}
	return filepath.WalkDir(srcAssets, func(path string, info fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name := filepath.Base(path); strings.HasPrefix(name, ".") {
			// Do not include the hidden files.
			return nil
		}
		if info.IsDir() {
			return nil
		}
		dst := dstAssets + "/" + path[len(srcAssets)+1:]
		return copyFile(dst, path)
	})
}

func lookupCert(optName string) ([]byte, error) {
	if IsCertSHA1(optName) {
		return lookupCertSHA1(optName)
	}
	if optName != "" {
		return lookupCertNamed(optName)
	}
	// Distribution certs are for store artifacts ("bellui release") only; a
	// --release package keeps the Developer/Development cert so it still
	// installs on registered devices (#144).
	if buildDistribution {
		// Grabs the first certificate for "iPhone Distribution"; will not work if there
		// are multiple certificates and the first is not desired.
		pemString, err := lookupCertNamed("iPhone Distribution")
		if err != nil {
			// If no "iPhone Distribution" cert is found then try the new "Apple Development".
			return lookupCertNamed("Apple Distribution")
		}
		return pemString, nil
	}
	// Grabs the first certificate for "iPhone Developer"; will not work if there
	// are multiple certificates and the first is not desired.
	pemString, err := lookupCertNamed("iPhone Developer")
	if err != nil {
		// If no "iPhone Developer" cert is found then try the new "Apple Development".
		return lookupCertNamed("Apple Development")
	}
	return pemString, err
}

func lookupCertNamed(name string) ([]byte, error) {
	cmd := exec.Command(
		"security", "find-certificate",
		"-c", name, "-p",
	)
	return cmd.Output()
}

// iosInfoPlistData is the data for the app's Info.plist, from the arguments
// and the build settings RunNewBuild fills.
func iosInfoPlistData(bundleID, appName, version string, build int,
	usageDescriptions map[string]string,
) infoplistTmplData {
	return infoplistTmplData{
		BundleID:          bundleID,
		Credit:            buildIconCredit,        // the default icon's attribution (#362)
		Name:              strings.Title(appName), //lint:ignore SA1019 It is fine for our uses.
		Version:           version,
		Build:             build,
		UsageDescriptions: sortedPlistEntries(usageDescriptions),
		URLSchemes:        buildURLSchemes,
		MimeTypes:         buildFileMimeTypes,
		ContentTypes:      mimeTypesToUTIs(buildFileMimeTypes),
		SceneDelegate:     true,
	}
}

type infoplistTmplData struct {
	BundleID string
	Name     string
	Version  string
	Build    int
	// Credit is the default icon's attribution (NSHumanReadableCopyright).
	Credit string
	// UsageDescriptions are the iOS Info.plist usage-description entries
	// (NSCameraUsageDescription, …), pre-sorted by key for deterministic output.
	UsageDescriptions []plistEntry
	// URLSchemes declares custom URL schemes the app handles (pre-rebrand tracker #622), emitted
	// as CFBundleURLTypes so iOS routes myapp:// deep links to the app.
	URLSchemes []string
	// MimeTypes declares the document MIME types the app can open, emitted as a
	// CFBundleDocumentTypes entry so the app appears in "Open in…" for them.
	MimeTypes []string
	// ContentTypes are the UTIs (derived from MimeTypes) emitted as
	// LSItemContentTypes. iOS 14+ routes "Open in…" / share-sheet document
	// targets by UTI, not the legacy CFBundleTypeMIMETypes, so without these the
	// app never surfaces as a file handler (pre-rebrand tracker #622).
	ContentTypes []string
	// SceneDelegate writes the UIApplicationSceneManifest naming
	// iosSceneDelegateClass. It is false only for an app linked against a
	// bellui that predates the class (#1117).
	SceneDelegate bool
}

// mimeTypesToUTIs maps document MIME types to the iOS Uniform Type Identifiers
// used in LSItemContentTypes. Well-known types resolve to their system UTI;
// otherwise the top-level type picks a broad system UTI (text/image/audio/video
// → public.text/image/audio/movie), falling back to public.data. Deduplicated,
// order-preserving.
func mimeTypesToUTIs(mimes []string) []string {
	known := map[string]string{
		"text/plain":               "public.plain-text",
		"text/html":                "public.html",
		"text/csv":                 "public.comma-separated-values-text",
		"text/markdown":            "net.daringfireball.markdown",
		"text/xml":                 "public.xml",
		"application/xml":          "public.xml",
		"application/json":         "public.json",
		"application/pdf":          "com.adobe.pdf",
		"application/zip":          "public.zip-archive",
		"application/rtf":          "public.rtf",
		"application/octet-stream": "public.data",
		"image/png":                "public.png",
		"image/jpeg":               "public.jpeg",
		"image/gif":                "com.compuserve.gif",
		"image/tiff":               "public.tiff",
		"image/heic":               "public.heic",
		"image/svg+xml":            "public.svg-image",
		"audio/mpeg":               "public.mp3",
		"audio/wav":                "com.microsoft.waveform-audio",
		"video/mp4":                "public.mpeg-4",
		"video/quicktime":          "com.apple.quicktime-movie",
	}
	var out []string
	seen := map[string]bool{}
	add := func(uti string) {
		if uti != "" && !seen[uti] {
			seen[uti] = true
			out = append(out, uti)
		}
	}
	for _, m := range mimes {
		m = strings.ToLower(strings.TrimSpace(m))
		if uti, ok := known[m]; ok {
			add(uti)
			continue
		}
		switch {
		case strings.HasPrefix(m, "text/"):
			add("public.text")
		case strings.HasPrefix(m, "image/"):
			add("public.image")
		case strings.HasPrefix(m, "audio/"):
			add("public.audio")
		case strings.HasPrefix(m, "video/"):
			add("public.movie")
		default:
			add("public.data")
		}
	}
	return out
}

// plistEntry is one Info.plist key/value pair (a usage-description string).
type plistEntry struct {
	Key   string
	Value string
}

// sortedPlistEntries flattens the usage-description map into a slice sorted by
// key, so the generated Info.plist is deterministic (Go map iteration order is
// randomized) — reproducible builds and stable test golden output.
func sortedPlistEntries(m map[string]string) []plistEntry {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	entries := make([]plistEntry, len(keys))
	for i, k := range keys {
		entries[i] = plistEntry{Key: k, Value: m[k]}
	}
	return entries
}

// iosSceneDelegateClass is the UIWindowSceneDelegate in the toolkit's iOS
// runtime (internal/driver/mobile/app/darwin_ios.m) that the Info.plist's
// UIApplicationSceneManifest names. Apps built with the iOS 27 SDK do not
// launch without a scene manifest (#1117).
const iosSceneDelegateClass = "GoAppSceneDelegate"

var infoplistTmpl = template.Must(template.New("infoplist").Funcs(templates.XMLFuncs).Parse(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>en</string>
  <key>CFBundleExecutable</key>
  <string>main</string>
  <key>CFBundleIdentifier</key>
  <string>{{xml .BundleID}}</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  {{- if .Credit}}
  <key>NSHumanReadableCopyright</key>
  <string>{{xml .Credit}}</string>
  {{- end}}
  <key>CFBundleName</key>
  <string>{{xml .Name}}</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>{{xml .Version}}</string>
  <key>CFBundleSignature</key>
  <string>????</string>
  <key>CFBundleVersion</key>
  <string>{{.Build}}</string>
  <key>CFBundleIcons</key>
  <dict>
    <key>CFBundlePrimaryIcon</key>
    <dict>
      <key>CFBundleIconFiles</key>
      <array>
        <string>AppIcon60x60</string>
      </array>
      <key>CFBundleIconName</key>
      <string>AppIcon</string>
    </dict>
  </dict>
  <key>CFBundleIcons~ipad</key>
  <dict>
    <key>CFBundlePrimaryIcon</key>
    <dict>
      <key>CFBundleIconFiles</key>
      <array>
        <string>AppIcon60x60</string>
        <string>AppIcon76x76</string>
      </array>
      <key>CFBundleIconName</key>
      <string>AppIcon</string>
    </dict>
  </dict>
  <key>CFBundleIconName</key>
  <string>AppIcon</string>
  <key>LSRequiresIPhoneOS</key>
  <true/>
  {{- if .SceneDelegate}}
  <key>UIApplicationSceneManifest</key>
  <dict>
    <key>UIApplicationSupportsMultipleScenes</key>
    <false/>
    <key>UISceneConfigurations</key>
    <dict>
      <key>UIWindowSceneSessionRoleApplication</key>
      <array>
        <dict>
          <key>UISceneConfigurationName</key>
          <string>Default Configuration</string>
          <key>UISceneDelegateClassName</key>
          <string>` + iosSceneDelegateClass + `</string>
        </dict>
      </array>
    </dict>
  </dict>
  {{- end}}
  <key>UILaunchStoryboardName</key>
  <string>LaunchScreen</string>
  <key>UIRequiredDeviceCapabilities</key>
  <array>
    <string>arm64</string>
  </array>
  <key>UIRequiresFullScreen</key>
  <true/>
  <key>UISupportedInterfaceOrientations</key>
  <array>
    <string>UIInterfaceOrientationPortrait</string>
    <string>UIInterfaceOrientationLandscapeLeft</string>
    <string>UIInterfaceOrientationLandscapeRight</string>
  </array>
  <key>UISupportedInterfaceOrientations~ipad</key>
  <array>
    <string>UIInterfaceOrientationPortrait</string>
    <string>UIInterfaceOrientationPortraitUpsideDown</string>
    <string>UIInterfaceOrientationLandscapeLeft</string>
    <string>UIInterfaceOrientationLandscapeRight</string>
  </array>
{{- range .UsageDescriptions}}
  <key>{{xml .Key}}</key>
  <string>{{xml .Value}}</string>
{{- end}}
{{- if .URLSchemes}}
  <key>CFBundleURLTypes</key>
  <array>
    <dict>
      <key>CFBundleURLName</key>
      <string>{{xml .BundleID}}</string>
      <key>CFBundleURLSchemes</key>
      <array>
{{- range .URLSchemes}}
        <string>{{xml .}}</string>
{{- end}}
      </array>
    </dict>
  </array>
{{- end}}
{{- if .MimeTypes}}
  <key>CFBundleDocumentTypes</key>
  <array>
    <dict>
      <key>CFBundleTypeName</key>
      <string>{{xml .Name}} Document</string>
      <key>CFBundleTypeRole</key>
      <string>Editor</string>
      <key>LSHandlerRank</key>
      <string>Alternate</string>
{{- if .ContentTypes}}
      <key>LSItemContentTypes</key>
      <array>
{{- range .ContentTypes}}
        <string>{{xml .}}</string>
{{- end}}
      </array>
{{- end}}
      <key>CFBundleTypeMIMETypes</key>
      <array>
{{- range .MimeTypes}}
        <string>{{xml .}}</string>
{{- end}}
      </array>
    </dict>
  </array>
{{- end}}
</dict>
</plist>
`))

// iosProjectData is the data for the generated Xcode project, from the
// arguments and the build settings (IOSDeploymentTarget among them).
func iosProjectData(bundleID, cert, profile, teamID string, release bool) projPbxprojTmplData {
	projData := projPbxprojTmplData{
		BitcodeEnabled:   bitcodeEnabled,
		BundleID:         bundleID,
		Certificate:      cert,
		Debug:            !release,
		Profile:          profile,
		TeamID:           teamID,
		Type:             "Manual",
		DeploymentTarget: IOSDeploymentTarget(),
	}
	if profile == "" {
		projData.Certificate = "iPhone Developer"
		projData.Type = "Auto"
	}
	return projData
}

type projPbxprojTmplData struct {
	BitcodeEnabled bool
	BundleID       string
	Certificate    string
	Profile        string
	TeamID, Type   string
	Debug          bool
	// Entitlements is true when a main/main.entitlements file is generated (e.g.
	// for Associated Domains / Universal Links) and must be code-signed in.
	Entitlements bool
	// Embeds are the dynamic frameworks from ios/Frameworks the Embed
	// Frameworks build phase copies into the app and signs (#672).
	Embeds []iosEmbed
	// DeploymentTarget is the lowest iOS version the app runs on, from
	// IOSDeploymentTarget. It used to be a fixed 14.0, which Xcode 27 rejects
	// (#410).
	DeploymentTarget string
	// Localizations are the languages of the InfoPlist.strings variant group,
	// from ios_localized_usage_descriptions (bellui#2048).
	Localizations []iosLocalization
}

var projPbxprojTmpl = template.Must(template.New("projPbxproj").Parse(`// !$*UTF8*$!
{
  archiveVersion = 1;
  classes = {
  };
  objectVersion = 46;
  objects = {

/* Begin PBXBuildFile section */
    254BB84F1B1FD08900C56DE9 /* Images.xcassets in Resources */ = {isa = PBXBuildFile; fileRef = 254BB84E1B1FD08900C56DE9 /* Images.xcassets */; };
    254BB8681B1FD16500C56DE9 /* main in Resources */ = {isa = PBXBuildFile; fileRef = 254BB8671B1FD16500C56DE9 /* main */; };
    25FB30331B30FDEE0005924C /* assets in Resources */ = {isa = PBXBuildFile; fileRef = 25FB30321B30FDEE0005924C /* assets */; };
    B5E1F0D10000000000000000 /* PrivacyInfo.xcprivacy in Resources */ = {isa = PBXBuildFile; fileRef = B5E1F0D00000000000000000 /* PrivacyInfo.xcprivacy */; };
{{- if .Localizations}}
    B5E1F0E20000000000000000 /* InfoPlist.strings in Resources */ = {isa = PBXBuildFile; fileRef = B5E1F0E00000000000000000 /* InfoPlist.strings */; };
{{- end}}
{{- range .Embeds}}
    {{.BuildFile}} /* {{.Name}} in Embed Frameworks */ = {isa = PBXBuildFile; fileRef = {{.FileRef}} /* {{.Name}} */; settings = {ATTRIBUTES = (CodeSignOnCopy, RemoveHeadersOnCopy, ); }; };
{{- end}}
/* End PBXBuildFile section */

/* Begin PBXFileReference section */
    254BB83E1B1FD08900C56DE9 /* main.app */ = {isa = PBXFileReference; explicitFileType = wrapper.application; includeInIndex = 0; path = main.app; sourceTree = BUILT_PRODUCTS_DIR; };
    254BB8421B1FD08900C56DE9 /* Info.plist */ = {isa = PBXFileReference; lastKnownFileType = text.plist.xml; path = Info.plist; sourceTree = "<group>"; };
    254BB84E1B1FD08900C56DE9 /* Images.xcassets */ = {isa = PBXFileReference; lastKnownFileType = folder.assetcatalog; path = Images.xcassets; sourceTree = "<group>"; };
    254BB8671B1FD16500C56DE9 /* main */ = {isa = PBXFileReference; lastKnownFileType = "compiled.mach-o.executable"; path = main; sourceTree = "<group>"; };
    25FB30321B30FDEE0005924C /* assets */ = {isa = PBXFileReference; lastKnownFileType = folder; name = assets; path = main/assets; sourceTree = "<group>"; };
    B5E1F0D00000000000000000 /* PrivacyInfo.xcprivacy */ = {isa = PBXFileReference; lastKnownFileType = text.xml; path = PrivacyInfo.xcprivacy; sourceTree = "<group>"; };
{{- range .Localizations}}
    {{.FileRef}} /* {{.Lang}} */ = {isa = PBXFileReference; lastKnownFileType = text.plist.strings; name = "{{.Lang}}"; path = "{{.Lang}}.lproj/InfoPlist.strings"; sourceTree = "<group>"; };
{{- end}}
{{- range .Embeds}}
    {{.FileRef}} /* {{.Name}} */ = {isa = PBXFileReference; lastKnownFileType = wrapper.framework; name = "{{.Name}}"; path = "main/Frameworks/{{.Name}}"; sourceTree = "<group>"; };
{{- end}}
/* End PBXFileReference section */

/* Begin PBXGroup section */
    254BB8351B1FD08900C56DE9 = {
      isa = PBXGroup;
      children = (
        25FB30321B30FDEE0005924C /* assets */,
{{- range .Embeds}}
        {{.FileRef}} /* {{.Name}} */,
{{- end}}
        254BB8401B1FD08900C56DE9 /* main */,
        254BB83F1B1FD08900C56DE9 /* Products */,
      );
      sourceTree = "<group>";
      usesTabs = 0;
    };
    254BB83F1B1FD08900C56DE9 /* Products */ = {
      isa = PBXGroup;
      children = (
        254BB83E1B1FD08900C56DE9 /* main.app */,
      );
      name = Products;
      sourceTree = "<group>";
    };
    254BB8401B1FD08900C56DE9 /* main */ = {
      isa = PBXGroup;
      children = (
        254BB8671B1FD16500C56DE9 /* main */,
        254BB84E1B1FD08900C56DE9 /* Images.xcassets */,
        B5E1F0D00000000000000000 /* PrivacyInfo.xcprivacy */,
{{- if .Localizations}}
        B5E1F0E00000000000000000 /* InfoPlist.strings */,
{{- end}}
        254BB8411B1FD08900C56DE9 /* Supporting Files */,
      );
      path = main;
      sourceTree = "<group>";
    };
    254BB8411B1FD08900C56DE9 /* Supporting Files */ = {
      isa = PBXGroup;
      children = (
        254BB8421B1FD08900C56DE9 /* Info.plist */,
      );
      name = "Supporting Files";
      sourceTree = "<group>";
    };
/* End PBXGroup section */

{{- if .Localizations}}
/* Begin PBXVariantGroup section */
    B5E1F0E00000000000000000 /* InfoPlist.strings */ = {
      isa = PBXVariantGroup;
      children = (
{{- range .Localizations}}
        {{.FileRef}} /* {{.Lang}} */,
{{- end}}
      );
      name = InfoPlist.strings;
      sourceTree = "<group>";
    };
/* End PBXVariantGroup section */
{{- end}}

{{- if .Embeds}}
/* Begin PBXCopyFilesBuildPhase section */
    B5E1F0C00000000000000000 /* Embed Frameworks */ = {
      isa = PBXCopyFilesBuildPhase;
      buildActionMask = 2147483647;
      dstPath = "";
      dstSubfolderSpec = 10;
      files = (
{{- range .Embeds}}
        {{.BuildFile}} /* {{.Name}} in Embed Frameworks */,
{{- end}}
      );
      name = "Embed Frameworks";
      runOnlyForDeploymentPostprocessing = 0;
    };
/* End PBXCopyFilesBuildPhase section */
{{- end}}

/* Begin PBXNativeTarget section */
    254BB83D1B1FD08900C56DE9 /* main */ = {
      isa = PBXNativeTarget;
      buildConfigurationList = 254BB8611B1FD08900C56DE9 /* Build configuration list for PBXNativeTarget "main" */;
      buildPhases = (
        254BB83C1B1FD08900C56DE9 /* Resources */,
{{- if .Embeds}}
        B5E1F0C00000000000000000 /* Embed Frameworks */,
{{- end}}
      );
      buildRules = (
      );
      dependencies = (
      );
      name = main;
      productName = main;
      productReference = 254BB83E1B1FD08900C56DE9 /* main.app */;
      productType = "com.apple.product-type.application";
    };
/* End PBXNativeTarget section */

/* Begin PBXProject section */
    254BB8361B1FD08900C56DE9 /* Project object */ = {
      isa = PBXProject;
      attributes = {
        LastUpgradeCheck = 0630;
        ORGANIZATIONNAME = Developer;
        TargetAttributes = {
          254BB83D1B1FD08900C56DE9 = {
            CreatedOnToolsVersion = 6.3.1;
            DevelopmentTeam = {{.TeamID}};
            ProvisioningStyle = {{.Type}};
          };
        };
      };
      buildConfigurationList = 254BB8391B1FD08900C56DE9 /* Build configuration list for PBXProject "main" */;
      compatibilityVersion = "Xcode 3.2";
      developmentRegion = English;
      hasScannedForEncodings = 0;
      knownRegions = (
        en,
        Base,
{{- range .Localizations}}{{if ne .Lang "en"}}
        "{{.Lang}}",
{{- end}}{{end}}
      );
      mainGroup = 254BB8351B1FD08900C56DE9;
      productRefGroup = 254BB83F1B1FD08900C56DE9 /* Products */;
      projectDirPath = "";
      projectRoot = "";
      targets = (
        254BB83D1B1FD08900C56DE9 /* main */,
      );
    };
/* End PBXProject section */

/* Begin PBXResourcesBuildPhase section */
    254BB83C1B1FD08900C56DE9 /* Resources */ = {
      isa = PBXResourcesBuildPhase;
      buildActionMask = 2147483647;
      files = (
        25FB30331B30FDEE0005924C /* assets in Resources */,
        254BB8681B1FD16500C56DE9 /* main in Resources */,
        254BB84F1B1FD08900C56DE9 /* Images.xcassets in Resources */,
        B5E1F0D10000000000000000 /* PrivacyInfo.xcprivacy in Resources */,
{{- if .Localizations}}
        B5E1F0E20000000000000000 /* InfoPlist.strings in Resources */,
{{- end}}
      );
      runOnlyForDeploymentPostprocessing = 0;
    };
/* End PBXResourcesBuildPhase section */

/* Begin XCBuildConfiguration section */
    254BB8601B1FD08900C56DE9 /* Release */ = {
      isa = XCBuildConfiguration;
      buildSettings = {
        ALWAYS_SEARCH_USER_PATHS = NO;
        CLANG_CXX_LANGUAGE_STANDARD = "gnu++0x";
        CLANG_CXX_LIBRARY = "libc++";
        CLANG_ENABLE_MODULES = YES;
        CLANG_ENABLE_OBJC_ARC = YES;
        CLANG_WARN_BOOL_CONVERSION = YES;
        CLANG_WARN_CONSTANT_CONVERSION = YES;
        CLANG_WARN_DIRECT_OBJC_ISA_USAGE = YES_ERROR;
        CLANG_WARN_EMPTY_BODY = YES;
        CLANG_WARN_ENUM_CONVERSION = YES;
        CLANG_WARN_INT_CONVERSION = YES;
        CLANG_WARN_OBJC_ROOT_CLASS = YES_ERROR;
        CLANG_WARN_UNREACHABLE_CODE = YES;
        CLANG_WARN__DUPLICATE_METHOD_MATCH = YES;
        "CODE_SIGN_IDENTITY[sdk=iphoneos*]" = "{{.Certificate}}";
        COPY_PHASE_STRIP = NO;
        DEBUG_INFORMATION_FORMAT = "dwarf-with-dsym";
        ENABLE_NS_ASSERTIONS = NO;
        ENABLE_STRICT_OBJC_MSGSEND = YES;
        GCC_C_LANGUAGE_STANDARD = gnu99;
        GCC_NO_COMMON_BLOCKS = YES;
        GCC_WARN_64_TO_32_BIT_CONVERSION = YES;
        GCC_WARN_ABOUT_RETURN_TYPE = YES_ERROR;
        GCC_WARN_UNDECLARED_SELECTOR = YES;
        GCC_WARN_UNINITIALIZED_AUTOS = YES_AGGRESSIVE;
        GCC_WARN_UNUSED_FUNCTION = YES;
        GCC_WARN_UNUSED_VARIABLE = YES;
        IPHONEOS_DEPLOYMENT_TARGET = {{.DeploymentTarget}};
        MTL_ENABLE_DEBUG_INFO = {{if .Debug}}YES{{else}}NO{{end}};
        PRODUCT_BUNDLE_IDENTIFIER = {{.BundleID}};
        PROVISIONING_PROFILE_SPECIFIER = "{{.Profile}}";
        SDKROOT = iphoneos;
        TARGETED_DEVICE_FAMILY = "1,2";
        VALIDATE_PRODUCT = YES;
        {{if not .BitcodeEnabled}}ENABLE_BITCODE = NO;{{end}}
      };
      name = Release;
    };
    254BB8631B1FD08900C56DE9 /* Release */ = {
      isa = XCBuildConfiguration;
      buildSettings = {
        ASSETCATALOG_COMPILER_APPICON_NAME = AppIcon;
        {{if .Entitlements}}CODE_SIGN_ENTITLEMENTS = main/main.entitlements;{{end}}
        INFOPLIST_FILE = main/Info.plist;
        LD_RUNPATH_SEARCH_PATHS = "$(inherited) @executable_path/Frameworks";
        PRODUCT_NAME = "$(TARGET_NAME)";
      };
      name = Release;
    };
/* End XCBuildConfiguration section */

/* Begin XCConfigurationList section */
    254BB8391B1FD08900C56DE9 /* Build configuration list for PBXProject "main" */ = {
      isa = XCConfigurationList;
      buildConfigurations = (
        254BB8601B1FD08900C56DE9 /* Release */,
      );
      defaultConfigurationIsVisible = 0;
      defaultConfigurationName = Release;
    };
    254BB8611B1FD08900C56DE9 /* Build configuration list for PBXNativeTarget "main" */ = {
      isa = XCConfigurationList;
      buildConfigurations = (
        254BB8631B1FD08900C56DE9 /* Release */,
      );
      defaultConfigurationIsVisible = 0;
      defaultConfigurationName = Release;
    };
/* End XCConfigurationList section */
  };
  rootObject = 254BB8361B1FD08900C56DE9 /* Project object */;
}
`))

const contentsJSON = `{
  "images" : [
    {
      "idiom" : "iphone",
      "size" : "29x29",
      "scale" : "2x"
    },
    {
      "idiom" : "iphone",
      "size" : "29x29",
      "scale" : "3x"
    },
    {
      "idiom" : "iphone",
      "size" : "40x40",
      "scale" : "2x"
    },
    {
      "idiom" : "iphone",
      "size" : "40x40",
      "scale" : "3x"
    },
    {
      "idiom" : "iphone",
      "size" : "60x60",
      "scale" : "2x"
    },
    {
      "idiom" : "iphone",
      "size" : "60x60",
      "scale" : "3x"
    },
    {
      "idiom" : "ipad",
      "size" : "29x29",
      "scale" : "1x"
    },
    {
      "idiom" : "ipad",
      "size" : "29x29",
      "scale" : "2x"
    },
    {
      "idiom" : "ipad",
      "size" : "40x40",
      "scale" : "1x"
    },
    {
      "idiom" : "ipad",
      "size" : "40x40",
      "scale" : "2x"
    },
    {
      "idiom" : "ipad",
      "size" : "76x76",
      "scale" : "1x"
    },
    {
      "idiom" : "ipad",
      "size" : "76x76",
      "scale" : "2x"
    }
  ],
  "info" : {
    "version" : 1,
    "author" : "xcode"
  }
}
`

// rfc1034Label sanitizes the name to be usable in a uniform type identifier.
// The sanitization is similar to xcode's rfc1034identifier macro that
// replaces illegal characters (not conforming the rfc1034 label rule) with '-'.
func rfc1034Label(name string) string {
	// * Uniform type identifier:
	//
	// According to
	// https://developer.apple.com/library/ios/documentation/FileManagement/Conceptual/understanding_utis/understand_utis_conc/understand_utis_conc.html
	//
	// A uniform type identifier is a Unicode string that usually contains characters
	// in the ASCII character set. However, only a subset of the ASCII characters are
	// permitted. You may use the Roman alphabet in upper and lower case (A–Z, a–z),
	// the digits 0 through 9, the dot (“.”), and the hyphen (“-”). This restriction
	// is based on DNS name restrictions, set forth in RFC 1035.
	//
	// Uniform type identifiers may also contain any of the Unicode characters greater
	// than U+007F.
	//
	// Note: the actual implementation of xcode does not allow some unicode characters
	// greater than U+007f. In this implementation, we just replace everything non
	// alphanumeric with "-" like the rfc1034identifier macro.
	//
	// * RFC1034 Label
	//
	// <label> ::= <letter> [ [ <ldh-str> ] <let-dig> ]
	// <ldh-str> ::= <let-dig-hyp> | <let-dig-hyp> <ldh-str>
	// <let-dig-hyp> ::= <let-dig> | "-"
	// <let-dig> ::= <letter> | <digit>
	const surrSelf = 0x10000
	begin := false

	var res []rune
	for i, r := range name {
		if r == '.' && !begin {
			continue
		}
		begin = true

		switch {
		case 'a' <= r && r <= 'z', 'A' <= r && r <= 'Z':
			res = append(res, r)
		case '0' <= r && r <= '9':
			if i == 0 {
				res = append(res, '-')
			} else {
				res = append(res, r)
			}
		default:
			if r < surrSelf {
				res = append(res, '-')
			} else {
				res = append(res, '-', '-')
			}
		}
	}
	return string(res)
}
