//go:build !gl && wasm

package webgpu

import "syscall/js"

// The WebGPU binding reads Go's memory through window.wasm, which a page sets
// before it runs the app (docs/webgpu.md). wasmbrowsertest's page keeps the
// instance to itself, and has no option for another page. Go's own object in the
// page has it too, so take it from there (#169).
func init() {
	js.Global().Call("eval", `{
		const proto = Go.prototype, make = proto._makeFuncWrapper;
		proto._makeFuncWrapper = function (id) {
			globalThis.wasm ??= {instance: this._inst};
			return make.call(this, id);
		};
	}`)
	js.FuncOf(func(js.Value, []js.Value) any { return nil }).Release()
	if js.Global().Get("wasm").IsUndefined() {
		panic("the page's WebAssembly instance was not found: has Go's wasm_exec.js changed?")
	}
}
