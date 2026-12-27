//go:build !ci && !android && !ios && !tinygo && !noos && !tamago

package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/belluikit/bellui/v2/test"
)

// Scripts run from a temp directory whose path has a space and a quote, and
// several at once each run their own script: each writes its own number,
// so a script that ran another's file writes the wrong one. The unquoted path split the
// PowerShell command, and a shared counter let two scripts share one file,
// the first one's Remove deleting the second's (#1819).
func TestRunScriptFile_OddTempDirAndConcurrent(t *testing.T) {
	test.NewTempApp(t)
	tmp := filepath.Join(t.TempDir(), "with space's")
	if err := os.Mkdir(tmp, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMP", tmp)
	t.Setenv("TEMP", tmp)
	out := t.TempDir()

	const n = 8
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			marker := filepath.Join(out, fmt.Sprintf("ran-%d", i))
			errs[i] = runScriptFile("test",
				fmt.Sprintf("Set-Content -NoNewline -LiteralPath $env:BELLUI_TEST_MARKER -Value %d", i),
				[]string{"BELLUI_TEST_MARKER=" + marker})
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("script %d: %v", i, err)
		}
		got, err := os.ReadFile(filepath.Join(out, fmt.Sprintf("ran-%d", i)))
		if err != nil {
			t.Errorf("script %d did not run: %v", i, err)
		} else if string(got) != fmt.Sprint(i) {
			t.Errorf("script %d ran script %s's text", i, got)
		}
	}
	left, _ := filepath.Glob(filepath.Join(tmp, "*.ps1"))
	if len(left) > 0 {
		t.Errorf("scripts left behind: %v", left)
	}
}
