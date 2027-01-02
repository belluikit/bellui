//go:build wasm

package webview

import (
	"encoding/json"
	"strconv"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// These tests need a real DOM, so they run under a browser rather than node:
//
//	go install github.com/agnivade/wasmbrowsertest@latest
//	GOOS=js GOARCH=wasm go test -exec="$(go env GOPATH)/bin/wasmbrowsertest" ./webview/
//
// Content is loaded with LoadHTML, which shows it in a sandboxed frame with an
// opaque origin (GHSA-qgm4-6p8q-hx7h), so Eval and the message round-trip go
// over postMessage, for real. A base URL doesn't change that: it only moves
// where relative references resolve.

// newDOMView attaches a view over a stand-in canvas, since the backend
// positions itself against the canvas bellui's driver would have created.
func newDOMView(t *testing.T, enableBridge bool) *WebView {
	t.Helper()

	doc := js.Global().Get("document")
	canvas := doc.Call("createElement", "canvas")
	doc.Get("body").Call("appendChild", canvas)

	test.NewTempApp(t)
	w := New("")
	if enableBridge {
		w.EnableBridge(TrustAllOrigins())
	}
	require.NoError(t, w.attachRaw(nil))

	t.Cleanup(func() {
		w.Destroy()
		if p := canvas.Get("parentNode"); p.Truthy() {
			p.Call("removeChild", canvas)
		}
	})
	return w
}

// loadAndWait loads literal content and waits for the frame's load event, which
// is also when the bridge shim is installed.
func loadAndWait(t *testing.T, w *WebView, html string) {
	t.Helper()
	loadBaseAndWait(t, w, html, "")
}

// loadBaseAndWait is loadAndWait with a base URL.
func loadBaseAndWait(t *testing.T, w *WebView, html, baseURL string) {
	t.Helper()

	loaded := make(chan struct{}, 1)
	remove := w.AddLoadChangedListener(func(e LoadEvent) {
		if e.State == LoadStateComplete {
			select {
			case loaded <- struct{}{}:
			default:
			}
		}
	})
	defer remove()
	w.LoadHTML(html, baseURL)

	select {
	case <-loaded:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the frame to load")
	}
}

// evalResult runs EvalResult and waits for its answer.
func evalResult(t *testing.T, w *WebView, script string) (json.RawMessage, error) {
	t.Helper()

	type answer struct {
		v   json.RawMessage
		err error
	}
	got := make(chan answer, 1)
	w.EvalResult(script, func(v json.RawMessage, err error) { got <- answer{v, err} })
	select {
	case a := <-got:
		return a.v, a.err
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for the result of %q", script)
		return nil, nil
	}
}

func TestWasm_AttachBuildsAClippedFrame(t *testing.T) {
	w := newDOMView(t, false)

	assert.True(t, w.attachedRaw(), "a view with a frame reports attached")
	assert.Equal(t, "IFRAME", w.frame.Get("tagName").String())
	// The wrapper is what gives the host its native clip; without overflow
	// hidden the content would spill out of an enclosing Scroll.
	assert.Equal(t, "hidden", w.clip.Get("style").Call("getPropertyValue", "overflow").String())
	assert.True(t, w.frame.Get("parentNode").Equal(w.clip))
}

func TestWasm_DestroyRemovesTheFrameAndIsIdempotent(t *testing.T) {
	w := newDOMView(t, true)
	clip := w.clip

	w.Destroy()
	assert.False(t, w.attachedRaw(), "a destroyed view is not attached")
	assert.False(t, clip.Get("parentNode").Truthy(), "the wrapper is out of the document")

	w.Destroy() // must be safe without a live view
}

func TestWasm_SetGeometryPlacesAndClips(t *testing.T) {
	w := newDOMView(t, false)

	// The canvas is the origin, so measure against where it actually sits
	// rather than assuming the viewport corner.
	origin := w.canvas.Call("getBoundingClientRect")
	ox, oy := origin.Get("left").Float(), origin.Get("top").Float()
	dpr := js.Global().Get("devicePixelRatio").Float()

	rect := geo.Rectangle{Pos: geo.NewPos(10, 20), Size: geo.NewSize(200, 100)}
	clip := geo.Rectangle{Pos: geo.NewPos(0, 40), Size: geo.NewSize(150, 50)}
	w.SetGeometry(rect, clip, float32(dpr)) // scale == dpr, so 1 point == 1 CSS px

	style := func(el js.Value, prop string) float64 {
		v := el.Get("style").Call("getPropertyValue", prop).String()
		f, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64)
		require.NoError(t, err, "parsing %s=%q", prop, v)
		return f
	}

	assert.InDelta(t, ox+0, style(w.clip, "left"), 0.01)
	assert.InDelta(t, oy+40, style(w.clip, "top"), 0.01)
	assert.InDelta(t, 150, style(w.clip, "width"), 0.01)
	assert.InDelta(t, 50, style(w.clip, "height"), 0.01)

	// The frame is placed relative to the wrapper, so the part outside the clip
	// is masked rather than drawn.
	assert.InDelta(t, 10, style(w.frame, "left"), 0.01)
	assert.InDelta(t, 20-40, style(w.frame, "top"), 0.01)
	assert.InDelta(t, 200, style(w.frame, "width"), 0.01)
	assert.InDelta(t, 100, style(w.frame, "height"), 0.01)
}

