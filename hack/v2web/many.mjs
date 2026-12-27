// many.mjs <probe.wasm> <page.html> <shot.png>: a page of small one-widget canvases.
import http from 'node:http'; import fs from 'node:fs'; import os from 'node:os'; import path from 'node:path'; import {spawn, execSync} from 'node:child_process'
const [wasm, page, shot] = process.argv.slice(2)
const files = {'/': [page, 'text/html'], '/probe.wasm': [wasm, 'application/wasm'], '/wasm_exec.js': [execSync('go env GOROOT').toString().trim() + '/lib/wasm/wasm_exec.js', 'text/javascript']}
const srv = http.createServer((q, r) => { const f = files[q.url]; if (!f) { r.writeHead(404); return r.end() } r.writeHead(200, {'content-type': f[1]}); fs.createReadStream(f[0]).pipe(r) })
await new Promise(ok => srv.listen(0, '127.0.0.1', ok))
const prof = fs.mkdtempSync(path.join(os.tmpdir(), 'v2web-')), sleep = ms => new Promise(r => setTimeout(r, ms))
const chrome = spawn('/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', ['--headless=new', '--remote-debugging-port=0', '--user-data-dir=' + prof, '--window-size=1000,900', '--no-first-run', '--enable-unsafe-webgpu', 'about:blank'], {stdio: ['ignore', 'ignore', 'pipe']})
try {
  const port = await new Promise(ok => { let b = ''; chrome.stderr.on('data', d => { b += d; const m = b.match(/127\.0\.0\.1:(\d+)\//); if (m) ok(m[1]) }) })
  const t = await (await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {method: 'PUT'})).json()
  const ws = new WebSocket(t.webSocketDebuggerUrl); await new Promise(r => ws.onopen = r)
  let n = 0; const wait = {}; ws.onmessage = m => { m = JSON.parse(m.data); if (m.id) wait[m.id](m) }
  const send = (method, params = {}) => new Promise((ok, no) => { const id = ++n; wait[id] = m => m.error ? no(Error(JSON.stringify(m.error))) : ok(m.result); setTimeout(() => no(Error('no answer ' + method)), 20000); ws.send(JSON.stringify({id, method, params})) })
  const js = async e => (await send('Runtime.evaluate', {expression: e, awaitPromise: true, returnByValue: true})).result.value
  await send('Page.enable'); await send('Page.navigate', {url: `http://127.0.0.1:${srv.address().port}/`})
  let ok = false; for (let i = 0; i < 150 && !(ok = await js('!!window.v2ready')); i++) await sleep(100)
  if (!ok) throw Error('not ready')
  await sleep(800); const state = async () => JSON.parse(await js('v2state()'))
  const s = await state(), ids = Object.keys(s).filter(k => /^w\d/.test(k))
  console.log('canvases', ids.length, 'devices', s.devices, 'wasm memory MB', await js('Math.round(wasm.instance.exports.mem.buffer.byteLength/1048576)'))
  const labels = ids.filter(k => +k.slice(1) % 4 === 3)
  if (labels.length) { await js(`v2animate('${labels.join(' ')}')`); await sleep(300); const a = await state(), t0 = await js('performance.now()'); await sleep(3000); const b = await state(), dt = (await js('performance.now()') - t0) / 1000
    console.log('animating', labels.length, 'of them:', labels.map(k => ((b[k].frames - a[k].frames) / dt).toFixed(0)).join(' '), 'fps; others painted', ids.filter(k => !labels.includes(k)).reduce((x, k) => x + b[k].frames - a[k].frames, 0)); await js(`v2animate('')`) }
  if (s.w2) { const r = await js(`(r=>[r.left+r.width/2,r.top+r.height/2])(document.getElementById('w2').getBoundingClientRect())`)
    for (const [type, o] of [['mouseMoved', {}], ['mousePressed', {button: 'left', buttons: 1, clickCount: 1}], ['mouseReleased', {button: 'left', clickCount: 1}]]) await send('Input.dispatchMouseEvent', {type, x: r[0], y: r[1], ...o})
    await sleep(500); console.log('select opened, pop-ups', (await state()).w2.popups) }
  fs.writeFileSync(shot, Buffer.from((await send('Page.captureScreenshot')).data, 'base64'))
} catch (e) { console.log('ERROR', String(e)) } finally { chrome.kill(); srv.close(); await sleep(300); fs.rmSync(prof, {recursive: true, force: true}) }
process.exit(0)
