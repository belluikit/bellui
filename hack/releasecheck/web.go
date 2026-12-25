package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// webTimeout is how long the walk may take in the browser. It takes about one
// minute.
const webTimeout = 5 * time.Minute

// notOnWeb are the probe's checks that a browser page cannot show: the app
// does not size its own window there.
var notOnWeb = []string{"SM-07"}

type webOptions struct {
	chrome string // the browser; empty: look for one
	show   bool   // open a window instead of running headless
	out    string // where the captures and the report go; empty: a new temporary directory
}

// web serves the companion app with this checkout's bellui command, opens it in
// Chrome and runs the probe's scenarios there (#2068). Clicks and keys are the
// browser's own input events and captures are its screenshots, so nothing on
// this computer's screen is touched. It returns the exit code: 1 when an
// assertion failed or the probe did not finish.
func web(o webOptions) int {
	if o.chrome == "" {
		o.chrome = findChrome()
	}
	if o.chrome == "" {
		fatalf("no Chrome or Chromium found: name one with -chrome")
	}
	repo := repoRoot()
	o.out = newOutput(o.out)
	copied := filepath.Join(o.out, "src", "bellui")
	p := &packager{
		repo: repo, out: o.out,
		bellui:    filepath.Join(o.out, "bin", "bellui"+exeSuffix()),
		companion: filepath.Join(copied, "hack", "releasecheck", "app"),
		env:       packageEnv(os.Environ()),
	}
	together(
		func() {
			command(filepath.Join(repo, "cmd", "bellui"), "go", "build", "-buildvcs=false", "-o", p.bellui, ".")
		},
		func() { extract(repo, workingTree(repo, o.out), copied) },
	)

	shots := filepath.Join(o.out, "web")
	if err := os.MkdirAll(shots, 0o755); err != nil {
		fatalf("%v", err)
	}
	served := &scripted{id: "CLI-04"}
	code, err := -1, errors.New("the page was not opened")
	p.served(served, "companion app", p.companion, func(s server) {
		fmt.Println("Running the probe in", o.chrome)
		code, err = drive(o, "http://localhost:"+s.port, shots)
	})

	now := output(repo, "git", "describe", "--always", "--dirty", "--exclude", "*")
	probe, readErr := os.ReadFile(filepath.Join(shots, "report.md"))
	if err == nil {
		err = readErr
	}
	path := filepath.Join(o.out, "report.md")
	if werr := os.WriteFile(path, []byte(webReport(now, string(probe), served, err)), 0o644); werr != nil {
		fatalf("write the report: %v", werr)
	}
	for _, line := range strings.Split(string(probe), "\n") {
		if strings.HasPrefix(line, "- FAIL") {
			fmt.Println(line)
		}
	}
	for _, f := range served.facts {
		if !f.ok {
			fmt.Printf("- FAIL: %s (read: %s)\n", f.what, firstLines(f.read, 12))
		}
	}
	if err != nil {
		fmt.Println("- FAIL: the probe did not finish:", err)
	}
	fmt.Printf("Report: %s\n", path)
	if err != nil || code != 0 || served.verdict() != pass {
		return 1
	}
	return 0
}

// webReport is the probe's own report, then every web check left to a person.
func webReport(now, probe string, served *scripted, err error) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# The companion app in a browser, bellui %s\n\nThis checkout: %s. %s, %s.\n\n",
		version, now, runtime.GOOS, time.Now().Format("2006-01-02 15:04"))
	if err != nil {
		fmt.Fprintf(&b, "**The probe did not finish:** %v\n\n", err)
	}
	for _, f := range served.facts {
		if !f.ok {
			fmt.Fprintf(&b, "- FAIL: %s (read: %s)\n", f.what, f.read)
		}
	}
	b.WriteString("Captures are in `web/`. They are the browser's screenshots.\n\n")
	b.WriteString(strings.Replace(probe, "# Release", "## Release", 1))
	b.WriteString("\n## Left to a person\n\nLook at every LOOK capture above. Then these web checks, which nothing above covers:\n\n")
	for _, c := range filter(checks, "web", "") {
		switch {
		case slices.Contains(packaged, c.ID):
			fmt.Fprintf(&b, "- %s %s: `make release-packages P=web` does what a script can of it\n", c.ID, c.Title)
		case err != nil || !slices.Contains(probed, c.ID) || slices.Contains(notOnWeb, c.ID):
			fmt.Fprintf(&b, "- %s %s\n", c.ID, c.Title)
		}
	}
	return b.String()
}

