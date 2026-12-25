// Copyright 2015 The Go Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mobile

import (
	"bytes"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/belluikit/bellui/cmd/bellui/internal/mobile/binres"
	"github.com/belluikit/bellui/cmd/bellui/internal/templates"
	"github.com/belluikit/bellui/cmd/bellui/internal/util"
	"golang.org/x/tools/go/packages"
)

type manifestTmplData struct {
	JavaPkgPath  string
	Name         string
	Debug        bool
	LibName      string
	Version      string
	Build        int
	AdaptiveIcon bool
	URLSchemes   []string
	MimeTypes    []string
	Credit       string // the default icon's attribution, as a meta-data entry
}

// androidManifestData returns the AndroidManifest.xml bytes for the build: the
// project's own manifest if present (returning the library name parsed from it),
// otherwise one generated from the template. Split out of goAndroidBuild to keep
// that function under the cyclomatic-complexity cap.
func androidManifestData(dir, bundleID, appName, libName, version string, build int,
	iconFG, iconBG, iconMono string,
) (manifestData []byte, outLibName string, err error) {
	manifestPath := filepath.Join(dir, "AndroidManifest.xml")
	manifestData, err = os.ReadFile(filepath.Clean(manifestPath))
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, libName, err
		}

		foreground, _, _ := detectAdaptiveIcons(dir, iconFG, iconBG, iconMono)
		adaptive := foreground != "" && util.Exists(foreground)

		buf := new(bytes.Buffer)
		buf.WriteString(`<?xml version="1.0" encoding="utf-8"?>`)
		err = templates.ManifestAndroid.Execute(buf, manifestTmplData{
			JavaPkgPath:  bundleID,
			Name:         strings.Title(appName), //lint:ignore SA1019 It is fine for our uses.
			Debug:        !buildRelease,
			LibName:      libName,
			Version:      version,
			Build:        build,
			AdaptiveIcon: adaptive,
			URLSchemes:   buildURLSchemes,
			MimeTypes:    buildFileMimeTypes,
			Credit:       buildIconCredit,
		})
		if err != nil {
			return nil, libName, err
		}
		manifestData = buf.Bytes()
		if buildV {
			fmt.Fprintf(os.Stderr, "generated AndroidManifest.xml:\n%s\n", manifestData)
		}
		return manifestData, libName, nil
	}
	outLibName, err = manifestLibName(manifestData)
	if err != nil {
		return nil, libName, fmt.Errorf("error parsing %s: %v", manifestPath, err)
	}
	return withManifestVersion(manifestData, build, version), outLibName, nil
}

// withManifestVersion sets android:versionCode and android:versionName on an
// app's own manifest to the build's -app-build and -app-version, when given
// (SetAndroidVersionGiven), replacing values the manifest has, and says so on
// stderr when they differ. aapt2's --version-code only fills a missing value,
// and the binres path reads the manifest alone, so a manifest's own numbers
// otherwise won silently, and Play refuses a version code it has seen
// (#1114).
func withManifestVersion(manifest []byte, build int, version string) []byte {
	if buildVersionCodeGiven {
		manifest = withManifestAttr(manifest, "android:versionCode", fmt.Sprint(build), "-app-build")
	}
	if buildVersionNameGiven {
		manifest = withManifestAttr(manifest, "android:versionName", version, "-app-version")
	}
	return manifest
}

// manifestStartTag matches the <manifest> start tag.
var manifestStartTag = regexp.MustCompile(`<manifest[\s>]`)

// withManifestAttr sets attr on <manifest> to value, which flag supplied.
func withManifestAttr(manifest []byte, attr, value, flag string) []byte {
	s := string(manifest)
	loc := manifestStartTag.FindStringIndex(s)
	if loc == nil {
		return manifest
	}
	start := loc[0]
	end := strings.Index(s[start:], ">")
	if end < 0 {
		return manifest
	}
	end += start
	var escaped strings.Builder
	_ = xml.EscapeText(&escaped, []byte(value))
	existing := regexp.MustCompile(`\s` + regexp.QuoteMeta(attr) + `\s*=\s*("[^"]*"|'[^']*')`)
	if m := existing.FindStringSubmatchIndex(s[start:end]); m != nil {
		old := s[start+m[2]+1 : start+m[3]-1]
		if old == escaped.String() {
			return manifest
		}
		fmt.Fprintf(os.Stderr, "bellui: warning: AndroidManifest.xml sets %s=%q; the package uses %q, from %s or manifest.pxf\n", attr, old, value, flag)
		return []byte(s[:start+m[2]] + `"` + escaped.String() + `"` + s[start+m[3]:])
	}
	at := start + len("<manifest")
	return []byte(s[:at] + " " + attr + `="` + escaped.String() + `"` + s[at:])
}

// androidPageSizeLDFLAG links native libraries with 16 KB page alignment.
// Devices with 16 KB pages cannot load a library aligned for 4 KB, and Google
// Play requires the alignment for apps targeting Android 15 and up. NDKs before
// r28 link for 4 KB pages by default; the flag is harmless on later ones
// (#626).
const androidPageSizeLDFLAG = "-Wl,-z,max-page-size=16384"

// androidLinkEnv returns the CGO_LDFLAGS an Android build runs with: the
// user's own, then the page alignment. Every build gets it, not only release:
// an APK installed while testing runs on the same devices.
func androidLinkEnv(userLDFLAGS string) []string {
	return []string{"CGO_LDFLAGS=" + strings.TrimSpace(userLDFLAGS+" "+androidPageSizeLDFLAG)}
}