func TestWasm_SetVisibleTogglesDisplay(t *testing.T) {
	w := newDOMView(t, false)

	w.SetVisible(false)
	assert.Equal(t, "none", w.clip.Get("style").Call("getPropertyValue", "display").String())
	w.SetVisible(true)
	assert.Equal(t, "block", w.clip.Get("style").Call("getPropertyValue", "display").String())
}

// TestWasm_BridgeOffInstallsNothing is the opt-in invariant: with the bridge
// disabled the page must have no window.bellui at all, not an ignored one.
func TestWasm_BridgeOffInstallsNothing(t *testing.T) {
	w := newDOMView(t, false)
	require.Empty(t, w.shim, "no shim is prepared when the bridge is off")

	loadAndWait(t, w, "<html><body>hi</body></html>")

	res, err := evalResult(t, w, "typeof window.bellui")
	require.NoError(t, err)
	assert.JSONEq(t, `"undefined"`, string(res), "the page has no bridge object")
}

func TestWasm_EvalAndEvalResultReachSameOriginContent(t *testing.T) {
	w := newDOMView(t, false)
	loadAndWait(t, w, "<html><body><div id='x'>before</div></body></html>")

	w.Eval("document.getElementById('x').textContent = 'after';")

	got := make(chan json.RawMessage, 1)
	w.EvalResult("document.getElementById('x').textContent", func(v json.RawMessage, err error) {
		require.NoError(t, err)
		got <- v
	})
	select {
	case v := <-got:
		assert.JSONEq(t, `"after"`, string(v))
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the eval result")
	}
}

func TestWasm_EvalResultReportsAThrow(t *testing.T) {
	w := newDOMView(t, false)
	loadAndWait(t, w, "<html><body></body></html>")

	done := make(chan error, 1)
	w.EvalResult("throw new Error('boom')", func(_ json.RawMessage, err error) {
		done <- err
	})
	select {
	case err := <-done:
		require.Error(t, err, "a throwing script reports an error, it does not hang")
		assert.Contains(t, err.Error(), "boom")
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the eval error")
	}
}

// TestWasm_PageToBelluiMessage exercises the whole inbound path for real: the
// shim is injected into the srcdoc document, the page posts, the parent's
// message listener attributes the origin, and the origin policy admits it.
func TestWasm_PageToBelluiMessage(t *testing.T) {
	w := newDOMView(t, true)
	require.NotEmpty(t, w.shim, "the bridge prepares a shim when enabled")

	msgs := make(chan Message, 1)
	w.SetOnMessage(func(m Message) { msgs <- m })

	loadAndWait(t, w, `<html><body><script>
		window.bellui.post({hello: "world"});
	</script></body></html>`)

	select {
	case m := <-msgs:
		var payload struct {
			Hello string `json:"hello"`
		}
		require.NoError(t, m.Decode(&payload))
		assert.Equal(t, "world", payload.Hello)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the page message")
	}
}

