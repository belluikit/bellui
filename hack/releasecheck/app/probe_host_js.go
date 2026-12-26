//go:build js

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"syscall/js"
	"time"
)

// In a browser the probe has no disk, no way to post input and no process to
// end. "releasecheck web" serves the page and drives the browser it is in, and
// does these for the probe over /rc/ (see web.go).

const probeTitle = "web"

// noResize: the canvas fills the page, so the app cannot size its window.
const noResize = true

// fastLimit is longer than on a desktop: each of ED-05's 60 clicks switches the
// language, which takes headless Chrome about 0.2 s.
const fastLimit = 30 * time.Second

// pageProbe is "web" when the page was opened with ?probe, which is how a
// browser is told what -probe says elsewhere.
func pageProbe() string {
	q, err := url.ParseQuery(trimQuestion(js.Global().Get("location").Get("search").String()))
	if err != nil || !q.Has("probe") {
		return ""
	}
	return "web"
}

func trimQuestion(s string) string {
	if s != "" && s[0] == '?' {
		return s[1:]
	}
	return s
}

func rc(what string, q url.Values, body io.Reader) ([]byte, error) {
	at := js.Global().Get("location").Get("origin").String() + "/rc/" + what + "?" + q.Encode()
	resp, err := http.Post(at, "application/octet-stream", body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err == nil && resp.StatusCode != http.StatusOK {
		err = errors.New(what + ": " + resp.Status + ": " + string(data))
	}
	return data, err
}

type pageFile struct {
	bytes.Buffer
	name string
}

func (f *pageFile) Close() error {
	_, err := rc("file", url.Values{"name": {f.name}}, &f.Buffer)
	return err
}

func probeFile(_, name string) (io.WriteCloser, error) { return &pageFile{name: name}, nil }

func probeExit(code int) {
	_, _ = rc("exit", url.Values{"code": {strconv.Itoa(code)}}, nil)
}

// probeGrab is the page as the browser shows it, not the painter's own capture,
// so a fault between the painter and the screen shows too.
var probeGrab = func() image.Image {
	data, err := rc("shot", nil, nil)
	if err != nil {
		fmt.Println("probe: screenshot:", err)
		return nil
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		fmt.Println("probe: screenshot:", err)
		return nil
	}
	return img
}

type pageInput struct{}

func newProbeInput() (probeInput, error) { return pageInput{}, nil }

func (pageInput) contentWidth() (float32, error) {
	return float32(js.Global().Get("innerWidth").Float()), nil
}

func (pageInput) mouse(kind mouseKind, x, y float32) {
	send("mouse", url.Values{
		"kind": {strconv.Itoa(int(kind))},
		"x":    {fmt.Sprint(x)},
		"y":    {fmt.Sprint(y)},
	})
}

func (pageInput) clicks(at [][2]float32, gap time.Duration) {
	body, err := json.Marshal(at)
	if err == nil {
		_, err = rc("clicks", url.Values{"gap": {gap.String()}}, bytes.NewReader(body))
	}
	if err != nil {
		panic(err)
	}
}

func (pageInput) key(k probeKey) { send("key", url.Values{"key": {k.name}}) }

// send panics when the input was not delivered: a check that expects nothing
// to happen would pass.
func send(what string, q url.Values) {
	if _, err := rc(what, q, nil); err != nil {
		panic(err)
	}
}

// ctrlTabLeaves: the browser keeps Ctrl+Tab for its own tabs.
const ctrlTabLeaves = false
