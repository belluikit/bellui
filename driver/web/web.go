// Package web shows widgets in elements of a web page that is not the app's own:
// a page with its own text, fields and layout, of which Bellui draws parts.
//
// An app that has the page to itself doesn't need it. There, [bellui.App]'s
// NewWindow fills the page.
//
// Mount exists only in builds for the browser (GOOS=js, GOARCH=wasm), as it
// takes an element of the page.
//
// The page has to keep the instantiated module in a global named wasm before it
// runs it, as the page "bellui package" writes does:
//
//	const go = new Go()
//	WebAssembly.instantiateStreaming(fetch("app.wasm"), go.importObject).then(r => {
//		window.wasm = r
//		go.run(r.instance)
//	})
//
// Since: 2.0
package web
