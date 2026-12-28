// The reading place (spec 11.1): a document opens where it was left.
import { act, useRef } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { goTo, keepStep, keyOf, lastTrace, setPlacesOf, stepIn, useReadingPlace, whereIs } from './place'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

// Every block has a height; what stands above it and how far the window is
// scrolled say where it is.
type Sec = [id: string, heights: number[]]
const TEXT: Sec[] = [['s-goals', [100, 300]], ['s-trace', [100, 400, 400]], ['general', [100, 900]]]
let scroll = 0
const top = (el: Element): number => {
  let y = 200
  for (const x of document.querySelectorAll('[data-h]')) {
    if (x === el || el.contains(x)) return y
    y += Number(x.getAttribute('data-h'))
  }
  return y
}
const height = (el: Element) => (el.hasAttribute('data-h') ? Number(el.getAttribute('data-h')) : [...el.querySelectorAll('[data-h]')].reduce((n, x) => n + Number(x.getAttribute('data-h')), 0))

function Page({ id, text = TEXT }: { id: string; text?: Sec[] }) {
  const page = useRef<HTMLDivElement>(null)
  useReadingPlace(page, id)
  return (
    <div ref={page}>
      <div className="doc-text">
        {text.map(([sec, hs]) => (
          <section className="sec" id={sec} key={sec}>
            {hs.map((h, i) => (
              <p key={i} data-h={h} />
            ))}
          </section>
        ))}
      </div>
    </div>
  )
}

let host: HTMLDivElement
let root: Root
const open = (id: string, text?: Sec[]) => act(async () => root.render(<Page key={id + Math.random()} id={id} text={text} />))
const read = async (y: number) => {
  window.dispatchEvent(new Event('wheel'))
  scroll = y
  window.dispatchEvent(new Event('scroll'))
  await new Promise((r) => setTimeout(r, 40))
}

describe('the reading place', () => {
  beforeEach(() => {
    const kept = new Map<string, string>()
    vi.stubGlobal('localStorage', { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v), removeItem: (k: string) => void kept.delete(k) })
    scroll = 0
    Object.defineProperty(window, 'scrollY', { configurable: true, get: () => scroll })
    vi.stubGlobal('scrollTo', (_x: number, y: number) => (scroll = y))
    vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
      const y = top(this) - scroll
      return { top: y, bottom: y + height(this), height: height(this) } as DOMRect
    })
    location.hash = '#/doc/a.md'
    setPlacesOf('')
    host = document.body.appendChild(document.createElement('div'))
    root = createRoot(host)
  })
  afterEach(() => {
    act(() => root.unmount())
    host.remove()
    location.hash = ''
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
  })

  it('is kept for each document, and a new one opens at its top', async () => {
    await open('a')
    await read(900)
    await open('b')
    expect(scroll).toBe(0)
    await read(500)
    await open('a')
    expect(scroll).toBe(900)
    await open('b')
    expect(scroll).toBe(500)
  })

  it('is the paragraph, also when the text before it has changed', async () => {
    await open('a')
    await read(900) // in the second paragraph of the trace
    await open('b')
    await open('a', [['s-new', [250]], ['s-goals', [100, 50]], TEXT[1], TEXT[2]])
    expect(scroll).toBe(900) // 250 more and 250 fewer above it
    await open('b')
    await open('a', [['s-new', [250]], ...TEXT])
    expect(scroll).toBe(1150)
  })

  it('is about as far down when the section is gone', async () => {
    await open('a')
    await read(900)
    await open('a', [TEXT[0], TEXT[2]])
    expect(scroll).toBe(900)
  })

  it('gives way to a place that the address names', async () => {
    await open('a')
    await read(900)
    await open('b')
    location.hash = '#/doc/a.md?at=general'
    await open('a')
    expect(scroll).toBe(0) // the page itself goes there
  })

  it('is given up at the top of the document', async () => {
    await open('a')
    await read(900)
    await read(0)
    await open('b')
    scroll = 700
    await open('a')
    expect(scroll).toBe(0)
  })

  it('is not lost by leaving before the page has settled', async () => {
    await open('a')
    await read(900)
    await open('a')
    scroll = 300 // the page was still short, and the browser moved it
    window.dispatchEvent(new Event('scroll'))
    await new Promise((r) => setTimeout(r, 40))
    await open('b')
    await open('a')
    expect(scroll).toBe(900)
  })

  it('goes to the section when the block is in a closed fold', async () => {
    await open('a')
    const page = host.firstElementChild as HTMLElement
    scroll = 900
    const at = whereIs(page)!
    expect(at.sec).toBe('s-trace')
    page.querySelectorAll('#s-trace p')[at.block].setAttribute('data-h', '0')
    scroll = 0
    goTo(page, at)
    expect(scroll).toBeGreaterThan(400)
  })

  it('knows the folder, the version, and the latest 200', () => {
    setPlacesOf('one')
    const one = keyOf('a.md')
    keepStep(one, 1, 'C2')
    expect([stepIn(one, 1), stepIn(one, 0), lastTrace(one, 2), lastTrace(one, 1)]).toEqual(['C2', undefined, 1, 0])
    setPlacesOf('two')
    expect(stepIn(keyOf('a.md'), 1)).toBeUndefined()
    expect(keyOf('a.md', 2)).not.toBe(keyOf('a.md'))
    for (let i = 0; i < 200; i++) keepStep(keyOf(i + '.md'), 0, 'x')
    expect(stepIn(one, 1)).toBeUndefined()
    expect(stepIn(keyOf('0.md'), 0)).toBe('x')
  })
})
