package main

import (
	_ "embed"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/belluikit/bellui/v2/hack/releasecheck/settle"
)

// galleryWalker is built into a copy of the gallery; see the file's comment.
//
//go:embed _gallery/releasecheck_walk.go
var galleryWalker []byte

// probed are the desktop checks the companion app's probe covers. The report
// lists every other desktop check as left to a person.
var probed = []string{
	"SM-07", "SM-08", "SM-09", "WG-01", "WG-02", "WG-03", "WG-05", "WG-07", "WG-09",
	"RTL-04", "RTL-07", "TK-03", "TK-06", "TK-08", "TK-13", "I18N-01", "I18N-03", "I18N-04", "ED-05",
}

type compareOptions struct {
	since      string // the release to compare with; empty: the last tag
	apps       string // companion, gallery or both
	gallery    string // the gallery checkout
	galleryRef string // what to build from it
	out        string // where the report goes; empty: a new temporary directory
}

// compare builds the companion app and the gallery against the last release
// and against this checkout, runs the same scripted walk on both, and reports
// the captures that differ (#2068). It returns the exit code: 1 when the probe
// failed an assertion on this checkout. Changed captures do not fail it: a
// release changes things on purpose, and a person says which.
func compare(o compareOptions) int {
	repo := repoRoot()
	apps := strings.Split(o.apps, ",")
	for _, a := range apps {
		if a != "companion" && a != "gallery" {
			fatalf("unknown app %q: want companion, gallery or both, comma-separated", a)
		}
	}
	if slices.Contains(apps, "companion") && runtime.GOOS != "darwin" {
		fatalf("the companion app's probe runs on macOS only; use -app gallery here")
	}
	if o.since == "" {
		path, err := modulePath(repo)
		if err != nil {
			fatalf("find the last release: %v", err)
		}
		tags := releaseTags(path)
		if output(repo, "git", "tag", "--list", tags) == "" {
			fatalf("there is no %s release to compare with yet", tags)
		}
		o.since = output(repo, "git", "describe", "--tags", "--abbrev=0", "--match", tags)
	}
	if o.gallery == "" {
		o.gallery = filepath.Join(filepath.Dir(mainCheckout(repo)), "gallery")
	}
	o.out = newOutput(o.out)
	fmt.Printf("Comparing this checkout with %s, in %s\n", o.since, o.out)

	// The last release, with this checkout's release check in it: both builds
	// run the same apps and the same walk, and only the toolkit differs.
	src := filepath.Join(o.out, "src")
	base := filepath.Join(src, "bellui-base")
	extract(repo, o.since, base)
	tool := filepath.Join("hack", "releasecheck")
	if err := errors.Join(os.RemoveAll(filepath.Join(base, tool)), os.CopyFS(filepath.Join(base, tool), os.DirFS(filepath.Join(repo, tool)))); err != nil {
		fatalf("put this checkout's release check into %s: %v", o.since, err)
	}

	r := report{
		since: o.since + " (" + output(repo, "git", "rev-parse", "--short", o.since+"^{commit}") + ")",
		now:   output(repo, "git", "describe", "--always", "--dirty", "--exclude", "*"),
	}
	for _, app := range apps {
		dir := filepath.Join(o.out, app)
		var bins [2]string
		for i, toolkit := range []string{base, repo} {
			bins[i] = filepath.Join(src, "bin", app+[]string{"-base", "-new"}[i]+exeSuffix())
			fmt.Printf("Building the %s against %s\n", app, []string{o.since, "this checkout"}[i])
			if app == "companion" {
				command(toolkit, "go", "build", "-buildvcs=false", "-o", bins[i], "./hack/releasecheck/app")
			} else {
				buildGallery(o, toolkit, filepath.Join(src, "gallery-"+[]string{"base", "new"}[i]), bins[i])
			}
		}
		if app == "companion" {
			fmt.Println("The companion's probe moves the mouse pointer: leave the mouse and keyboard alone until it is done (about 5 minutes).")
		}
		fmt.Println("Keep the app's window uncovered: macOS gives a covered window no frames.")
		// This checkout runs twice. What differs between two runs of one build
		// says nothing about the toolkit, so it is listed apart.
		for _, run := range []struct{ name, bin string }{{"base", bins[0]}, {"new", bins[1]}, {"again", bins[1]}} {
			fmt.Printf("Running the %s: %s\n", app, run.name)
			walk(app, run.bin, filepath.Join(dir, run.name), filepath.Join(src, "tmp-"+app+"-"+run.name))
		}
		res, err := compareRuns(dir)
		if err != nil {
			fatalf("compare the %s captures: %v", app, err)
		}
		res.app = app
		r.apps = append(r.apps, res)
	}

	path := filepath.Join(o.out, "report.md")
	if err := os.WriteFile(path, []byte(r.markdown()), 0o644); err != nil {
		fatalf("write the report: %v", err)
	}
	failed := 0
	for _, a := range r.apps {
		fmt.Printf("%s: %s\n", a.app, a.summary())
		failed += len(a.failed)
	}
	fmt.Printf("Report: %s\n", path)
	if failed > 0 {
		return 1
	}
	return 0
}