// TestWasm_ForeignFrameCannotImpersonateThePage locks the check that makes the
// origin gate meaningful here: window receives every frame's messages, so a
// message from anything but our own frame must be ignored outright.
func TestWasm_ForeignFrameCannotImpersonateThePage(t *testing.T) {
	w := newDOMView(t, true)

	got := make(chan Message, 1)
	w.SetOnMessage(func(m Message) { got <- m })

	loadAndWait(t, w, "<html><body></body></html>")

	// Post from the top-level window rather than the view's frame. It carries a
	// trusted origin and a well-formed envelope, so only the source check can
	// reject it.
	js.Global().Call("postMessage", `{"v":1,"kind":"post","payload":{"spoofed":true}}`, "*")

	select {
	case m := <-got:
		t.Fatalf("a message from another window was accepted: %s", m.Payload)
	case <-time.After(500 * time.Millisecond):
	}
}

// waitingApp keeps what is posted to the main goroutine until the test runs it.
type waitingApp struct {
	bellui.App
	posted chan func()
}

func (a *waitingApp) Driver() bellui.Driver { return waitingDriver{a.App.Driver(), a.posted} }

type waitingDriver struct {
	bellui.Driver
	posted chan func()
}

func (d waitingDriver) DoFromGoroutine(f func(), _ bool) { d.posted <- f }

// The app's callbacks use widgets, so none may run inside the browser's event
// (#2349).
func TestWasm_CallbacksWaitForTheMainGoroutine(t *testing.T) {
	w := newDOMView(t, true)
	a := &waitingApp{App: bellui.CurrentApp(), posted: make(chan func(), 20)}
	bellui.SetCurrentApp(a)
	t.Cleanup(func() { bellui.SetCurrentApp(a.App) })

	onMain, heard := false, map[string]bool{}
	hear := func(what string) {
		assert.True(t, onMain, "%s was told inside the browser's event", what)
		heard[what] = true
	}
	w.SetOnMessage(func(Message) { hear("message") })
	w.SetOnLoadChanged(func(e LoadEvent) {
		if e.State == LoadStateComplete {
			hear("load")
		}
	})
	w.LoadHTML(`<script>addEventListener('load', () => bellui.post('hi'))</script>`, "")
	w.EvalResult("1+1", func(json.RawMessage, error) { hear("eval") })

	for late := time.After(5 * time.Second); len(heard) < 3; {
		select {
		case f := <-a.posted:
			onMain = true
			f()
			onMain = false
		case <-late:
			t.Fatalf("heard only %v", heard)
		}
	}
}

func TestWasm_FocusBridge(t *testing.T) {
	w := newDOMView(t, false)
	loadAndWait(t, w, "<html><body></body></html>")

	assert.False(t, w.HasFocus(), "a fresh frame does not hold the focus")

	if !w.TakeFocus() {
		t.Skip("the browser did not give the frame focus (window not focused)")
	}
	assert.True(t, w.HasFocus())

	assert.True(t, w.ResignFocus(), "the frame gives the focus back")
	assert.False(t, w.HasFocus())
}

