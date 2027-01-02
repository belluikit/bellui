// run.mjs <probe.wasm> [-software] [-ratio n] [-secs n] [-poke] [NAME=value ...]
//
// Runs an app in a Chrome of its own with the check of partial repaint on, until
// it says "PROBE done", and prints what the check said. From the repository root:
//
//	GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o p.wasm ./hack/partialprobe
//	node hack/partialprobe/run.mjs p.wasm
//	node hack/partialprobe/run.mjs p.wasm PROBE_FAULT=1    # the control: it must find the fault
//
// Built with -tags gl it is the WebGL painter, which needs a gl-js whose
// ReadPixels works in a browser (belluikit/gl-js#4). -software draws without the GPU.
// -poke moves the mouse about, clicks and presses Tab meanwhile, for an app that
// does not do it all by itself, such as the gallery with a tour of its pages.
// BELLUI_PARTIAL_VERIFY=7 checks every 7th frame, so that faults can add up.
// It ends with 1 unless there was a check and none found a mismatch.
import {open, sleep} from '../webmountprobe/browser.mjs'

const args = process.argv.slice(2), options = {page: '../partialprobe/page.html'}
const env = new URLSearchParams({BELLUI_PARTIAL_VERIFY: '1'})
const wasm = args.shift()
let secs = 90, poke = false
while (args.length) {
  const a = args.shift()
  if (a === '-software') options.software = true
  else if (a === '-ratio') options.ratio = +args.shift()
  else if (a === '-poke') poke = true
  else if (a === '-secs') secs = +args.shift()
  else env.set(...a.split('='))
}
options.query = '?' + env

await open(wasm, async p => {
  const end = Date.now() + secs * 1000
  let pokes = 0
  const use = async () => {
    const n = ++pokes, x = 30 + n * 137 % 900, y = 75 + n * 89 % 650
    await p.mouse('mouseMoved', x, y, {button: 'none'})
    await sleep(40)
    if (n % 3 === 0) {
      await p.mouse('mousePressed', x, y, {buttons: 1})
      await sleep(40)
      await p.mouse('mouseReleased', x, y)
    }
    if (n % 4 === 0) await p.key('Tab', 9)
    if (n % 15 === 0) await p.key('Escape', 27)
  }
  while (!p.logs.some(l => l.includes('PROBE done'))) {
    if (Date.now() > end || p.logs.some(l => /EXCEPTION|panic:/.test(l))) break
    await (poke ? use() : sleep(250))
  }
  if (poke) console.log(pokes, 'pokes')
  await sleep(1000)
  const lines = p.logs.join('\n').split('\n').filter(l => /PARTIAL_VERIFY|PROBE|EXCEPTION|panic|rror/.test(l))
  console.log(lines.slice(0, 20).join('\n'))
  if (lines.length > 20) console.log('...\n' + lines.slice(-6).join('\n'))
  const last = lines.filter(l => l.includes('summary:')).at(-1) ?? ''
  const [checks, wrong] = ['checks', 'mismatches'].map(n => +(last.match(n + '=(\\d+)')?.[1] ?? -1))
  const ok = lines.some(l => l.includes('PROBE done')) && checks > 0 && wrong === 0
  console.log(ok ? 'PASS' : 'FAIL', `${checks} checks, ${wrong} mismatches`)
  process.exitCode = ok ? 0 : 1
}, options)
process.exit()