// drive opens the page in a browser and does what the probe in it asks, until
// it reports its exit code.
func drive(o webOptions, page, shots string) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), webTimeout)
	defer cancel()
	b, err := startBrowser(ctx, o.chrome, o.show)
	if err != nil {
		return -1, err
	}
	defer b.stop()

	upstream, err := url.Parse(page)
	if err != nil {
		return -1, err
	}
	ended := make(chan int, 1)
	h := &probeHost{b: b, dir: shots, ended: ended}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /rc/{what}", h.serve)
	mux.Handle("/", httputil.NewSingleHostReverseProxy(upstream))
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return -1, err
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(l) }()
	defer srv.Close()

	// localhost, not the address: a browser offers WebGPU to a secure page only.
	at := fmt.Sprintf("http://localhost:%d/?probe", l.Addr().(*net.TCPAddr).Port)
	if err := b.open(at); err != nil {
		return -1, err
	}
	select {
	case code := <-ended:
		return code, nil
	case <-b.gone:
		return -1, fmt.Errorf("the browser ended: %w", b.err)
	case <-ctx.Done():
		return -1, fmt.Errorf("no answer in %v. The page's console said:\n%s", webTimeout, b.console.String())
	}
}

// probeHost does for the page what it cannot do itself (probe_host_js.go).
type probeHost struct {
	b     *browser
	dir   string
	ended chan int
}

var probeFileName = regexp.MustCompile(`^[a-z0-9-]+\.(png|md)$`)

func (h *probeHost) serve(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var err error
	switch what := r.PathValue("what"); what {
	case "mouse":
		var x, y float64
		x, err = strconv.ParseFloat(q.Get("x"), 64)
		if err == nil {
			y, err = strconv.ParseFloat(q.Get("y"), 64)
		}
		if err == nil {
			err = h.b.mouse(q.Get("kind"), x, y)
		}
	case "clicks":
		var at [][2]float64
		var gap time.Duration
		if gap, err = time.ParseDuration(q.Get("gap")); err == nil {
			err = json.NewDecoder(r.Body).Decode(&at)
		}
		if err == nil {
			err = h.b.clicks(at, gap)
		}
	case "key":
		err = h.b.key(q.Get("key"))
	case "shot":
		var data []byte
		if data, err = h.b.screenshot(); err == nil {
			_, _ = w.Write(data)
			return
		}
	case "file":
		name := q.Get("name")
		if !probeFileName.MatchString(name) {
			err = fmt.Errorf("not a name the probe uses: %q", name)
			break
		}
		var data []byte
		if data, err = io.ReadAll(r.Body); err == nil {
			err = os.WriteFile(filepath.Join(h.dir, name), data, 0o644)
		}
	case "exit":
		var code int
		if code, err = strconv.Atoi(q.Get("code")); err == nil {
			select {
			case h.ended <- code:
			default:
			}
		}
	default:
		err = fmt.Errorf("unknown request %q", what)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Input, as the DevTools protocol's Input domain takes it.

func (b *browser) mouse(kind string, x, y float64) error {
	wait, err := b.sendMouse(kind, x, y)
	if err != nil {
		return err
	}
	return wait(nil)
}

// clicks sends every click a gap apart and does not wait for the answers. The
// browser answers an input event once the page has handled it, so waiting for
// each would slow the clicks to the page's own pace: 60 took 15 seconds.
func (b *browser) clicks(at [][2]float64, gap time.Duration) error {
	for _, c := range at {
		for _, kind := range []string{"0", "1", "3"} {
			if _, err := b.sendMouse(kind, c[0], c[1]); err != nil {
				return err
			}
		}
		time.Sleep(gap)
	}
	return nil
}

func (b *browser) sendMouse(kind string, x, y float64) (func(any) error, error) {
	event := map[string]any{"x": x, "y": y}
	switch kind { // mouseKind in app/probe.go
	case "0":
		event["type"] = "mouseMoved"
	case "1":
		event["type"], event["button"], event["buttons"], event["clickCount"] = "mousePressed", "left", 1, 1
	case "2":
		event["type"], event["button"], event["buttons"] = "mouseMoved", "left", 1
	case "3":
		event["type"], event["button"], event["buttons"], event["clickCount"] = "mouseReleased", "left", 0, 1
	default:
		return nil, fmt.Errorf("unknown mouse event %q", kind)
	}
	return b.send(b.session, "Input.dispatchMouseEvent", event)
}

var browserKeys = map[string]struct {
	code string
	vk   int
	text string
}{
	"Tab":       {"Tab", 9, ""},
	"Enter":     {"Enter", 13, "\r"},
	"Escape":    {"Escape", 27, ""},
	"ArrowLeft": {"ArrowLeft", 37, ""},
	"a":         {"KeyA", 65, "a"},
}

func (b *browser) key(name string) error {
	k, ok := browserKeys[name]
	if !ok {
		return fmt.Errorf("unknown key %q", name)
	}
	event := map[string]any{"type": "keyDown", "key": name, "code": k.code, "windowsVirtualKeyCode": k.vk}
	if k.text != "" {
		event["text"] = k.text
	}
	if err := b.page("Input.dispatchKeyEvent", event, nil); err != nil {
		return err
	}
	delete(event, "text")
	event["type"] = "keyUp"
	return b.page("Input.dispatchKeyEvent", event, nil)
}

func (b *browser) screenshot() ([]byte, error) {
	var shot struct{ Data string }
	if err := b.page("Page.captureScreenshot", map[string]any{"format": "png"}, &shot); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(shot.Data)
}
