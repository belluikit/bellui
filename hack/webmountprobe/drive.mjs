// drive.mjs <probe.wasm> [-software] [-gl] [-ratio n] [-shots dir] [input|page|frames ...]
//
// Uses the page as a reader would and checks what the widgets and the page do.
// Each part has a browser of its own. -software is for a machine with no
// GPU, -gl for an app built with -tags gl.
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
    await touch('touchStart', ...at); await touch('touchEnd'); await sleep(500)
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
}

for (const name of parts.length ? parts : Object.keys(suites)) {
  console.log('---- ' + name)
  try {
    await open(wasm, async p => {
      try { await suites[name](p) } finally {
        const bad = p.logs.filter(l => /panic|EXCEPTION|fatal|deadlock/.test(l))
        check('the app logged no crash', bad.length === 0, bad)
        if (p.logs.length) console.log('INFO  the page logged:\n      ' + p.logs.slice(0, 8).map(l => l.slice(0, 400)).join('\n      '))
      }
    }, options)
  } catch (e) { failed++; console.log('ERROR ' + String(e).slice(0, 1500)) }
}
console.log(failed ? `DONE ${failed} failed, ${passed} passed` : `DONE all ${passed} passed`)
process.exit(failed ? 1 : 0)
