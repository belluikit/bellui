package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func rcMux(h *probeHost) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /rc/{what}", h.serve)
	return mux
}

// The page may write its report and captures, and nothing outside their folder.
func TestProbeHost_FileNames(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "web")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	mux := rcMux(&probeHost{dir: dir})
	for name, want := range map[string]int{
		"report.md":          http.StatusOK,
		"wg01-light.png":     http.StatusOK,
		"../outside.png":     http.StatusInternalServerError,
		"%2Ftmp%2Fa.png":     http.StatusInternalServerError,
		"..%5Coutside.png":   http.StatusInternalServerError,
		"script.sh":          http.StatusInternalServerError,
		"":                   http.StatusInternalServerError,
		"a.png%0Aevil.png%0": http.StatusInternalServerError,
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", "/rc/file?name="+name, strings.NewReader("data")))
		if w.Code != want {
			t.Errorf("%q: %d, want %d", name, w.Code, want)
		}
	}
	got, err := os.ReadFile(filepath.Join(dir, "report.md"))
	if err != nil || string(got) != "data" {
		t.Errorf("report.md: %q, %v", got, err)
	}
	if all, _ := filepath.Glob(filepath.Join(dir, "..", "*.png")); len(all) != 0 {
		t.Errorf("written outside: %v", all)
	}
}

// Input that cannot be delivered is an error for the page, which stops the
// probe: a check that expects nothing to happen would pass.
func TestProbeHost_BadInput(t *testing.T) {
	mux := rcMux(&probeHost{b: &browser{}})
	for _, q := range []string{"key?key=F13", "mouse?kind=9&x=1&y=1", "mouse?kind=1&x=&y=1", "clicks?gap=soon", "nothing"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", "/rc/"+q, strings.NewReader("[]")))
		if w.Code != http.StatusInternalServerError {
			t.Errorf("%s: %d, want an error", q, w.Code)
		}
	}
}

// Every web check is either covered above the list or on it.
func TestWebReport_ListsWhatIsLeft(t *testing.T) {
	served := &scripted{id: "CLI-04", facts: []fact{{ok: true, what: "served"}}}
	done := webReport("abc", "# Release check probe, web\n", served, nil)
	stopped := webReport("abc", "", served, errors.New("no answer"))
	if !strings.Contains(stopped, "did not finish:** no answer") {
		t.Error("the report does not say that the probe stopped")
	}
	listed := func(report, id string) bool { return strings.Contains(report, "\n- "+id+" ") }
	for _, c := range filter(checks, "web", "") {
		scripted := false
		for _, id := range probed {
			scripted = scripted || id == c.ID
		}
		for _, id := range notOnWeb {
			scripted = scripted && id != c.ID
		}
		if listed(done, c.ID) == scripted {
			t.Errorf("%s: scripted %v, listed %v", c.ID, scripted, !scripted)
		}
		if !listed(stopped, c.ID) {
			t.Errorf("%s is not listed though the probe stopped", c.ID)
		}
	}
}
