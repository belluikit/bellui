package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// androidABI is the one architecture the Android checks package. It is what
// current phones run; all four would take four times as long.
const androidABI = "android/arm64"

// android is CLI-01, CLI-05 and CLI-06.
func (p *packager) android() []*scripted {
	tools := &scripted{id: "CLI-01", left: "Install both packages on a phone and start them; and package on Windows, if a Windows computer is available."}
	libs := &scripted{id: "CLI-05", left: "On a phone, open the gallery's Media Player and Audio Player, and play something."}
	store := &scripted{id: "CLI-06", left: "On a phone: the installed size, Back on the confirm dialog (Android 16), and plugging in a keyboard."}
	all := []*scripted{tools, libs, store}

	sdk := os.Getenv("ANDROID_HOME")
	versions, err := buildToolsIn(sdk)
	if err != nil || runtime.GOOS == "windows" {
		for _, s := range all {
			s.blocked = "needs ANDROID_HOME, with build-tools in it, on macOS or Linux"
		}
		return all
	}
	newest := versions[0]
	overlay, used, err := watchedSDK(sdk, filepath.Join(p.out, "sdk"), versions)
	if err != nil {
		fatalf("wrap the Android build-tools: %v", err)
	}
	env := []string{"ANDROID_HOME=" + overlay}
	if os.Getenv("ANDROID_NDK_HOME") == "" {
		if ndks, _ := filepath.Glob(filepath.Join(sdk, "ndk", "*")); len(ndks) > 0 {
			env = append(env, "ANDROID_NDK_HOME="+slices.MaxFunc(ndks, func(a, b string) int { return compareVersions(filepath.Base(a), filepath.Base(b)) }))
		}
	}
	tool := func(name string) string { return filepath.Join(sdk, "build-tools", newest, name) }

	// The store bundle comes from a second copy of the companion app: two
	// builds in one folder would write the same files.
	second := filepath.Join(p.out, "src", "store")
	var galleryErr, companionErr error
	together(
		func() { _, galleryErr = p.run(p.gallery, env, p.bellui, "package", "-os", androidABI) },
		func() { _, companionErr = p.run(p.companion, env, p.bellui, "package", "-os", androidABI) },
		func() {
			extract(p.repo, p.tree, second)
			p.storeBundle(store, filepath.Join(second, "hack", "releasecheck", "app"), env)
		},
	)

	for _, a := range []struct {
		name, dir string
		err       error
	}{{"gallery", p.gallery, galleryErr}, {"companion app", p.companion, companionErr}} {
		if !tools.succeeds("bellui package -os "+androidABI+" packages the "+a.name, a.err) {
			continue
		}
		apk, err := one(a.dir, "*.apk")
		if !tools.succeeds("there is one APK of the "+a.name, err) {
			continue
		}
		_, err = p.run("", nil, tool("apksigner"), "verify", apk)
		tools.succeeds("apksigner accepts the "+a.name+"'s signature", err)
		// Every library loaded straight from the APK has to start on a page.
		_, err = p.run("", nil, tool("zipalign"), "-c", "-P", "16", "4", apk)
		store.succeeds("the "+a.name+"'s APK is aligned for 16 KB pages", err)
		manifest, err := p.run("", nil, tool("aapt2"), "dump", "xmltree", "--file", "AndroidManifest.xml", apk)
		if store.succeeds("the "+a.name+"'s manifest can be read", err) {
			store.expect(extractsNot.MatchString(manifest), "Android runs the "+a.name+"'s library from the APK, and keeps no second copy (extractNativeLibs is false)", manifest)
		}
		packaged, resources, err := readAPK(apk)
		if !libs.succeeds("the "+a.name+"'s libraries can be read", err) {
			continue
		}
		tools.expect(resources, "the "+a.name+"'s resources.arsc is stored, not compressed (Android 11 and later refuse it compressed)", "compressed or missing")
		bad := missingLibs(packaged)
		libs.expect(len(bad) == 0, "each library the "+a.name+" loads is packaged beside it, or part of Android", strings.Join(bad, "\n"))
		var names, small []string
		for _, l := range packaged {
			names = append(names, l.name)
			if !l.stored || l.align < 16<<10 {
				small = append(small, fmt.Sprintf("%s: stored %v, segments aligned to %d", l.name, l.stored, l.align))
			}
		}
		store.expect(len(packaged) > 0 && len(small) == 0, "the "+a.name+"'s libraries are stored, with segments aligned to 16 KB", strings.Join(small, "\n"))
		if a.name == "gallery" {
			hasFFmpeg(libs, names)
		}
	}

	log, err := os.ReadFile(used)
	if tools.succeeds("the build ran programs from the build-tools", err) {
		var old []string
		for line := range strings.Lines(string(log)) {
			if v, _, _ := strings.Cut(line, " "); v != newest {
				old = append(old, line)
			}
		}
		tools.expect(len(old) == 0, "the newest build-tools are used ("+newest+", of "+strings.Join(versions, ", ")+")", strings.Join(old, ""))
	}
	return all
}

