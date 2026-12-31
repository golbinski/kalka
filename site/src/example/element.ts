// <kalka-example>: the button Edit of a drawn example. React and the checker
// are loaded only when it is pressed.
import type { Checked, ExampleData } from '../../../web/src/Example'
import { isPacked, unpacking } from '../../../web/page/unpack'

const base = import.meta.env.BASE_URL.replace(/\/$/, '')

type Answer = (name: string, text: string, beside: string) => string
declare global {
  var Go: new () => { importObject: WebAssembly.Imports; run(i: WebAssembly.Instance): Promise<void> }
  var kalkaCheck: Answer | undefined
}

let checker: Promise<Answer> | undefined

/** loadChecker starts kalka's own checker, compiled to WebAssembly. */
async function loadChecker(): Promise<Answer> {
  await new Promise<void>((done, failed) => {
    const s = document.createElement('script')
    s.src = base + '/checker/wasm_exec.js'
    s.onload = () => done()
    s.onerror = () => failed(new Error('the checker did not load'))
    document.head.append(s)
  })
  const answer = await fetch(base + '/checker/checker.wasm.zst')
  if (!answer.ok || !answer.body) throw new Error('the checker did not load')
  let bytes = await answer.arrayBuffer()
  // A server may have unpacked it already.
  if (isPacked(new Uint8Array(bytes, 0, 2))) bytes = await new Response(new Blob([bytes]).stream().pipeThrough(unpacking())).arrayBuffer()
  const go = new Go()
  const { instance } = await WebAssembly.instantiate(bytes, go.importObject)
  void go.run(instance)
  if (!globalThis.kalkaCheck) throw new Error('the checker did not start')
  return globalThis.kalkaCheck
}

/** step goes a stop back or on in a drawn walkthrough: only the stop with
 * the class now is in sight. */
function step(target: Element) {
  const button = target.closest<HTMLElement>('[data-by]')
  const walk = button?.closest('[data-walk]')
  if (!button || !walk) return
  const stops = [...walk.querySelectorAll('.ex-stop')]
  const at = stops.findIndex((s) => s.classList.contains('now')) + Number(button.dataset.by)
  if (!stops[at]) return
  stops.forEach((s, i) => s.classList.toggle('now', i === at))
  walk.querySelector('[data-by="-1"]')!.setAttribute('aria-disabled', String(at === 0))
  walk.querySelector('[data-by="1"]')!.setAttribute('aria-disabled', String(at === stops.length - 1))
}

class KalkaExample extends HTMLElement {
  connectedCallback() {
    const root = this.shadowRoot
    const button = root?.querySelector<HTMLButtonElement>('[data-edit]')
    if (!root || !button) return
    root.querySelector('.ex-drawn')?.addEventListener('click', (e) => step(e.target as Element))
    button.addEventListener('click', () => void this.edit(root, button))
  }

  async edit(root: ShadowRoot, button: HTMLButtonElement) {
    const drawn = root.querySelector<HTMLElement>('.ex-drawn')!
    const live = root.querySelector<HTMLElement>('.ex-live')!
    const ex = JSON.parse(root.querySelector('script')!.textContent!) as ExampleData
    button.disabled = true
    button.textContent = 'Loading…'
    try {
      checker ??= loadChecker()
      const [answer, { editExample }] = await Promise.all([checker, import('../../../web/src/ExampleClient')])
      editExample(live, ex, (name, text, beside) => JSON.parse(answer(name, text, JSON.stringify(beside))) as Checked, () => {
        live.hidden = true
        drawn.hidden = false
        button.focus()
      })
      drawn.hidden = true
      live.hidden = false
      button.textContent = 'Edit'
    } catch {
      checker = undefined
      button.textContent = 'Could not load. Try again'
    }
    button.disabled = false
  }
}

customElements.define('kalka-example', KalkaExample)
