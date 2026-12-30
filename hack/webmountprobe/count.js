// Count what the app asks the browser for.
window.seen = {devices: 0, textures: 0, bytes: 0, waits: 0, paints: {}}
{
  const wrap = (o, name, before) => { const f = o[name]; o[name] = function (...args) { before.call(this); return f.apply(this, args) } }
  if (window.GPUAdapter) {
    const f = GPUAdapter.prototype.requestDevice
    GPUAdapter.prototype.requestDevice = async function (...args) { seen.devices++; return window.gpuDevice = await f.apply(this, args) }
  }
  // The textures the app has not let go of, and what they take.
  if (window.GPUDevice) {
    const make = GPUDevice.prototype.createTexture
    GPUDevice.prototype.createTexture = function (d) {
      const t = make.call(this, d), size = t.width * t.height * t.depthOrArrayLayers * t.sampleCount * (t.format.startsWith('r8') ? 1 : 4)
      const drop = t.destroy
      seen.textures++; seen.bytes += size
      t.destroy = function () { seen.textures--; seen.bytes -= size; t.destroy = drop; return drop.call(t) }
      return t
    }
  }
  const paint = canvas => { const id = canvas.parentNode?.id ?? '?'; seen.paints[id] = (seen.paints[id] || 0) + 1 }
  if (window.GPUCanvasContext) wrap(GPUCanvasContext.prototype, 'getCurrentTexture', function () { paint(this.canvas) })
  wrap(window, 'requestAnimationFrame', () => seen.waits++)
}
