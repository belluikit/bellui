// run.mjs <probe.wasm> <shots dir>: drives the probe in headless Chrome with real input.
import http from 'node:http'; import fs from 'node:fs'; import os from 'node:os'; import path from 'node:path'
import {spawn, execSync} from 'node:child_process'
const [wasm, shots] = process.argv.slice(2), here = import.meta.dirname
const files = {'/': [here + '/index.html', 'text/html'], '/probe.wasm': [wasm, 'application/wasm'],
  '/wasm_exec.js': [execSync('go env GOROOT').toString().trim() + '/lib/wasm/wasm_exec.js', 'text/javascript']}
const srv = http.createServer((q, r) => { const f = files[q.url.split('?')[0]]
  if (!f) { r.writeHead(404); return r.end() } r.writeHead(200, {'content-type': f[1]}); fs.createReadStream(f[0]).pipe(r) })
await new Promise(ok => srv.listen(0, '127.0.0.1', ok))
const url = `http://127.0.0.1:${srv.address().port}/`
const prof = fs.mkdtempSync(path.join(os.tmpdir(), 'v2web-'))
const chrome = spawn('/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', ['--headless=new', '--remote-debugging-port=0',
  '--user-data-dir=' + prof, '--window-size=1000,900', '--no-first-run', '--enable-unsafe-webgpu', 'about:blank'], {stdio: ['ignore', 'ignore', 'pipe']})