func goAndroidBuild(pkg *packages.Package, bundleID string, androidArchs []string,
	iconPath, appName, version string, build, target int, release, distribution bool, iconFG, iconBG, iconMono string,
) (map[string]bool, error) {
	env := androidLinkEnv(os.Getenv("CGO_LDFLAGS"))

	ndkRoot, err := ndkRoot()
	if err != nil {
		return nil, err
	}
	libName := androidPkgName(appName)

	// TODO(hajimehoshi): This works only with Go tools that assume all source files are in one directory.
	// Fix this to work with other Go tools.
	dir := filepath.Dir(pkg.GoFiles[0])

	var manifestData []byte
	manifestData, libName, err = androidManifestData(dir, bundleID, appName, libName, version, build, iconFG, iconBG, iconMono)
	if err != nil {
		return nil, err
	}

	// Elements the app marks tools:node="remove" leave the manifest here,
	// whether or not a library brings them (#1168).
	manifestData, removed, err := withoutRemovedElements(manifestData)
	if err != nil {
		return nil, fmt.Errorf("AndroidManifest.xml: %w", err)
	}

	// Library dependencies from android/libs (#672): merged into the
	// manifest, linked with aapt2 and dexed below.
	libs, err := prepareAndroidLibs(dir, manifestData, removed, androidArchs, libName, iconPath, iconFG, iconBG, iconMono,
		target, build, version)
	if err != nil {
		return nil, err
	}

	libFiles := []string{}
	nmpkgs := make(map[string]map[string]bool) // map: arch -> extractPkgs' output

	for _, arch := range androidArchs {
		files, pkgs, err := buildAndroidLib(pkg, arch, libName, env, ndkRoot, release)
		if err != nil {
			return nil, err
		}
		nmpkgs[arch] = pkgs
		libFiles = append(libFiles, files...)
	}
	libFiles, err = withAARNativeFiles(libFiles, libs.nativeFiles)
	if err != nil {
		return nil, err
	}

	// Only a distribution build ("bellui release") produces the .aab store
	// bundle; a --release package stays an installable .apk (#144).
	ext := ".apk"
	if distribution {
		ext = ".aab"
	}
	if buildO == "" {
		buildO = androidPkgName(appName) + ext
	}
	if !strings.HasSuffix(buildO, ext) {
		return nil, fmt.Errorf("output file name %q does not end in '%s", buildO, ext)
	}

	var out io.Writer
	var apkFile *os.File
	if !buildN {
		apkFile, err = os.Create(buildO[:len(buildO)-3] + "apk")
		if err != nil {
			return nil, err
		}
		defer func() {
			if apkFile != nil {
				_ = apkFile.Close()
			}
		}()
		out = apkFile
	}

	shrink := javaShrink(release, libs)
	appDex, err := mergeAppJavaDex(dir, libs.libs.jars, libs.rJava(), shrink)
	if err != nil {
		return nil, err
	}
	mapping := ""
	if shrink != nil && appDex != nil {
		mapping = shrink.mapping
	}

	apkw, err := buildAPK(out, nmpkgs, libFiles, androidArchs, appDex)
	if err != nil {
		return nil, err
	}
	err = addAssets(apkw, manifestData, dir, iconPath, target, build, version, iconFG, iconBG, iconMono, libs)
	if err != nil {
		return nil, err
	}

	// TODO: add gdbserver to apk?

	if !buildN {
		if err := apkw.Close(); err != nil {
			return nil, err
		}
		// Closed before the re-sign below: on Windows zipalign's output
		// cannot be renamed over a file that is still open ("Access is
		// denied", #714).
		err = apkFile.Close()
		apkFile = nil
		if err != nil {
			return nil, err
		}
	}
	if !distribution && !buildN {
		// The built-in Writer only applies an APK Signature Scheme v1 (JAR)
		// signature, which Android 11+ (API >= 30) rejects at install. Re-sign
		// the debug APK with apksigner (v1+v2) so `bellui package` output installs
		// directly on modern devices — required for the plain debug build
		// and just as much for a --release one (non-debuggable, still
		// debug-key-signed so it sideloads, #144). Only
		// a distribution build skips this: its signing belongs to the caller's
		// keystore in `bellui release`.
		apkPath := buildO[:len(buildO)-3] + "apk"
		if err := resignDebugAPK(apkPath); err != nil {
			return nil, err
		}
	}
	if distribution {
		_, err := exec.LookPath("bundletool")
		if err != nil {
			_, _ = fmt.Fprint(os.Stderr, "Required command 'bundletool' not found when building Android for release.\n")
			_, _ = fmt.Fprint(os.Stderr, "For more information see https://developer.android.com/tools/bundletool.\n")
			return nil, fmt.Errorf("bundletool: command not found")
		}
		err = convertAPKToAAB(buildO, mapping)
		if err != nil {
			return nil, err
		}
	}
	if mapping != "" {
		// Beside the package, to read a stack trace from a phone with
		// retrace; Play reads the copy in the bundle.
		if err := util.CopyFile(mapping, mappingPath(buildO)); err != nil {
			return nil, err
		}
	}

	// TODO: return nmpkgs
	return nmpkgs[androidArchs[0]], nil
}

// detectAdaptiveIcons checks for adaptive icon layers based on metadata or convention
// Returns: foreground path, background path, monochrome path (empty strings if not found)
func detectAdaptiveIcons(dir, foreground, background, monochrome string) (string, string, string) {
	if !util.Exists(foreground) {
		foreground = filepath.Join(dir, "Icon-foreground.png")
	}
	if !util.Exists(background) {
		background = filepath.Join(dir, "Icon-background.png")
	}
	if !util.Exists(monochrome) {
		monochrome = filepath.Join(dir, "Icon-monochrome.png")
	}

	if !util.Exists(foreground) {
		return "", "", ""
	}

	fg := foreground
	bg := ""
	if util.Exists(background) {
		bg = background
	}
	mono := ""
	if util.Exists(monochrome) {
		mono = monochrome
	}
	return fg, bg, mono
}

