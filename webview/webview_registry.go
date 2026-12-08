//go:build (darwin && !wasm) || android

package webview

import "sync"

// Callbacks arrive from ObjC or Java carrying a token rather than a Go pointer,
// which cgo would not allow us to hand out. The registry resolves it back.
//
// It is mutex-guarded: on Android Java delivers on the UI thread while Attach
// and Destroy run on the main goroutine, and on darwin Attach and Destroy may
// race a late callback.
//
// It is shared by macOS (webview_darwin.go), iOS (webview_ios.go) and Android
// (webview_android.go), which differ in how their view is hosted, not in how a
// callback finds its way home. Windows keeps its own, single-threaded one.
var (
	registryMu   sync.Mutex
	registry     = map[uint64]*WebView{}
	registryNext uint64
)

// registerView assigns w a token and records it, so native callbacks can
// resolve it. It is called from init, and again by registerAgain when a
// destroyed view is attached again.
func registerView(w *WebView) uint64 {
	registryMu.Lock()
	defer registryMu.Unlock()

	registryNext++
	registry[registryNext] = w
	return registryNext
}

// forgetView drops a token, so a callback still in flight when the view was
// destroyed simply finds nothing rather than reaching a released view.
func forgetView(token uint64) {
	registryMu.Lock()
	defer registryMu.Unlock()

	delete(registry, token)
}

func lookupView(token uint64) *WebView {
	registryMu.Lock()
	defer registryMu.Unlock()

	return registry[token]
}

// registerAgain gives a view that Destroy dropped from the registry a new
// token, so callbacks from the native view the next attach creates resolve
// again. Each attachRaw calls it first. Without it, every callback after
// Destroy and Attach found no view: navigations went through unchecked, and
// bridge messages, load events and Eval results were lost
// (GHSA-mx4f-rc9h-xhcg).
//
// The token is new rather than the old one put back, so a callback still in
// flight from the destroyed native view keeps finding nothing.
func (w *WebView) registerAgain() {
	if lookupView(w.token) == nil {
		w.token = registerView(w)
	}
}

// navigationAllowed decides a navigation the engine reports for token. A token
// that names no view is refused: the view was destroyed, and allowing would
// let a navigation through that OnNavigate never saw (GHSA-mx4f-rc9h-xhcg).
func navigationAllowed(token uint64, req NavigationRequest) bool {
	w := lookupView(token)
	if w == nil {
		return false
	}
	return w.decideNavigation(req)
}