// newOutput makes the output directory. An existing one must be empty: a
// capture left from another run would be compared as if this run took it.
func newOutput(dir string) string {
	if dir == "" {
		tmp, err := os.MkdirTemp("", "releasecheck-")
		if err != nil {
			fatalf("%v", err)
		}
		return tmp
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		fatalf("%v", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fatalf("%v", err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
		fatalf("-out %s: want a new or empty directory (%d entries, %v)", dir, len(entries), err)
	}
	return dir
}

// mainCheckout is the repository's main working tree, which the gallery sits
// next to. repo may be a linked worktree somewhere else.
func mainCheckout(repo string) string {
	return filepath.Dir(output(repo, "git", "rev-parse", "--path-format=absolute", "--git-common-dir"))
}

// extract writes ref's files to dir, leaving the checkout as it is.
func extract(repo, ref, dir string) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fatalf("%v", err)
	}
	archive := dir + ".tar"
	command(repo, "git", "archive", "-o", archive, ref)
	command(dir, "tar", "-xf", archive)
	_ = os.Remove(archive)
}

// buildGallery builds a copy of the gallery, with the walker in it, against
// the bellui checkout toolkit.
func buildGallery(o compareOptions, toolkit, dir, bin string) {
	copyGallery(o.gallery, o.galleryRef, toolkit, dir)
	if err := os.WriteFile(filepath.Join(dir, "releasecheck_walk.go"), galleryWalker, 0o644); err != nil {
		fatalf("%v", err)
	}
	if err := pinClock(filepath.Join(dir, "pages", "pickers.go")); err != nil {
		// Not fatal: the page's captures are then listed as unsteady.
		fmt.Printf("The gallery's Pickers page shows the real time: %v\n", err)
	}
	command(dir, "go", "mod", "tidy")
	command(dir, "go", "build", "-buildvcs=false", "-o", bin, ".")
}

// copyGallery writes the gallery's files at ref (its origin/main when empty) to
// dir, set to use the bellui checkout toolkit.
func copyGallery(gallery, ref, toolkit, dir string) {
	if ref == "" {
		command(gallery, "git", "fetch", "-q", "origin")
		ref = "origin/main"
	}
	extract(gallery, ref, dir)
	flags, err := replaces(toolkit)
	if err != nil {
		fatalf("point the gallery at %s: %v", toolkit, err)
	}
	command(dir, "go", append([]string{"mod", "edit"}, flags...)...)
}

// pinClock gives one page of the gallery's copy a fixed time to start from.
// The Pickers page shows the current one, so no two runs would match.
func pinClock(path string) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	pinned := strings.ReplaceAll(string(src), "time.Now()", "time.Date(2026, 3, 9, 9, 30, 0, 0, time.Local)")
	if pinned == string(src) {
		return fmt.Errorf("%s does not call time.Now()", path)
	}
	return os.WriteFile(path, []byte(pinned), 0o644)
}