func addAssets(apkw *Writer, manifestData []byte, dir, iconPath string, target int, versionCode int,
	versionName, iconFG, iconBG, iconMono string, libs *preparedLibs,
) error {
	written := map[string]bool{}
	// Add any assets.
	var arsc struct {
		iconPath string
	}
	arsc.iconPath = iconPath
	assetsDir := filepath.Join(dir, "assets")
	assetsDirExists := true
	fi, err := os.Stat(assetsDir)
	if err != nil {
		if os.IsNotExist(err) {
			assetsDirExists = false
		} else {
			return err
		}
	} else {
		assetsDirExists = fi.IsDir()
	}
	if assetsDirExists {
		// if assets is a symlink, follow the symlink.
		assetsDir, err = filepath.EvalSymlinks(assetsDir)
		if err != nil {
			return err
		}
		err = filepath.WalkDir(assetsDir, func(path string, info fs.DirEntry, err error) error {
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

			if rel, err := filepath.Rel(assetsDir, path); rel == "icon.png" && err == nil {
				arsc.iconPath = path
				// TODO returning here does not write the assets/icon.png to the final assets output,
				// making it unavailable via the assets API. Should the file be duplicated into assets
				// or should assets API be able to retrieve files from the generated resource table?
				return nil
			}

			name := "assets/" + filepath.ToSlash(path[len(assetsDir)+1:])
			written[name] = true
			return apkwWriteFile(name, path, apkw)
		})
		if err != nil {
			return fmt.Errorf("asset %v", err)
		}
	}

	if err := libs.libs.writeLibraryAssets(apkw, written); err != nil {
		return err
	}
	if libs.linked != nil {
		// Library resources were linked with the app's before dexing, so
		// their R classes could be compiled in (#672).
		return writeLinkedResources(apkw, libs.linked)
	}

	iconForeground, iconBackground, iconMonochrome := detectAdaptiveIcons(dir, iconFG, iconBG, iconMono)

	// No adaptive icons, use legacy build
	if iconForeground == "" {
		return legacyAddAssets(apkw, manifestData, arsc.iconPath, target)
	}

	// Use iconForeground as background if no separate background provided
	if iconBackground == "" {
		iconBackground = iconForeground
	}

	// Compile adaptive icon resources with aapt2
	arscPath, resDir, compiledManifestPath, err := compileAndroidResources(
		tmpdir,
		manifestData,
		arsc.iconPath,
		iconForeground,
		iconBackground,
		iconMonochrome,
		target,
		versionCode,
		versionName,
	)
	if err != nil {
		return fmt.Errorf("failed to compile adaptive icon resources: %w", err)
	}

	w, err := apkwCreate("resources.arsc", apkw)
	if err != nil {
		return err
	}
	arscData, err := os.ReadFile(arscPath)
	if err != nil {
		return err
	}
	if _, err := w.Write(arscData); err != nil {
		return err
	}

	err = filepath.Walk(resDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		relPath, err := filepath.Rel(resDir, path)
		if err != nil {
			return err
		}
		// Zip entries use forward slashes; filepath.Rel gives backslashes
		// on Windows, which Android does not read as directories.
		return apkwWriteFile("res/"+filepath.ToSlash(relPath), path, apkw)
	})
	if err != nil {
		return fmt.Errorf("failed to write res directory: %w", err)
	}

	return apkwWriteFile("AndroidManifest.xml", compiledManifestPath, apkw)
}

func legacyAddAssets(apkw *Writer, manifestData []byte, iconPath string, target int) error {
	// Legacy single icon mode using binres
	bxml, err := binres.UnmarshalXML(bytes.NewReader(manifestData), iconPath != "", buildAndroidMinSDK, target)
	if err != nil {
		return err
	}

	// generate resources.arsc identifying single xxxhdpi icon resource.
	if iconPath != "" {
		pkgname, err := bxml.RawValueByName("manifest", xml.Name{Local: "package"})
		if err != nil {
			return err
		}
		tbl, name := binres.NewMipmapTable(pkgname)
		if err := apkwWriteFile(name, iconPath, apkw); err != nil {
			return err
		}
		w, err := apkwCreate("resources.arsc", apkw)
		if err != nil {
			return err
		}
		bin, err := tbl.MarshalBinary()
		if err != nil {
			return err
		}
		if _, err := w.Write(bin); err != nil {
			return err
		}
	}

	w, err := apkwCreate("AndroidManifest.xml", apkw)
	if err != nil {
		return err
	}
	bin, err := bxml.MarshalBinary()
	if err != nil {
		return err
	}
	if _, err := w.Write(bin); err != nil {
		return err
	}
	return nil
}