// TestWasm_CanGoBackIsHonestlyFalse records the documented platform limit: an
// iframe shares the top-level session history, so this cannot be answered.
// TestWasm_DisabledInputStopsAtTheClip pins #1279 on the web: an inert frame is
// not hit, and the clip that is hit in its place keeps the event from the
// document, where the driver listens. Script in the page goes on.
func TestWasm_DisabledInputStopsAtTheClip(t *testing.T) {
	w := newDOMView(t, false)
	w.SetGeometry(geo.NewRectangle(0, 0, 200, 100), geo.NewRectangle(0, 0, 200, 100), 1)
	w.SetVisible(true)
	loadAndWait(t, w, `<input id=i autofocus style="width:150px;height:80px">`)

	doc := js.Global().Get("document")
	hit := func() js.Value {
		r := w.clip.Call("getBoundingClientRect")
		return doc.Call("elementFromPoint", r.Get("left").Float()+20, r.Get("top").Float()+20)
	}
	reached := 0
	onDoc := js.FuncOf(func(js.Value, []js.Value) any { reached++; return nil })
	defer onDoc.Release()
	doc.Call("addEventListener", "mousedown", onDoc)
	defer doc.Call("removeEventListener", "mousedown", onDoc)
	wheeled := 0
	onWheel := js.FuncOf(func(js.Value, []js.Value) any { wheeled++; return nil })
	defer onWheel.Release()
	doc.Call("addEventListener", "wheel", onWheel)
	defer doc.Call("removeEventListener", "wheel", onWheel)
	press := func(el js.Value) {
		opts := map[string]any{"bubbles": true, "cancelable": true}
		el.Call("dispatchEvent", js.Global().Get("MouseEvent").New("mousedown", opts))
		el.Call("dispatchEvent", js.Global().Get("WheelEvent").New("wheel", opts))
	}

	require.True(t, hit().Equal(w.frame), "an enabled frame is hit")
	require.True(t, w.TakeFocus())

	w.setInput(false)
	assert.False(t, w.HasFocus(), "a disabled page lets the keyboard go")
	assert.False(t, w.TakeFocus())
	w.frame.Call("focus")
	assert.False(t, w.HasFocus(), "an inert frame takes no focus")
	require.True(t, hit().Equal(w.clip), "the clip is hit in the inert frame's place")
	press(hit())
	assert.Zero(t, reached, "a press stops at the clip")
	assert.Zero(t, wheeled, "a wheel stops at the clip")
	v, err := evalResult(t, w, "6*7")
	require.NoError(t, err)
	assert.JSONEq(t, "42", string(v), "Eval goes on")

	w.setInput(true)
	assert.True(t, hit().Equal(w.frame))
	assert.True(t, w.TakeFocus())

	// The control: the same press, on an element that swallows nothing.
	press(doc.Get("body"))
	assert.Equal(t, 1, reached)
	assert.Equal(t, 1, wheeled)
}

func TestWasm_CanGoBackIsHonestlyFalse(t *testing.T) {
	w := newDOMView(t, false)
	loadAndWait(t, w, "<html><body></body></html>")

	assert.False(t, w.CanGoBack())
	assert.False(t, w.CanGoForward())
}

func TestWasm_OnNavigateVetoesAProgrammaticLoad(t *testing.T) {
	w := newDOMView(t, false)

	w.SetOnNavigate(func(NavigationRequest) bool { return false })

	failed := make(chan LoadEvent, 1)
	w.SetOnLoadChanged(func(e LoadEvent) {
		if e.State == LoadStateFailed {
			failed <- e
		}
	})
	w.LoadURL("https://example.com/blocked")

	select {
	case e := <-failed:
		assert.ErrorIs(t, e.Err, ErrNavigationCancelled)
		assert.Empty(t, w.frame.Get("src").String(), "the frame never navigated")
	case <-time.After(2 * time.Second):
		t.Fatal("a refused navigation must report a cancelled load")
	}
}

func TestEscapeAttr(t *testing.T) {
	assert.Equal(t, "https://example.com/a&amp;b", escapeAttr("https://example.com/a&b"))
	assert.Equal(t,
		"&quot;&gt;&lt;script&gt;alert(1)&lt;/script&gt;",
		escapeAttr(`"><script>alert(1)</script>`),
		"a base URL cannot close its attribute and inject markup")
}

// appOrigin is the origin the test page itself runs in.
func appOrigin() string {
	return js.Global().Get("location").Get("origin").String()
}

// TestWasm_LoadHTMLContentHasAnOpaqueOrigin is GHSA-qgm4-6p8q-hx7h: content
// loaded with no base URL must not run in the app's origin. It must not reach
// the app's document, and the bridge must report its origin as OriginOpaque.
func TestWasm_LoadHTMLContentHasAnOpaqueOrigin(t *testing.T) {
	w := newDOMView(t, true)
	msgs := make(chan Message, 1)
	w.SetOnMessage(func(m Message) { msgs <- m })

	loadAndWait(t, w, `<html><body><script>
		var r;
		try { r = "reached:" + typeof parent.document.title; } catch (e) { r = "blocked:" + e.name; }
		try { localStorage.getItem("x"); r += ",storage"; } catch (e) { r += ",no-storage"; }
		window.bellui.post(r);
	</script></body></html>`)

	assert.Equal(t, sandboxFlags, w.frame.Call("getAttribute", "sandbox").String())
	select {
	case m := <-msgs:
		var got string
		require.NoError(t, m.Decode(&got))
		assert.Equal(t, "blocked:SecurityError,no-storage", got, "the content can't reach the app's document or storage")
		assert.Equal(t, OriginOpaque, m.Origin)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the page message")
	}
}

