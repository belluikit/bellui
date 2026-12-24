package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// packageTimeout is how long one bellui command may take. A first build with a
// cold Go cache takes minutes; a warm one well under one.
const packageTimeout = 15 * time.Minute

// packaged are the checks the packages command covers, in full or in part.
var packaged = []string{
	"CLI-01", "CLI-02", "CLI-03", "CLI-04", "CLI-05", "CLI-06", "CLI-07", "CLI-08", "CLI-09", "CLI-10", "CLI-11",
}

type packagesOptions struct {
	platform   string
	gallery    string // the gallery checkout
	galleryRef string // what to package from it
	out        string // where the packages and the report go; empty: a new temporary directory
}

// Verdicts of a scripted check, as run writes them.
const (
	pass    = "PASS"
	fail    = "FAIL"
	blocked = "BLOCKED"
)

// scripted is what the packages command found for one check.
type scripted struct {
	id      string
	facts   []fact
	blocked string // why the check could not run on this machine
	left    string // the part of the check a person still does
}

// fact is one thing read from a package or a command's output.
type fact struct {
	ok   bool
	what string // what should hold
	read string // what was seen, when it does not hold or is worth recording
}

func (s *scripted) expect(ok bool, what, read string) {
	s.facts = append(s.facts, fact{ok, what, read})
}

// succeeds records whether a step worked, and reports it.
func (s *scripted) succeeds(what string, err error) bool {
	read := ""
	if err != nil {
		read = err.Error()
	}
	s.expect(err == nil, what, read)
	return err == nil
}

// verdict is FAIL when anything did not hold. A check that read nothing did
// not pass: it is a failure of the script.
func (s *scripted) verdict() string {
	switch {
	case slices.ContainsFunc(s.facts, func(f fact) bool { return !f.ok }):
		return fail
	case s.blocked != "":
		return blocked
	case len(s.facts) == 0:
		return fail
	}
	return pass
}

// packager runs the bellui command built from this checkout.
type packager struct {
	repo, out string
	tree      string // the checkout's files, as a git tree
	bellui    string // the built command
	companion string // a copy of the companion app, in a copy of the checkout
	probe     string // a copy of hack/webviewprobe, beside it
	gallery   string // a copy of the gallery that uses this checkout
	env       []string
}

// packages packages the companion app and the gallery for one platform with
// the bellui command from this checkout, checks what comes out, and reports it
// (#2068). It returns the exit code: 1 when a check failed. It packages copies,
// because bellui package raises the build number in the app's manifest.
func packages(o packagesOptions) int {
	repo := repoRoot()
	if o.gallery == "" {
		o.gallery = filepath.Join(filepath.Dir(mainCheckout(repo)), "gallery")
	}
	if _, err := os.Stat(filepath.Join(o.gallery, "go.mod")); err != nil {
		fatalf("no gallery checkout: %v (name one with -gallery)", err)
	}
	o.out = newOutput(o.out)
	fmt.Printf("Packaging for %s, in %s\n", o.platform, o.out)

	tree := workingTree(repo, o.out)
	copied := filepath.Join(o.out, "src", "bellui")
	p := &packager{
		repo: repo, tree: tree, out: o.out,
		bellui:    filepath.Join(o.out, "bin", "bellui"+exeSuffix()),
		companion: filepath.Join(copied, "hack", "releasecheck", "app"),
		probe:     filepath.Join(copied, "hack", "webviewprobe"),
		gallery:   filepath.Join(o.out, "src", "gallery"),
		env:       packageEnv(os.Environ()),
	}
	together(
		func() {
			command(filepath.Join(repo, "cmd", "bellui"), "go", "build", "-buildvcs=false", "-o", p.bellui, ".")
		},
		func() { extract(repo, tree, copied) },
		func() {
			copyGallery(o.gallery, o.galleryRef, repo, p.gallery)
			command(p.gallery, "go", "mod", "tidy")
		},
	)

	var results []*scripted
	switch o.platform {
	case "desktop":
		results = p.desktop()
	case "android":
		results = p.android()
	case "ios":
		results = p.ios()
	case "web":
		results = p.web()
	}
	slices.SortFunc(results, func(a, b *scripted) int { return strings.Compare(a.id, b.id) })

	path := filepath.Join(o.out, "report.md")
	now := output(repo, "git", "describe", "--always", "--dirty", "--exclude", "*")
	if err := os.WriteFile(path, []byte(packagesReport(o.platform, now, results)), 0o644); err != nil {
		fatalf("write the report: %v", err)
	}
	code := 0
	for _, r := range results {
		fmt.Printf("%s %s: %s\n", r.verdict(), r.id, titleOf(r.id))
		if r.blocked != "" {
			fmt.Printf("    not run: %s\n", r.blocked)
		}
		for _, f := range r.facts {
			if !f.ok {
				fmt.Printf("    %s (read: %s)\n", f.what, firstLines(f.read, 12))
			}
		}
		if r.verdict() == fail {
			code = 1
		}
	}
	fmt.Printf("Report: %s\n", path)
	return code
}