// buildAndroidLib builds the app's library for one architecture, with the
// shared libraries it loads from its Go modules beside it. It returns their
// APK paths, the app's library last, and the packages extractPkgs found.
func buildAndroidLib(pkg *packages.Package, arch, libName string, env []string, ndkRoot string, release bool) ([]string, map[string]bool, error) {
	toolchain := ndk.Toolchain(arch)
	libPath := "lib/" + toolchain.abi + "/lib" + libName + ".so"
	libAbsPath := filepath.Join(tmpdir, libPath)
	if err := mkdir(filepath.Dir(libAbsPath)); err != nil {
		return nil, nil, err
	}
	// If building release and no ldflags are set then remove the useless debug and DWARF build options
	if release && buildLdflags == "" {
		buildLdflags = "-w" // not -s: extractPkgs reads the symbols, and stripLibrary drops them after
	}
	err := goBuild(
		pkg.PkgPath,
		append(env, androidEnv[arch]...),
		"-buildmode=c-shared",
		"-o", libAbsPath,
	)
	if err != nil {
		return nil, nil, err
	}
	if !buildN {
		if err := checkActivityNatives(libAbsPath); err != nil {
			return nil, nil, err
		}
	}
	pkgs, err := extractPkgs(toolchain.Path(ndkRoot, "nm"), libAbsPath)
	if err != nil {
		return nil, nil, err
	}
	files, err := bundleAndroidSharedLibs(libAbsPath, "lib/"+toolchain.abi)
	if err != nil {
		return nil, nil, err
	}
	if release {
		if err := stripLibrary(toolchain.Path(ndkRoot, "strip"), libAbsPath); err != nil {
			return nil, nil, err
		}
	}
	return append(files, libPath), pkgs, nil
}

// withAARNativeFiles adds the native libraries of android/libs' AARs to the
// APK's. Two zip entries of one name install whichever the reader keeps, so
// one the app's Go modules also bundle is an error.
func withAARNativeFiles(libFiles, native []string) ([]string, error) {
	for _, f := range native {
		if slices.Contains(libFiles, f) {
			return nil, fmt.Errorf("android/libs: an AAR ships %s, which the app's Go modules also bundle", f)
		}
	}
	return append(libFiles, native...), nil
}

// bundleAndroidSharedLibs copies the shared libraries the app's library lib
// loads from its Go modules (goffmpeg's FFmpeg, #1122) into abiDir, the
// lib/<abi> directory under tmpdir that lib sits in, and returns their APK
// paths. Android loads an app library's dependencies from the same
// directory, by the names it lists (DT_NEEDED). The libraries go in as they
// are: they arrive linked for 16 KB pages, and the APK writer stores every
// .so uncompressed on a 16 KB boundary like the app's own.
func bundleAndroidSharedLibs(lib, abiDir string) ([]string, error) {
	dirs, err := util.SharedLibDirs(lib)
	if err != nil || len(dirs) == 0 {
		return nil, err
	}
	return copyAndroidSharedLibs(lib, dirs, abiDir)
}

// copyAndroidSharedLibs copies what lib loads from dirs into abiDir under
// tmpdir, for bundleAndroidSharedLibs.
func copyAndroidSharedLibs(lib string, dirs []string, abiDir string) ([]string, error) {
	found, err := util.SharedLibs(lib, dirs)
	if err != nil {
		return nil, err
	}
	if len(found) > 0 {
		if err := mkdir(filepath.Join(tmpdir, abiDir)); err != nil {
			return nil, err
		}
	}
	var files, names []string
	for _, l := range found {
		dst := abiDir + "/" + l.Name
		if buildX {
			printcmd("cp %s %s", l.Path, filepath.Join("$WORK", dst))
		}
		if err := util.CopyExeFile(l.Path, filepath.Join(tmpdir, dst)); err != nil {
			return nil, fmt.Errorf("copying %s: %w", l.Name, err)
		}
		files = append(files, dst)
		names = append(names, l.Name)
	}
	if len(files) > 0 {
		log.Printf("bundled %s in %s", strings.Join(names, ", "), abiDir)
	}
	return files, nil
}

// stripLibrary removes a built library's symbol tables, which are about an
// eighth of its size. The dynamic symbols that Android loads it by stay, and so
// does the Go function table, so a panic's stack trace still names its functions.
func stripLibrary(strip, path string) error {
	return runCmd(exec.Command(strip, "--strip-all", path))
}

func buildAPK(out io.Writer, nmpkgs map[string]map[string]bool, libFiles []string, androidArchs []string, appDex []string) (*Writer, error) {
	block, _ := pem.Decode([]byte(debugCert))
	if block == nil {
		return nil, errors.New("no debug cert")
	}
	privKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	var apkw *Writer
	if !buildN {
		apkw = NewWriter(out, privKey)
	}

	if len(appDex) > 0 {
		// The app shipped android/*.java or android/libs; use the merged dex
		// (built-in + app + libraries), which d8 may split over several files.
		for _, dex := range appDex {
			if err := apkwWriteFile(filepath.Base(dex), dex, apkw); err != nil {
				return nil, err
			}
		}
	} else {
		w, err := apkwCreate("classes.dex", apkw)
		if err != nil {
			return nil, err
		}
		dexData, err := base64.StdEncoding.DecodeString(dexStr)
		if err != nil {
			log.Fatalf("internal error bad dexStr: %v", err)
		}
		if _, err := w.Write(dexData); err != nil {
			return nil, err
		}
	}

	for _, libFile := range libFiles {
		if err := apkwWriteFile(libFile, filepath.Join(tmpdir, libFile), apkw); err != nil {
			return nil, err
		}
	}

	for _, arch := range androidArchs {
		toolchain := ndk.Toolchain(arch)
		if nmpkgs[arch]["github.com/belluikit/bellui/internal/driver/mobile/exp/audio/al"] {
			dst := "lib/" + toolchain.abi + "/libopenal.so"
			if slices.Contains(libFiles, dst) {
				// An AAR in android/libs ships its own libopenal.so; a zip with
				// two entries of one name installs whichever the reader keeps.
				return nil, fmt.Errorf("android/libs: an AAR ships %s, which the exp/audio/al package also bundles", dst)
			}
			src := filepath.Join(gomobilepath, dst)
			if _, err := os.Stat(src); err != nil {
				return nil, errors.New("the Android requires the github.com/belluikit/bellui/internal/driver/mobile/exp/audio/al, but the OpenAL libraries was not found. Please run gomobile init with the -openal Flag pointing to an OpenAL source directory")
			}
			if err := apkwWriteFile(dst, src, apkw); err != nil {
				return nil, err
			}
		}
	}
	return apkw, nil
}

