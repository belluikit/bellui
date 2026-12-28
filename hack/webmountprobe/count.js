// Count what the app asks the browser for.
window.seen = {devices: 0, waits: 0, paints: {}}
{
  const wrap = (o, name, before) => { const f = o[name]; o[name] = function (...args) { before.call(this); return f.apply(this, args) } }
  if (window.GPUAdapter) wrap(GPUAdapter.prototype, 'requestDevice', () => seen.devices++)
  const paint = canvas => { const id = canvas.parentNode?.id ?? '?'; seen.paints[id] = (seen.paints[id] || 0) + 1 }
  if (window.GPUCanvasContext) wrap(GPUCanvasContext.prototype, 'getCurrentTexture', function () { paint(this.canvas) })
  wrap(window, 'requestAnimationFrame', () => seen.waits++)
}
