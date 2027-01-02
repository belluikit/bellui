//go:build wasm

package webview

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
)

// Supported reports whether this platform has a web engine binding.
//
// Since: 1.0
const Supported = true

// The web target is the one platform where the "native view" is already a web
// engine: the content goes in an <iframe> positioned over bellui's <canvas>.
// That makes it the cheapest backend to host and the most constrained one to
// talk to, because everything this package does to a page — inject the bridge,
// evaluate script, read session history, veto a navigation — is governed by the
// browser's same-origin policy rather than by us.
//
// What that costs, stated plainly rather than worked around:
//
//   - Eval, EvalResult, EvalFunc and Call reach same-origin content, and
//     LoadHTML content. Against a cross-origin page the browser refuses, and
//     they report that error rather than hanging.
//   - LoadHTML content is shown in a frame sandboxed with allow-scripts and
//     nothing else, with or without a base URL, so its origin is always
//     opaque: it can't reach the app's document, storage or cookies, and the
//     bridge reports its origin as OriginOpaque. Without the sandbox a srcdoc
//     frame takes on the app's own origin, whatever the base URL says
//     (GHSA-qgm4-6p8q-hx7h). The base URL only sets where relative
//     references resolve. Eval reaches it over postMessage instead, through
//     a small receiver placed ahead of the content (see sandboxReceiver).
//   - The bridge likewise needs same-origin content, since the page-side shim
//     has to be injected into the frame. A cross-origin page never gets a
//     window.bellui, which is also the safe default.
//   - The shim is injected when the frame's document has loaded, not at
//     document start: a browser offers no user-script hook. A page's own first
//     lines therefore run before window.bellui exists — use OnLoadChanged, or
//     LoadHTML, whose content carries the shim in its own markup.
//   - OnNavigate is consulted for navigations this package starts. A browser
//     exposes no navigation-policy hook for an iframe, so a link the user
//     follows inside the page cannot be vetoed; constrain such content with the
//     frame's own sandboxing instead.
//   - CanGoBack and CanGoForward always report false. An iframe shares the
//     top-level session history, and neither the browser nor this package can
//     tell whether the next entry belongs to the frame. GoBack and GoForward do
//     work for same-origin content.
//
// Some sites cannot be framed at all — X-Frame-Options or a CSP
// frame-ancestors directive makes the browser refuse — which is the site's
// decision and shows up as a frame that stays blank.

// webView is the wasm platform state: the <iframe> holding the content, the
// clipping wrapper around it, and the bellui <canvas> the pair is positioned
// against.
//
// Unlike the other backends there is no handle registry: a browser callback is
// a Go closure, so each listener simply captures its own view. The js.Func
// values are kept so Destroy can release them — an unreleased one leaks its
// closure for the life of the page.
type webView struct {
	url string

	frame  js.Value // the <iframe> showing the content
	clip   js.Value // wrapper div with overflow:hidden, the native clip
	canvas js.Value // bellui's canvas, the origin geometry is relative to

	onLoad          js.Func
	onWindowMessage js.Func
	onInput         js.Func // swallows the events an inert frame leaves to the clip

	// shim is the page-side bridge script, empty when the bridge is disabled.
	// It is captured at attach because that is when the bridge is installed.
	shim string

	// onReply hears the sandboxed frame's eval receiver: that it is ready,
	// that its document is going away, and the results of evals.
	onReply js.Func

	sandbox sandboxState
}

// sandboxState tracks the eval receiver in a sandboxed frame. A sandboxed
// document can only be reached by postMessage, so an eval is posted to it and
// its result posted back; this is what keeps every EvalResult answered
// exactly once while documents come and go.
type sandboxState struct {
	on bool // the frame shows LoadHTML content, which is always sandboxed

	// token names the current sandboxed document. It is random, and only this
	// view and that document know it. The receiver's ready and gone messages
	// carry it: a message from an older document, or from another frame, does
	// not match. It has to be a secret rather than a counter because a gone
	// message can't be checked by its source: the browser reports a null
	// source for a message whose sender has already unloaded.
	token string
	phase sandboxPhase

	queued   []sandboxEval   // asked for before the receiver was ready
	inflight map[uint64]bool // posted, waiting for a result
}