// resignDebugAPK adds an APK Signature Scheme v2 (+v1) signature to the debug
// APK with apksigner, using the built-in debug key. The internal Writer only
// produces a v1 (JAR) signature, which Android 11+ (API >= 30) refuses to
// install ("No signature found in package of version 2 or newer"). Re-signing
// makes `bellui package` output install directly on modern devices.
//
// It is a no-op that only warns (does not fail the build) when the Android
// build-tools are unavailable, so builds on machines without an SDK still work.
func resignDebugAPK(apkPath string) error {
	apksigner, err := util.AndroidBuildTool("apksigner")
	if err != nil {
		if p, err := exec.LookPath("apksigner"); err == nil {
			apksigner = p
		} else {
			fmt.Fprintln(os.Stderr, "bellui: warning: apksigner not found in the Android build-tools; "+
				"the debug APK carries only a v1 signature and will not install on Android 11+ (API >= 30). "+
				"Install the Android build-tools, or re-sign the APK with apksigner.")
			return nil
		}
	}

	keyPath, certPath, cleanup, err := writeDebugSigningFiles()
	if err != nil {
		return err
	}
	defer cleanup()

	// apksigner preserves the alignment of its input, so zipalign (uncompressed
	// entries to 4 bytes) must run before signing. The Writer already 4-aligns,
	// but align defensively when the tool is present.
	if zipalign, err := util.AndroidBuildTool("zipalign"); err == nil {
		aligned := apkPath + ".aligned"
		cmd := exec.Command(zipalign, "-f", "4", apkPath, aligned)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("zipalign debug apk: %w", err)
		}
		if err := os.Rename(aligned, apkPath); err != nil {
			return err
		}
	}

	cmd, err := util.Command(apksigner, "sign",
		"--key", keyPath, "--cert", certPath,
		"--v1-signing-enabled", "true", "--v2-signing-enabled", "true",
		apkPath)
	if err != nil {
		return fmt.Errorf("apksigner sign debug apk: %w", err)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("apksigner sign debug apk: %w", err)
	}
	_ = os.Remove(apkPath + ".idsig") // apksigner sidecar, not needed to install
	return nil
}

// writeDebugSigningFiles writes the built-in debug key (PKCS#8 DER) and a
// matching self-signed certificate (DER) to temp files for apksigner's
// --key/--cert. The certificate is deterministic (fixed serial/subject/validity,
// identical to the internal JAR signer's) so every build produces the same
// signing identity and installed debug apps stay upgradable in place.
//
// It stays SHA-1 for that reason (#1860). Android compares the certificate's
// bytes, so the same certificate signed with SHA-256 is refused over an
// installed app (INSTALL_FAILED_UPDATE_INCOMPATIBLE, measured on Android 14)
// until that app is uninstalled, data included. A stronger signature would
// protect nobody: the key is public, and only debug builds use it. If Android
// ever refuses SHA-1 here, "apksigner rotate" gives a proof that lets the new
// certificate install over the old one from Android 9.
func writeDebugSigningFiles() (keyPath, certPath string, cleanup func(), err error) {
	block, _ := pem.Decode([]byte(debugCert))
	if block == nil {
		return "", "", nil, errors.New("no debug cert")
	}
	priv, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return "", "", nil, err
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return "", "", nil, err
	}

	// Same identity the internal signPKCS7 uses, so the signing cert is stable.
	template := &x509.Certificate{
		SerialNumber:       big.NewInt(0x5462c4dd),
		SignatureAlgorithm: x509.SHA1WithRSA,
		Subject:            pkix.Name{CommonName: "gomobile"},
		NotBefore:          time.Date(2013, time.January, 1, 12, 0, 0, 0, time.UTC),
		NotAfter:           time.Date(2120, time.January, 1, 12, 0, 0, 0, time.UTC),
	}
	certDER, err := x509.CreateCertificate(rand.Reader, template, template, priv.Public(), priv)
	if err != nil {
		return "", "", nil, err
	}

	keyPath = filepath.Join(tmpdir, "bellui-debug.pk8")
	if err := os.WriteFile(keyPath, keyDER, 0o600); err != nil {
		return "", "", nil, err
	}
	certPath = filepath.Join(tmpdir, "bellui-debug.x509.der")
	if err := os.WriteFile(certPath, certDER, 0o600); err != nil {
		_ = os.Remove(keyPath)
		return "", "", nil, err
	}
	cleanup = func() {
		_ = os.Remove(keyPath)
		_ = os.Remove(certPath)
	}
	return keyPath, certPath, cleanup, nil
}

// javaShrink says how a build shrinks its Java: a release build with R8, so
// that a store build's libraries aren't shipped whole (bellui#2099); nil, for
// the others, which d8 dexes as they are, more quickly.
func javaShrink(release bool, libs *preparedLibs) *r8Inputs {
	if !release || buildN {
		return nil
	}
	return &r8Inputs{rules: libs.r8Rules(), mapping: filepath.Join(tmpdir, "mapping.txt")}
}

