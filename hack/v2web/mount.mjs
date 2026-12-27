// mount.mjs <probe.wasm> <shots dir> [pixel ratio]: widgets mounted in a page's elements, on mount.html.
import http from 'node:http'; import fs from 'node:fs'; import os from 'node:os'; import path from 'node:path'; import {spawn, execSync} from 'node:child_process'
const [wasm, shots, dpr = "1"] = process.argv.slice(2), here = import.meta.dirname
const files = {'/': [here + '/mount.html', 'text/html'], '/probe.wasm': [wasm, 'application/wasm'], '/wasm_exec.js': [execSync('go env GOROOT').toString().trim() + '/lib/wasm/wasm_exec.js', 'text/javascript']}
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
  let n = 0; const wait = {}, cast = []; ws.onmessage = m => { m = JSON.parse(m.data); if (m.id) return wait[m.id](m)
    if (m.method === 'Page.screencastFrame') { cast.push(m.params.data); send('Page.screencastFrameAck', {sessionId: m.params.sessionId}); return }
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

  const W = (id) => js(`(e=>{const c=e.querySelector('canvas'),r=e.getBoundingClientRect();if(!c)return null;const k=c.getBoundingClientRect();return {w:r.width,h:r.height,cw:k.width,ch:k.height,pw:c.width,ph:c.height,x:k.left,y:k.top}})(document.getElementById('${id}'))`)
  const call = async e => { const v = JSON.parse(await js(e)); await sleep(450); return v }
  const under = id => js(`document.getElementById('${id}').getBoundingClientRect().top`)
  const page = [238, 246, 232]
  let a = await W('text'), b = await W('btn')
  await shot('mount.png')
  check('the canvas is as wide as the page makes its element', a.cw === a.w && a.w === 400, a)
  check('and as tall as its text needs, wrapped', a.ch > 60 && a.h === a.ch && a.ph === Math.round(a.ch * dpr), a)
  { const [c, m] = await pixel([b.x + 1, b.y + 1], [b.x + 8, b.y + b.ch / 2]); check('the page shows behind a button\'s round corner', apart(c, page) < 3 && apart(m, page) > 20, [c, m]) }
  { const [c] = await pixel([a.x + a.cw - 3, a.y + 2]); check('and behind text', apart(c, page) < 3, c) }

  // Light or dark as the page is: the darkest or palest pixel of the paragraph.
  const ink = async () => { const w = await W('text'), pts = []; for (let i = 0; i < 160; i++) pts.push([w.x + 10 + i, w.y + 17]); const c = await pixel(...pts); return c.reduce((m, v) => apart(v, page) > apart(m, page) ? v : m, page) }
  const root = async v => { await js(`document.documentElement.style.colorScheme='${v}'`); await sleep(350); return ink() }
  const media = async v => { await send('Emulation.setEmulatedMedia', {features: [{name: 'prefers-color-scheme', value: v}]}); await sleep(350); return ink() }
  const L = c => c[0] + c[1] + c[2]
  const none = await ink(); await media('dark'); const noneDark = await ink(); await media('light')
  check('a page that declares nothing gets the light theme, readable on it', L(none) < 250, none)
  check('also when the reader\'s system is dark, as the browser does for the page itself', L(noneDark) < 250, noneDark)
  const dk = await root('dark'); await shot('scheme-dark.png'); check('a page that turns dark later gets the dark theme', L(dk) > 640, dk)
  await root('light dark'); const sysD = await media('dark'), sysL = await media('light'); check('a page that takes both follows the reader\'s system, live', L(sysD) > 640 && L(sysL) < 250, [sysD, sysL])
  await js(`document.getElementById('text').parentNode.style.colorScheme='';document.head.insertAdjacentHTML('beforeend','<style>.night{color-scheme:dark}</style>');document.getElementById('text').classList.add('night')`); await sleep(350); const cls = await ink()
  await js(`document.getElementById('text').classList.remove('night')`); await sleep(350); check('a class on an element around it is enough', L(cls) > 640 && L(await ink()) < 250, cls)
  await root('')

  const y0 = await under('after-text'); await js(`document.getElementById('text').style.width='200px'`); await sleep(400)
  let n1 = await W('text'), y1 = await under('after-text'); await shot('narrow.png')
  check('a narrower element gets taller and the page moves down', n1.cw === 200 && n1.ch > a.ch * 1.5 && Math.abs((y1 - y0) - (n1.ch - a.ch)) < 1, [n1, y0, y1])
  await js(`document.getElementById('text').style.width='400px'`); await sleep(400)
  check('and back', (await W('text')).ch === a.ch, await W('text'))
  await call(`m.settext('text','short')`); const sh = await W('text')
  check('changing the text changes the height', sh.ch < a.ch && sh.ch > 10, sh)
  await call(`m.settext('text','')`)

  const drag = await js(`(async()=>{const e=document.getElementById('text'),c=e.querySelector('canvas'),k=devicePixelRatio;let off=0,n=0,worst=0;await m.settext('text','');
    for(let i=0;i<60;i++){e.style.width=(400-i*3)+'px';await new Promise(r=>requestAnimationFrame(r));n++;const d=Math.abs(c.width-c.getBoundingClientRect().width*k);if(d>1)off++;worst=Math.max(worst,d)}return [n,off,worst]})()`)
  console.log('INFO  while the page changes the width each frame:', drag[1], 'of', drag[0], 'frames had a canvas of the last width, off by', drag[2], 'px at most')
  await js(`document.getElementById('text').style.width='400px'`); await sleep(400)

  // What Chrome shows, frame by frame, at a point the button always covers.
  const seen = async step => { cast.length = 0; const r = await rect('btn'); await send('Page.startScreencast', {format: 'png', everyNthFrame: 1})
    await js(`(async()=>{const e=document.getElementById('btn');for(let i=0;i<60;i++){${step};document.getElementById('field').value=i;await new Promise(r=>requestAnimationFrame(r))}e.style.width='220px'})()`); await sleep(200); await send('Page.stopScreencast')
    const frames = [...cast]; await js('window.fr=[]'); for (const d of frames) await js(`(async()=>{const i=new Image;i.src='data:image/png;base64,${d}';await i.decode();const c=new OffscreenCanvas(i.width,i.height).getContext('2d');c.drawImage(i,0,0);const k=i.width/innerWidth;fr.push([...c.getImageData(${r[0] + 30}*k|0,${r[1] + r[3] / 2}*k|0,1,1).data].slice(0,3).join())})()`)
    const got = await js('fr'), page = got.filter(v => v === '238,246,232').length; return [got.length, page, [...new Set(got)].slice(0, 4)] }
  const still = await seen(''), moving1 = await seen(`e.style.width=(220-i)+'px'`), gone = await seen(`e.style.visibility=i<59?'hidden':'visible'`)
  console.log('INFO  frames shown, and those where the button was missing: still', still.slice(0, 2).join('/'), ' resizing', moving1.slice(0, 2).join('/'), ' hidden on purpose', gone.slice(0, 2).join('/'), JSON.stringify(moving1[2]))
  check('resizing never shows it blank', moving1[0] > 10 && moving1[1] === 0 && gone[1] > 10, [still, moving1, gone])

  const menuOf = async id => { const w = await W(id); await click(w.x + 60, w.y + w.ch / 2); const q = await pops(); const [c] = q.length ? await pixel([q[0][1] + q[0][3] / 2, q[0][2] + q[0][4] * .75]) : [[0, 0, 0]]; await shot('menu-' + id + '.png'); await key('Escape', 27); return [q.length, c] }
  const dark = await menuOf('sel1'), light = await menuOf('sel2')
  check('a widget with a light theme opens a light menu, its neighbour a dark one', dark[0] === 1 && light[0] === 1 && Math.max(...dark[1]) < 90 && Math.min(...light[1]) > 200, [dark, light])
  const face = async id => { const w = await W(id); return (await pixel([w.x + w.cw / 2, w.y + 6]))[0] }
  const f0 = await face('sel1'); await call(`m.theme('sel1',true)`); const f1 = await face('sel1'), other = await face('sel2')
  check('the theme can change later', Math.min(...f1) > 200 && Math.max(...f0) < 90, [f0, f1, other])
  await call(`m.theme('sel1',false)`); check('and go back to the page\'s', apart(await face('sel1'), f0) < 3, await face('sel1'))

  await call(`m.content('btn','text')`); check('the content can be replaced', (await W('btn')).ch > b.ch, await W('btn')); await call(`m.content('btn','button')`)
  b = await W('btn'); await click(b.x + b.cw / 2, b.y + b.ch / 2); check('a button works', (await call('m.state()')).taps.btn === 1, await call('m.state()'))

  await js(`document.getElementById('hid').style.display='block'`); await sleep(400); const hid = await W('hid'); await shot('hidden-shown.png')
  check('an element hidden at first is sized when the page shows it', hid.cw === 300 && hid.ch > 60 && hid.ph === Math.round(hid.ch * dpr), hid)
  const late = await call(`m.mount('late','keep')`); check('mounting later, in a new element', (await W('late'))?.ch > 10, await W('late'))
  await call(`m.unmount('late')`); check('unmounting takes the canvas off', await W('late') === null, await W('late'))
  await call(`m.mount('late','keep')`); const lt = await W('late'); await shot('again.png')
  { const w = await W('late'); await click(w.x + 40, w.y + w.ch / 2); check('the same widget can be mounted again, and works', lt.ch > 10 && (await call('m.state()')).taps.keep === 1, [lt, await call('m.state()')]) }

  let s = await call('m.state()'); const mem0 = s.mem, all = s.ids
  for (let i = 0; i < 30; i++) { await js(`m.mount('late2','select')`); await sleep(60); await js(`m.unmount('late2')`); await sleep(30) }
  s = await call('m.state()'); console.log('INFO  30 mounts and unmounts: wasm memory', (mem0 / 1e6).toFixed(0), 'to', (s.mem / 1e6).toFixed(0), 'MB; live heap', s.heap0, s.heap, 'KB')
  check('30 mounts and unmounts leave no canvas and one GPU device', s.ids.length === all.length && s.devices === 1 && await js(`document.querySelectorAll('canvas').length`) === all.length, s)
  for (const id of s.ids) await js(`m.unmount('${id}')`); await sleep(500)
  check('with nothing mounted the app goes on', (await call('m.state()')).ids.length === 0 && await js(`document.querySelectorAll('canvas').length`) === 0, await call('m.state()'))
  await call(`m.mount('btn','button')`); b = await W('btn'); const t0 = (await call('m.state()')).taps.btn; await click(b.x + b.cw / 2, b.y + b.ch / 2); await shot('last.png')
  check('and mounts again', b.ch > 10 && (await call('m.state()')).taps.btn === t0 + 1, [b, await call('m.state()')])
  console.log('LOGS', logs.length ? logs.slice(0, 8).map(l => l.slice(0, 500)).join('\n     ') : 'none')
} catch (e) { failed++; console.log('ERROR', String(e), logs.slice(0, 3).join(' ').slice(0, 1500)) } finally { chrome.kill(); srv.close(); await sleep(300); fs.rmSync(prof, {recursive: true, force: true}) }
console.log(failed ? `DONE ${failed} failed` : 'DONE all passed'); process.exit(0)