// together runs steps that do not depend on each other at the same time.
func together(steps ...func()) {
	var wg sync.WaitGroup
	for _, s := range steps {
		wg.Go(s)
	}
	wg.Wait()
}

// workingTree names a git tree that holds the checkout's tracked files as they
// are now, edits included. It works on a copy of the index, in dir, so it
// neither changes the checkout nor waits for another git command in it.
func workingTree(repo, dir string) string {
	index := filepath.Join(dir, "index")
	data, err := os.ReadFile(output(repo, "git", "rev-parse", "--path-format=absolute", "--git-path", "index"))
	if err := errors.Join(err, os.WriteFile(index, data, 0o644)); err != nil {
		fatalf("copy the git index: %v", err)
	}
	git := func(args ...string) string {
		c := exec.Command("git", args...)
		c.Dir, c.Env = repo, append(os.Environ(), "GIT_INDEX_FILE="+index)
		out, err := c.Output()
		if err != nil {
			fatalf("git %s, in %s: %v", strings.Join(args, " "), repo, err)
		}
		return strings.TrimSpace(string(out))
	}
	git("add", "-u")
	return git("write-tree")
}

// packageEnv drops the shell's own cgo settings, as the gallery's Android
// script does: flags for this computer's compiler break a build for another.
func packageEnv(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool { return strings.HasPrefix(kv, "CGO_") })
}

// run runs a program in dir and returns what it printed. env is added to the
// packager's own.
func (p *packager) run(dir string, env []string, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), packageTimeout)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.Dir = dir
	c.Env = append(slices.Clone(p.env), env...)
	c.WaitDelay = 5 * time.Second
	out, err := c.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %w\n%s", filepath.Base(name), strings.Join(args, " "), err, out)
	}
	return string(out), nil
}

// one is the only match of pattern in dir.
func one(dir, pattern string) (string, error) {
	found, err := filepath.Glob(filepath.Join(dir, pattern))
	if err == nil && len(found) != 1 {
		err = fmt.Errorf("want one %s in %s, found %d", pattern, dir, len(found))
	}
	if err != nil {
		return "", err
	}
	return found[0], nil
}

// ---- desktop ----

func (p *packager) desktop() []*scripted {
	help, translate := p.help(), p.translate()
	results := []*scripted{help, translate}
	var plist, libs, cef *scripted
	together(
		func() { plist = p.macPlist() },
		func() { libs = p.desktopLibs() },
		func() { cef = p.linuxCEF() },
	)
	return append(results, plist, libs, cef)
}

// macPlist is CLI-03.
func (p *packager) macPlist() *scripted {
	s := &scripted{id: "CLI-03"}
	if runtime.GOOS != "darwin" {
		s.blocked = "needs macOS"
		return s
	}
	_, err := p.run(p.companion, nil, p.bellui, "package", "-os", "darwin")
	if !s.succeeds("bellui package -os darwin packages the companion app", err) {
		return s
	}
	info := filepath.Join(p.companion, "Release Check.app", "Contents", "Info.plist")
	out, err := p.run("", nil, "plutil", "-lint", info)
	if !s.succeeds("plutil accepts Info.plist", err) {
		return s
	}
	s.expect(strings.HasSuffix(strings.TrimSpace(out), "OK"), "plutil says OK", out)
	out, err = p.run("", nil, "plutil", "-p", info)
	if s.succeeds("Info.plist can be read", err) {
		s.expect(strings.Contains(out, `"CFBundleIdentifier" => "io.bellui.releasecheck"`), "Info.plist names the app", out)
		s.expect(!strings.Contains(out, "LSApplicationCategoryType"), "no category, since the app sets none", out)
	}
	return s
}

// desktopLibs is CLI-05 on this computer.
func (p *packager) desktopLibs() *scripted {
	s := &scripted{id: "CLI-05", left: "Open the packaged gallery's Media Player and Audio Player, and play something."}
	switch runtime.GOOS {
	case "darwin":
		p.macLibs(s)
	case "linux":
		p.linuxLibs(s)
	default:
		s.blocked = "no script for " + runtime.GOOS
	}
	return s
}

// linuxCEF is CLI-08.
func (p *packager) linuxCEF() *scripted {
	s := &scripted{id: "CLI-08", left: "Start the packaged probe: its web view draws its page."}
	if runtime.GOOS != "linux" {
		s.blocked = "needs Linux"
		return s
	}
	out, err := p.run(p.probe, nil, p.bellui, "package", "-os", "linux")
	if s.succeeds("bellui package -os linux packages the web view probe", err) {
		s.expect(strings.Contains(out, "bundled CEF "+cefMajor+"."), "it bundles Chromium "+cefMajor, out)
	}
	return s
}

// cefMajor is the Chromium version check CLI-08 names.
const cefMajor = "158"

