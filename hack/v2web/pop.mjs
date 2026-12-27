// pop.mjs <probe.wasm> <shots dir> [pixel ratio]: pop-ups larger than their canvas, on popups.html.
import http from 'node:http'; import fs from 'node:fs'; import os from 'node:os'; import path from 'node:path'; import {spawn, execSync} from 'node:child_process'
const [wasm, shots, dpr = "1"] = process.argv.slice(2), here = import.meta.dirname
const files = {'/': [here + '/popups.html', 'text/html'], '/probe.wasm': [wasm, 'application/wasm'], '/wasm_exec.js': [execSync('go env GOROOT').toString().trim() + '/lib/wasm/wasm_exec.js', 'text/javascript']}
const srv = http.createServer((q, r) => { const f = files[q.url]; if (!f) { r.writeHead(404); return r.end() } r.writeHead(200, {'content-type': f[1]}); fs.createReadStream(f[0]).pipe(r) })
await new Promise(ok => srv.listen(0, '127.0.0.1', ok))
const prof = fs.mkdtempSync(path.join(os.tmpdir(), 'v2web-')), sleep = ms => new Promise(r => setTimeout(r, ms))
const chrome = spawn('/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', ['--headless=new', '--remote-debugging-port=0', '--user-data-dir=' + prof, '--window-size=1000,900', '--no-first-run', '--force-device-scale-factor=' + dpr, '--enable-unsafe-webgpu', 'about:blank'], {stdio: ['ignore', 'ignore', 'pipe']})
let failed = 0; const check = (n, ok, got) => { if (!ok) failed++; console.log((ok ? 'PASS ' : 'FAIL ') + n + (ok ? '' : '  got ' + JSON.stringify(got))) }
const logs = []
try {
  const port = await new Promise(ok => { let b = ''; chrome.stderr.on('data', d => { b += d; const m = b.match(/127\.0\.0\.1:(\d+)\//); if (m) ok(m[1]) }) })
  const t = await (await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {method: 'PUT'})).json()
  const ws = new WebSocket(t.webSocketDebuggerUrl); await new Promise(r => ws.onopen = r)
  let n = 0; const wait = {}; ws.onmessage = m => { m = JSON.parse(m.data); if (m.id) return wait[m.id](m)
    if (m.method === 'Runtime.consoleAPICalled') logs.push(m.params.args.map(a => a.value ?? a.description).join(' '))
    if (m.method === 'Runtime.exceptionThrown') logs.push('EXC ' + JSON.stringify(m.params.exceptionDetails).slice(0, 500)) }
  const send = (method, params = {}) => new Promise((ok, no) => { const id = ++n; wait[id] = m => m.error ? no(Error(JSON.stringify(m.error))) : ok(m.result); setTimeout(() => no(Error('no answer ' + method + ' ' + (params.expression || ''))), 8000); ws.send(JSON.stringify({id, method, params})) })
  const js = async e => (await send('Runtime.evaluate', {expression: e, awaitPromise: true, returnByValue: true})).result.value
  const mouse = (type, x, y, o = {}) => send('Input.dispatchMouseEvent', {type, x, y, button: 'left', clickCount: 1, ...o})
  const click = async (x, y) => { await mouse('mouseMoved', x, y, {button: 'none'}); await mouse('mousePressed', x, y, {buttons: 1}); await mouse('mouseReleased', x, y); await sleep(600) }
  const key = async (k, c) => { for (const type of ['rawKeyDown', 'keyUp']) await send('Input.dispatchKeyEvent', {type, key: k, code: k, windowsVirtualKeyCode: c}); await sleep(450) }
  const rect = id => js(`(r=>[r.left,r.top,r.width,r.height])(document.getElementById('${id}').getBoundingClientRect())`)
  const mid = async id => { const r = await rect(id); return [r[0] + r[2] / 2, r[1] + r[3] / 2] }
  const open = async id => click(...await mid(id))
  const pops = () => js(`[...document.querySelectorAll('canvas[popover]')].map(e=>{const r=e.getBoundingClientRect();return [e.dataset.bellui,r.left,r.top,r.width,r.height]})`)
  const state = async () => JSON.parse(await js('v2state()'))
  const shot = async f => fs.writeFileSync(path.join(shots, f), Buffer.from((await send('Page.captureScreenshot')).data, 'base64'))
  // The page's real pixels at a point, from a screenshot.
  const pixel = async (...pts) => { const d = (await send('Page.captureScreenshot')).data
    return js(`(async()=>{const i=new Image;i.src='data:image/png;base64,${d}';await i.decode();const c=new OffscreenCanvas(i.width,i.height).getContext('2d');c.drawImage(i,0,0);const k=i.width/innerWidth;return ${JSON.stringify(pts)}.map(([x,y])=>[...c.getImageData(x*k|0,y*k|0,1,1).data].slice(0,3))})()`) }
  const apart = (a, b) => Math.max(...a.map((v, i) => Math.abs(v - b[i])))
  await send('Runtime.enable'); await send('Page.enable'); await send('Page.navigate', {url: `http://127.0.0.1:${srv.address().port}/`})
  let ok = false; for (let i = 0; i < 100 && !(ok = await js('!!window.v2ready')); i++) await sleep(100)
  if (!ok) throw Error('not ready ' + logs.join(' ').slice(0, 900)); await sleep(500)

  await open('sel'); let p = await pops(), r = await rect('sel'); await shot('menu.png')
  check('the menu is shown whole, past the canvas and its clipping box', p.length === 1 && p[0][4] > 120, p)
  const under = await js(`document.elementFromPoint(${r[0] + 100},${r[1] + r[3] + 60}).tagName + (document.elementFromPoint(${r[0] + 100},${r[1] + r[3] + 60}).dataset.bellui||'')`)
  check('it is above the page\'s high z-index element', under === 'CANVASsel', under)
  console.log('INFO  first open', (await state()).openMS.toFixed(1), 'ms; element', JSON.stringify(p[0]))
  await click(r[0] + 60, r[1] + r[3] + 17 + 42 * 2); let s = await state()
  check('a click on a choice outside the canvas picks it', s.sel.selected === 'three', s.sel.selected)
  check('the element goes when the menu closes', (await pops()).length === 0, await pops())
  check('the page button under the menu was not clicked', !(await js('window.hits')), await js('window.hits'))

  await open('sel'); console.log('INFO  second open', (await state()).openMS.toFixed(1), 'ms'); await key('ArrowDown', 40); await key('Enter', 13); s = await state()
  check('arrow keys and Enter choose', s.sel.selected !== 'three' && s.sel.popups === 0, [s.sel.selected, s.sel.popups])
  await open('sel'); await key('Escape', 27); check('Escape closes it', (await state()).sel.popups === 0 && (await pops()).length === 0, await pops())
  await open('sel'); await click(700, 300); check('a click on the page closes it', (await state()).sel.popups === 0 && (await pops()).length === 0, await pops())
  await open('sel'); await open('field'); check('a click in a page field closes it and gets the focus', (await pops()).length === 0 && await js('document.activeElement.id') === 'field', await js('document.activeElement.id'))
  await open('sel'); await open('dlg').catch(() => {}); s = await state(); check('a click on another canvas closes it and works there', s.sel.popups === 0 && s.dlg.popups === 1, [s.sel.popups, s.dlg.popups])

  p = await pops(); await shot('dialog.png')
  { const [a, b] = await pixel([700, 300], [990, 5]); check('the page shows through the dimming', apart(a, [120, 124, 117]) < 12 && apart(b, a) < 12, [a, b]) }
  check('a dialog covers the page', p.length === 1 && p[0][1] === 0 && p[0][2] === 0 && p[0][3] >= 980 && p[0][4] === await js('innerHeight'), [p, await js('[innerWidth,innerHeight]')])
  await click(...await mid('pagebtn')); check('the page under a dialog gets no clicks', !(await js('window.hits')) && (await state()).dlg.popups === 1, await js('window.hits'))
  await key('Escape', 27); check('Escape closes the dialog', (await state()).dlg.popups === 0 && (await pops()).length === 0, await pops())

  await open('frm'); await shot('form-open.png')
  { const at = (await state()).frm.at.entry, r = await rect('frm'), x = r[0] + at[0] + at[2] / 2, y = r[1] + at[1]
    const [box, line, bg] = await pixel([x, y + 8], [x, y + at[3] - 1.5], [x, y - 8])
    check('the field is drawn in the dialog', apart(box, bg) > 4 && apart(line, bg) > 60, [box, line, bg]) }
  await js('scrollTo(0,60)'); await sleep(500); p = await pops()
  check('a dialog stays over the page when it scrolls', p.length === 1 && p[0][1] === 0 && p[0][2] === 0 && p[0][4] === await js('innerHeight'), p)
  await shot('form.png'); await send('Input.insertText', {text: 'hello'}); await sleep(400); await shot('form-typed.png')
  if ((await state()).frm.text !== 'hello') { await click(530, 400); await send('Input.insertText', {text: 'hello'}); await sleep(400) }
  check('typing goes into a dialog\'s field', (await state()).frm.text === 'hello', (await state()).frm.text)
  await key('Escape', 27); await js('scrollTo(0,0)'); await sleep(300)
  await open('lit'); await shot('light.png'); await key('Escape', 27)
  await open('low'); p = await pops(); await shot('low.png'); const H = await js('innerHeight')
  check('at the bottom of the page the menu stays in view', p.length === 1 && p[0][2] + p[0][4] <= H && p[0][4] > 120, [p, H])
  await mouse('mouseWheel', 600, 200, {button: 'none', deltaX: 0, deltaY: 100}); await sleep(700)
  check('scrolling the page closes a menu', (await pops()).length === 0 && await js('scrollY') > 0, [await pops(), await js('scrollY')])
  await js('scrollTo(0,0)'); await sleep(200); await open('sel'); await key('Escape', 27); const tex = (await state()).sel.textures
  for (let i = 0; i < 12; i++) { await open('sel'); await key('Escape', 27) }
  s = await state(); check('opening it many times leaves nothing behind, and one GPU device', (await pops()).length === 0 && s.devices === 1, [await pops(), s.devices])
  check('and no textures', s.sel.textures <= tex, [tex, s.sel.textures]); console.log('INFO  textures', tex, s.sel.textures, 'pixel ratio', await js('devicePixelRatio'))
  await shot('after.png')
  console.log('LOGS', logs.length ? logs.slice(0, 8).map(l => l.slice(0, 500)).join('\n     ') : 'none')
} catch (e) { failed++; console.log('ERROR', String(e), logs.slice(0, 3).join(' ').slice(0, 1500)) } finally { chrome.kill(); srv.close(); await sleep(300); fs.rmSync(prof, {recursive: true, force: true}) }
console.log(failed ? `DONE ${failed} failed` : 'DONE all passed'); process.exit(0)
