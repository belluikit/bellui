// Start the app.
const go = new Go()
WebAssembly.instantiateStreaming(fetch('probe.wasm'), go.importObject).then(r => { window.wasm = r; go.run(r.instance) }).catch(e => console.error(String(e)))