type sandboxPhase int

const (
	sandboxLoading sandboxPhase = iota // the receiver has not announced itself yet
	sandboxReady                       // evals can be posted
	sandboxGone                        // the document left; nothing will answer
)

type sandboxEval struct {
	script string
	id     uint64
	result bool
}

// sandboxFlags is the frame's sandbox for LoadHTML content: scripts run, and
// nothing else is allowed. Leaving out allow-same-origin is the point: it is
// what gives the content an opaque origin.
const sandboxFlags = "allow-scripts"

// errSandboxGone is what an eval gets when the sandboxed document it was sent
// to has gone, by a navigation inside the page or a new load.
var errSandboxGone = errors.New("webview: the page left its LoadHTML content before the script ran")

// sandboxReceiver is placed ahead of LoadHTML content shown in the sandbox. It
// runs scripts the parent posts and posts their results back; it announces
// itself when it starts and when its document goes away. It only takes
// messages from the parent window, the app. /*TOKEN*/ is the document's token.
//
// It is there with the bridge off too. It is not the bridge: it gives the page
// no window.bellui and reaches none of the app's handlers. The page can post
// replies of its own, but they can only answer evals sent to that same page,
// which runs them anyway.
const sandboxReceiver = `(function () {
  var parent = window.parent, token = "/*TOKEN*/";
  window.addEventListener("message", function (e) {
    if (e.source !== parent) { return; }
    var m = e.data;
    if (!m || m.belluiEval !== 1) { return; }
    var r = {belluiEvalReply: 1, id: m.id};
    try {
      var v = (0, eval)(m.script);
      if (m.result) {
        var s = JSON.stringify(v);
        r.value = typeof s === "string" ? s : "null";
      }
    } catch (err) {
      r.error = String(err && err.message ? err.message : err);
    }
    if (m.result) { parent.postMessage(r, "*"); }
  });
  window.addEventListener("pagehide", function () {
    parent.postMessage({belluiEvalGone: 1, token: token}, "*");
  });
  parent.postMessage({belluiEvalReady: 1, token: token}, "*");
})();`

func (w *WebView) init() {}

// attachRaw creates the iframe over bellui's canvas.
//
// win is unused: the web target draws every bellui window into the single
// canvas the page owns — extra windows are emulated inside it as in-canvas
// InnerWindows (pre-rebrand tracker #499) — so there is exactly one surface to position against,
// and the host's canvas-absolute geometry is already in its coordinate space.
func (w *WebView) attachRaw(win bellui.Window) error {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		return errors.New("webview: no document")
	}
	canvas := doc.Call("querySelector", "canvas")
	if !canvas.Truthy() {
		return errors.New("webview: no bellui canvas in the document")
	}
	w.canvas = canvas

	w.clip = doc.Call("createElement", "div")
	setStyle(w.clip, map[string]string{
		"position": "fixed",
		"overflow": "hidden",
		"padding":  "0",
		"margin":   "0",
		"border":   "0",
		// Above the canvas: a hosted native view is drawn over bellui's
		// surface, never composited into it.
		"z-index": "1000",
	})

	w.frame = doc.Call("createElement", "iframe")
	setStyle(w.frame, map[string]string{
		"position": "absolute",
		"border":   "0",
		"margin":   "0",
		"padding":  "0",
	})
	w.clip.Call("appendChild", w.frame)
	doc.Get("body").Call("appendChild", w.clip)

	// The bridge is installed here and only here, so a view attached with it
	// disabled has no page-side channel at all rather than an ignored one.
	w.shim = w.bridgeScript("window.parent.postMessage(s, '*');")

	w.onLoad = js.FuncOf(func(js.Value, []js.Value) any {
		w.frameLoaded()
		return nil
	})
	w.frame.Call("addEventListener", "load", w.onLoad)

	// With the frame inert (setInputRaw) its events go to the clip under it,
	// and from there to the document, where the driver listens. The page's own
	// events never reach this document, so these are only ever an inert
	// frame's.
	w.onInput = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		args[0].Call("stopPropagation")
		if args[0].Get("cancelable").Truthy() {
			args[0].Call("preventDefault") // no scrolling of the page around it
		}
		return nil
	})
	for _, name := range clipEvents {
		w.clip.Call("addEventListener", name, w.onInput, map[string]any{"passive": false})
	}

	w.onReply = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) > 0 {
			bellui.Do(func() { w.sandboxMessage(args[0]) })
		}
		return nil
	})
	js.Global().Call("addEventListener", "message", w.onReply)

	if w.shim != "" {
		w.onWindowMessage = js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) > 0 {
				bellui.Do(func() { w.pageMessage(args[0]) })
			}
			return nil
		})
		js.Global().Call("addEventListener", "message", w.onWindowMessage)
	}
	return nil
}

