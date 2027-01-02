// A page in a Chrome of its own, used through the DevTools protocol: the input
// events are the browser's own, not made by a script on the page.
import http from 'node:http'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import {spawn, execSync} from 'node:child_process'

export const sleep = ms => new Promise(r => setTimeout(r, ms))

function findChrome() {
  if (process.env.BELLUI_CHROME) return process.env.BELLUI_CHROME
  const mac = '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
  if (fs.existsSync(mac)) return mac
  for (const name of ['chromium', 'google-chrome', 'google-chrome-stable', 'chromium-browser']) {
    try { return execSync(`command -v ${name}`, {shell: '/bin/sh', stdio: ['ignore', 'pipe', 'ignore']}).toString().trim() } catch {}
  }
  throw Error('no Chrome or Chromium found; set BELLUI_CHROME')
}

// open serves page.html with the app in wasm, opens it, with query after its
// address, and calls use(page).
export async function open(wasm, use, {page = 'page.html', software = false, ratio = 1, slow = 1, query = ''} = {}) {
  const goroot = execSync('go env GOROOT').toString().trim()
  const files = {
    '/': [path.join(import.meta.dirname, page), 'text/html'],
    '/count.js': [path.join(import.meta.dirname, 'count.js'), 'text/javascript'],
    '/start.js': [path.join(import.meta.dirname, 'start.js'), 'text/javascript'],
    '/probe.wasm': [wasm, 'application/wasm'],
    '/wasm_exec.js': [path.join(goroot, 'lib/wasm/wasm_exec.js'), 'text/javascript'],
  }
  const server = http.createServer((q, r) => {
    const f = files[q.url.split('?')[0]]
    if (!f) { r.writeHead(404); return r.end() }
    r.writeHead(200, {'content-type': f[1]})
    fs.createReadStream(f[0]).pipe(r)
  })
  await new Promise(ok => server.listen(0, '127.0.0.1', ok))
  const profile = fs.mkdtempSync(path.join(os.tmpdir(), 'webmount-'))
  const args = ['--remote-debugging-port=0', '--user-data-dir=' + profile, '--window-size=1000,900',
    '--no-first-run', '--no-default-browser-check', '--force-device-scale-factor=' + ratio, '--enable-unsafe-webgpu']
  if (software) args.push('--no-sandbox', '--enable-features=Vulkan', '--use-webgpu-adapter=swiftshader')
  // On Linux a screenshot leaves out what WebGPU drew, except from a window
  // that Vulkan composites. So there it needs a display, such as Xvfb.
  if (software && process.platform === 'linux') args.push('--use-vulkan=swiftshader')
  else args.push('--headless=new', ...software ? ['--use-angle=swiftshader'] : [])
  const chrome = spawn(findChrome(), [...args, 'about:blank'], {stdio: ['ignore', 'ignore', 'pipe']})
  const gone = new Promise(r => chrome.on('exit', r))
  try {
    const port = await new Promise((ok, no) => {
      let out = ''
      chrome.stderr.on('data', d => { out += d; const m = out.match(/DevTools listening on ws:\/\/127\.0\.0\.1:(\d+)\//); if (m) ok(m[1]) })
      setTimeout(() => no(Error('Chrome did not start: ' + out)), 20000)
    })
    const target = await (await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, {method: 'PUT'})).json()
    const ws = new WebSocket(target.webSocketDebuggerUrl)
    await new Promise(r => ws.onopen = r)
    const p = pageOver(ws)
    await p.send('Runtime.enable')
    await p.send('Page.enable')
    await p.send('Page.bringToFront')
    await p.send('Page.navigate', {url: `http://127.0.0.1:${server.address().port}/${query}`})
    for (let i = 0; !(await p.js('!!window.ready')); i++) {
      if (i > 400) throw Error('the app did not start: ' + p.logs.join(' ').slice(0, 900))
      await sleep(100)
    }
    await sleep(700)
    if (slow > 1) await p.send('Emulation.setCPUThrottlingRate', {rate: slow})
    await use(p)
  } finally {
    chrome.kill()
    server.close()
    // A page with a file dialog open can keep Chrome from ending.
    const insist = setTimeout(() => chrome.kill('SIGKILL'), 5000)
    await gone
    clearTimeout(insist)
    // Chrome's helpers write to the profile for a moment after it exits.
    for (let i = 0; fs.existsSync(profile); i++) {
      try { fs.rmSync(profile, {recursive: true, force: true}) } catch (e) {
        if (i === 20) { console.log('INFO  the browser profile stays: ' + e); break }
        await sleep(250)
      }
    }
  }
}

function pageOver(ws) {
  let last = 0
  const waiting = {}, logs = []
  ws.onmessage = m => {
    m = JSON.parse(m.data)
    if (m.id) return waiting[m.id](m)
    if (m.method === 'Runtime.consoleAPICalled') logs.push(m.params.args.map(a => a.value ?? a.description).join(' '))
    if (m.method === 'Runtime.exceptionThrown') logs.push('EXCEPTION ' + JSON.stringify(m.params.exceptionDetails).slice(0, 500))
  }
  const send = (method, params = {}) => new Promise((ok, no) => {
    const id = ++last
    const late = setTimeout(() => no(Error(`no answer to ${method} ${params.expression ?? ''}; the page said: ${logs.slice(-3).join(' ').slice(0, 900)}`)), 15000)
    waiting[id] = m => { clearTimeout(late); m.error ? no(Error(method + ' ' + JSON.stringify(m.error))) : ok(m.result) }
    ws.send(JSON.stringify({id, method, params}))
  })
  const js = async expression => {
    const r = await send('Runtime.evaluate', {expression, awaitPromise: true, returnByValue: true})
    if (r.exceptionDetails) throw Error(expression + ': ' + JSON.stringify(r.exceptionDetails).slice(0, 300))
    return r.result.value
  }
  const p = {send, js, logs}
  // call runs probe.<name> and returns the app's state after it.
  p.call = async (name, ...args) => { const s = JSON.parse(await js(`probe.${name}(...${JSON.stringify(args)})`)); await sleep(350); return s }
  p.state = async () => JSON.parse(await js('probe.state()'))
  // box is the canvas in the element: its place on the page, and its size in pixels.
  p.box = id => js(`(e=>{const c=e.querySelector('canvas');if(!c)return null;const r=c.getBoundingClientRect();return {x:r.left,y:r.top,w:r.width,h:r.height,pw:c.width,ph:c.height,element:e.getBoundingClientRect().height}})(document.getElementById('${id}'))`)
  p.mouse = (type, x, y, more = {}) => send('Input.dispatchMouseEvent', {type, x, y, button: 'left', clickCount: 1, ...more})
  p.clickAt = async (x, y) => {
    await p.mouse('mouseMoved', x, y, {button: 'none'})
    await p.mouse('mousePressed', x, y, {buttons: 1})
    await p.mouse('mouseReleased', x, y)
    await sleep(450)
  }
  p.at = async (id, part) => { const b = await p.box(id), r = (await p.state()).panes[id].at[part]; return [b.x + r[0] + r[2] / 2, b.y + r[1] + r[3] / 2] }
  p.click = async (id, part) => p.clickAt(...await p.at(id, part))
  p.clickMiddle = async id => { const b = await p.box(id); await p.clickAt(b.x + b.w / 2, b.y + b.h / 2) }
  p.wheel = async (x, y, deltaY) => { await p.mouse('mouseWheel', x, y, {button: 'none', deltaX: 0, deltaY}); await sleep(500) }
  p.key = async (key, code, modifiers = 0) => {
    for (const type of ['rawKeyDown', 'keyUp']) await send('Input.dispatchKeyEvent', {type, key, code: key, windowsVirtualKeyCode: code, modifiers})
    await sleep(250)
  }
  p.type = async text => {
    for (const c of text) {
      const k = {key: c, code: 'Key' + c.toUpperCase(), windowsVirtualKeyCode: c.toUpperCase().charCodeAt(0)}
      await send('Input.dispatchKeyEvent', {type: 'keyDown', text: c, ...k})
      await send('Input.dispatchKeyEvent', {type: 'keyUp', ...k})
    }
    await sleep(250)
  }
  // pixels are the page's real colours at points, from a screenshot.
  p.pixels = async points => {
    const {data} = await send('Page.captureScreenshot')
    return js(`(async()=>{const i=new Image;i.src='data:image/png;base64,${data}';await i.decode();const c=new OffscreenCanvas(i.width,i.height).getContext('2d');c.drawImage(i,0,0);const k=i.width/innerWidth;return ${JSON.stringify(points)}.map(([x,y])=>[...c.getImageData(x*k|0,y*k|0,1,1).data].slice(0,3))})()`)
  }
  p.shot = async file => fs.writeFileSync(file, Buffer.from((await send('Page.captureScreenshot')).data, 'base64'))
  return p
}