// mergeAppJavaDex compiles any android/*.java the app ships in its main package
// directory, plus extraJava (the R classes generated for library resources),
// against android.jar and the library jars, then merges the classes and the
// jars with bellui's built-in dex. It returns the dex files d8 wrote
// (classes.dex, then classes2.dex… when the methods overflow one file), or nil
// when the app ships neither android/*.java nor android/libs (the common
// case), in which case the built-in dex is used unchanged. With shrink, R8
// takes the place of d8 (r8Dex).
//
// This lets apps provide small JNI shims (e.g. a LocationListener for GPS)
// and library dependencies (#672) without a gradle project: drop a .java in
// <appdir>/android/, or a .jar/.aar in <appdir>/android/libs/, and `bellui
// package` compiles and bundles it. Requires ANDROID_HOME (javac + android.jar)
// and the build-tools (d8) on the system.
func mergeAppJavaDex(dir string, jars, extraJava []string, shrink *r8Inputs) ([]string, error) {
	appJava, err := filepath.Glob(filepath.Join(dir, "android", "*.java"))
	if err != nil {
		return nil, err
	}
	if len(appJava) == 0 && len(jars) == 0 {
		// Nothing would read the R classes: an app whose only extra is
		// android/res keeps the built-in dex (#928).
		return nil, nil
	}
	javaFiles := append(slices.Clip(appJava), extraJava...)
	if buildN {
		// -n only prints commands; javac and d8 would write under the
		// literal "$WORK".
		if shrink != nil {
			printcmd("# javac android/*.java and shrink them with android/libs and the activity with r8 into classes*.dex (not run under -n)")
		} else {
			printcmd("# javac android/*.java and d8 them with android/libs into classes*.dex (not run under -n)")
		}
		return nil, nil
	}

	androidHome := os.Getenv("ANDROID_HOME")
	if androidHome == "" {
		return nil, errors.New("found android/*.java or android/libs but ANDROID_HOME is not set (needed to compile app Java)")
	}
	// The same android.jar aapt2 links the resources against: javac, d8 and
	// aapt2 must agree on one platform.
	androidJar, err := binres.LatestAPIResourcesPath()
	if err != nil {
		return nil, err
	}

	classFiles, err := compileAppJava(javaFiles, jars, androidJar)
	if err != nil {
		return nil, err
	}
	if shrink != nil {
		return r8Dex(dir, appJava, classFiles, jars, androidJar, shrink)
	}

	// Write bellui's built-in dex so d8 can merge into it.
	baseDex := filepath.Join(tmpdir, "bellui-classes.dex")
	builtin, err := base64.StdEncoding.DecodeString(dexStr)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(baseDex, builtin, 0o644); err != nil {
		return nil, err
	}

	// d8 merges the built-in dex, the app classes and the library jars.
	// android.jar is the library d8 desugars against (default and static
	// interface methods in library bytecode need it).
	outDir := filepath.Join(tmpdir, "appdex")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	d8, err := util.AndroidBuildTool("d8")
	if err != nil {
		return nil, err
	}
	d8Args := []string{"--min-api", fmt.Sprint(buildAndroidMinSDK), "--lib", androidJar, "--output", outDir, baseDex}
	d8Args = append(d8Args, classFiles...)
	d8Args = append(d8Args, jars...)
	if out, err := runD8(d8, d8Args); err != nil {
		os.Stderr.Write(out)
		return nil, fmt.Errorf("d8 merge app dex: %w", err)
	}
	dexes, err := filepath.Glob(filepath.Join(outDir, "classes*.dex"))
	if err != nil {
		return nil, err
	}
	if len(dexes) == 0 {
		return nil, fmt.Errorf("d8 wrote no dex to %s", outDir)
	}
	sort.Strings(dexes) // classes.dex sorts before classes2.dex
	return dexes, nil
}

// runD8 runs d8 with args passed in an argument file (one per line, read
// verbatim). An app's class files and jars are one argument each, which on
// Windows would soon outgrow the 8191 characters cmd.exe allows the d8.bat
// command line; the file also keeps the paths away from cmd.exe's quoting.
func runD8(d8 string, args []string) ([]byte, error) {
	for _, a := range args {
		if strings.ContainsAny(a, "\r\n") {
			return nil, fmt.Errorf("cannot pass %q to d8: an argument file holds one argument per line", a)
		}
	}
	argFile := filepath.Join(tmpdir, "d8-args.txt")
	if err := os.WriteFile(argFile, []byte(strings.Join(args, "\n")+"\n"), 0o644); err != nil {
		return nil, err
	}
	cmd, err := util.Command(d8, "@"+argFile)
	if err != nil {
		return nil, err
	}
	return cmd.CombinedOutput()
}