func (w *WebView) attachedRaw() bool { return w.frame.Truthy() }

func (w *WebView) destroyRaw() {
	if !w.frame.Truthy() {
		return
	}
	w.frame.Call("removeEventListener", "load", w.onLoad)
	w.onLoad.Release()
	for _, name := range clipEvents {
		w.clip.Call("removeEventListener", name, w.onInput)
	}
	w.onInput.Release()
	js.Global().Call("removeEventListener", "message", w.onReply)
	w.onReply.Release()
	w.sandboxDrop(ErrNotAttached)
	w.sandbox = sandboxState{}
	if w.onWindowMessage.Truthy() {
		js.Global().Call("removeEventListener", "message", w.onWindowMessage)
		w.onWindowMessage.Release()
	}
	if parent := w.clip.Get("parentNode"); parent.Truthy() {
		parent.Call("removeChild", w.clip)
	}
	w.frame, w.clip, w.canvas = js.Undefined(), js.Undefined(), js.Undefined()
	w.shim = ""
}

// ---- page callbacks ----
//
// The browser calls these on a goroutine of its own and goes on only when they
// return. What they tell the app is posted to the main goroutine, as the app's
// callbacks use widgets, and one that waited for the main goroutine here would hang
// the page (#2349).

// frameLoaded runs when the frame's document has finished loading. It is both
// where the bridge shim is (re)installed — so it survives navigation, exactly
// as a document-start user script would elsewhere — and where a completed load
// is reported.
func (w *WebView) frameLoaded() {
	// Sandboxed content carries the shim in its own markup, and can't be
	// reached by evalIn anyway.
	if w.shim != "" && !w.sandbox.on {
		if _, err := w.evalIn(w.shim); err != nil {
			// Cross-origin content cannot be injected into. That is the browser
			// enforcing the same-origin policy, not a failure to report: such a
			// page simply has no bridge.
			bellui.LogError("webview: bridge unavailable for cross-origin content", err)
		}
	}
	url := w.currentURL()
	bellui.Do(func() {
		if w.frame.Truthy() { // not destroyed meanwhile
			w.deliverLoad(LoadStateComplete, url, "")
		}
	})
}

// pageMessage handles a window "message" event, which is how the page-side shim
// reaches us on this platform.
func (w *WebView) pageMessage(event js.Value) {
	// window receives every frame's messages, and any script on the page can
	// post one. Only our own frame's are ours: without this check another frame
	// could impersonate the page and reach the app's Handle functions with an
	// origin it does not have.
	if !w.frame.Truthy() {
		return // destroyed meanwhile
	}
	if src := event.Get("source"); !src.Truthy() || !src.Equal(w.frame.Get("contentWindow")) {
		return
	}
	data := event.Get("data")
	if data.Type() != js.TypeString {
		return // not one of ours; the shim always posts a JSON string
	}
	// The origin is the browser's own attribution of the sending frame, never
	// anything the message itself claims — which is what makes the OriginPolicy
	// meaningful for framed content.
	w.deliverMessage(event.Get("origin").String(), data.String())
}

// ---- eval ----

func (w *WebView) evalRaw(script string) {
	if w.sandbox.on {
		w.sandboxEval(sandboxEval{script: script})
		return
	}
	if _, err := w.evalIn(script); err != nil {
		bellui.LogError("webview: Eval", err)
	}
}

