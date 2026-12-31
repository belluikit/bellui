package mobile

import (
	"archive/zip"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/belluikit/bellui/cmd/bellui/v2/internal/util"
)

// r8Rules are the keep rules every release build gives R8: the Android Gradle
// plugin's defaults, bellui's activity, and what the activity loads by name.
//
//go:embed r8-rules.pro
var r8Rules string

// appRulesFile is where an app keeps R8 rules of its own, beside
// android/libs: a class its Java or a library reaches by reflection, a
// warning to silence.
const appRulesFile = "proguard-rules.pro"

// r8Inputs are what a release build shrinks with besides the classes: the
// rule files the libraries and aapt2 bring, and where R8 writes its mapping
// of old names to new.
type r8Inputs struct {
	rules   []string
	mapping string
}

// r8Dex shrinks, optimizes and renames the app's Java, its libraries and
// bellui's activity with R8, as a Gradle release build does, and returns the
// dex files it wrote. Google Play limits an app with more than 10 MB of dex
// that isn't (bellui#2099). appJava are the app's own sources: Go calls
// their classes by name over JNI, so they are kept whole; the classes they and
// the activity use from the libraries are kept, and the rest is dropped.
func r8Dex(dir string, appJava, classFiles, jars []string, androidJar string, in *r8Inputs) ([]string, error) {
	r8, err := r8Jar()
	if err != nil {
		return nil, err
	}
	work := filepath.Join(tmpdir, "r8")
	if err := os.MkdirAll(work, 0o755); err != nil {
		return nil, err
	}
	builtin, err := base64.StdEncoding.DecodeString(classesJarStr)
	if err != nil {
		return nil, err
	}
	activityJar := filepath.Join(work, "bellui-classes.jar")
	if err := os.WriteFile(activityJar, builtin, 0o644); err != nil {
		return nil, err
	}
	// Class files go in as one jar: a list of them could outgrow a command
	// line, and a jar's entries keep their package paths.
	appJar := filepath.Join(work, "app-classes.jar")
	if err := jarClassFiles(appJar, filepath.Join(tmpdir, "appjava"), classFiles); err != nil {
		return nil, err
	}

	keep, err := keepAppClasses(appJava)
	if err != nil {
		return nil, err
	}
	rules := filepath.Join(work, "bellui-rules.pro")
	if err := os.WriteFile(rules, []byte(r8Rules+"\n# The app's own Java, which Go calls by name.\n"+keep), 0o644); err != nil {
		return nil, err
	}
	confs := append([]string{rules}, in.rules...)
	if p := filepath.Join(dir, "android", appRulesFile); util.Exists(p) {
		confs = append(confs, p)
	}

	outDir := filepath.Join(tmpdir, "appdex")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	args := []string{
		"--release", "--min-api", fmt.Sprint(buildAndroidMinSDK), "--lib", androidJar,
		"--output", outDir, "--pg-map-output", in.mapping,
	}
	for _, c := range confs {
		args = append(args, "--pg-conf", c)
	}
	args = append(args, activityJar, appJar)
	args = append(args, jars...)
	if out, err := runR8(r8, filepath.Join(work, "args.txt"), args); err != nil {
		os.Stderr.Write(out)
		return nil, fmt.Errorf("r8: %w (a class it can't find, or one only reflection reaches, takes a rule in android/%s)", err, appRulesFile)
	}
	dexes, err := filepath.Glob(filepath.Join(outDir, "classes*.dex"))
	if err != nil {
		return nil, err
	}
	if len(dexes) == 0 {
		return nil, fmt.Errorf("r8 wrote no dex to %s", outDir)
	}
	sort.Strings(dexes)
	return dexes, nil
}

// r8Jar is the jar that holds R8: the build-tools' d8 is a script around it.
func r8Jar() (string, error) {
	p := filepath.Join(util.AndroidBuildToolsPath(), "lib", "d8.jar")
	if !util.Exists(p) {
		return "", fmt.Errorf("a release build shrinks its Java with R8, which is in %s: install the Android SDK build-tools", p)
	}
	return p, nil
}

// runR8 runs R8 with args in an argument file, one a line, for the reason
// runD8 does.
func runR8(jar, argFile string, args []string) ([]byte, error) {
	for _, a := range args {
		if strings.ContainsAny(a, "\r\n") {
			return nil, fmt.Errorf("cannot pass %q to r8: an argument file holds one argument per line", a)
		}
	}
	if err := os.WriteFile(argFile, []byte(strings.Join(args, "\n")+"\n"), 0o644); err != nil {
		return nil, err
	}
	java, err := exec.LookPath("java")
	if err != nil {
		return nil, errors.New("a release build runs R8 with java, which isn't on PATH")
	}
	cmdArgs := []string{"-cp", jar, "com.android.tools.r8.R8", "@" + argFile}
	if buildX {
		printcmd("%s %s", java, strings.Join(cmdArgs, " "))
	}
	return exec.Command(java, cmdArgs...).CombinedOutput()
}

var javaPackage = regexp.MustCompile(`(?m)^\s*package\s+([\w.]+)\s*;`)

// keepAppClasses returns a rule keeping each class an app's Java file
// declares, with its members and nested classes, named by the file's package
// and name as Java requires of a public class.
func keepAppClasses(javaFiles []string) (string, error) {
	var b strings.Builder
	for _, f := range javaFiles {
		src, err := os.ReadFile(f)
		if err != nil {
			return "", err
		}
		name := strings.TrimSuffix(filepath.Base(f), ".java")
		if m := javaPackage.FindSubmatch(src); m != nil {
			name = string(m[1]) + "." + name
		}
		fmt.Fprintf(&b, "-keep class %s { *; }\n-keep class %s$* { *; }\n", name, name)
	}
	return b.String(), nil
}

// jarClassFiles writes the class files under root to a jar, each named by
// its path below root.
func jarClassFiles(jar, root string, classFiles []string) error {
	f, err := os.Create(jar)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	for _, c := range classFiles {
		rel, err := filepath.Rel(root, c)
		if err != nil || strings.HasPrefix(rel, "..") {
			_ = f.Close()
			return fmt.Errorf("class file %s isn't under %s", c, root)
		}
		data, err := os.ReadFile(c)
		if err != nil {
			_ = f.Close()
			return err
		}
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			_ = f.Close()
			return err
		}
		if _, err := w.Write(data); err != nil {
			_ = f.Close()
			return err
		}
	}
	if err := zw.Close(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
