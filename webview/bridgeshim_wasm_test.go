//go:build wasm

package webview

import (
	"strings"
	"syscall/js"
	"testing"
)

// The shim's handler and pending tables have no prototype, so a call for a
// name such as "toString" finds no handler and is refused, instead of
// running Object.prototype.toString (#1830). The shim runs as the page
// gets it, with its transport collecting what it sends.
func TestBridgeShim_NamesFromTheObjectPrototypeAreNotHandlers(t *testing.T) {
	g := js.Global()
	g.Call("eval", `window.__saved1830 = [window.__belluiDispatch, window.bellui];
		delete window.__belluiDispatch; delete window.bellui; window.__sent1830 = [];`)
	defer g.Call("eval", `delete window.__belluiDispatch; delete window.bellui;
		window.__belluiDispatch = window.__saved1830[0]; window.bellui = window.__saved1830[1];`)

	g.Call("eval", strings.Replace(bridgeShim, "/*POST*/", "window.__sent1830.push(JSON.parse(s));", 1))
	for i, name := range []string{"toString", "constructor", "__proto__", "hasOwnProperty"} {
		g.Call("__belluiDispatch", js.ValueOf(map[string]any{"v": 1, "kind": "call", "id": i + 1, "name": name}))
	}

	sent := g.Get("__sent1830")
	if n := sent.Length(); n != 4 {
		t.Fatalf("%d replies, want 4", n)
	}
	for i := 0; i < 4; i++ {
		reply := sent.Index(i)
		if e := reply.Get("error"); e.Type() != js.TypeString || !strings.Contains(e.String(), "no page handler") {
			t.Errorf("call %d (%s) was answered with %s, want a no-handler error",
				i+1, reply.Get("id").String(), g.Get("JSON").Call("stringify", reply).String())
		}
	}
}