// replaces are the go mod edit flags that point a module at a bellui checkout
// and at the x/ modules in it that are written against it.
func replaces(toolkit string) ([]string, error) {
	root, err := modulePath(toolkit)
	if err != nil {
		return nil, err
	}
	out := []string{"-replace=" + root + "=" + toolkit}
	for _, m := range xModules {
		dir := filepath.Join(toolkit, "x", m)
		path, require, err := readGoMod(dir)
		if err != nil {
			return nil, err
		}
		if slices.Contains(require, root) {
			out = append(out, "-replace="+path+"="+dir)
		}
	}
	return out, nil
}

// walk runs one build's scripted walk, which writes its captures and a
// report.md to dir.
func walk(app, bin, dir, tmp string) {
	if err := errors.Join(os.MkdirAll(dir, 0o755), os.MkdirAll(tmp, 0o755)); err != nil {
		fatalf("%v", err)
	}
	c := exec.Command(bin)
	if app == "companion" {
		c.Args = append(c.Args, "-probe", dir)
	}
	c.Env = walkEnv(os.Environ(), dir, tmp)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	err := c.Run()
	var exit *exec.ExitError
	if app == "companion" && errors.As(err, &exit) && exit.ExitCode() == 1 {
		return // failed assertions: they are in its report
	}
	if err != nil {
		fatalf("the %s walk did not finish: %v (its report so far: %s)", app, err, filepath.Join(dir, "report.md"))
	}
}

// walkEnv is the environment of a walk. The gallery's demo data comes from
// math/rand, seeded the same here each time. Its assistant pages keep an index
// in the temporary directory, which must not outlive the build it was made
// from, and they take API keys, which a scripted run has no use for.
func walkEnv(env []string, dir, tmp string) []string {
	godebug := "randautoseed=0"
	var out []string
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		switch {
		case k == "GODEBUG" && v != "":
			godebug = v + "," + godebug
		case strings.HasSuffix(k, "_API_KEY"):
		default:
			out = append(out, kv)
		}
	}
	return append(out, "GODEBUG="+godebug, "RELEASECHECK_WALK="+dir, "TMPDIR="+tmp)
}

// difference is how one capture changed.
type difference struct {
	name        string
	before, now image.Point // sizes in pixels
	pixels      int         // how many differ
	level       int         // the largest difference in one channel, of 255
	box         image.Rectangle
}

// appResult is the comparison of one app's three runs.
type appResult struct {
	app       string
	same      int
	changed   []difference
	unsteady  []difference // differ between two runs of this checkout
	gone, new []string     // captured by one build only
	failed    []string     // assertions that fail on this checkout
	fixed     []string     // assertions that fail on the last release only
	notes     []string     // pages skipped, and captures partly painted grey
}

func (a appResult) summary() string {
	return fmt.Sprintf("%d captures the same, %d changed, %d unsteady, %d in one build only, %d failed assertion(s)",
		a.same, len(a.changed), len(a.unsteady), len(a.gone)+len(a.new), len(a.failed))
}

