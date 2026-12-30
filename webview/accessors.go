package webview

import "github.com/belluikit/bellui/v2/internal/own"

// OnMessage is the handler [WebView.SetOnMessage] set, or nil.
//
// Since: 2.0
func (w *WebView) OnMessage() func(Message) {
	own.Check()
	return w.onMessage
}

// SetOnMessage sets the one function to call when the page posts a one-way
// notification, in place of the one it had:
//
//	window.bellui.post({hello: "world"})
//
// It runs on the main goroutine. It is only ever called while the bridge is
// enabled and the sending page passed the [OriginPolicy]. A message that
// arrives with no handler and no listener is dropped.
//
// It belongs to whoever makes the view; other code uses
// [WebView.AddMessageListener]. Use [WebView.Handle] instead when the page
// expects an answer.
//
// Since: 2.0
func (w *WebView) SetOnMessage(handler func(Message)) {
	own.Check()
	w.onMessage = handler
}

// AddMessageListener adds a function to call when the page posts a one-way
// notification, after the handler and the listeners added before. The function
// it returns removes it.
//
// Since: 2.0
func (w *WebView) AddMessageListener(listener func(Message)) (remove func()) {
	own.Check()
	return w.messageListeners.Add(listener)
}

func (w *WebView) fireMessage(m Message) {
	if w.onMessage != nil {
		w.onMessage(m)
	}
	w.messageListeners.Each(func(f func(Message)) { f(m) })
}

// OnLoadChanged is the handler [WebView.SetOnLoadChanged] set, or nil.
//
// Since: 2.0
func (w *WebView) OnLoadChanged() func(LoadEvent) {
	own.Check()
	return w.onLoadChanged
}

// SetOnLoadChanged sets the one function to call at every change of
// [WebView.LoadState] for the main frame, in place of the one it had: a
// navigation starting, finishing, or failing. It runs on the main goroutine.
//
// It belongs to whoever makes the view; other code uses
// [WebView.AddLoadChangedListener].
//
// Since: 2.0
func (w *WebView) SetOnLoadChanged(handler func(LoadEvent)) {
	own.Check()
	w.onLoadChanged = handler
}

// AddLoadChangedListener adds a function to call at every change of
// [WebView.LoadState] for the main frame, after the handler and the listeners
// added before. The function it returns removes it.
//
// Since: 2.0
func (w *WebView) AddLoadChangedListener(listener func(LoadEvent)) (remove func()) {
	own.Check()
	return w.loadChangedListeners.Add(listener)
}

func (w *WebView) fireLoadChanged(ev LoadEvent) {
	if w.onLoadChanged != nil {
		w.onLoadChanged(ev)
	}
	w.loadChangedListeners.Each(func(f func(LoadEvent)) { f(ev) })
}

// OnNavigate is the function [WebView.SetOnNavigate] set, or nil.
//
// Since: 2.0
func (w *WebView) OnNavigate() func(NavigationRequest) bool {
	own.Check()
	return w.onNavigate
}

// SetOnNavigate sets the function that is asked before each navigation the
// engine is about to start, in place of the one it had. The navigation is
// cancelled when it returns false. With nil, as at first, every navigation is
// allowed.
//
// It is the place to keep a view pinned to content you trust: pair it with the
// bridge's [OriginPolicy], which decides who may talk to bellui, where this
// decides who may be shown. It runs on the main goroutine and must return
// promptly, as the engine is waiting on it.
//
// There is one answer to give, so it has no listeners. To add a rule of your
// own to a view that has one already, set a function that also asks the one
// [WebView.OnNavigate] returned.
//
// Since: 2.0
func (w *WebView) SetOnNavigate(allow func(NavigationRequest) bool) {
	own.Check()
	w.onNavigate = allow
}