const sleep = ms => new Promise(r => setTimeout(r, ms))
let failed = 0
const check = (name, ok, got) => { if (!ok) failed++; console.log((ok ? 'PASS ' : 'FAIL ') + name + (ok ? '' : '  got ' + JSON.stringify(got))) }
try {
  const port = await new Promise((ok, no) => { let b = ''; chrome.stderr.on('data', d => { b += d; const m = b.match(/127\.0\.0\.1:(\d+)\//); if (m) ok(m[1]) }); setTimeout(() => no(Error('no chrome: ' + b)), 15000) })
  const open = async (query) => {
    const t = await (await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {method: 'PUT'})).json()
    const ws = new WebSocket(t.webSocketDebuggerUrl); await new Promise(r => ws.onopen = r)
    let n = 0; const wait = {}, logs = []
    ws.onmessage = m => { m = JSON.parse(m.data); if (m.id) { wait[m.id](m); return }
      if (m.method === 'Runtime.consoleAPICalled') logs.push(m.params.args.map(a => a.value ?? a.description).join(' '))
      if (m.method === 'Runtime.exceptionThrown') logs.push('EXC ' + JSON.stringify(m.params.exceptionDetails).slice(0, 400)) }
    const send = (method, params = {}) => new Promise((ok, no) => { const id = ++n; setTimeout(() => no(Error('no answer to ' + method + ' ' + (params.expression || '')  + ' | ' + logs.slice(-3).join(' ').slice(0, 900))), 8000); wait[id] = m => m.error ? no(Error(method + JSON.stringify(m.error))) : ok(m.result); ws.send(JSON.stringify({id, method, params})) })
    const js = async e => { const r = await send('Runtime.evaluate', {expression: e, awaitPromise: true, returnByValue: true}); if (r.exceptionDetails) throw Error(e + ': ' + JSON.stringify(r.exceptionDetails).slice(0, 300)); return r.result.value }
    await send('Runtime.enable'); await send('Page.enable'); await send('Page.bringToFront')
    await send('Page.navigate', {url: url + query})
    for (let i = 0; ; i++) { if (await js('!!window.v2ready')) break; if (i > 80) throw Error('not ready: ' + logs.join(" ").slice(0,600)); await sleep(100) }
    await sleep(700)
    const p = {js, send, logs, ws}
    p.state = async () => JSON.parse(await js('v2state()'))
    p.at = async (id, w) => { const s = await p.state(), r = await js(`(r=>[r.left,r.top])(document.getElementById('${id}').getBoundingClientRect())`), b = s[id].at[w]; return [r[0] + b[0] + b[2] / 2, r[1] + b[1] + b[3] / 2] }
    p.mouse = (type, x, y, o = {}) => send('Input.dispatchMouseEvent', {type, x, y, button: 'left', clickCount: 1, ...o})
    p.clickAt = async (x, y) => { await p.mouse('mouseMoved', x, y, {button: 'none'}); await p.mouse('mousePressed', x, y, {buttons: 1}); await p.mouse('mouseReleased', x, y); await sleep(450) }
    p.click = async (id, w) => p.clickAt(...await p.at(id, w))
    p.type = async t => { for (const c of t) { await send('Input.dispatchKeyEvent', {type: 'keyDown', key: c, code: 'Key' + c.toUpperCase(), windowsVirtualKeyCode: c.toUpperCase().charCodeAt(0), text: c}); await send('Input.dispatchKeyEvent', {type: 'keyUp', key: c, code: 'Key' + c.toUpperCase(), windowsVirtualKeyCode: c.toUpperCase().charCodeAt(0)}) } await sleep(200) }
    p.key = async (key, code, modifiers = 0) => { for (const type of ['rawKeyDown', 'keyUp']) await send('Input.dispatchKeyEvent', {type, key, code: key, windowsVirtualKeyCode: code, modifiers}); await sleep(250) }
    p.active = () => js('document.activeElement.id || document.activeElement.tagName')
    p.shot = async name => fs.writeFileSync(path.join(shots, name), Buffer.from((await send('Page.captureScreenshot')).data, 'base64'))
    return p
  }
  const only = process.argv[4]
  if (only !== 'rates') {
  const p = await open('')
  let s = await p.state()
  check('both canvases take their element\'s size', s.a.size[0] === 420 && s.a.size[1] === 380 && s.b.size[0] === 340 && s.b.size[1] === 420, [s.a.size, s.b.size])
  check('one GPU device', s.devices === 1, s.devices)
  await p.shot('start.png')
  check('a new widget\'s canvas is known at once', JSON.stringify(JSON.parse(await p.js('v2added()'))) === '{"a":"a","b":"b"}', await p.js('v2added()'))

  await p.click('a', 'entry'); await p.type('abc')
  await p.click('b', 'entry'); await p.type('xy')
  s = await p.state(); check('typing reaches only the focused canvas', s.a.text === 'abc' && s.b.text === 'xy', [s.a.text, s.b.text])
  check('moving between canvases never leaves the app', s.bg === 0, [s.fg, s.bg])
  await p.click('a', 'entry'); await p.type('d')
  s = await p.state(); check('going back types on', s.a.text.length === 4 && s.b.text === 'xy', [s.a.text, s.b.text])
  await p.click('b', 'button'); await p.click('b', 'button')
  s = await p.state(); check('taps reach only the canvas clicked', s.a.taps === 0 && s.b.taps === 2, [s.a.taps, s.b.taps])
  await p.click('b', 'pass'); await p.type('pw'); await p.click('a', 'entry'); await p.type('e')
  s = await p.state(); check('the password input is shared safely', s.b.pass === 'pw' && s.a.text.length === 5 && s.a.pass === '', [s.a, s.b])

  await p.click('a', 'select'); s = await p.state()
  check('a pop-up opens on its own canvas', s.a.popups === 1 && s.b.popups === 0, [s.a.popups, s.b.popups]); await p.shot('popup.png')
  await p.click('b', 'select'); s = await p.state(); const both = [s.a.popups, s.b.popups]
  console.log('INFO  pop-ups after opening the other canvas\'s: a,b =', both.join())
  await p.key('Escape', 27); s = await p.state()
  check('Escape closes only the focused canvas\'s pop-up', s.b.popups === 0 && s.a.popups === both[0], [s.a.popups, s.b.popups])
  if (s.a.popups) { await p.click('a', 'entry'); }

  const [lx, ly] = await p.at('b', 'list')
  await p.mouse('mouseWheel', lx, ly, {button: 'none', deltaX: 0, deltaY: 120}); await sleep(400)
  s = await p.state(); check('the wheel scrolls only the canvas under it, not the page', s.b.scroll > 0 && s.a.scroll === 0 && await p.js('scrollY') === 0, [s.a.scroll, s.b.scroll, await p.js('scrollY')])
  await p.mouse('mouseWheel', 480, 700, {button: 'none', deltaX: 0, deltaY: 100}); await sleep(500)
  check('the page itself still scrolls', await p.js('scrollY') > 0, await p.js('scrollY'))
  const before = (await p.state()).b.taps; await p.click('b', 'button')
  check('clicks land right after the page scrolled', (await p.state()).b.taps === before + 1, (await p.state()).b.taps)
  await p.js('scrollTo(0,0)')

  // Tab: page field -> a -> between -> b -> after, and back.
  const pageAt = await p.js(`(r=>[r.left+5,r.top+5])(document.getElementById('before').getBoundingClientRect())`)
  await p.clickAt(...pageAt); await p.type('q')
  s = await p.state(); check('the page\'s own field keeps its typing', await p.js('document.getElementById("before").value') === 'q' && !s.a.text.includes('q'), s.a.text)
  console.log('INFO  app told it left the foreground while the page is in view:', s.bg)
  const seen = []
  const mark = async () => { const el = await p.active(), st = await p.state(); return ['a', 'b'].includes(el) || el.startsWith('dummy') ? (await p.js('v2who()')) + ':' + (st[await p.js('v2who()')]?.focus) : el }
  await p.js('window.v2who=()=>{const e=document.activeElement.id;return e.startsWith("dummy")?window.v2last:e};document.addEventListener("focusin",e=>{if(e.target.tagName==="CANVAS")window.v2last=e.target.id})')
  for (let i = 0; i < 14; i++) { await p.key('Tab', 9); const m = await mark(); seen.push(m); if (m === 'after') break }
  console.log('INFO  Tab:', seen.join(' > '))
  check('Tab goes through a, the page, b, and out', JSON.stringify(seen.filter(x => !x.includes(':'))) === '["between","after"]' && seen[0] === 'a:entry' && seen.includes('b:entry') && seen.filter(x => x.startsWith('a:')).length === seen.filter(x => x.startsWith('b:')).length, seen)
  const back = []
  for (let i = 0; i < 14; i++) { await p.key('Tab', 9, 8); const m = await mark(); back.push(m); if (m === 'before') break }
  console.log('INFO  Shift+Tab:', back.join(' > '))
  check('Shift+Tab goes the same way back', JSON.stringify(back) === JSON.stringify([...seen.slice(0, -1).reverse(), 'before']), back)

  await p.js(`document.getElementById('a').style.width='300px'`); await sleep(500); s = await p.state()
  check('a canvas follows its element\'s size, the other does not', s.a.size[0] === 300 && s.b.size[0] === 340, [s.a.size, s.b.size])

  // A composed word (IME) goes to the focused canvas.
  await p.click('b', 'entry'); const bt = (await p.state()).b.text
  await p.send('Input.imeSetComposition', {text: 'に', selectionStart: 1, selectionEnd: 1}); await p.send('Input.insertText', {text: '日'}); await sleep(300)
  s = await p.state(); check('composed text reaches the focused canvas', s.b.text.length === bt.length + 1 && s.b.text.includes('日') && !s.a.text.includes('日'), [s.a.text, s.b.text])

  await p.click('b', 'entry'); await p.js('v2newwindow()'); await sleep(400); s = await p.state()
  check('a new window opens in the canvas in use', s.b.popups === 1 && s.a.popups === 0, [s.a.popups, s.b.popups]); await p.shot('end.png')

  await p.js(`v2close('b')`); await sleep(500); await p.click('a', 'button'); s = await p.state()
  check('closing one canvas leaves the other working', s.a.taps === 1, s.a.taps)
  console.log('LOGS', p.logs.length ? p.logs.slice(0, 12).join('\n     ') : 'none')
  p.ws.close()

  }
  if (only !== 'page') {
  const rate = async (q, what) => { try { return await rate1(q, what) } catch (e) { console.log(`RATE ${q} animating ${what}: STUCK, ${String(e).slice(0, 1100)}`); return [0, 0] } }
  const rate1 = async (q, what) => {
    const p = await open(q); await p.js(`v2animate('${[...what].join(' ')}')`); await sleep(500)
    const t0 = await p.js('performance.now()'), a = await p.state()
    await sleep(3000); const t1 = await p.js('performance.now()'), b = await p.state(), dt = (t1 - t0) / 1000
    const r = k => ((b[k].frames - a[k].frames) / dt).toFixed(1)
    console.log(`RATE ${(q || 'one frame, one device').padEnd(24)} animating ${what.padEnd(3)} a ${r('a')}/s  b ${r('b')}/s  devices ${b.devices}  waits ${((b.waits - a.waits) / dt).toFixed(1)}/s`)
    p.ws.close(); return [+r('a'), +r('b')]
  }
  for (const q of ['', '?perwindow', '?perwindow-drop', '?devices']) { await rate(q, 'ab'); if (q !== '?devices') await rate(q, 'a') }
  const r = await rate('', 'b'); check('a still canvas paints nothing while the other moves', r[0] === 0 && r[1] > 50, r)
}
} finally { chrome.kill(); srv.close(); await sleep(300); fs.rmSync(prof, {recursive: true, force: true}) }
console.log(failed ? `DONE ${failed} failed` : 'DONE all passed'); process.exit(failed ? 1 : 0)