// TestWasm_LoadHTMLWithTheAppsBaseURLIsStillSandboxed is the rest of
// GHSA-qgm4-6p8q-hx7h. Passing your own site as the base URL, so the content's
// relative images load, must not hand untrusted markup the app's origin: a
// srcdoc frame would take it whatever the base says. The base URL still does
// its one job, resolving relative references.
func TestWasm_LoadHTMLWithTheAppsBaseURLIsStillSandboxed(t *testing.T) {
	w := newDOMView(t, true)
	msgs := make(chan Message, 1)
	w.SetOnMessage(func(m Message) { msgs <- m })

	base := appOrigin() + "/assets/"
	loadBaseAndWait(t, w, `<html><body><script>
		var r;
		try { r = "reached:" + typeof parent.document.title; } catch (e) { r = "blocked:" + e.name; }
		try { localStorage.getItem("x"); r += ",storage"; } catch (e) { r += ",no-storage"; }
		r += "," + new URL("logo.png", document.baseURI).href;
		window.bellui.post(r);
	</script></body></html>`, base)

	assert.Equal(t, sandboxFlags, w.frame.Call("getAttribute", "sandbox").String())
	select {
	case m := <-msgs:
		var got string
		require.NoError(t, m.Decode(&got))
		assert.Equal(t, "blocked:SecurityError,no-storage,"+base+"logo.png", got,
			"the content can't reach the app, and its relative references resolve against the base URL")
		assert.Equal(t, OriginOpaque, m.Origin)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the page message")
	}
}

// TestWasm_OpaqueContentFailsAnAppOriginPolicy checks the other half: a policy
// that trusts only the app's own origin now refuses LoadHTML content, as it
// does on every other backend. Before the sandbox the content claimed the
// app's origin and was let through.
func TestWasm_OpaqueContentFailsAnAppOriginPolicy(t *testing.T) {
	doc := js.Global().Get("document")
	canvas := doc.Call("createElement", "canvas")
	doc.Get("body").Call("appendChild", canvas)
	w := New("")
	w.EnableBridge(TrustOrigins(appOrigin()))
	require.NoError(t, w.attachRaw(nil))
	t.Cleanup(func() {
		w.Destroy()
		canvas.Get("parentNode").Call("removeChild", canvas)
	})

	got := make(chan Message, 1)
	w.SetOnMessage(func(m Message) { got <- m })
	loadAndWait(t, w, `<script>window.bellui.post("hi")</script>`)

	select {
	case m := <-got:
		t.Fatalf("content with an opaque origin passed a policy for %s: %s", appOrigin(), m.Payload)
	case <-time.After(500 * time.Millisecond):
	}
}

// TestWasm_EvalBeforeTheContentLoadsIsHeld sends evals right after LoadHTML,
// before the sandboxed document exists. They wait for its receiver and then
// run in that document, in order.
func TestWasm_EvalBeforeTheContentLoadsIsHeld(t *testing.T) {
	w := newDOMView(t, false)
	w.LoadHTML(`<html><body><div id="x">loaded</div></body></html>`, "")

	w.Eval(`window.seen = (window.seen || "") + "a";`)
	v, err := evalResult(t, w, `(window.seen || "") + document.getElementById("x").textContent`)
	require.NoError(t, err)
	assert.JSONEq(t, `"aloaded"`, string(v))
}

