// drive.mjs <probe.wasm> [-software] [-gl] [-ratio n] [-slow n] [-shots dir] [input|page|removed|lost|frames|popups ...]
//
// Uses the page as a reader would and checks what the widgets and the page do.
// Each part has a browser of its own. -software is for a machine with no
// GPU, -gl for an app built with -tags gl. -slow n gives the page an n-th of the
// processor's speed, as a busy CI machine does.
import path from 'node:path'
import {open, sleep} from './browser.mjs'

const args = process.argv.slice(2), options = {}
let shots = ''
const parts = []
const wasm = args.shift()
while (args.length) {
  const a = args.shift()
  if (a === '-software') options.software = true
  else if (a === '-gl') options.gl = true
  else if (a === '-ratio') options.ratio = +args.shift()
  else if (a === '-slow') options.slow = +args.shift()
  else if (a === '-shots') shots = args.shift()
  else parts.push(a)
}

let failed = 0, passed = 0
const check = (name, ok, got) => {
  ok ? passed++ : failed++
  console.log((ok ? 'PASS ' : 'FAIL ') + name + (ok ? '' : '  got ' + JSON.stringify(got)))
}
const shot = async (p, name) => { if (shots) await p.shot(path.join(shots, name + '.png')) }
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b)

const suites = {
  // The keyboard, the pointer and the wheel, between two canvases and the page.
  async input(p) {
    const start = await p.state()
    check('the app starts in the foreground, once', start.entered === 1 && start.exited === 0, start)
    check('no widget takes the keyboard from the page as it loads', await p.js('document.activeElement === document.body'), await p.js('document.activeElement.outerHTML'))
    await shot(p, 'input')

    await p.click('a', 'entry'); await p.type('abc')
    await p.click('b', 'entry'); await p.type('xy')
    let {a, b} = (await p.state()).panes
    check('typing reaches only the canvas with the keyboard', a.text === 'abc' && b.text === 'xy', [a.text, b.text])
    await p.click('a', 'entry'); await p.type('d')
    ;({a, b} = (await p.state()).panes)
    check('and goes on where it was after a return', a.text.length === 4 && a.text.includes('d') && b.text === 'xy', [a.text, b.text])
    await p.click('b', 'button'); await p.click('b', 'button')
    ;({a, b} = (await p.state()).panes)
    check('a click reaches only the canvas under it', a.taps === 0 && b.taps === 2, [a.taps, b.taps])
    await p.click('b', 'pass'); await p.type('pw'); await p.click('a', 'entry'); await p.type('e')
    ;({a, b} = (await p.state()).panes)
    check('a password stays in its field', b.pass === 'pw' && a.pass === '' && a.text.length === 5, [a, b])

    await p.click('b', 'entry')
    await p.send('Input.imeSetComposition', {text: 'に', selectionStart: 1, selectionEnd: 1})
    await p.send('Input.insertText', {text: '日'}); await sleep(300)
    ;({a, b} = (await p.state()).panes)
    check('composed text reaches the canvas with the keyboard', b.text.includes('日') && b.text.length === 3 && !a.text.includes('日'), [a.text, b.text])

    await p.click('a', 'choice'); const opened = (await p.state()).panes
    check('a pop-up opens on its own canvas', opened.a.popups === 1 && opened.b.popups === 0, opened); await shot(p, 'popup')
    await p.key('Tab', 9); check('Tab stays in an open pop-up', await p.js('document.activeElement.id') !== 'between' && (await p.state()).panes.a.popups === 1, await p.js('document.activeElement.outerHTML'))
    await p.key('Escape', 27)
    check('Escape closes it', (await p.state()).panes.a.popups === 0, (await p.state()).panes.a)

    const [lx, ly] = await p.at('b', 'list')
    await p.wheel(lx, ly, 120); ({a, b} = (await p.state()).panes)
    check('the wheel scrolls the list under it, not the page', b.scroll > 0 && a.scroll === 0 && await p.js('scrollY') === 0, [a.scroll, b.scroll, await p.js('scrollY')])
    const [ex, ey] = await p.at('b', 'button'), was = b.scroll
    await p.wheel(ex, ey, 100)
    check('over a button it scrolls the page', await p.js('scrollY') > 0 && (await p.state()).panes.b.scroll === was, await p.js('scrollY'))
    await p.click('b', 'button')
    check('a click lands right after the page scrolled', (await p.state()).panes.b.taps === 3, (await p.state()).panes.b.taps)
    await p.js('scrollTo(0,0)'); await sleep(200)
    const [ax, ay] = await p.at('a', 'list')
    await p.wheel(ax, ay, -100); check('a list at its top leaves the wheel to the page', (await p.state()).panes.a.scroll === 0, (await p.state()).panes.a.scroll)
    for (let i = 0; i < 12; i++) await p.wheel(ax, ay, 400)
    check('and so does one at its end', await p.js('scrollY') > 0, [await p.js('scrollY'), (await p.state()).panes.a.scroll])
    await p.js('scrollTo(0,0)'); await sleep(200)

    // A finger.
    const touch = async (type, x, y) => p.send('Input.dispatchTouchEvent', {type, touchPoints: type === 'touchEnd' ? [] : [{x, y}]})
    const swipe = async (x, y, by) => {
      await touch('touchStart', x, y)
      for (let i = 1; i <= 10; i++) { await touch('touchMove', x, y + by * i / 10); await sleep(16) }
      await touch('touchEnd'); await sleep(700)
    }
    const tapped = (await p.state()).panes.b.taps, at = await p.at('b', 'button')
    await Promise.all([touch('touchStart', ...at), touch('touchEnd')]); // together: a slow page's answer to the press would make it a long one
    await sleep(500)
    check('a finger taps', (await p.state()).panes.b.taps === tapped + 1, (await p.state()).panes.b.taps)
    const list = await p.at('b', 'list'), from = (await p.state()).panes.b.scroll
    await swipe(...list, 60); check('and scrolls a list, not the page', (await p.state()).panes.b.scroll !== from && await p.js('scrollY') === 0, [from, (await p.state()).panes.b.scroll, await p.js('scrollY')])
    await swipe(...at, -200); check('a swipe that nothing in the widget uses scrolls the page', await p.js('scrollY') > 0, [await p.js('scrollY'), (await p.state()).panes.b])
    await p.js('scrollTo(0,0)'); await sleep(300)
    check('without a tap', (await p.state()).panes.b.taps === tapped + 1, (await p.state()).panes.b.taps)

    const text = (await p.state()).panes.a.text
    await p.clickAt(...await p.js(`(r=>[r.left+5,r.top+5])(document.getElementById('before').getBoundingClientRect())`)); await p.type('q')
    check("the page's own field gets its typing", await p.js('document.getElementById("before").value') === 'q' && (await p.state()).panes.a.text === text, await p.state())
    await p.call('point', 'b'); await p.type('r')
    check('a field that code focuses leaves the keyboard with the page', await p.js('document.getElementById("before").value') === 'qr' && (await p.state()).panes.b.focus === 'entry' && !(await p.state()).panes.b.text.includes('r'), [await p.js('document.activeElement.outerHTML'), (await p.state()).panes.b])
    check('using the page never leaves the foreground', (await p.state()).exited === 0, await p.state())

    const where = async () => {
      const el = await p.js(`(e=>e.tagName==='CANVAS'?e.parentNode.id:(e.id||e.tagName))(document.activeElement)`)
      const ps = (await p.state()).panes
      if (el === 'dummyEntry' || el === 'dummyPasswordEntry' || el in ps) { const id = await p.js('window.canvasInUse'); return id + ':' + ps[id]?.focus }
      return el
    }
    await p.js(`document.addEventListener('focusin', e => { if (e.target.tagName === 'CANVAS') window.canvasInUse = e.target.parentNode.id })`)
    const there = [], back = []
    for (let i = 0; i < 20 && there.at(-1) !== 'after'; i++) { await p.key('Tab', 9); there.push(await where()) }
    const stops = there.filter(x => x.includes(':'))
    check('Tab goes through a, the page, b, and out', there[0] === 'a:entry' && there.includes('between') && there.includes('b:entry') && there.at(-1) === 'after' &&
      stops.filter(x => x[0] === 'a').length === stops.filter(x => x[0] === 'b').length && new Set(there).size === there.length, there)
    for (let i = 0; i < 20 && back.at(-1) !== 'before'; i++) { await p.key('Tab', 9, 8); back.push(await where()) }
    check('Shift+Tab goes the same way back', same(back, [...there.slice(0, -1).reverse(), 'before']), back)

    await p.call('focus', 'b'); await p.key('Tab', 9)
    check('the app can give a widget the keyboard', (await where()).startsWith('b:'), await where())
    await p.call('close', 'b'); check('closing a window takes its canvas away', await p.box('b') === null && (await p.state()).windows === start.windows - 1, await p.state())
    await p.click('a', 'button'); check('and leaves the other working', (await p.state()).panes.a.taps === 1, await p.state())
  },

  // Size, colours and lifetime.
  async page(p) {
    const ratio = options.ratio ?? 1, ground = [238, 246, 232]
    const apart = (a, b) => Math.max(...a.map((v, i) => Math.abs(v - b[i]))), sum = c => c[0] + c[1] + c[2]
    await p.js(`document.getElementById('text').scrollIntoView({block:'start'})`); await sleep(300)
    const top = id => p.js(`document.getElementById('${id}').getBoundingClientRect().top+scrollY`)
    const width = async (id, w) => { await p.js(`document.getElementById('${id}').style.width='${w}px'`); await sleep(400) }
    const text = await p.box('text'), btn = await p.box('btn')
    await shot(p, 'page')
    check('the canvas is as wide as the page makes its element', text.w === 400 && text.pw === Math.round(400 * ratio), text)
    check('and as tall as its text needs', text.h > 40 && text.element === text.h && text.ph === Math.round(text.h * ratio), text)
    const [corner, face, besideText] = await p.pixels([[btn.x + 1, btn.y + 1], [btn.x + 8, btn.y + btn.h / 2], [text.x + text.w - 3, text.y + 2]])
    check("the page shows behind a button's round corner, and behind text", apart(corner, ground) < 3 && apart(face, ground) > 10 && apart(besideText, ground) < 3, [corner, face, besideText])

    // The colour of the text: the pixel in its first lines furthest from the page's.
    const ink = async () => {
      const b = await p.box('text'), points = []
      for (let y = 8; y < 28; y += 2) for (let x = 0; x < 120; x++) points.push([b.x + 10 + x, b.y + y])
      return (await p.pixels(points)).reduce((far, c) => apart(c, ground) > apart(far, ground) ? c : far, ground)
    }
    const dark = c => sum(c) < 300, pale = c => sum(c) > 640
    const scheme = async v => { await p.js(`document.documentElement.style.colorScheme='${v}'`); await sleep(400); return ink() }
    const system = async v => { await p.send('Emulation.setEmulatedMedia', {features: [{name: 'prefers-color-scheme', value: v}]}); await sleep(400); return ink() }
    const plain = [await system('light'), await system('dark')]
    check('a page that says nothing gets light widgets, whatever the reader prefers', dark(plain[0]) && dark(plain[1]), plain)
    await system('light')
    const turned = await scheme('dark'); check('one that turns dark later gets dark ones', pale(turned), turned)
    await scheme('light dark')
    const both = [await system('dark'), await system('light')]; check('one that takes both follows the reader, live', pale(both[0]) && dark(both[1]), both)
    await p.call('light', 'text', true); const own = await scheme('dark'); check('SetTheme keeps its theme on a page that turns dark', dark(own), own)
    await p.call('light', 'text', false); const again = await ink(); check('and with nil the page decides again', pale(again), again)
    await p.js(`document.getElementById('text').style.display='none'`); await sleep(200); await scheme(''); await p.js(`document.getElementById('text').style.display=''`); await sleep(500)
    const shown = await ink(); check('a widget hidden while the page turned light is light when shown', dark(shown), shown)

    const before = await top('after-text'); await width('text', 200)
    const narrow = await p.box('text'), after = await top('after-text')
    check('a narrower element gets taller and the page moves down', narrow.w === 200 && narrow.h > text.h * 1.4 && Math.abs(after - before - (narrow.h - text.h)) < 1, [text, narrow, before, after])
    await width('text', 400); check('and back', (await p.box('text')).h === text.h, await p.box('text'))
    await p.call('text', 'text', 'short'); const short = await p.box('text')
    check('less text makes it shorter', short.h < text.h && short.h > 10, short)

    await p.call('content', 'btn', 'text'); const other = await p.box('btn')
    check('the content can be replaced', other.h > btn.h * 1.5, [btn, other]); await p.call('content', 'btn', 'button')
    await p.clickMiddle('btn'); check('a button works', (await p.state()).taps.btn === 1, await p.state())
    await p.js(`document.getElementById('hidden').style.display='block'`); await sleep(500); const hid = await p.box('hidden')
    check('an element hidden at first is sized when the page shows it', hid.w === 300 && hid.h > 40 && hid.ph === Math.round(hid.h * ratio), hid)

    const canvases = () => p.js(`document.querySelectorAll('canvas').length`), count = await canvases()
    await p.call('mount', 'late', 'kept'); check('a widget can be mounted later', (await p.box('late'))?.h > 10, await p.box('late'))
    await p.call('unmount', 'late'); check('unmounting leaves the element empty', await p.box('late') === null, await p.box('late'))
    await p.call('mount', 'late', 'kept'); await p.clickMiddle('late'); check('the same widget can be mounted again, and works', (await p.state()).taps.kept === 1, await p.state())
    await p.call('unmount', 'late')
    for (let i = 0; i < 20; i++) { await p.js(`probe.mount('late','pane')`); await sleep(40); await p.js(`probe.unmount('late')`) }
    check('20 more mounts leave no canvas and use one GPU device', await canvases() === count && await p.js('seen.devices') === (options.gl ? 0 : 1), [await canvases(), count, await p.js('seen')])
    await p.call('missing'); check('an element that does not exist is logged, not a crash', p.logs.some(l => l.includes('no such element')) && (await p.state()).windows > 0, p.logs)
    for (const id of ['a', 'b', 'text', 'btn', 'hidden']) await p.call('unmount', id)
    check('with nothing mounted the app goes on', await canvases() === 0 && (await p.state()).windows === 0, await p.state())
    await p.call('mount', 'btn', 'button'); await p.js(`document.getElementById('btn').scrollIntoView()`); await sleep(200); await p.clickMiddle('btn')
    check('and mounts again', (await p.state()).taps.btn === 2, await p.state())
  },

  // The page takes elements out without unmounting, and puts them back.
  async removed(p) {
    await p.js(`window.el = id => window['el_' + id] ??= document.getElementById(id); window.out = id => el(id).remove(); window.back = id => document.body.append(el(id))`)
    const held = async () => { await sleep(500); return p.js('({textures: seen.textures, bytes: seen.bytes})') }
    const picture = async id => { const b = await p.box(id); return p.pixels(Array.from({length: 80}, (_, i) => [b.x + b.w * (i + .5) / 80, b.y + b.h * (i * 7 % 80 + .5) / 80])) }
    await p.js(`el('a').style.position = 'absolute'; el('a').style.top = '90px'; el('a').style.left = '20px'`); await sleep(400)
    await p.click('a', 'entry'); await p.type('abc'); await p.click('b', 'entry'); await sleep(400)
    const before = await picture('a'), all = await held()
    await p.js(`window.shown = el('a').querySelector('canvas'); out('a')`); const without = await held()
    check('an element taken out gives back what it drew with', without.bytes < all.bytes && without.textures < all.textures, [all, without])
    const pixels = await p.js('shown.width'); check('and its canvas has no pixels left', pixels === 0, pixels)
    console.log(`INFO  textures: ${all.textures} of ${(all.bytes / 1e6).toFixed(1)} MB, without one of the forms ${without.textures} of ${(without.bytes / 1e6).toFixed(1)} MB`)
    await p.type('xy'); check('the other form works on', (await p.state()).panes.b.text === 'xy', (await p.state()).panes.b)
    await p.js(`back('a')`); await sleep(500); const after = await picture('a'); await shot(p, 'removed')
    check('put back, it looks the same', same(after, before), [before.slice(0, 9), after.slice(0, 9)])
    await p.click('a', 'entry'); await p.type('d'); check('with its text, and works', (await p.state()).panes.a.text.length === 4, (await p.state()).panes.a)
    await p.click('b', 'entry'); await sleep(400); const typed = await picture('a')

    await p.js(`window.lost = 0; { const f = GPUCanvasContext.prototype.unconfigure; GPUCanvasContext.prototype.unconfigure = function () { lost++; return f.call(this) } }`)
    await p.js(`out('a'); back('a')`); await sleep(400); check('moving an element frees nothing', await p.js('lost') === 0, await p.js('lost'))
    await p.js(`new Promise(ok => { out('a'); setTimeout(() => { back('a'); ok() }, 0) })`); await sleep(500)
    const quick = await picture('a'); check('put back at once by another task, it is drawn', same(quick, typed), [await p.js('lost'), typed.slice(0, 9), quick.slice(0, 9)])

    await p.js(`el('a').style.display = 'none'`); const hidden = await held()
    await p.js(`out('a')`); const gone = await held(); check('so does one that was hidden first', gone.bytes < hidden.bytes, [hidden, gone])
    await p.js(`back('a'); el('a').style.display = ''`); await sleep(500); const shown = await picture('a'); check('and is drawn when it is back and shown', same(shown, typed), [typed.slice(0, 9), shown.slice(0, 9)])

    await p.js(`{ const host = document.createElement('div'), inside = host.attachShadow({mode: 'open'}); host.id = 'host'; document.body.append(host); inside.append(el('a')) }`); const shadow = await held()
    await p.js(`el('a').remove()`); const left = await held(); check('and one in a shadow root', left.bytes < shadow.bytes, [shadow, left])

    await p.js(`for (const id of ['b', 'text', 'btn', 'hidden']) out(id)`); const none = await held(); check('with all taken out nothing is held', none.bytes === 0, none)
    await p.js(`for (const id of ['a', 'b', 'text', 'btn']) back(id)`); await sleep(600)
    const again = await picture('b'); check('and they come back', new Set(again.map(String)).size > 2 && (await p.state()).panes.b.text === 'xy', [await held(), again.slice(0, 9)])
    await p.js(`out('b')`); await sleep(300); await p.call('unmount', 'b'); check('one that is out can be unmounted', await p.js(`el('b').childElementCount`) === 0 && !(await p.state()).panes.b?.text, await p.state())
    for (const id of ['a', 'text', 'btn', 'hidden']) await p.call('unmount', id)
    await p.js(`document.body.append('nothing is mounted now')`); await sleep(300)
    await p.call('mount', 'late', 'pane'); const late = await held(); await p.js(`out('late')`); const over = await held()
    check('one mounted after all were unmounted is freed too', late.bytes > 0 && over.bytes === 0, [late, over])

    // The browser collects an element that nothing holds, and Go what it no longer uses.
    const collect = async () => { for (let i = 0; i < 4; i++) { await p.call('gc'); await p.send('HeapProfiler.collectGarbage'); await sleep(100) } return !!(await p.state()).panes.late }
    check('an element that the page still holds keeps its widget', await collect())
    await p.js(`back('late')`); await sleep(500)
    check('which is back in it', await p.js(`el('late').childElementCount === 1 && !!el('late').querySelector('canvas')`) && (await held()).bytes > 0, await held())
    check('and stays, with the stand-in collected', await collect())
    await p.js(`out('late'); window.el_late = null`); await sleep(300)
    check('one that the page has let go of is unmounted', !await collect(), await p.state())
  },

  // The browser takes the GPU device away, as it does after a driver reset.
  async lost(p) {
    const boxes = [await p.box('a'), await p.box('b')]
    // How many colours a row of points across each form has: 1 when it is blank.
    const seenIn = async () => Promise.all(boxes.map(async b => new Set((await p.pixels(Array.from({length: 60}, (_, i) => [b.x + b.w * (i + .5) / 60, b.y + b.h * (i + .5) / 60]))).map(String)).size))
    const start = await seenIn(); check('two forms are shown', Math.min(...start) > 2, start)
    await p.click('a', 'entry'); await p.type('abc')
    const before = await seenIn()
    await p.js('gpuDevice.destroy()'); await sleep(1500)
    const idle = await seenIn(); await shot(p, 'lost'); check('both are shown again, with nothing done on the page', same(idle, before), [before, idle])
    check('with one new GPU device', await p.js('seen.devices') === 2, await p.js('seen.devices'))
    await p.type('d'); const typed = await seenIn()
    check('and work as before', (await p.state()).panes.a.text === 'abcd' && Math.min(...typed) > 2, [(await p.state()).panes.a, typed])
    await p.call('animate', 'a', 'b'); await sleep(300); await p.js('gpuDevice.destroy()'); await sleep(1000); await p.call('animate')
    const moving = await seenIn(); check('so do two that were changing', Math.min(...moving) > 2 && await p.js('seen.devices') === 3, [moving, await p.js('seen.devices')])
  },

  // Two canvases that change every frame, or one of them.
  async frames(p) {
    const rate = async ids => {
      await p.call('animate', ...ids); await sleep(500)
      const from = await p.js('({at: performance.now(), ...structuredClone(seen)})'); await sleep(3000)
      const to = await p.js('({at: performance.now(), ...structuredClone(seen)})'), per = n => n / (to.at - from.at) * 1000
      const r = {a: per(to.paints.a - from.paints.a), b: per(to.paints.b - from.paints.b), waits: per(to.waits - from.waits)}
      console.log(`INFO  animating ${ids.join('+')}: a ${r.a.toFixed(1)}, b ${r.b.toFixed(1)} paints a second, ${r.waits.toFixed(1)} frames asked for`)
      return r
    }
    const one = await rate(['b']); check('one canvas changes while the other is not painted', one.a === 0 && one.b > 5, one)
    const both = await rate(['a', 'b']); check('two change together', both.a > 5 && Math.abs(both.a - both.b) < 2, both)
    check('and wait for one frame, not one each', both.waits < both.a * 1.3 + 2, both)
    if (!options.software) check('at the speed of one', both.a > one.b * 0.9, [one, both])
    const s = (await p.state()).panes; check('each shows its own count', s.a.beats > 0 && s.b.beats > s.a.beats, [s.a.beats, s.b.beats])
    check('with one GPU device', await p.js('seen.devices') === 1, await p.js('seen'))
  },

  // Pop-ups that don't fit in their canvas. A WebGL build cuts them off there.
  async popups(p) {
    const [W, H] = await p.js('[document.documentElement.clientWidth, innerHeight]'), ratio = options.ratio ?? 1
    const apart = (a, b) => Math.max(...a.map((v, i) => Math.abs(v - b[i])))
    // The canvases pop-ups are on.
    const pops = () => p.js(`[...document.querySelectorAll('[data-bellui=popup]')].map(e=>{const r=e.getBoundingClientRect();return {in:e.parentNode.id,x:r.left,y:r.top,w:r.width,h:r.height,pw:e.width,ph:e.height}})`)
    const of = async id => (await p.state()).openers[id]
    // none waits for what id opened to be off the page. That takes a fade and a
    // frame, 0.1 s on an idle machine and over 0.25 s on a busy one.
    const none = async id => {
      for (const from = Date.now(); ; await sleep(20)) {
        const waited = Date.now() - from
        if ((await of(id)).popups === 0 && (await pops()).length === 0) {
          if (waited > 20) console.log(`INFO  ${id} was closed ${waited} ms after the usual wait`)
          return true
        }
        if (waited > 2000) return false
      }
    }
    const middle = async css => p.js(`(r=>[r.left+r.width/2,r.top+r.height/2])(document.querySelector('${css}').getBoundingClientRect())`)
    // on is where the page shows a part of what an opener opened.
    const on = async (id, part) => { const b = await p.box(id), r = (await of(id))[part]; return {x: b.x + r[0], y: b.y + r[1], w: r[2], h: r[3]} }
    const show = async (id, what) => { await p.call('show', id, what); await sleep(500) }
    const scroll = async y => { await p.js(`scrollTo(0,${y})`); await sleep(500) }
    const covers = b => b && Math.abs(b.x) < 1 && Math.abs(b.y) < 1 && Math.abs(b.w - W) < 1.1 && Math.abs(b.h - H) < 1.1
    const inView = b => b && b.x >= -.5 && b.y >= -.5 && b.x + b.w <= W + .5 && b.y + b.h <= H + .5

    // A menu.
    await p.clickMiddle('sel'); let [m] = await pops(), b = await p.box('sel'); await shot(p, 'menu')
    check('a menu is shown whole, past its canvas and the box that clips it', m?.h > 120 && m.pw === Math.round(m.w * ratio), m)
    const under = await p.js(`document.elementFromPoint(${b.x + 100},${b.y + b.h + 60}).dataset.bellui`)
    check('above an element with a high z-index', under === 'popup', under)
    const row = await p.pixels([...Array(60)].map((_, i) => [b.x + 10 + i, b.y + b.h + 17 + 42]))
    check('its choices are drawn there', row.some(c => apart(c, row[0]) > 60), row.slice(0, 20))
    await p.clickAt(b.x + 60, b.y + b.h + 17 + 42 * 2); let s = await of('sel')
    check('a click on a choice outside the canvas picks it', s.picked === 'three', s)
    check('the menu and its canvas go, and the page got no click', await none('sel') && !(await p.js('window.hits')), [s, await pops(), await p.js('window.hits')])
    await p.clickMiddle('sel'); await p.key('ArrowDown', 40); await p.key('Enter', 13); s = await of('sel')
    check('the arrow keys and Enter choose', s.picked !== 'three' && await none('sel'), s)
    await p.clickMiddle('sel'); await p.key('Escape', 27); check('Escape closes it', await none('sel'), await pops())
    await p.clickMiddle('sel'); await p.clickAt(600, 500); check('so does a click on the page', await none('sel'), await pops())
    await p.clickMiddle('sel'); await p.clickAt(...await middle('#field'))
    check('and one in a page field, which gets the keyboard', await none('sel') && await p.js('document.activeElement.id') === 'field', await p.js('document.activeElement.id'))
    await p.clickMiddle('sel'); await p.clickMiddle('right'); check('and one on another widget, which gets it too', await none('sel') && (await of('right')).taps === 1, await p.state())
    await p.clickMiddle('sel'); await p.wheel(600, 500, 100); check('scrolling the page closes it', await none('sel') && await p.js('scrollY') > 0, [await pops(), await p.js('scrollY')]); await scroll(0)
    await p.clickMiddle('low'); [m] = await pops(); check('at the bottom of the page it stays in view', inView(m) && m.h > 120, m); await p.key('Escape', 27)
    await p.clickMiddle('any'); await p.clickMiddle('any'); check('a widget goes on working after others opened menus', (await of('any')).taps === 2, await of('any'))

    // Its theme.
    await p.clickMiddle('drk'); b = await p.box('drk'); const face = (await p.pixels([[b.x + 190, b.y + b.h + 60]]))[0]; await shot(p, 'dark')
    check('a dark widget opens a dark menu', face[0] + face[1] + face[2] < 240, face); await p.key('Escape', 27)

    // A submenu, beside a widget at the right edge.
    await p.clickMiddle('right'); await show('right', 'menu'); await p.key('ArrowDown', 40); await p.key('ArrowDown', 40); await p.key('ArrowRight', 39); [m] = await pops(); await shot(p, 'submenu')
    check('a submenu stays in view', inView(m) && m.w > 100, m); await p.key('Enter', 13); check('and works', (await of('right')).picked === 'deep' && await none('right'), await of('right'))

    // Dialogs.
    const spot = [600, 720], bright = (await p.pixels([spot]))[0]
    await p.clickMiddle('dlg'); [m] = await pops(); await shot(p, 'dialog')
    const [dim, dim2] = await p.pixels([spot, [W - 20, 60]])
    check('a dialog covers the page in view', (await pops()).length === 1 && covers(m), [m, W, H])
    check('the page shows through, dimmed', apart(dim, bright) > 40 && apart(dim, dim2) < 4, [bright, dim, dim2])
    const [body] = await p.pixels([[W / 2 - 100, H / 2 + 60]]); check('a light widget opens a light dialog', body[0] > 200, body)
    await p.clickAt(...await middle('#pagebtn')); check('the page under it gets no clicks', !(await p.js('window.hits')) && (await of('dlg')).popups === 1, [await p.js('window.hits'), await of('dlg')])
    await p.key('Escape', 27); check('Escape closes it', await none('dlg') && (await of('dlg')).answered === 'no', await of('dlg'))
    await p.clickMiddle('frm'); let f = await on('frm', 'name')
    check('a form is in the middle of the page', Math.abs(f.y - H / 2) < 120 && f.w > 60, f)
    const [box, line, ground] = await p.pixels([[f.x + f.w / 2, f.y + 8], [f.x + f.w / 2, f.y + f.h - 1.5], [f.x + f.w / 2, f.y - 8]])
    check('its field is drawn', apart(box, ground) > 4 && apart(line, ground) > 40, [box, line, ground])
    await p.type('ab'); if (!(await of('frm')).text) { await p.clickAt(f.x + f.w / 2, f.y + f.h / 2); await p.type('ab') }
    await shot(p, 'form'); check('and takes text', (await of('frm')).text === 'ab', await of('frm'))
    await p.key('Tab', 9); check('Tab stays in the dialog', await p.js(`!['field','pagebtn'].includes(document.activeElement.id)`) && (await of('frm')).popups > 0, await p.js('document.activeElement.outerHTML'))
    await scroll(60); [m] = await pops(); f = await on('frm', 'name')
    check('it stays over the page when that scrolls', covers(m) && Math.abs(f.y - H / 2) < 120, [m, f])
    await p.js(`document.getElementById('push').style.height='0';document.body.style.paddingTop='70px'`); await sleep(500); f = await on('frm', 'name')
    await p.clickAt(f.x + f.w / 2, f.y + f.h / 2); await p.type('c')
    check('and when the page moves the widget with no scroll', covers((await pops())[0]) && Math.abs(f.y - H / 2) < 120 && (await of('frm')).text.includes('c'), [await pops(), f, await of('frm')])
    await p.key('Escape', 27); await p.js(`document.body.style.paddingTop=''`); await scroll(0)

    // What opens at an edge.
    const at = async what => { await show('any', what); await shot(p, what); return on('any', 'inside') }
    let i = await at('bottom'); check('a bottom sheet is at the bottom of the page', H - i.y < 200 && H - i.y > 0, i)
    await scroll(50); i = await on('any', 'inside'); check('and stays there when the page scrolls', H - i.y < 200 && H - i.y > 0 && (await of('any')).popups === 1, i); await scroll(0)
    await p.clickAt(i.x + 20, i.y + i.h + 20); check('its button works', (await of('any')).picked === 'inside', await of('any'))
    await p.clickAt(600, 300); check('a click on the page closes it', await none('any'), await pops())
    await p.clickMiddle('any'); await at('bottom-modal'); check('a modal one dims the page', covers((await pops())[0]), await pops())
    await p.key('Escape', 27); check('and closes', await none('any'), await pops())
    i = await at('side'); check('a side sheet is at the right edge, from the top', W - i.x < 420 && W - i.x > 0 && i.y < 60, i); await p.key('Escape', 27)
    await show('any', 'drawer'); await shot(p, 'drawer'); const [shut, far] = await p.pixels([[340, H - 60], [700, H - 60]])
    check('a drawer is at the left edge, over a dimmed page', covers((await pops())[0]) && apart(shut, far) > 20, [shut, far])
    await p.clickAt(600, 700); await sleep(400); check('a click beside it closes it', await none('any'), await pops())

    // What closes by itself.
    await show('any', 'toast'); [m] = await pops(); await shot(p, 'toast')
    check('a toast is at the bottom of the page', inView(m) && H - m.y - m.h < 40 && Math.abs(m.x + m.w / 2 - W / 2) < 8, m)
    const taps = (await of('any')).taps; await p.clickMiddle('any'); check('the widget works meanwhile', (await of('any')).taps === taps + 1, await of('any'))
    await p.wheel(...await (async () => { const b = await p.box('any'); return [b.x + 100, b.y + 10] })(), 60)
    ;[m] = await pops(); check('and the page scrolls, with the toast where it was', await p.js('scrollY') > 0 && m && H - m.y - m.h < 40, [await p.js('scrollY'), m]); await scroll(0)
    for (let n = 0; n < 60 && !(await none('any')); n++) await sleep(100)
    check('then it goes', await none('any'), await pops())
    await show('any', 'snackbar'); [m] = await pops(); await shot(p, 'snackbar'); await p.clickAt(m.x + m.w - 45, m.y + m.h / 2)
    check("a snackbar's button works", (await of('any')).picked === 'undo', [m, await of('any')])
    for (let n = 0; n < 20 && !(await none('any')); n++) await sleep(100)

    await p.call('forget', 'any'); i = await at('window'); check('one more window of the app opens over the page', inView(i) && Math.abs(i.y - H / 2) < 150, i)
    await p.clickAt(i.x + 20, i.y + i.h + 20); check('and works', (await of('any')).picked === 'inside', await of('any'))
    await p.call('unmount', 'any'); check('unmounting a widget takes its pop-ups along', (await pops()).length === 0, await pops())

    // A finger.
    const touch = (type, x, y) => p.send('Input.dispatchTouchEvent', {type, touchPoints: type === 'touchEnd' ? [] : [{x, y}]})
    const tap = async (x, y) => { await Promise.all([touch('touchStart', x, y), touch('touchEnd')]); await sleep(600) }
    b = await p.box('sel'); await tap(b.x + 60, b.y + b.h / 2); check('a finger opens a menu', (await pops()).length === 1, await pops())
    await tap(b.x + 60, b.y + b.h + 17 + 42); check('and picks from it', (await of('sel')).picked === 'two' && await none('sel'), await of('sel'))
    await tap(b.x + 60, b.y + b.h / 2); const r = await p.box('right'), had = (await of('right')).taps
    await tap(r.x + 100, r.y + r.h / 2); check('a tap on another widget closes it', await none('sel') && (await of('right')).taps === had + 1, await p.state())

    await p.call('mount', 'any', 'any'); await p.call('show', 'any', 'list'); await sleep(400)
    await touch('touchStart', W / 2, H / 2 + 60)
    for (let n = 1; n <= 10; n++) { await touch('touchMove', W / 2, H / 2 + 60 - 12 * n); await sleep(16) }
    await touch('touchEnd'); await sleep(700)
    check('a finger scrolls a list in a dialog, not the page', (await of('any')).scroll > 60 && await p.js('scrollY') === 0, [(await of('any')).scroll, await p.js('scrollY')])
    await p.call('unmount', 'any')

    // A page's own modal dialog.
    await p.js(`document.getElementById('modal').showModal()`); await sleep(500); await p.clickMiddle('own'); b = await p.box('own'); await shot(p, 'modal')
    await p.clickAt(b.x + 60, b.y + b.h + 17 + 42 * 2); check("a menu works in a page's modal dialog", (await of('own')).picked === 'three', await of('own'))
    await p.clickMiddle('own'); await p.js(`document.getElementById('modal').close()`); await sleep(500)
    check('hiding a widget hides its menu', (await pops()).every(e => e.w === 0) || (await pops()).length === 0, await pops())

    await p.clickMiddle('sel'); await p.key('Escape', 27)
    for (let n = 0; n < 12; n++) { await p.clickMiddle('sel'); await p.key('Escape', 27) }
    check('opening a menu many times leaves nothing, and one GPU device', await none('sel') && await p.js('seen.devices') === 1, [await pops(), await p.js('seen')])
  },
}
const pages = {popups: 'popups.html'}

for (const name of parts.length ? parts : Object.keys(suites).filter(x => !options.gl || !['popups', 'removed', 'lost', 'frames'].includes(x))) {
  console.log('---- ' + name)
  try {
    await open(wasm, async p => {
      try { await suites[name](p) } finally {
        const bad = p.logs.filter(l => /panic|EXCEPTION|fatal|deadlock/.test(l))
        check('the app logged no crash', bad.length === 0, bad)
        // Such a call waits for the main loop, which hangs the app if the browser
        // waits for the caller (#2242).
        const off = p.logs.filter(l => /Error in GUI call thread/.test(l))
        check('and no GUI call from the wrong goroutine', off.length === 0, off)
        if (p.logs.length) console.log('INFO  the page logged:\n      ' + p.logs.slice(0, 8).map(l => l.slice(0, 400)).join('\n      '))
      }
    }, {page: pages[name], ...options})
  } catch (e) { failed++; console.log('ERROR ' + String(e).slice(0, 1500)) }
}
console.log(failed ? `DONE ${failed} failed, ${passed} passed` : `DONE all ${passed} passed`)
process.exit(failed ? 1 : 0)