// compareRuns compares the runs in dir: base, new and again. It writes a
// picture of each change to dir/changed.
func compareRuns(dir string) (appResult, error) {
	var res appResult
	names := map[string][]string{}
	for _, run := range []string{"base", "new", "again"} {
		files, err := filepath.Glob(filepath.Join(dir, run, "*.png"))
		if err != nil {
			return res, err
		}
		if len(files) == 0 {
			return res, fmt.Errorf("the %s run took no captures", run)
		}
		for _, f := range files {
			names[run] = append(names[run], strings.TrimSuffix(filepath.Base(f), ".png"))
		}
	}
	load := func(run, name string) (*image.NRGBA, error) { return readPNG(filepath.Join(dir, run, name+".png")) }

	for _, name := range names["base"] {
		if !slices.Contains(names["new"], name) {
			res.gone = append(res.gone, name)
		}
	}
	for _, name := range names["new"] {
		now, err := load("new", name)
		if err != nil {
			return res, err
		}
		// A capture the second run did not take is unsteady too: a page whose
		// height changes gives a different number of them.
		var steady difference
		differs := true
		if slices.Contains(names["again"], name) {
			again, err := load("again", name)
			if err != nil {
				return res, err
			}
			steady, differs = diff(name, now, again)
		} else {
			steady = difference{name: name, before: now.Rect.Size()}
		}
		if differs {
			res.unsteady = append(res.unsteady, steady)
			continue
		}
		if !slices.Contains(names["base"], name) {
			res.new = append(res.new, name)
			continue
		}
		before, err := load("base", name)
		if err != nil {
			return res, err
		}
		d, differs := diff(name, before, now)
		if !differs {
			res.same++
			continue
		}
		res.changed = append(res.changed, d)
		if err := writePNG(filepath.Join(dir, "changed", name+".png"), sideBySide(before, now)); err != nil {
			return res, err
		}
	}

	was, _, err := readRun(filepath.Join(dir, "base", "report.md"))
	if err != nil {
		return res, err
	}
	for _, run := range []string{"new", "again"} {
		failed, notes, err := readRun(filepath.Join(dir, run, "report.md"))
		if err != nil {
			return res, err
		}
		for _, f := range failed {
			if !slices.ContainsFunc(res.failed, func(g string) bool { return assertion(g) == assertion(f) }) {
				res.failed = append(res.failed, f)
			}
		}
		for _, n := range notes {
			if !slices.Contains(res.notes, n) {
				res.notes = append(res.notes, n)
			}
		}
	}
	for _, f := range was {
		if !slices.ContainsFunc(res.failed, func(g string) bool { return assertion(g) == assertion(f) }) {
			res.fixed = append(res.fixed, f)
		}
	}
	return res, nil
}

// assertion is a failure without what was read, which differs between runs.
func assertion(line string) string {
	what, _, _ := strings.Cut(line, " (read: ")
	return what
}

// readRun picks a walk's failures and remarks out of its report.
func readRun(path string) (failed, notes []string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "- FAIL: "):
			failed = append(failed, strings.TrimPrefix(line, "- FAIL: "))
		case strings.HasPrefix(line, "**PROBE ABORTED:**"):
			failed = append(failed, line)
		case strings.HasPrefix(line, "- SKIPPED "), strings.HasPrefix(line, "- STILL MOVING "):
			notes = append(notes, strings.TrimPrefix(line, "- "))
		}
	}
	slices.Sort(notes)
	return failed, notes, nil
}

