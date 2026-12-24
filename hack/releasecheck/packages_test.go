package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A check passes only when something was read and all of it held.
func TestScriptedVerdict(t *testing.T) {
	good, bad := fact{ok: true}, fact{ok: false}
	for _, tt := range []struct {
		name string
		s    scripted
		want string
	}{
		{"all held", scripted{facts: []fact{good, good}}, pass},
		{"one did not", scripted{facts: []fact{good, bad}}, fail},
		{"nothing was read", scripted{}, fail},
		{"could not run", scripted{blocked: "needs Linux"}, blocked},
		{"part could not run", scripted{facts: []fact{good}, blocked: "needs bundletool"}, blocked},
		{"failed before it was blocked", scripted{facts: []fact{bad}, blocked: "needs bundletool"}, fail},
	} {
		if got := tt.s.verdict(); got != tt.want {
			t.Errorf("%s: %s, want %s", tt.name, got, tt.want)
		}
	}
}

// Every packaged ID names a check, and every packaging check has a script.
func TestPackagedAreTheCLIChecks(t *testing.T) {
	var cli []string
	for _, c := range checks {
		if c.Area == "cli" {
			cli = append(cli, c.ID)
		}
	}
	if !slices.Equal(cli, packaged) {
		t.Errorf("the cli checks are %v, packaged is %v", cli, packaged)
	}
	if !strings.Contains(titleOf("CLI-08"), "Chromium "+cefMajor) {
		t.Errorf("CLI-08 is titled %q, the script expects Chromium %s", titleOf("CLI-08"), cefMajor)
	}
}

func TestPackagesReportSaysWhatIsLeft(t *testing.T) {
	report := packagesReport("desktop", "abc", []*scripted{
		{id: "CLI-05", facts: []fact{{ok: true, what: "bundled"}}, left: "Play something."},
		{id: "CLI-08", blocked: "needs Linux"},
		{id: "CLI-09", facts: []fact{{ok: true, what: "names"}}},
		{id: "CLI-10", facts: []fact{{what: "readable", read: "-rw-------"}}},
	})
	_, left, _ := strings.Cut(report, "## Left to a person")
	for _, want := range []string{"CLI-05 Packages carry the FFmpeg libraries: Play something.", "all of it (needs Linux)", "- SM-01 "} {
		if !strings.Contains(left, want) {
			t.Errorf("%q is not listed as left:\n%s", want, left)
		}
	}
	if strings.Contains(left, "CLI-09") {
		t.Error("CLI-09 is listed as left, and all of it was scripted")
	}
	if !strings.Contains(report, "- FAIL: readable. Read:\n\n  ```\n  -rw-------") {
		t.Errorf("the failure is not shown with what was read:\n%s", report)
	}
}

func TestHelpTargets(t *testing.T) {
	help := "OPTIONS:\n   --target value, --os value       set operating system to target (android, ios, or any other GOOS)\n   --tags value  tags (none)\n"
	if got, want := helpTargets(help), []string{"android", "ios", "or any other GOOS"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := helpTargets("OPTIONS:\n   --tags value  tags (none)\n"); got != nil {
		t.Errorf("no --target line, but got %q", got)
	}
}

func TestBuildToolsNewestFirst(t *testing.T) {
	sdk := t.TempDir()
	want := []string{"37.0.0", "37.0.0-rc10", "37.0.0-rc2", "36.1.0", "9.0.0"}
	for _, v := range append([]string{".DS_Store"}, want...) {
		if err := os.MkdirAll(filepath.Join(sdk, "build-tools", v), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	got, err := buildToolsIn(sdk)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
}

func TestMissingLibs(t *testing.T) {
	libs := []archived{
		{name: "lib/arm64-v8a/libapp.so", needs: []string{"libc.so", "libav.so"}},
		{name: "lib/arm64-v8a/libav.so", needs: []string{"libm.so"}},
		{name: "lib/x86_64/libapp.so", needs: []string{"libav.so"}},
	}
	got := missingLibs(libs)
	if want := []string{"lib/x86_64/libapp.so loads libav.so, which is not packaged"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The tree packaged holds uncommitted edits, and making it leaves the
// checkout's own index alone.
func TestWorkingTreeHoldsEdits(t *testing.T) {
	repo := t.TempDir()
	git := func(args ...string) string {
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		c.Dir = repo
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	write := func(text string) {
		if err := os.WriteFile(filepath.Join(repo, "file"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	write("committed")
	git("add", "file")
	git("commit", "-q", "-m", "one")
	write("edited")
	before := git("status", "--porcelain")
	tree := workingTree(repo, t.TempDir())
	if got := git("show", tree+":file"); got != "edited" {
		t.Errorf("the tree holds %q", got)
	}
	if after := git("status", "--porcelain"); after != before {
		t.Errorf("status was %q, is %q", before, after)
	}
}