// help is CLI-09.
func (p *packager) help() *scripted {
	s := &scripted{id: "CLI-09"}
	for _, cmd := range []string{"build", "package", "release", "install"} {
		out, err := p.run(p.repo, nil, p.bellui, cmd, "--help")
		if !s.succeeds("bellui "+cmd+" --help runs", err) {
			continue
		}
		targets := helpTargets(out)
		read := strings.Join(targets, ", ")
		switch cmd {
		case "build":
			s.expect(hasAll(targets, "android", "ios", "darwin", "linux", "windows", "web", "wasm", "or any other GOOS"), "build names the bellui targets, and says any other GOOS goes to Go", read)
		case "package", "release":
			s.expect(hasAll(targets, "web", "wasm", "iossimulator"), cmd+" names web, wasm and iossimulator", read)
		case "install":
			devices := hasAll(targets, "android", "ios", "iossimulator") && !slices.ContainsFunc(targets, func(t string) bool {
				return !strings.HasPrefix(t, "android") && !strings.HasPrefix(t, "ios") && t != "unset for this computer"
			})
			s.expect(devices, "install names devices only", read)
		}
	}
	return s
}

var targetLine = regexp.MustCompile(`(?m)^\s*--target value.*\(([^()]*)\)\s*$`)

// helpTargets is the list in brackets on a command's --target line.
func helpTargets(help string) []string {
	m := targetLine.FindStringSubmatch(help)
	if m == nil {
		return nil
	}
	return strings.Split(m[1], ", ")
}

func hasAll(list []string, want ...string) bool {
	return !slices.ContainsFunc(want, func(w string) bool { return !slices.Contains(list, w) })
}

// translate is CLI-10. The companion app has no translations folder.
func (p *packager) translate() *scripted {
	s := &scripted{id: "CLI-10"}
	dir := filepath.Join(p.companion, "translations")
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		s.expect(false, "the companion app has no translations folder to begin with", fmt.Sprint(err))
		return s
	}
	_, err := p.run(p.companion, nil, p.bellui, "translate", "translations/en.pxf")
	if !s.succeeds("bellui translate translations/en.pxf succeeds", err) {
		return s
	}
	files, err := os.ReadDir(dir)
	if !s.succeeds("it creates the folder", err) {
		return s
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name())
	}
	s.expect(slices.Equal(names, []string{"en.pxf"}), "the folder holds en.pxf and no temporary file", strings.Join(names, ", "))
	info, err := os.Stat(filepath.Join(dir, "en.pxf"))
	if s.succeeds("the catalog is there", err) {
		s.expect(info.Size() > 0, "the catalog is not empty", "0 bytes")
		s.expect(info.Mode().Perm()&0o444 == 0o444, "everyone can read the catalog", info.Mode().String())
	}
	return s
}

// ---- report ----

func titleOf(id string) string {
	if i := slices.IndexFunc(checks, func(c check) bool { return c.ID == id }); i >= 0 {
		return checks[i].Title
	}
	return ""
}

func firstLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = append(lines[:n], fmt.Sprintf("(%d more lines in the report)", len(lines)-n))
	}
	return strings.Join(lines, "\n    ")
}

func packagesReport(platform, now string, results []*scripted) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Packages for %s, bellui %s\n\nThis checkout: %s. Packaged on %s/%s, %s.\n\n| Check | Verdict |\n|---|---|\n",
		platform, version, now, runtime.GOOS, runtime.GOARCH, time.Now().Format("2006-01-02 15:04"))
	for _, r := range results {
		fmt.Fprintf(&b, "| %s %s | %s |\n", r.id, titleOf(r.id), r.verdict())
	}
	for _, r := range results {
		fmt.Fprintf(&b, "\n## %s %s\n\n", r.id, titleOf(r.id))
		if r.blocked != "" {
			fmt.Fprintf(&b, "Not run: %s.\n", r.blocked)
		}
		for _, f := range r.facts {
			if f.ok {
				fmt.Fprintf(&b, "- ok: %s\n", f.what)
				continue
			}
			fmt.Fprintf(&b, "- FAIL: %s. Read:\n\n  ```\n  %s\n  ```\n\n", f.what, strings.ReplaceAll(strings.TrimSpace(f.read), "\n", "\n  "))
		}
	}
	b.WriteString("\n## Left to a person\n\n")
	for _, c := range filter(checks, platform, "") {
		i := slices.IndexFunc(results, func(r *scripted) bool { return r.id == c.ID })
		switch {
		case i >= 0 && results[i].verdict() == blocked:
			fmt.Fprintf(&b, "- %s %s: all of it (%s)\n", c.ID, c.Title, results[i].blocked)
		case i >= 0 && results[i].left != "":
			fmt.Fprintf(&b, "- %s %s: %s\n", c.ID, c.Title, results[i].left)
		case i >= 0:
		case platform == "desktop" && slices.Contains(probed, c.ID):
			fmt.Fprintf(&b, "- %s %s: `make release-compare` checks it, on a Mac\n", c.ID, c.Title)
		default:
			fmt.Fprintf(&b, "- %s %s\n", c.ID, c.Title)
		}
	}
	return b.String()
}