func (w *WebView) evalResultRaw(script string, callID uint64) {
	if w.sandbox.on {
		w.sandboxEval(sandboxEval{script: script, id: callID, result: true})
		return
	}
	v, err := w.evalIn(script)
	if err != nil {
		w.deliverEvalResult(callID, "", err.Error())
		return
	}
	encoded, err := jsonStringify(v)
	if err != nil {
		w.deliverEvalResult(callID, "", err.Error())
		return
	}
	w.deliverEvalResult(callID, encoded, "")
}

// evalIn runs script inside the frame and returns its completion value. It
// fails when the frame has no document yet, and when the content is
// cross-origin — the browser denies access to another origin's window, which
// surfaces here as an error rather than as a silently discarded script.
func (w *WebView) evalIn(script string) (v js.Value, err error) {
	if !w.frame.Truthy() {
		return js.Undefined(), ErrNotAttached
	}
	defer catchJS(&err)

	win := w.frame.Get("contentWindow")
	if !win.Truthy() {
		return js.Undefined(), ErrNotAttached
	}
	return win.Call("eval", script), nil
}

func jsonStringify(v js.Value) (s string, err error) {
	defer catchJS(&err)

	out := js.Global().Get("JSON").Call("stringify", v)
	if out.Type() != js.TypeString {
		// undefined, a function, or a symbol: no JSON representation, which the
		// eval contract reports as the null literal.
		return "null", nil
	}
	return out.String(), nil
}

// catchJS turns a JavaScript exception — which syscall/js delivers as a panic —
// into an error on *err. Every call this package makes into the page can throw:
// a SecurityError for cross-origin access, a TypeError for a circular value, or
// whatever the evaluated script itself raises.
func catchJS(err *error) {
	r := recover()
	if r == nil {
		return
	}
	if jsErr, ok := r.(js.Error); ok {
		*err = errors.New(strings.TrimPrefix(jsErr.Error(), "JavaScript error: "))
		return
	}
	*err = fmt.Errorf("webview: %v", r)
}

// ---- navigation ----

func (w *WebView) loadURLRaw(url string) {
	if !w.frame.Truthy() {
		return
	}
	// A browser offers no navigation-policy hook for an iframe, so the loads
	// this package starts are the ones OnNavigate can still see. Asking here
	// keeps a programmatic LoadURL vetoable, matching the other backends.
	if !w.decideNavigation(NavigationRequest{URL: url, Kind: NavigationOther, MainFrame: true}) {
		return
	}
	// A loaded URL has the origin of its own address, so it needs no sandbox,
	// and same-origin content keeps Eval through direct access. The attribute
	// takes effect at the next navigation, which is the one below.
	w.leaveSandbox()
	w.frame.Call("removeAttribute", "srcdoc")
	w.frame.Set("src", url)
	w.deliverLoad(LoadStateLoading, url, "")
}

func (w *WebView) loadHTMLRaw(html, baseURL string) {
	if !w.frame.Truthy() {
		return
	}
	// srcdoc is the only way to hand literal markup to a frame, and it carries
	// the bridge in the document itself — so unlike a loaded URL the page really
	// does get window.bellui before its own first line runs.
	//
	// The frame is always sandboxed, so the content gets an opaque origin. A
	// srcdoc document would otherwise take the app's own origin whatever the
	// base URL says: <base href> moves where relative references resolve, not
	// the origin. Keeping the app's origin when the base URL names it was
	// rejected, because passing your own site as the base so relative images
	// load is the natural way to call this, and it would run untrusted markup
	// as the app (GHSA-qgm4-6p8q-hx7h). Content that must run as the app is
	// served and loaded with LoadURL.
	var b strings.Builder
	if baseURL != "" {
		b.WriteString(`<base href="` + escapeAttr(baseURL) + `">`)
	}
	w.enterSandbox()
	b.WriteString("<script>" + strings.Replace(sandboxReceiver, "/*TOKEN*/", w.sandbox.token, 1) + "</script>")
	if w.shim != "" {
		b.WriteString("<script>" + w.shim + "</script>")
	}
	b.WriteString(html)

	w.frame.Set("srcdoc", b.String())
	w.deliverLoad(LoadStateLoading, baseURL, "")
}