var extractsNot = regexp.MustCompile(`extractNativeLibs\([^)]*\)=(false|\(type 0x12\)0x0\b)`)

// storeBundle makes the companion's Google Play bundle, signed with a key made
// for this run.
func (p *packager) storeBundle(s *scripted, app string, env []string) {
	for _, tool := range []string{"keytool", "jarsigner", "bundletool"} {
		if _, err := exec.LookPath(tool); err != nil {
			s.blocked = "the store bundle needs " + tool + " on the PATH"
			return
		}
	}
	const secret = "releasecheck" // of a key that lives as long as this run's folder
	keys := filepath.Join(p.out, "test.keystore")
	_, err := p.run("", nil, "keytool", "-genkeypair", "-keystore", keys, "-storepass", secret, "-keypass", secret,
		"-alias", "test", "-keyalg", "RSA", "-validity", "30", "-dname", "CN=releasecheck")
	if !s.succeeds("keytool makes a test key", err) {
		return
	}
	_, err = p.run(app, env, p.bellui, "release", "-os", androidABI, "--keystore", keys,
		"--keystore-pass", secret, "--key-pass", secret, "--key-name", "test")
	if !s.succeeds("bellui release -os "+androidABI+" makes the companion's bundle", err) {
		return
	}
	bundle, err := one(app, "*.aab")
	if !s.succeeds("there is one bundle", err) {
		return
	}
	out, err := p.run("", nil, "jarsigner", "-verify", bundle)
	if s.succeeds("jarsigner reads the bundle", err) {
		s.expect(strings.Contains(out, "jar verified."), "the bundle is signed", out)
	}
	out, err = p.run("", nil, "bundletool", "dump", "config", "--bundle="+bundle)
	if s.succeeds("bundletool reads the bundle", err) {
		s.expect(strings.Contains(out, "PAGE_ALIGNMENT_16K"), "the bundle asks for 16 KB alignment (PAGE_ALIGNMENT_16K)", out)
	}
}

// readAPK reads the native libraries of an APK, and whether its resource table
// is stored uncompressed.
func readAPK(file string) (libs []archived, resourcesStored bool, err error) {
	z, err := zip.OpenReader(file)
	if err != nil {
		return nil, false, err
	}
	defer z.Close()
	for _, f := range z.File {
		stored := f.Method == zip.Store
		if f.Name == "resources.arsc" {
			resourcesStored = stored
		}
		if !strings.HasPrefix(f.Name, "lib/") || !strings.HasSuffix(f.Name, ".so") {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return nil, false, err
		}
		l, err := readLib(f.Name, stored, r)
		if err := errors.Join(err, r.Close()); err != nil {
			return nil, false, err
		}
		libs = append(libs, l)
	}
	return libs, resourcesStored, nil
}