// TestWasm_EvalResultsAreJSON checks the values that come back over
// postMessage keep EvalResult's contract.
func TestWasm_EvalResultsAreJSON(t *testing.T) {
	w := newDOMView(t, false)
	loadAndWait(t, w, `<html><body></body></html>`)

	for script, want := range map[string]string{
		`({a: [1, "b"]})`: `{"a":[1,"b"]}`,
		`undefined`:       `null`,
		`(function(){})`:  `null`,
	} {
		v, err := evalResult(t, w, script)
		require.NoError(t, err, script)
		assert.JSONEq(t, want, string(v), script)
	}
	_, err := evalResult(t, w, `var o = {}; o.o = o; o`)
	assert.Error(t, err, "a value JSON can't hold is an error")
}

// TestWasm_EvalAfterThePageLeavesFails navigates the sandboxed content away
// from itself. The page it went to has no receiver, so an eval must fail at
// once rather than wait forever.
func TestWasm_EvalAfterThePageLeavesFails(t *testing.T) {
	w := newDOMView(t, false)
	loads := make(chan struct{}, 4)
	w.SetOnLoadChanged(func(e LoadEvent) {
		if e.State == LoadStateComplete {
			loads <- struct{}{}
		}
	})
	w.LoadHTML(`<html><body></body></html>`, "")
	<-loads

	_, err := evalResult(t, w, `location.href = "data:text/html,elsewhere"; 1`)
	require.NoError(t, err)
	select {
	case <-loads:
	case <-time.After(5 * time.Second):
		t.Fatal("the page did not navigate")
	}

	_, err = evalResult(t, w, `1`)
	assert.EqualError(t, err, errSandboxGone.Error())
}

// TestWasm_NewContentFailsEvalsForTheOld checks that an eval held for one
// document is not run in the next one.
func TestWasm_NewContentFailsEvalsForTheOld(t *testing.T) {
	w := newDOMView(t, false)
	w.LoadHTML(`<p>one</p>`, "")

	got := make(chan error, 1)
	w.EvalResult(`1`, func(_ json.RawMessage, err error) { got <- err })
	w.LoadHTML(`<p>two</p>`, "")

	select {
	case err := <-got:
		assert.Error(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("an eval for replaced content was neither run nor failed")
	}
}

// TestWasm_LoadURLLeavesTheSandbox: a loaded URL has the origin of its own
// address, so the frame drops the sandbox for it.
func TestWasm_LoadURLLeavesTheSandbox(t *testing.T) {
	w := newDOMView(t, false)
	loadAndWait(t, w, `<p>sandboxed</p>`)
	require.True(t, w.frame.Call("hasAttribute", "sandbox").Bool())

	w.LoadURL("about:blank")
	assert.False(t, w.frame.Call("hasAttribute", "sandbox").Bool())
	assert.False(t, w.sandbox.on)
}

// TestWasm_ForeignWindowCannotAnswerAnEval: only this view's frame can answer
// its evals.
func TestWasm_ForeignWindowCannotAnswerAnEval(t *testing.T) {
	w := newDOMView(t, false)
	loadAndWait(t, w, `<p></p>`)

	got := make(chan json.RawMessage, 1)
	w.EvalResult(`new Promise(function () {}); "real"`, func(v json.RawMessage, _ error) { got <- v })
	js.Global().Call("postMessage", map[string]any{"belluiEvalReply": 1, "id": float64(w.eval.nextID), "value": `"forged"`}, "*")

	select {
	case v := <-got:
		assert.JSONEq(t, `"real"`, string(v))
	case <-time.After(5 * time.Second):
		t.Fatal("timed out")
	}
}

// TestWasm_CrossOriginLoadIsReported: a page from another origin reports its
// load like any other. Reading its location.href throws, and js.Value.Get let
// that exception out of the load callback, so the load was never reported.
func TestWasm_CrossOriginLoadIsReported(t *testing.T) {
	w := newDOMView(t, false)
	done := make(chan LoadEvent, 1)
	w.SetOnLoadChanged(func(e LoadEvent) {
		if e.State == LoadStateComplete {
			done <- e
		}
	})
	w.LoadURL("data:text/html,another origin")

	select {
	case e := <-done:
		assert.Equal(t, "data:text/html,another origin", e.URL, "the address asked for stands in for the one the page won't tell")
	case <-time.After(5 * time.Second):
		t.Fatal("a cross-origin page never reported its load")
	}
}