func (w *WebView) navRaw(op navOp) bool {
	if !w.frame.Truthy() {
		return false
	}
	switch op {
	case navCanGoBack, navCanGoForward:
		// An iframe shares the top-level session history, so history.length
		// counts the parent's entries too and says nothing about whether the
		// frame itself can move. Reporting false is the honest answer; GoBack
		// and GoForward still work for same-origin content.
		return false
	case navGoBack:
		return w.historyCall("back")
	case navGoForward:
		return w.historyCall("forward")
	case navReload:
		// Re-assigning the frame's own source reloads whatever it is showing
		// without needing access to its document, so this works cross-origin
		// too. Literal content lives in srcdoc rather than src.
		if src := w.frame.Get("src"); src.Truthy() && src.String() != "" {
			url := src.String()
			w.frame.Set("src", url)
			w.deliverLoad(LoadStateLoading, url, "")
			return true
		}
		if doc := w.frame.Get("srcdoc"); doc.Truthy() && doc.String() != "" {
			if w.sandbox.on {
				// The reloaded document has the same token, so it is waited
				// for like a new one.
				w.sandboxDrop(errSandboxGone)
				w.sandbox.phase = sandboxLoading
			}
			w.frame.Set("srcdoc", doc.String())
			w.deliverLoad(LoadStateLoading, w.url, "")
			return true
		}
		return false
	case navStopLoading:
		return w.frameWindowCall("stop")
	}
	return false
}

// historyCall moves the frame through session history. It needs same-origin
// content, since another origin's history object is not reachable — a denial
// arrives as a JavaScript exception, which leaves the named result false.
func (w *WebView) historyCall(name string) (ok bool) {
	var ignored error
	defer catchJS(&ignored)

	win := w.frame.Get("contentWindow")
	if !win.Truthy() {
		return false
	}
	getJS(win, "history").Call(name)
	return true
}

// frameWindowCall invokes a method on the framed window, reporting whether it
// was reachable — cross-origin content is not.
func (w *WebView) frameWindowCall(name string) (ok bool) {
	var ignored error
	defer catchJS(&ignored)

	win := w.frame.Get("contentWindow")
	if !win.Truthy() {
		return false
	}
	win.Call(name)
	return true
}

// currentURL reports where the frame actually is, falling back to the address
// it was asked for when the content is cross-origin and will not say.
func (w *WebView) currentURL() (url string) {
	url = w.url // the fallback, kept if reading the frame's location throws

	var ignored error
	defer catchJS(&ignored)

	if win := w.frame.Get("contentWindow"); win.Truthy() {
		if href := getJS(getJS(win, "location"), "href"); href.Type() == js.TypeString {
			return href.String()
		}
	}
	return url
}

// getJS reads a property the way js.Value.Get does, except that a JavaScript
// exception becomes a panic that catchJS can recover. Value.Get doesn't do
// that: reading a cross-origin frame's location.href threw out of the load
// callback, so a cross-origin or sandboxed page never reported its load.
// Reflect.get goes through Value.Call, which does.
func getJS(v js.Value, name string) js.Value {
	return js.Global().Get("Reflect").Call("get", v, name)
}

// ---- the sandbox ----

// enterSandbox prepares the frame for a new sandboxed document: the sandbox
// attribute is set before srcdoc, so it applies to the load srcdoc starts.
// Evals still waiting for the previous document fail; they were meant for it.
func (w *WebView) enterSandbox() {
	w.sandboxDrop(errSandboxGone)
	w.frame.Call("setAttribute", "sandbox", sandboxFlags)
	w.sandbox.on = true
	w.sandbox.token = newSandboxToken()
	w.sandbox.phase = sandboxLoading
}

func newSandboxToken() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("webview: no randomness for the sandbox token: " + err.Error())
	}
	return hex.EncodeToString(b[:])
}

// leaveSandbox takes the sandbox off for content that has an origin of its own.
func (w *WebView) leaveSandbox() {
	if !w.sandbox.on {
		return
	}
	w.sandboxDrop(errSandboxGone)
	w.frame.Call("removeAttribute", "sandbox")
	w.sandbox.on = false
}

// sandboxEval sends an eval to the sandboxed document, or holds it until the
// document's receiver is ready.
func (w *WebView) sandboxEval(e sandboxEval) {
	switch w.sandbox.phase {
	case sandboxLoading:
		w.sandbox.queued = append(w.sandbox.queued, e)
	case sandboxGone:
		if e.result {
			w.deliverEvalResult(e.id, "", errSandboxGone.Error())
		}
	default:
		w.postEval(e)
	}
}

