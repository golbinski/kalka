// The reading place (spec 11.1): a document opens where it was left. Kept is
// what was at the top of the window, not a distance from the top, so it is
// found again in a window of another width and after the text has changed.
import { useLayoutEffect, type RefObject } from 'react'
import type { Doc } from './api'

/** What was at the top: the section, the block in it, and how far the block's
 * top was from the window's; y is the way back when the section is gone. */
interface At {
  sec: string
  block: number
  off: number
  y: number
}

interface Kept {
  text?: At
  trace?: { index: number; step?: string }
}

const STORE = 'kalka.places'
const MOST = 200
/** Where reading starts, below the bars. */
const LINE = 110
/** How long what loads late may still move the text back to its place. */
const SETTLE = 3000

let root = ''
/** setPlacesOf says which folder the documents on screen are of. */
export function setPlacesOf(folder: string) {
  root = folder
}

/** keyOf names a document's place by its path in the folder on screen. */
export const keyOf = (rel: string, version?: number) => [root, rel, version || ''].join('\n')
export const placeKey = (doc: Pick<Doc, 'rel' | 'domain'>) => keyOf(doc.rel, doc.domain?.viewing)

function all(): [string, Kept][] {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(STORE) ?? '[]')
    return Array.isArray(v) ? v.filter((x) => Array.isArray(x) && typeof x[0] === 'string' && x[1]) : []
  } catch {
    return []
  }
}

const load = (key: string): Kept => all().find(([k]) => k === key)?.[1] ?? {}

function save(key: string, change: Kept) {
  const l = all()
  const next = { ...l.find(([k]) => k === key)?.[1], ...change }
  const rest = l.filter(([k]) => k !== key)
  try {
    // The latest first; the oldest are forgotten.
    localStorage.setItem(STORE, JSON.stringify((next.text || next.trace ? [[key, next], ...rest] : rest).slice(0, MOST)))
  } catch {
    /* a private window */
  }
}

const sections = (page: HTMLElement) => [...page.querySelectorAll<HTMLElement>('.doc-text > .sec')]
const blocks = (sec: HTMLElement) => [...sec.querySelectorAll<HTMLElement>('h1, h2, h3, h4, h5, h6, p, li, pre, tr, blockquote')]

/** whereIs is the place on screen, undefined at the top of the document. */
export function whereIs(page: HTMLElement): At | undefined {
  if (window.scrollY < 40) return undefined
  const secs = sections(page)
  const i = secs.findIndex((s) => s.getBoundingClientRect().bottom > LINE)
  const sec = secs[i < 0 ? secs.length - 1 : i]
  if (!sec) return undefined
  // In a closed fold a block has no height, and no place.
  const block = blocks(sec).findIndex((b) => b.getBoundingClientRect().height > 0 && b.getBoundingClientRect().bottom > LINE)
  const el = blocks(sec)[block] ?? sec
  return { sec: sec.id, block, off: Math.round(el.getBoundingClientRect().top), y: Math.round(window.scrollY) }
}

/** goTo scrolls to a place. */
export function goTo(page: HTMLElement, at: At) {
  const sec = at.sec ? sections(page).find((s) => s.id === at.sec) : sections(page)[0]
  const block = sec && blocks(sec)[at.block]
  const el = block && block.getBoundingClientRect().height > 0 ? block : sec
  const y = el ? window.scrollY + el.getBoundingClientRect().top - at.off : at.y
  if (Math.abs(y - window.scrollY) >= 1) window.scrollTo(0, y)
}

/** named: the address says where to go in the document. */
const named = () => new URLSearchParams(location.hash.split('?')[1] ?? '').has('at')

/** useReadingPlace opens the document where it was left, and keeps the place
 * while it is read. */
export function useReadingPlace(page: RefObject<HTMLElement | null>, key: string) {
  useLayoutEffect(() => {
    const el = page.current
    if (!el) return
    const at = named() ? undefined : load(key).text
    let holding = !!at
    let ro: ResizeObserver | undefined
    let now: { at: At | undefined } | undefined
    let frame = 0
    let timer: ReturnType<typeof setTimeout> | undefined

    const write = () => {
      clearTimeout(timer)
      timer = undefined
      if (now) save(key, { text: now.at })
      now = undefined
    }
    const scrolled = () => {
      if (holding || frame) return
      frame = requestAnimationFrame(() => {
        frame = 0
        now = { at: whereIs(el) }
        timer ??= setTimeout(write, 300)
      })
    }
    // The person moves on, and nothing moves the text any more.
    const inputs = ['wheel', 'touchstart', 'pointerdown', 'keydown'] as const
    const release = () => {
      holding = false
      ro?.disconnect()
      clearTimeout(settled)
      inputs.forEach((t) => window.removeEventListener(t, release, true))
    }
    const settled = setTimeout(release, SETTLE)

    if (at) {
      goTo(el, at)
      if (typeof ResizeObserver !== 'undefined') {
        ro = new ResizeObserver(() => goTo(el, at))
        ro.observe(el)
      }
      inputs.forEach((t) => window.addEventListener(t, release, { capture: true, passive: true }))
    } else {
      release()
      // The document before may have been further down.
      if (!named() && window.scrollY > 0) window.scrollTo(0, 0)
    }
    window.addEventListener('scroll', scrolled, { passive: true })
    window.addEventListener('pagehide', write)
    return () => {
      release()
      cancelAnimationFrame(frame)
      write()
      window.removeEventListener('scroll', scrolled)
      window.removeEventListener('pagehide', write)
    }
  }, [page, key])
}

/** keepStep keeps the trace that is open, and its chosen step. */
export function keepStep(key: string, index: number, step?: string) {
  save(key, { trace: { index, step } })
}

/** stepIn is the step chosen last in a trace of a document. */
export function stepIn(key: string, index: number): string | undefined {
  const t = load(key).trace
  return t?.index === index ? t.step : undefined
}

/** lastTrace is the trace of a document that was open last, of so many. */
export function lastTrace(key: string, count: number): number {
  const i = load(key).trace?.index ?? 0
  return i < count ? i : 0
}