// diff compares two captures pixel by pixel. There is no tolerance: one would
// hide a real small change.
func diff(name string, before, now *image.NRGBA) (difference, bool) {
	d := difference{name: name, before: before.Rect.Size(), now: now.Rect.Size()}
	if d.before != d.now {
		return d, true
	}
	if settle.Equal(before, now) {
		return d, false
	}
	for y := range d.now.Y {
		for x := range d.now.X {
			i := before.PixOffset(x, y)
			level := 0
			for c := range 4 {
				level = max(level, abs(int(before.Pix[i+c])-int(now.Pix[i+c])))
			}
			if level > 0 {
				d.pixels++
				d.level = max(d.level, level)
				d.box = d.box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return d, true
}

func abs(n int) int { return max(n, -n) }

// sideBySide is a picture of a change: before, now, and now faded with the
// differing pixels in magenta, so a change of one level shows too.
func sideBySide(before, now *image.NRGBA) *image.NRGBA {
	const gap = 16
	a, b := before.Rect.Size(), now.Rect.Size()
	w, h := max(a.X, b.X), max(a.Y, b.Y)
	out := image.NewNRGBA(image.Rect(0, 0, 3*w+2*gap, h))
	for y := range h {
		for x := range w {
			p, q := before.NRGBAAt(x, y), now.NRGBAAt(x, y) // zero outside
			out.SetNRGBA(x, y, p)
			out.SetNRGBA(w+gap+x, y, q)
			if p != q {
				out.SetNRGBA(2*(w+gap)+x, y, color.NRGBA{R: 255, B: 255, A: 255})
			} else {
				fade := func(c uint8) uint8 { return 191 + c/4 }
				out.SetNRGBA(2*(w+gap)+x, y, color.NRGBA{R: fade(q.R), G: fade(q.G), B: fade(q.B), A: 255})
			}
		}
	}
	return out
}

func readPNG(path string) (*image.NRGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return settle.NRGBA(img), nil
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join((&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(f, img), f.Close())
}

type report struct {
	since, now string
	apps       []appResult
}

func (r report) markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Captures compared with %s\n\nThis checkout: %s. %s, %s.\n\n", r.since, r.now, runtime.GOOS, time.Now().Format("2006-01-02 15:04"))
	b.WriteString("A comparison shows what changed since that release, not what was already wrong with it. ")
	b.WriteString("The captures come from the window's own painter, not from the screen.\n")
	for _, a := range r.apps {
		a.write(&b)
	}
	b.WriteString("\n## Left to a person\n\n")
	b.WriteString("Every change above: is it meant? Then these desktop checks, which this comparison does not cover:\n\n")
	ran := slices.ContainsFunc(r.apps, func(a appResult) bool { return a.app == "companion" })
	for _, c := range filter(checks, "desktop", "") {
		switch {
		case slices.Contains(packaged, c.ID):
			fmt.Fprintf(&b, "- %s %s: `make release-packages` does what a script can of it\n", c.ID, c.Title)
		case !ran || !slices.Contains(probed, c.ID):
			fmt.Fprintf(&b, "- %s %s\n", c.ID, c.Title)
		}
	}
	return b.String()
}

func (a appResult) write(b *strings.Builder) {
	fmt.Fprintf(b, "\n## The %s\n\n%s.\n", a.app, a.summary())
	list := func(title string, lines []string) {
		if len(lines) == 0 {
			return
		}
		fmt.Fprintf(b, "\n### %s\n\n", title)
		for _, l := range lines {
			fmt.Fprintf(b, "- %s\n", l)
		}
	}
	table := func(title, dir string, ds []difference) {
		if len(ds) == 0 {
			return
		}
		fmt.Fprintf(b, "\n### %s\n\n| Capture | Pixels that differ | Largest difference, of 255 | Where |\n|---|---|---|---|\n", title)
		for _, d := range ds {
			name := "`" + d.name + "`"
			if dir != "" {
				name = fmt.Sprintf("[%s](%s/%s/%s.png)", d.name, a.app, dir, d.name)
			}
			switch {
			case d.now == image.Point{}:
				fmt.Fprintf(b, "| %s | taken in one run only | | |\n", name)
			case d.before != d.now:
				fmt.Fprintf(b, "| %s | size %v, was %v | | |\n", name, d.now, d.before)
			default:
				fmt.Fprintf(b, "| %s | %d (%.2f%%) | %d | %v |\n", name, d.pixels, 100*float64(d.pixels)/float64(d.now.X*d.now.Y), d.level, d.box)
			}
		}
	}
	list("Assertions that fail on this checkout", a.failed)
	list("Assertions that failed on the last release and pass now", a.fixed)
	table("Changed", "changed", a.changed)
	list("Only in the last release's run", a.gone)
	list("Only in this checkout's run", a.new)
	table("Unsteady: differ between two runs of this checkout, so not compared", "", a.unsteady)
	list("Remarks from the run", a.notes)
}

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// command runs a build step and stops on a failure.
func command(dir, name string, args ...string) {
	c := exec.Command(name, args...)
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		fatalf("%s %s, in %s: %v\n%s", name, strings.Join(args, " "), dir, err, out)
	}
}

func output(dir, name string, args ...string) string {
	c := exec.Command(name, args...)
	c.Dir = dir
	out, err := c.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			err = fmt.Errorf("%w: %s", err, exit.Stderr)
		}
		fatalf("%s %s, in %s: %v", name, strings.Join(args, " "), dir, err)
	}
	return strings.TrimSpace(string(out))
}
