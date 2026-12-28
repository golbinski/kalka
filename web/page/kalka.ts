// kalka in the page: its own Go program, compiled to WebAssembly
// (tools/site/view), which reads the folder from GitHub and answers the
// requests the web UI would send to a kalka on the machine.
import type { Backend } from '../src/api'
import { memoryFS } from './memfs'

interface Program {
  /** The page's own query for an address on GitHub. */
  locate: (address: string) => Promise<{ query: string }>
  open: (query: string) => Promise<Opened>
  call: (method: string, path: string, body: string) => Promise<{ status: number; text: string }>
  events: (on: (type: string, data: string) => void) => void
}

/** Opened: the file the address names, "" for a folder; or why it could not
 * be read, with a link to look at. */
export interface Opened {
  file?: string
  error?: string
  link?: string
}

interface GoRuntime {
  importObject: WebAssembly.Imports
  run: (i: WebAssembly.Instance) => Promise<void>
}
declare global {
  var Go: new () => GoRuntime
  var kalkaReady: ((p: Program) => void) | undefined
}

/** NoWebAssembly: the browser cannot run the program. */
export class NoWebAssembly extends Error {}

const here = (file: string) => import.meta.env.BASE_URL + file

function script(src: string): Promise<void> {
  return new Promise((done, failed) => {
    const s = document.createElement('script')
    s.src = src
    s.onload = () => done()
    s.onerror = () => failed(new Error(src + ' did not load'))
    document.head.append(s)
  })
}

/** Loaded is how far the program is on its way here: the bytes that came,
 * and of how many, 0 when nobody says; then it starts. */
export type Loaded = { got: number; of: number } | 'starts'

/** BrokeOff: the program did not arrive in full. */
export class BrokeOff extends Error {}

let stopped = false
let program: Promise<Program> | undefined
let loaded: Loaded = { got: 0, of: 0 }
const following = new Set<(l: Loaded) => void>()
function tell(l: Loaded) {
  loaded = l
  following.forEach((on) => on(l))
}

/** follow tells on how far the program is, now and on each change. */
export function follow(on: (l: Loaded) => void): () => void {
  following.add(on)
  on(loaded)
  return () => void following.delete(on)
}

/** kalka starts the program, once. A start that failed can be tried again. */
export function kalka(): Promise<Program> {
  program ??= load().catch((e) => {
    program = undefined
    throw e
  })
  return program
}

async function load(): Promise<Program> {
  if (typeof WebAssembly !== 'object' || typeof DecompressionStream !== 'function') throw new NoWebAssembly()
  tell({ got: 0, of: 0 })
  // Go's files: its glue takes this filesystem, and has none of its own.
  ;(globalThis as { fs?: unknown }).fs = memoryFS((line) => console.log(line))
  const [wasm] = await Promise.all([arriving(), script(here('wasm_exec.js'))]).catch(() => {
    throw new BrokeOff()
  })
  const go = new Go()
  let instance: WebAssembly.Instance
  try {
    // Compiled while it arrives.
    instance = (await WebAssembly.instantiateStreaming(wasm, go.importObject)).instance
  } catch (e) {
    throw e instanceof WebAssembly.CompileError || e instanceof WebAssembly.LinkError ? new NoWebAssembly() : new BrokeOff()
  }
  return new Promise((ready, failed) => {
    globalThis.kalkaReady = ready
    go.run(instance).then(() => {
      stopped = true
      failed(new Error('kalka stopped'))
    }, failed)
  })
}

// arriving is the program as it comes in, unpacked, with its pieces
// counted. It is packed at build time: no server has to do it.
async function arriving(): Promise<Response> {
  const r = await fetch(here('kalka.wasm.gz'))
  if (!r.ok || !r.body) throw new BrokeOff()
  const pieces = r.body.getReader()
  const first = await pieces.read()
  // Some servers unpack a .gz on the way, and name the packed length.
  const packed = first.value?.[0] === 0x1f && first.value[1] === 0x8b
  const of = packed && !r.headers.get('content-encoding') ? Number(r.headers.get('content-length')) || 0 : 0
  let got = 0
  let piece = first
  const counted = new ReadableStream<Uint8Array<ArrayBuffer>>({
    async pull(to) {
      if (piece.done) {
        tell('starts')
        return to.close()
      }
      got += piece.value.length
      tell({ got, of })
      to.enqueue(piece.value)
      piece = await pieces.read()
    },
  })
  const bytes = packed ? counted.pipeThrough(new DecompressionStream('gzip')) : counted
  return new Response(bytes, { headers: { 'Content-Type': 'application/wasm' } })
}

/** inPage answers the web UI from the program. */
export function inPage(p: Program): Backend {
  const listening = new Set<(type: string, data: string) => void>()
  p.events((type, data) => listening.forEach((on) => on(type, data)))
  return {
    send: (method, path, body) =>
      stopped ? Promise.resolve({ status: 500, text: 'kalka stopped in this page. Load the page again.' }) : p.call(method, path, body ?? ''),
    events: (on) => {
      // One function a subscription, so that ending one leaves the others.
      const mine = (type: string, data: string) => on(type, data)
      listening.add(mine)
      return () => listening.delete(mine)
    },
  }
}