func (w *WebView) postEval(e sandboxEval) {
	win := w.frame.Get("contentWindow")
	if !win.Truthy() {
		if e.result {
			w.deliverEvalResult(e.id, "", ErrNotAttached.Error())
		}
		return
	}
	if e.result {
		if w.sandbox.inflight == nil {
			w.sandbox.inflight = map[uint64]bool{}
		}
		w.sandbox.inflight[e.id] = true
	}
	// An opaque origin can't be named as a target, so the target is "*". The
	// receiver is in the frame, and only this frame's window is posted to.
	win.Call("postMessage", map[string]any{
		"belluiEval": 1,
		"id":         float64(e.id),
		"result":     e.result,
		"script":     e.script,
	}, "*")
}

// sandboxDrop fails every eval that was queued or sent and not yet answered.
func (w *WebView) sandboxDrop(err error) {
	queued, inflight := w.sandbox.queued, w.sandbox.inflight
	w.sandbox.queued, w.sandbox.inflight = nil, nil
	for _, e := range queued {
		if e.result {
			w.deliverEvalResult(e.id, "", err.Error())
		}
	}
	for id := range inflight {
		w.deliverEvalResult(id, "", err.Error())
	}
}

// sandboxMessage handles what the sandboxed frame's receiver posts. Like the
// bridge, it only listens to this view's own frame.
func (w *WebView) sandboxMessage(event js.Value) {
	if !w.sandbox.on || !w.frame.Truthy() {
		return
	}
	data := event.Get("data")
	if data.Type() != js.TypeObject {
		return // the bridge's messages are strings; those are not handled here
	}
	src := event.Get("source")
	fromFrame := src.Truthy() && src.Equal(w.frame.Get("contentWindow"))
	current := func() bool {
		t := data.Get("token")
		return t.Type() == js.TypeString && t.String() == w.sandbox.token
	}
	switch {
	case data.Get("belluiEvalReady").Truthy():
		if !fromFrame || !current() {
			return
		}
		w.sandbox.phase = sandboxReady
		queued := w.sandbox.queued
		w.sandbox.queued = nil
		for _, e := range queued {
			w.postEval(e)
		}
	case data.Get("belluiEvalGone").Truthy():
		// No source check: the sender has unloaded, so the browser reports
		// none. The token is what shows the message is this document's.
		if !current() {
			return
		}
		w.sandbox.phase = sandboxGone
		w.sandboxDrop(errSandboxGone)
	case data.Get("belluiEvalReply").Truthy():
		if !fromFrame {
			return
		}
		idv := data.Get("id")
		if idv.Type() != js.TypeNumber {
			return
		}
		id := uint64(idv.Float())
		if !w.sandbox.inflight[id] {
			return // not asked for, or already failed
		}
		delete(w.sandbox.inflight, id)
		if e := data.Get("error"); e.Type() == js.TypeString {
			w.deliverEvalResult(id, "", e.String())
			return
		}
		value := "null"
		if v := data.Get("value"); v.Type() == js.TypeString {
			value = v.String()
		}
		w.deliverEvalResult(id, value, "")
	}
}

// ---- geometry, visibility and focus ----

