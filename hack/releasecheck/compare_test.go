package main

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// picture is a small white capture with the pixels at pts one level darker,
// the smallest change there is.
func picture(pts ...image.Point) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 6))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for _, p := range pts {
		img.SetNRGBA(p.X, p.Y, color.NRGBA{R: 254, G: 255, B: 255, A: 255})
	}
	return img
}

// writeRuns writes the three runs of an app: each capture's picture per run,
// nil for one that run did not take, and each run's report.
func writeRuns(t *testing.T, captures map[string][3]*image.NRGBA, reports [3]string) string {
	t.Helper()
	dir := t.TempDir()
	for i, run := range []string{"base", "new", "again"} {
		for name, imgs := range captures {
			if imgs[i] == nil {
				continue
			}
			if err := writePNG(filepath.Join(dir, run, name+".png"), imgs[i]); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.MkdirAll(filepath.Join(dir, run), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, run, "report.md"), []byte(reports[i]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// Every capture lands in the one list that says what is known about it. One
// pixel, one level apart, is a change; the same difference between two runs of
// this checkout is not evidence of one.
func TestCompareRuns_SortsCaptures(t *testing.T) {
	dot := image.Pt(3, 2)
	dir := writeRuns(t, map[string][3]*image.NRGBA{
		"same":     {picture(), picture(), picture()},
		"changed":  {picture(), picture(dot), picture(dot)},
		"unsteady": {picture(), picture(dot), picture()},
		"gone":     {picture(), nil, nil},
		"added":    {nil, picture(), picture()},
		"once":     {picture(), picture(), nil},
	}, [3]string{})
	res, err := compareRuns(dir)
	if err != nil {
		t.Fatal(err)
	}
	if res.same != 1 {
		t.Errorf("same = %d, want 1", res.same)
	}
	want := difference{name: "changed", before: image.Pt(8, 6), now: image.Pt(8, 6), pixels: 1, level: 1, box: image.Rect(3, 2, 4, 3)}
	if len(res.changed) != 1 || res.changed[0] != want {
		t.Errorf("changed = %+v, want %+v", res.changed, want)
	}
	var unsteady []string
	for _, d := range res.unsteady {
		unsteady = append(unsteady, d.name)
	}
	if !slices.Equal(unsteady, []string{"once", "unsteady"}) {
		t.Errorf("unsteady = %v", unsteady)
	}
	if !slices.Equal(res.gone, []string{"gone"}) || !slices.Equal(res.new, []string{"added"}) {
		t.Errorf("gone %v, new %v", res.gone, res.new)
	}

	img, err := readPNG(filepath.Join(dir, "changed", "changed.png"))
	if err != nil {
		t.Fatal(err)
	}
	magenta := color.NRGBA{R: 255, B: 255, A: 255}
	if got := img.NRGBAAt(2*(8+16)+3, 2); got != magenta {
		t.Errorf("the changed pixel is %v in the picture, want magenta", got)
	}
	if got := img.NRGBAAt(2*(8+16)+4, 2); got == magenta {
		t.Error("an unchanged pixel is magenta")
	}
}

// A run that took no captures is an error: an empty comparison would read as
// nothing changed.
func TestCompareRuns_NoCapturesIsAnError(t *testing.T) {
	dir := writeRuns(t, map[string][3]*image.NRGBA{"a": {picture(), picture(), nil}}, [3]string{})
	if _, err := compareRuns(dir); err == nil || !strings.Contains(err.Error(), "again") {
		t.Errorf("err = %v, want one naming the again run", err)
	}
}

// The probe's failures are told apart by build, whatever each run read, and
// its remarks are kept.
func TestCompareRuns_Assertions(t *testing.T) {
	pic := [3]*image.NRGBA{picture(), picture(), picture()}
	dir := writeRuns(t, map[string][3]*image.NRGBA{"a": pic}, [3]string{
		"- FAIL: both (read: 1)\n- FAIL: mended (read: 2)\n- PASS: fine (read: 3)\n",
		"- FAIL: both (read: 4)\n- STILL MOVING `a.png`: 2.0% of it\n",
		"- FAIL: both (read: 5)\n\n**PROBE ABORTED:** boom\n",
	})
	res, err := compareRuns(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.failed, []string{"both (read: 4)", "**PROBE ABORTED:** boom"}) {
		t.Errorf("failed = %q", res.failed)
	}
	if !slices.Equal(res.fixed, []string{"mended (read: 2)"}) {
		t.Errorf("fixed = %q", res.fixed)
	}
	if !slices.Equal(res.notes, []string{"STILL MOVING `a.png`: 2.0% of it"}) {
		t.Errorf("notes = %q", res.notes)
	}
}

// Each check the report counts as probed exists, runs on the desktop, and is
// named by an assertion or capture in the probe.
func TestProbedChecksAreInTheProbe(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("app", "probe.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range probed {
		i := slices.IndexFunc(checks, func(c check) bool { return c.ID == id })
		if i < 0 || !checks[i].on("desktop") {
			t.Errorf("%s is not a desktop check", id)
		}
		if !strings.Contains(string(src), id) {
			t.Errorf("app/probe.go does not mention %s", id)
		}
	}
}

// The report leaves every desktop check to a person except the ones the probe
// ran, and all of them when it did not run.
func TestReportListsWhatIsLeft(t *testing.T) {
	for _, app := range []string{"companion", "gallery"} {
		md := report{apps: []appResult{{app: app}}}.markdown()
		_, left, _ := strings.Cut(md, "## Left to a person")
		for _, c := range filter(checks, "desktop", "") {
			want := app == "gallery" || !slices.Contains(probed, c.ID)
			if got := strings.Contains(left, "- "+c.ID+" "); got != want {
				t.Errorf("%s: %s listed %v, want %v", app, c.ID, got, want)
			}
		}
	}
}

func TestWalkEnv(t *testing.T) {
	env := walkEnv([]string{"HOME=/h", "ANTHROPIC_API_KEY=x", "GODEBUG=gctrace=1"}, "/out", "/tmp/x")
	want := []string{"HOME=/h", "GODEBUG=gctrace=1,randautoseed=0", "RELEASECHECK_WALK=/out", "TMPDIR=/tmp/x"}
	if !slices.Equal(env, want) {
		t.Errorf("env = %q, want %q", env, want)
	}
}