// compileAppJava runs javac over javaFiles with the jars on the classpath and
// returns the .class files it wrote. No sources means no classes.
func compileAppJava(javaFiles, jars []string, androidJar string) ([]string, error) {
	if len(javaFiles) == 0 {
		return nil, nil
	}
	work := filepath.Join(tmpdir, "appjava")
	if err := os.MkdirAll(work, 0o755); err != nil {
		return nil, err
	}
	// core-lambda-stubs.jar holds the java.lang.invoke classes that javac
	// needs to compile a lambda and android.jar lacks; d8 then desugars the
	// lambda. The Android Gradle plugin puts it on the boot classpath too.
	boot := androidJar
	if stubs := filepath.Join(util.AndroidBuildToolsPath(), "core-lambda-stubs.jar"); util.Exists(stubs) {
		boot += string(os.PathListSeparator) + stubs
	}
	javacArgs := []string{"-source", "1.8", "-target", "1.8", "-bootclasspath", boot, "-d", work}
	if len(jars) > 0 {
		javacArgs = append(javacArgs, "-classpath", strings.Join(jars, string(os.PathListSeparator)))
	}
	javacArgs = append(javacArgs, javaFiles...)
	if out, err := exec.Command("javac", javacArgs...).CombinedOutput(); err != nil {
		os.Stderr.Write(out)
		return nil, fmt.Errorf("javac app android sources: %w", err)
	}

	var classFiles []string
	err := filepath.WalkDir(work, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".class") {
			classFiles = append(classFiles, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(classFiles) == 0 {
		return nil, fmt.Errorf("javac produced no classes from %v", javaFiles)
	}
	return classFiles, nil
}

func apkwCreate(name string, apkw *Writer) (io.Writer, error) {
	if buildV {
		fmt.Fprintf(os.Stderr, "apk: %s\n", name)
	}
	if buildN {
		return io.Discard, nil
	}
	return apkw.Create(name)
}

func apkwWriteFile(dst, src string, apkw *Writer) error {
	w, err := apkwCreate(dst, apkw)
	if err != nil {
		return err
	}
	if !buildN {
		f, err := os.Open(filepath.Clean(src))
		if err != nil {
			return err
		}
		defer f.Close()
		if _, err := io.Copy(w, f); err != nil {
			return err
		}
	}
	return nil
}

// androidPkgName sanitizes the go package name to be acceptable as a android
// package name part. The android package name convention is similar to the
// java package name convention described in
// https://docs.oracle.com/javase/specs/jls/se8/html/jls-6.html#jls-6.5.3.1
// but not exactly same.
func androidPkgName(name string) string {
	var res []rune
	for _, r := range name {
		switch {
		case 'a' <= r && r <= 'z', 'A' <= r && r <= 'Z', '0' <= r && r <= '9':
			res = append(res, r)
		default:
			res = append(res, '_')
		}
	}
	if len(res) == 0 || res[0] == '_' || ('0' <= res[0] && res[0] <= '9') {
		// Android does not seem to allow the package part starting with _.
		res = append([]rune{'g', 'o'}, res...)
	}
	s := string(res)
	// Look for Java keywords that are not Go keywords, and avoid using
	// them as a package name.
	//
	// This is not a problem for normal Go identifiers as we only expose
	// exported symbols. The upper case first letter saves everything
	// from accidentally matching except for the package name.
	//
	// Note that basic type names (like int) are not keywords in Go.
	switch s {
	case "abstract", "assert", "boolean", "byte", "catch", "char", "class",
		"do", "double", "enum", "extends", "final", "finally", "float",
		"implements", "instanceof", "int", "long", "native", "private",
		"protected", "public", "short", "static", "strictfp", "super",
		"synchronized", "this", "throw", "throws", "transient", "try",
		"void", "volatile", "while":
		s += "_"
	}
	return s
}

// bundleConfig is the BundleConfig every store bundle states (bundletool's
// JSON format, so not PXF). The native libraries go in uncompressed
// (extractNativeLibs="false"), and the store aligns them in the APKs it
// generates by this setting; left unset, the alignment is whatever the
// store's bundletool defaults to. Android 15+ devices with 16 KB pages need
// 16 KB (#1115).
const bundleConfig = `{"optimizations": {"uncompressNativeLibraries": {"enabled": true, "alignment": "PAGE_ALIGNMENT_16K"}}}`

// obfuscationMapMetadata is where a bundle's metadata holds R8's mapping, the
// name Play and bundletool read it by.
const obfuscationMapMetadata = "com.android.tools.build.obfuscation/proguard.map"

// mappingPath is where a release build leaves R8's mapping: Daysong.aab's is
// Daysong.mapping.txt.
func mappingPath(out string) string {
	return strings.TrimSuffix(out, filepath.Ext(out)) + ".mapping.txt"
}

// convertAPKToAAB turns the APK at aabPath's name into the bundle. mapping,
// when not "", is R8's mapping, which goes in the bundle's metadata where
// Play reads it to show readable stack traces (bellui#2099).
func convertAPKToAAB(aabPath, mapping string) error {
	apkPath := buildO[:len(aabPath)-3] + "apk"
	apkProtoPath := buildO[:len(aabPath)-3] + "apk-proto"
	tmpPath := filepath.Join(filepath.Dir(aabPath), "tmpbundle")
	err := os.MkdirAll(tmpPath, 0o755)
	if err != nil {
		return err
	}
	defer removeAll(tmpPath)

	aapt2, err := util.Aapt2Path()
	if err != nil {
		return err
	}
	cmd := exec.Command(aapt2, "convert", "--output-format", "proto", "-o", apkProtoPath, apkPath)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	err = cmd.Run()
	if err != nil {
		return err
	}
	_ = os.Remove(apkPath)

	cmd = exec.Command("unzip", apkProtoPath, "-x", "META-INF/*", "-d", tmpPath)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	err = cmd.Run()
	if err != nil {
		return err
	}
	_ = os.Remove(apkProtoPath)

	if err := bundleModuleLayout(tmpPath); err != nil {
		return err
	}

	cmd = exec.Command("zip", "../base.zip", "-r", ".")
	cmd.Dir = tmpPath
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	err = cmd.Run()
	if err != nil {
		return err
	}
	// The module zip is written next to the bundle, and bundletool resolves a
	// relative --modules against the working directory, so a bundle written
	// to another directory needs the full path.
	basePath := filepath.Join(filepath.Dir(aabPath), "base.zip")
	defer os.Remove(basePath)

	configPath := filepath.Join(filepath.Dir(aabPath), "BundleConfig.json")
	if err := os.WriteFile(configPath, []byte(bundleConfig), 0o644); err != nil {
		return err
	}
	defer os.Remove(configPath)

	args := []string{"build-bundle", "--output", aabPath, "--modules", basePath, "--config", configPath}
	if mapping != "" {
		args = append(args, "--metadata-file="+obfuscationMapMetadata+":"+mapping)
	}
	cmd = exec.Command("bundletool", args...)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	return cmd.Run()
}

// bundleModuleLayout moves an unzipped proto APK's manifest and dex files to
// where a bundle module keeps them: manifest/ and dex/. Every classesN.dex
// moves, not only classes.dex: d8 splits an app whose android/libs overflow
// one dex file (#672), and bundletool takes no dex outside dex/.
func bundleModuleLayout(dir string) error {
	for _, sub := range []string{"dex", "manifest"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			return err
		}
	}
	if err := os.Rename(filepath.Join(dir, "AndroidManifest.xml"), filepath.Join(dir, "manifest", "AndroidManifest.xml")); err != nil {
		return err
	}
	dexes, err := filepath.Glob(filepath.Join(dir, "classes*.dex"))
	if err != nil {
		return err
	}
	if len(dexes) == 0 {
		return fmt.Errorf("no classes.dex in %s", dir)
	}
	for _, dex := range dexes {
		if err := os.Rename(dex, filepath.Join(dir, "dex", filepath.Base(dex))); err != nil {
			return err
		}
	}
	return nil
}

// A random uninteresting private key.
// Must be consistent across builds so newer app versions can be installed.
const debugCert = `
-----BEGIN RSA PRIVATE KEY-----
MIIEowIBAAKCAQEAy6ItnWZJ8DpX9R5FdWbS9Kr1U8Z7mKgqNByGU7No99JUnmyu
NQ6Uy6Nj0Gz3o3c0BXESECblOC13WdzjsH1Pi7/L9QV8jXOXX8cvkG5SJAyj6hcO
LOapjDiN89NXjXtyv206JWYvRtpexyVrmHJgRAw3fiFI+m4g4Qop1CxcIF/EgYh7
rYrqh4wbCM1OGaCleQWaOCXxZGm+J5YNKQcWpjZRrDrb35IZmlT0bK46CXUKvCqK
x7YXHgfhC8ZsXCtsScKJVHs7gEsNxz7A0XoibFw6DoxtjKzUCktnT0w3wxdY7OTj
9AR8mobFlM9W3yirX8TtwekWhDNTYEu8dwwykwIDAQABAoIBAA2hjpIhvcNR9H9Z
BmdEecydAQ0ZlT5zy1dvrWI++UDVmIp+Ve8BSd6T0mOqV61elmHi3sWsBN4M1Rdz
3N38lW2SajG9q0fAvBpSOBHgAKmfGv3Ziz5gNmtHgeEXfZ3f7J95zVGhlHqWtY95
JsmuplkHxFMyITN6WcMWrhQg4A3enKLhJLlaGLJf9PeBrvVxHR1/txrfENd2iJBH
FmxVGILL09fIIktJvoScbzVOneeWXj5vJGzWVhB17DHBbANGvVPdD5f+k/s5aooh
hWAy/yLKocr294C4J+gkO5h2zjjjSGcmVHfrhlXQoEPX+iW1TGoF8BMtl4Llc+jw
lKWKfpECgYEA9C428Z6CvAn+KJ2yhbAtuRo41kkOVoiQPtlPeRYs91Pq4+NBlfKO
2nWLkyavVrLx4YQeCeaEU2Xoieo9msfLZGTVxgRlztylOUR+zz2FzDBYGicuUD3s
EqC0Wv7tiX6dumpWyOcVVLmR9aKlOUzA9xemzIsWUwL3PpyONhKSq7kCgYEA1X2F
f2jKjoOVzglhtuX4/SP9GxS4gRf9rOQ1Q8DzZhyH2LZ6Dnb1uEQvGhiqJTU8CXxb
7odI0fgyNXq425Nlxc1Tu0G38TtJhwrx7HWHuFcbI/QpRtDYLWil8Zr7Q3BT9rdh
moo4m937hLMvqOG9pyIbyjOEPK2WBCtKW5yabqsCgYEAu9DkUBr1Qf+Jr+IEU9I8
iRkDSMeusJ6gHMd32pJVCfRRQvIlG1oTyTMKpafmzBAd/rFpjYHynFdRcutqcShm
aJUq3QG68U9EAvWNeIhA5tr0mUEz3WKTt4xGzYsyWES8u4tZr3QXMzD9dOuinJ1N
+4EEumXtSPKKDG3M8Qh+KnkCgYBUEVSTYmF5EynXc2xOCGsuy5AsrNEmzJqxDUBI
SN/P0uZPmTOhJIkIIZlmrlW5xye4GIde+1jajeC/nG7U0EsgRAV31J4pWQ5QJigz
0+g419wxIUFryGuIHhBSfpP472+w1G+T2mAGSLh1fdYDq7jx6oWE7xpghn5vb9id
EKLjdwKBgBtz9mzbzutIfAW0Y8F23T60nKvQ0gibE92rnUbjPnw8HjL3AZLU05N+
cSL5bhq0N5XHK77sscxW9vXjG0LJMXmFZPp9F6aV6ejkMIXyJ/Yz/EqeaJFwilTq
Mc6xR47qkdzu0dQ1aPm4XD7AWDtIvPo/GG2DKOucLBbQc2cOWtKS
-----END RSA PRIVATE KEY-----
`
