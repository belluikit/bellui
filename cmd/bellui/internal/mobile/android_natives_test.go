package mobile

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

const driverDir = "../../../../internal/driver/mobile/app"

// The list the command checks libraries against is generated with the dex
// (gendex). Read here again from the sources, it must match: a native method
// added to the activity and its driver with no regenerated dex.go would
// otherwise go unchecked (#1992).
func TestTheActivityNativesAreCurrent(t *testing.T) {
	java, err := os.ReadFile(filepath.Join(driverDir, "GoNativeActivity.java"))
	if err != nil {
		t.Fatal(err)
	}
	defined := map[string]bool{}
	files, _ := filepath.Glob(filepath.Join(driverDir, "*.[cg]*"))
	for _, f := range files {
		if !strings.HasSuffix(f, ".c") && !strings.HasSuffix(f, ".go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`Java_org_golang_app_GoNativeActivity_(\w+)\(`).FindAllSubmatch(src, -1) {
			defined[string(m[1])] = true
		}
	}
	var want []string
	declared := regexp.MustCompile(`(?m)^\s*(?:private |public |protected |static )*native [\w<>\[\]]+ (\w+)\(`).FindAllSubmatch(java, -1)
	for _, m := range declared {
		if defined[string(m[1])] {
			want = append(want, "Java_org_golang_app_GoNativeActivity_"+string(m[1]))
		}
	}
	sort.Strings(want)
	if len(want) < 20 || !slices.Contains(want, "Java_org_golang_app_GoNativeActivity_trimMemory") {
		t.Fatalf("read %d of the driver's activity natives, trimMemory among them: %v; the patterns no longer read the sources", len(want), want)
	}
	if !slices.Equal(activityNatives, want) {
		t.Errorf("dex.go's activityNatives is stale: run go generate in cmd/bellui/internal/mobile\n got %v\nwant %v", activityNatives, want)
	}
	// the optional packages' natives stay out: an app without them is fine
	if len(declared) <= len(want) {
		t.Errorf("the activity declares %d natives and all are required; auth's and webview's should not be", len(declared))
	}
}

func TestMissingNatives(t *testing.T) {
	want := []string{"Java_org_golang_app_GoNativeActivity_a", "Java_org_golang_app_GoNativeActivity_trimMemory"}
	if got := missingNatives(map[string]bool{want[0]: true, want[1]: true, "other": true}, want); len(got) != 0 {
		t.Errorf("all present: missing %v", got)
	}
	if got := missingNatives(map[string]bool{want[0]: true}, want); !slices.Equal(got, []string{"trimMemory"}) {
		t.Errorf("trimMemory absent: missing %v, want [trimMemory]", got)
	}
}

// A real Android library: built with the NDK from C that defines the
// functions, all of them or all but trimMemory, as a bellui v1.17.0 library
// lacks it; that one calls trimMemory, so the name is there, undefined.
func TestCheckActivityNativesReadsALibrary(t *testing.T) {
	clangs, _ := filepath.Glob(filepath.Join(os.Getenv("ANDROID_NDK_HOME"), "toolchains", "llvm", "prebuilt", "*", "bin", "aarch64-linux-android2*-clang"))
	if len(clangs) == 0 {
		ndkOrSkip(t, "no NDK clang in $ANDROID_NDK_HOME")
	}
	dir := t.TempDir()
	build := func(name string, skip string) string {
		var c strings.Builder
		for _, n := range activityNatives {
			if strings.HasSuffix(n, "_"+skip) {
				// referenced, not defined: an undefined symbol is no export
				c.WriteString("extern void " + n + "(void);\nvoid callsIt(void) { " + n + "(); }\n")
				continue
			}
			c.WriteString("void " + n + "(void) {}\n")
		}
		src := filepath.Join(dir, name+".c")
		if err := os.WriteFile(src, []byte(c.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		lib := filepath.Join(dir, "lib"+name+".so")
		if out, err := exec.Command(clangs[len(clangs)-1], "-shared", "-fPIC", "-o", lib, src).CombinedOutput(); err != nil {
			t.Fatalf("clang: %v\n%s", err, out)
		}
		return lib
	}
	if err := checkActivityNatives(build("current", "")); err != nil {
		t.Errorf("a library with every function: %v", err)
	}
	err := checkActivityNatives(build("old", "trimMemory"))
	if err == nil || !strings.Contains(err.Error(), "lacks trimMemory,") || !strings.Contains(err.Error(), "#1992") {
		t.Errorf("a library without trimMemory: got %v, want an error naming trimMemory", err)
	}
	if err := checkActivityNatives(filepath.Join(dir, "current.c")); err == nil {
		t.Error("a file that isn't a library: no error")
	}
}

// The Android build runs the check on each library it builds: a Go library
// with none of the activity's functions, as a non-bellui c-shared library
// has, is refused, and no APK is made from it (#1992).
func TestBuildAndroidLibChecksTheActivityNatives(t *testing.T) {
	root, err := ndkRoot()
	if err != nil {
		ndkOrSkip(t, err.Error())
	}
	prevTmp, prevEnv := tmpdir, androidEnv
	tmpdir = t.TempDir()
	t.Cleanup(func() { tmpdir, androidEnv = prevTmp, prevEnv })
	if err := envInit(); err != nil {
		ndkOrSkip(t, err.Error())
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.dev/nonatives\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nimport \"C\"\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedName}, ".")
	if err != nil || len(pkgs) != 1 {
		t.Fatalf("loading the package: %v %v", pkgs, err)
	}
	// a host's macOS linker flags would break the Android link
	env := append(os.Environ(), "CGO_LDFLAGS=", "CGO_CFLAGS=")
	_, _, err = buildAndroidLib(pkgs[0], "arm64", "nonatives", env, root, false)
	if err == nil || !strings.Contains(err.Error(), "libnonatives.so") || !strings.Contains(err.Error(), "trimMemory") {
		t.Fatalf("building a library without the activity's functions: got %v, want the check's refusal naming trimMemory", err)
	}
}

// ndkOrSkip skips t for want of the NDK, or fails it under
// BELLUI_REQUIRE_ANDROID_NDK=1, as the CI leg that runs these sets: that leg
// can't pass by skipping (androidNDKOrSkip in internal/commands).
func ndkOrSkip(t *testing.T, msg string) {
	t.Helper()
	if os.Getenv("BELLUI_REQUIRE_ANDROID_NDK") == "1" {
		t.Fatalf("BELLUI_REQUIRE_ANDROID_NDK=1 but %s", msg)
	}
	t.Skipf("%s (set BELLUI_REQUIRE_ANDROID_NDK=1 to make this a failure)", msg)
}