// SetGeometry places the clip wrapper and the frame inside it.
//
// Bellui works in device-independent points and CSS works in CSS pixels, which
// differ by the ratio between the canvas scale and the browser's device pixel
// ratio — normally 1, since bellui derives its wasm scale from that same ratio,
// but not when the app has scaled itself. Positions are viewport-relative
// (the wrapper is position:fixed) and taken from the canvas's own client rect,
// so a page that puts other content around the canvas still lines up.
func (w *WebView) SetGeometry(rect, clip geo.Rectangle, scale float32) {
	if !w.frame.Truthy() {
		return
	}
	px := float64(scale) / js.Global().Get("devicePixelRatio").Float()
	if px == 0 || px != px { // a zero or NaN ratio would place the view nowhere
		px = 1
	}

	origin := w.canvas.Call("getBoundingClientRect")
	ox, oy := origin.Get("left").Float(), origin.Get("top").Float()

	setStyle(w.clip, map[string]string{
		"left":   cssPx(ox + float64(clip.Pos.X)*px),
		"top":    cssPx(oy + float64(clip.Pos.Y)*px),
		"width":  cssPx(float64(clip.Size.Width) * px),
		"height": cssPx(float64(clip.Size.Height) * px),
	})
	// The frame is positioned inside the wrapper, so the part of it that falls
	// outside the clip is masked by overflow:hidden — the native clip the host
	// requires, without which the content would overflow an enclosing Scroll.
	setStyle(w.frame, map[string]string{
		"left":   cssPx((float64(rect.Pos.X) - float64(clip.Pos.X)) * px),
		"top":    cssPx((float64(rect.Pos.Y) - float64(clip.Pos.Y)) * px),
		"width":  cssPx(float64(rect.Size.Width) * px),
		"height": cssPx(float64(rect.Size.Height) * px),
	})
}

// SetVisible shows or hides the frame.
func (w *WebView) SetVisible(visible bool) {
	if !w.clip.Truthy() {
		return
	}
	display := "none"
	if visible {
		display = "block"
	}
	w.clip.Get("style").Call("setProperty", "display", display)
}

// clipEvents are the input events the clip swallows; see attachRaw.
var clipEvents = []string{
	"mousedown", "mouseup", "mousemove", "click", "dblclick", "auxclick", "contextmenu", "wheel",
	"pointerdown", "pointerup", "pointermove", "pointercancel",
	"touchstart", "touchmove", "touchend", "touchcancel",
	"dragenter", "dragover", "drop",
}

// setInputRaw lets the user's input reach the page, or keeps it from it. inert
// keeps clicks, focus and a screen reader out of the frame, and
// pointer-events the pointer in a browser without inert.
func (w *WebView) setInputRaw(on bool) {
	if on {
		w.frame.Call("removeAttribute", "inert")
		w.frame.Get("style").Call("removeProperty", "pointer-events")
		return
	}
	w.frame.Call("setAttribute", "inert", "")
	setStyle(w.frame, map[string]string{"pointer-events": "none"})
}

// TakeFocus gives the page keyboard focus, as a click inside it would.
//
// While the frame holds the focus, keystrokes and input-method composition go
// to the page and bellui's canvas receives nothing. A hosted view is kept in
// step with bellui's own focus by [widget.NativeViewHost], which drives these
// three methods; call them directly only on an unhosted view.
func (w *WebView) TakeFocus() bool {
	if !w.frame.Truthy() || w.inputOff {
		return false
	}
	w.frame.Call("focus")
	return w.HasFocus()
}

// ResignFocus hands the keyboard focus back to bellui's canvas, so that keys
// and composition reach it again. It reports whether the frame gave the focus
// up; a frame that does not hold it reports success and changes nothing.
func (w *WebView) ResignFocus() bool {
	if !w.frame.Truthy() {
		return false
	}
	if !w.HasFocus() {
		return true
	}
	w.frame.Call("blur")
	if w.canvas.Truthy() && w.canvas.Get("focus").Truthy() {
		w.canvas.Call("focus")
	}
	return !w.HasFocus()
}

// HasFocus reports whether the keyboard focus is inside the page, meaning
// bellui is not receiving key events. A browser reports focus within a frame as
// the frame element being the document's active element.
func (w *WebView) HasFocus() bool {
	if !w.frame.Truthy() {
		return false
	}
	active := js.Global().Get("document").Get("activeElement")
	return active.Truthy() && active.Equal(w.frame)
}

// ---- small DOM helpers ----

func setStyle(el js.Value, props map[string]string) {
	style := el.Get("style")
	for name, value := range props {
		style.Call("setProperty", name, value)
	}
}

func cssPx(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64) + "px"
}

// escapeAttr quotes a value for use inside a double-quoted HTML attribute. It
// is used for the <base href> of literal content, whose baseURL comes from the
// app rather than the page, but which still must not be able to close the
// attribute and inject markup.
func escapeAttr(s string) string {
	return strings.NewReplacer(
		"&", "&amp;",
		`"`, "&quot;",
		"<", "&lt;",
		">", "&gt;",
	).Replace(s)
}