// buildToolsIn lists the build-tools versions in an Android SDK, newest first.
func buildToolsIn(sdk string) ([]string, error) {
	if sdk == "" {
		return nil, errors.New("ANDROID_HOME is not set")
	}
	entries, err := os.ReadDir(filepath.Join(sdk, "build-tools"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.Name()[0] >= '0' && e.Name()[0] <= '9' {
			out = append(out, e.Name())
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no build-tools")
	}
	slices.SortFunc(out, func(a, b string) int { return compareVersions(b, a) })
	return out, nil
}

// compareVersions orders SDK versions such as 9.0.0, 36.1.0 and 37.0.0-rc2: by
// number, with a pre-release before its release.
func compareVersions(a, b string) int {
	parts := func(v string) []int {
		number, pre, isPre := strings.Cut(v, "-")
		var out []int
		for _, s := range strings.Split(number, ".") {
			n, _ := strconv.Atoi(s)
			out = append(out, n)
		}
		for len(out) < 4 {
			out = append(out, 0)
		}
		if !isPre {
			return append(out, 1, 0)
		}
		n, _ := strconv.Atoi(strings.TrimLeft(pre, "abcdefghijklmnopqrstuvwxyz"))
		return append(out, 0, n)
	}
	return slices.Compare(parts(a), parts(b))
}

// watchedSDK makes a stand-in for the Android SDK in dir. It links to the real
// one, except that each program in each build-tools version first writes its
// version and name to the file used. bellui package does not say which version
// it picked, so this is how the check knows.
func watchedSDK(sdk, dir string, versions []string) (overlay, used string, err error) {
	used = dir + "-used.txt"
	if err := os.MkdirAll(filepath.Join(dir, "build-tools"), 0o755); err != nil {
		return "", "", err
	}
	entries, err := os.ReadDir(sdk)
	if err != nil {
		return "", "", err
	}
	for _, e := range entries {
		if e.Name() != "build-tools" {
			if err := os.Symlink(filepath.Join(sdk, e.Name()), filepath.Join(dir, e.Name())); err != nil {
				return "", "", err
			}
		}
	}
	for _, v := range versions {
		from, to := filepath.Join(sdk, "build-tools", v), filepath.Join(dir, "build-tools", v)
		if err := os.Mkdir(to, 0o755); err != nil {
			return "", "", err
		}
		files, err := os.ReadDir(from)
		if err != nil {
			return "", "", err
		}
		for _, f := range files {
			real, link := filepath.Join(from, f.Name()), filepath.Join(to, f.Name())
			info, err := os.Stat(real)
			if err != nil {
				return "", "", err
			}
			if info.IsDir() || info.Mode().Perm()&0o111 == 0 {
				err = os.Symlink(real, link)
			} else {
				script := fmt.Sprintf("#!/bin/sh\necho '%s %s' >> '%s'\nexec '%s' \"$@\"\n", v, f.Name(), used, real)
				err = os.WriteFile(link, []byte(script), 0o755)
			}
			if err != nil {
				return "", "", err
			}
		}
	}
	return dir, used, nil
}

// noAccountChanges stands in for xcrun, and drops the flag that lets Xcode
// register app IDs and make profiles in the developer's Apple account. A check
// signs with what is installed, or does not run.
const noAccountChanges = `#!/bin/bash
args=()
for a in "$@"; do [ "$a" = -allowProvisioningUpdates ] || args+=("$a"); done
exec /usr/bin/xcrun "${args[@]}"
`

var cannotSign = regexp.MustCompile(`No profiles for|requires a provisioning profile|No Accounts|No signing certificate|failed to look up certificate|not found in keychain`)

// ios is CLI-02, CLI-05 and CLI-07, all on one package of the gallery.
func (p *packager) ios() []*scripted {
	signed := &scripted{id: "CLI-02", left: "Install the app on a device: it starts and shows its icon."}
	libs := &scripted{id: "CLI-05", left: "On a device, open the gallery's Media Player and Audio Player, and play something."}
	store := &scripted{id: "CLI-07", left: "Start the app on the newest iOS; and with two distribution certificates in the keychain, run bellui release -os ios."}
	all := []*scripted{signed, libs, store}
	block := func(why string) []*scripted {
		for _, s := range all {
			s.blocked = why
		}
		return all
	}
	if runtime.GOOS != "darwin" {
		return block("needs macOS with Xcode")
	}
	shim := filepath.Join(p.out, "shim")
	if err := errors.Join(os.MkdirAll(shim, 0o755), os.WriteFile(filepath.Join(shim, "xcrun"), []byte(noAccountChanges), 0o755)); err != nil {
		fatalf("%v", err)
	}
	_, err := p.run(p.gallery, []string{"PATH=" + shim + ":" + os.Getenv("PATH")}, p.bellui, "package", "-os", "ios")
	if err != nil && cannotSign.MatchString(err.Error()) {
		return block("no installed profile and certificate can sign the gallery: " + cannotSign.FindString(err.Error()))
	}
	if !signed.succeeds("bellui package -os ios packages the gallery", err) {
		return block("the gallery did not package")
	}
	app, err := one(p.gallery, "*.app")
	if !signed.succeeds("there is one app", err) {
		return block("there is no app to look at")
	}

	_, err = p.run("", nil, "codesign", "--verify", "--deep", "--strict", app)
	signed.succeeds("codesign accepts the app", err)
	_, err = os.Stat(filepath.Join(app, "embedded.mobileprovision"))
	signed.succeeds("the app carries its provisioning profile", err)
	info, err := p.run("", nil, "plutil", "-p", filepath.Join(app, "Info.plist"))
	if store.succeeds("Info.plist can be read", err) {
		signed.expect(strings.Contains(info, `"CFBundleIconName" => "AppIcon"`), "Info.plist names the app's icon", info)
		store.expect(strings.Contains(info, `"UIApplicationSceneManifest"`) && strings.Contains(info, `"UISceneDelegateClassName"`), "Info.plist declares a scene manifest", info)
	}
	_, err = os.Stat(filepath.Join(app, "Assets.car"))
	signed.succeeds("the app carries its compiled icon", err)
	privacy, err := p.run("", nil, "plutil", "-p", filepath.Join(app, "PrivacyInfo.xcprivacy"))
	if store.succeeds("the privacy manifest is there", err) {
		store.expect(strings.Contains(privacy, "NSPrivacyAccessedAPIType"), "the privacy manifest declares the APIs used", privacy)
	}

	bins := []string{filepath.Join(app, "main")}
	frameworks, _ := filepath.Glob(filepath.Join(app, "Frameworks", "*.framework"))
	for _, f := range frameworks {
		bins = append(bins, filepath.Join(f, strings.TrimSuffix(filepath.Base(f), ".framework")))
	}
	var loads, bad []string
	for _, bin := range bins {
		ls, _, err := machoLoads(bin)
		if !libs.succeeds(filepath.Base(bin)+" can be read", err) {
			return all
		}
		loads = append(loads, ls...)
		for _, l := range ls {
			if rest, ok := strings.CutPrefix(l, "@rpath/"); ok {
				if _, err := os.Stat(filepath.Join(app, "Frameworks", rest)); err != nil {
					bad = append(bad, filepath.Base(bin)+" loads "+l+", which is not in Frameworks")
				}
			} else if strings.Contains(l, ffmpegMark) {
				bad = append(bad, filepath.Base(bin)+" loads "+l+", from outside the app")
			}
		}
	}
	hasFFmpeg(libs, loads)
	libs.expect(len(bad) == 0, "each framework the app and its frameworks load is in it", strings.Join(bad, "\n"))
	return all
}
