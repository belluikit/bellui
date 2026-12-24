package main

import (
	"bytes"
	"debug/elf"
	"debug/macho"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// ffmpegMark is in the file name of every FFmpeg library goffmpeg brings.
const ffmpegMark = "goffmpeg"

// macLibs checks the gallery's .app: every FFmpeg library a binary in it loads
// is in the app, and nothing is looked up outside it.
func (p *packager) macLibs(s *scripted) {
	_, err := p.run(p.gallery, nil, p.bellui, "package", "-os", "darwin")
	if !s.succeeds("bellui package -os darwin packages the gallery", err) {
		return
	}
	app, err := one(p.gallery, "*.app")
	if !s.succeeds("there is one app", err) {
		return
	}
	// Away from where it was built, as a user has it.
	moved := filepath.Join(p.out, "moved", filepath.Base(app))
	if err := errors.Join(os.MkdirAll(filepath.Dir(moved), 0o755), os.Rename(app, moved)); !s.succeeds("the app can be moved", err) {
		return
	}
	_, err = p.run("", nil, "codesign", "--verify", "--deep", "--strict", moved)
	s.succeeds("codesign accepts the app", err)

	exe, err := one(filepath.Join(moved, "Contents", "MacOS"), "*")
	if !s.succeeds("the app has one executable", err) {
		return
	}
	frameworks := filepath.Join(moved, "Contents", "Frameworks")
	bundled, _ := filepath.Glob(filepath.Join(frameworks, "*.dylib"))
	var loads, bad []string
	for _, bin := range append([]string{exe}, bundled...) {
		libs, rpaths, err := machoLoads(bin)
		if !s.succeeds(filepath.Base(bin)+" can be read", err) {
			return
		}
		for _, l := range libs {
			if !strings.Contains(l, ffmpegMark) {
				continue
			}
			loads = append(loads, l)
			if !strings.HasPrefix(l, "@") {
				bad = append(bad, filepath.Base(bin)+" loads "+l)
			} else if _, err := os.Stat(filepath.Join(frameworks, path.Base(l))); err != nil {
				bad = append(bad, filepath.Base(bin)+" loads "+l+", which is not in Contents/Frameworks")
			}
		}
		for _, r := range rpaths {
			if !strings.HasPrefix(r, "@") && !strings.HasPrefix(r, "/usr/lib") {
				bad = append(bad, filepath.Base(bin)+" searches "+r)
			}
		}
	}
	hasFFmpeg(s, loads)
	s.expect(len(bad) == 0, "every FFmpeg library is loaded from inside the app", strings.Join(bad, "\n"))
	p.macStart(s, moved, exe)
}

// hasFFmpeg fails a check whose app loads no FFmpeg library: everything said
// about the libraries would then hold for want of any.
func hasFFmpeg(s *scripted, libs []string) {
	for _, want := range []string{"libavformat", "libavcodec"} {
		s.expect(slices.ContainsFunc(libs, func(l string) bool { return strings.Contains(l, want) }), "the app loads "+want, strings.Join(libs, "\n"))
	}
}

// machoLoads reads what a macOS or iOS binary loads, and where it looks. Of a
// universal binary, which is how bellui package builds for iOS, it reads the
// first architecture.
func machoLoads(bin string) (libs, rpaths []string, err error) {
	var f *macho.File
	if fat, fatErr := macho.OpenFat(bin); fatErr == nil {
		defer fat.Close()
		f = fat.Arches[0].File
	} else if f, err = macho.Open(bin); err != nil {
		return nil, nil, err
	} else {
		defer f.Close()
	}
	for _, l := range f.Loads {
		if r, ok := l.(*macho.Rpath); ok {
			rpaths = append(rpaths, r.Path)
		}
	}
	libs, err = f.ImportedLibraries()
	return libs, rpaths, err
}

// macStart starts the app and has the system's loader say where each FFmpeg
// library came from. The app's window shows for a few seconds.
func (p *packager) macStart(s *scripted, app, exe string) {
	log, err := os.Create(filepath.Join(p.out, "start.log"))
	if !s.succeeds("the start can be logged", err) {
		return
	}
	defer log.Close()
	c := exec.Command(exe)
	c.Env = append(slices.Clone(p.env), "DYLD_PRINT_LIBRARIES=1")
	c.Stdout, c.Stderr = log, log
	if !s.succeeds("the app starts", c.Start()) {
		return
	}
	ended := make(chan error, 1)
	go func() { ended <- c.Wait() }()
	alive := true
	select {
	case err = <-ended:
		alive = false
	case <-time.After(5 * time.Second):
		_ = c.Process.Kill()
		<-ended
	}
	text, _ := os.ReadFile(log.Name())
	s.expect(alive, "the app still runs after 5 seconds", fmt.Sprintf("%v\n%s", err, text))
	real, err := filepath.EvalSymlinks(app)
	if err != nil {
		real = app
	}
	var inside, outside []string
	for line := range strings.Lines(string(text)) {
		if !strings.HasPrefix(line, "dyld[") || !strings.Contains(line, ffmpegMark) {
			continue
		}
		if strings.Contains(line, app+"/") || strings.Contains(line, real+"/") {
			inside = append(inside, line)
		} else {
			outside = append(outside, line)
		}
	}
	s.expect(len(inside) > 0 && len(outside) == 0, "the started app loads its FFmpeg libraries from itself",
		fmt.Sprintf("%d from the app; elsewhere:\n%s", len(inside), strings.Join(outside, "")))
}

// linuxLibs checks the gallery's Linux package the same way.
func (p *packager) linuxLibs(s *scripted) {
	_, err := p.run(p.gallery, nil, p.bellui, "package", "-os", "linux")
	if !s.succeeds("bellui package -os linux packages the gallery", err) {
		return
	}
	archive, err := one(p.gallery, "*.tar.?z")
	if !s.succeeds("there is one package", err) {
		return
	}
	dir := filepath.Join(p.out, "unpacked")
	_, err = p.run("", nil, "sh", "-c", `mkdir -p "$1" && tar -xf "$2" -C "$1"`, "sh", dir, archive)
	if !s.succeeds("the package unpacks", err) {
		return
	}
	// Some versions of tar put everything in one folder.
	exe, err := one(dir, filepath.Join("usr", "local", "bin", "*"))
	if err != nil {
		exe, err = one(dir, filepath.Join("*", "usr", "local", "bin", "*"))
	}
	if !s.succeeds("the package has one executable", err) {
		return
	}
	// ldd asks the system's loader, so the answer is what a start would load.
	out, err := p.run("", nil, "ldd", exe)
	if !s.succeeds("ldd reads the executable", err) {
		return
	}
	var libs, bad []string
	for line := range strings.Lines(out) {
		name, at, _ := strings.Cut(strings.TrimSpace(line), " => ")
		if strings.Contains(at, "not found") {
			bad = append(bad, line)
		}
		if strings.Contains(name, ffmpegMark) {
			libs = append(libs, name)
			if !strings.HasPrefix(filepath.Clean(at), dir+"/") {
				bad = append(bad, line)
			}
		}
	}
	hasFFmpeg(s, libs)
	s.expect(len(bad) == 0, "every library is found, and FFmpeg's inside the package", strings.Join(bad, ""))
}

// archived is a native library read from an Android package.
type archived struct {
	name   string // lib/<abi>/<file>
	stored bool   // not compressed
	needs  []string
	align  uint64 // the smallest alignment of its loaded segments
}

// readLib reads what matters of one library's ELF headers.
func readLib(name string, stored bool, r io.Reader) (archived, error) {
	a := archived{name: name, stored: stored}
	data, err := io.ReadAll(r)
	if err != nil {
		return a, err
	}
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return a, fmt.Errorf("%s: %w", name, err)
	}
	for _, seg := range f.Progs {
		if seg.Type == elf.PT_LOAD && (a.align == 0 || seg.Align < a.align) {
			a.align = seg.Align
		}
	}
	a.needs, err = f.ImportedLibraries()
	return a, err
}

// androidSystemLibs are the libraries every Android device has for apps. A
// package must carry any other it loads.
var androidSystemLibs = []string{
	"libaaudio.so", "libamidi.so", "libandroid.so", "libbinder_ndk.so", "libc.so", "libcamera2ndk.so", "libdl.so",
	"libEGL.so", "libGLESv1_CM.so", "libGLESv2.so", "libGLESv3.so", "libicu.so", "libjnigraphics.so", "liblog.so",
	"libm.so", "libmediandk.so", "libnativewindow.so", "libneuralnetworks.so", "libOpenMAXAL.so", "libOpenSLES.so",
	"libstdc++.so", "libsync.so", "libvulkan.so", "libz.so",
}

// missingLibs lists each library that a packaged one loads and that is neither
// in the same folder nor part of Android. An app with one stops at launch.
func missingLibs(libs []archived) []string {
	var bad []string
	for _, l := range libs {
		for _, n := range l.needs {
			beside := path.Join(path.Dir(l.name), n)
			if !slices.Contains(androidSystemLibs, n) && !slices.ContainsFunc(libs, func(o archived) bool { return o.name == beside }) {
				bad = append(bad, l.name+" loads "+n+", which is not packaged")
			}
		}
	}
	return bad
}
