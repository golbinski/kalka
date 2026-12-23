// The canvas the graph and the trace are drawn on (spec 11.1): dragged and
// scrolled to move, zoomed with the buttons, a pinch or Ctrl and the wheel.
// What floats over it has the class gfloat; the panels that can cover the
// drawing are gpanels. The view is kept out of React: a move only sets a
// transform.
import { useCallback, useEffect, useRef } from 'react'
import type { Box } from './graphLayout'
import { Icon } from './icons'

export interface View {
  x: number
  y: number
  s: number
}

/** This much of the drawing stays in sight, however far it is moved. */
const KEEP = 120

/** within is a view moved no further than that. */
export function within(v: View, b: Box, area: { w: number; h: number }): View {
  const axis = (p: number, lo: number, size: number, room: number) => {
    const keep = Math.min(KEEP, size * v.s, room)
    return Math.min(room - keep - lo * v.s, Math.max(keep - (lo + size) * v.s, p))
  }
  return { s: v.s, x: axis(v.x, b.x, b.w, area.w), y: axis(v.y, b.y, b.h, area.h) }
}

/** useCanvas moves a world inside an area, both drawn by the caller once
 * ready. fit gives the view for a size of the area, of everything with all;
 * bounds is what is drawn;
 * top is the room to leave for what floats at the top, and keep the node to
 * keep in sight when the area changes its size. */
export function useCanvas({
  ready,
  fit,
  bounds,
  top,
  keep = '',
}: {
  ready: boolean
  fit: (area: { w: number; h: number }, all: boolean) => View | null
  bounds: () => Box
  top: number
  keep?: string
}) {
  const page = useRef<HTMLDivElement>(null)
  const area = useRef<HTMLDivElement>(null)
  const world = useRef<HTMLDivElement>(null)
  const view = useRef<View>({ x: 0, y: 0, s: 1 })
  const fitNow = useRef(fit)
  fitNow.current = fit
  const boundsNow = useRef(bounds)
  boundsNow.current = bounds
  const keepNow = useRef(keep)
  keepNow.current = keep

  const look = useCallback((v: View) => {
    view.current = v
    if (world.current) {
      world.current.style.transform = `translate(${v.x}px, ${v.y}px) scale(${v.s})`
      // How far the top of the area is into the world, for what stays there.
      world.current.style.setProperty('--pin', `${Math.max(0, -v.y / v.s)}px`)
    }
    if (area.current) {
      area.current.style.backgroundPosition = `${v.x}px ${v.y}px`
      area.current.style.backgroundSize = `${24 * v.s}px ${24 * v.s}px`
    }
  }, [])
  // By hand: no further than the drawing's edge.
  const move = useCallback(
    (v: View) => {
      const el = area.current
      if (el) look(within(v, boundsNow.current(), { w: el.clientWidth, h: el.clientHeight }))
    },
    [look],
  )
  const refit = useCallback(
    (all = false) => {
      const el = area.current
      const v = el && fitNow.current({ w: el.clientWidth, h: el.clientHeight }, all)
      if (v) look(v)
    },
    [look],
  )
  const zoom = useCallback(
    (by: number, at?: { x: number; y: number }) => {
      const el = area.current
      if (!el) return
      const v = view.current
      const c = at ?? { x: el.clientWidth / 2, y: el.clientHeight / 2 }
      const s = Math.min(1.6, Math.max(0.15, v.s * by))
      move({ s, x: c.x - ((c.x - v.x) * s) / v.s, y: c.y - ((c.y - v.y) * s) / v.s })
    },
    [move],
  )

  /** bring moves the canvas so that a node is in sight, beside the panels. */
  const bring = useCallback(
    (id: string) => {
      const [el, a] = [world.current && byNode(world.current, id), area.current]
      if (!el || !a) return
      const [r, p] = [el.getBoundingClientRect(), a.getBoundingClientRect()]
      let [dx, dy] = [0, 0]
      if (r.left < p.left + 16) dx = p.left + 24 - r.left
      else if (r.right > p.right - 16) dx = p.right - 24 - r.right
      if (r.top < p.top + top) dy = p.top + top + 12 - r.top
      else if (r.bottom > p.bottom - 16) dy = p.bottom - 40 - r.bottom
      for (const f of a.querySelectorAll('.gpanel')) {
        const k = f.getBoundingClientRect()
        const covered = r.left + dx < k.right + 8 && r.right + dx > k.left - 8 && r.top + dy < k.bottom + 8 && r.bottom + dy > k.top - 8
        if (covered && k.right + 16 + r.width < p.right) dx = k.right + 16 - r.left
        else if (covered && k.left - 16 - r.width > p.left) dx = k.left - 16 - r.right
        else if (covered) dy = k.top - 20 - r.bottom
      }
      if (dx || dy) look({ ...view.current, x: view.current.x + dx, y: view.current.y + dy })
    },
    [look, top],
  )

  // A wheel moves the canvas, with Ctrl or ⌘ (or a pinch) it zooms; React's
  // own wheel listener cannot stop the page from scrolling.
  useEffect(() => {
    // The page ends at the bottom of the window, whatever banners are above it.
    const reach = () => {
      const p = page.current
      if (p) p.style.height = `calc(100vh - ${Math.round(p.getBoundingClientRect().top + window.scrollY)}px)`
    }
    reach()
    const observer = (f: () => void) => (typeof ResizeObserver === 'undefined' ? undefined : new ResizeObserver(f))
    const above = document.querySelector('.banners')
    const bo = observer(reach)
    if (above) bo?.observe(above)
    const el = area.current
    const wheel = (e: WheelEvent) => {
      if (!el || (e.target as Element).closest('.gfloat')) return
      e.preventDefault()
      const r = el.getBoundingClientRect()
      if (e.ctrlKey || e.metaKey) zoom(Math.exp(-e.deltaY * 0.01), { x: e.clientX - r.left, y: e.clientY - r.top })
      else move({ ...view.current, x: view.current.x - e.deltaX, y: view.current.y - e.deltaY })
    }
    el?.addEventListener('wheel', wheel, { passive: false })
    const ro = observer(() => {
      refit()
      if (keepNow.current) bring(keepNow.current)
    })
    if (el) ro?.observe(el)
    return () => {
      el?.removeEventListener('wheel', wheel)
      ro?.disconnect()
      bo?.disconnect()
    }
  }, [ready, refit, move, zoom, bring])

  const drag = useRef<{ x: number; y: number; from: View; on: boolean } | null>(null)
  const dragged = useRef(false)
  /** For the area. A click that ends a drag has dragged.current set. */
  const handlers = {
    onPointerDown: (e: React.PointerEvent) => {
      dragged.current = false
      if (e.button === 0 && !(e.target as Element).closest('.gfloat')) drag.current = { x: e.clientX, y: e.clientY, from: view.current, on: false }
    },
    onPointerMove: (e: React.PointerEvent) => {
      const d = drag.current
      if (!d) return
      const [dx, dy] = [e.clientX - d.x, e.clientY - d.y]
      if (!d.on && Math.hypot(dx, dy) < 5) return
      if (!d.on) {
        d.on = true
        dragged.current = true
        e.currentTarget.setPointerCapture(e.pointerId)
      }
      move({ ...d.from, x: d.from.x + dx, y: d.from.y + dy })
    },
    onPointerUp: () => {
      drag.current = null
      // The click of this drag comes first.
      setTimeout(() => (dragged.current = false))
    },
    onPointerCancel: () => void (drag.current = null),
  }
  /** For the world: what the keyboard reaches comes into sight. */
  const onFocus = (e: React.FocusEvent) => {
    const id = (e.target as HTMLElement).dataset.node
    if (id && !drag.current) bring(id)
  }
  return { page, area, world, view, look, refit, zoom, bring, dragged, handlers, onFocus }
}

export const byNode = (root: HTMLElement, id: string) => [...root.querySelectorAll<HTMLElement>('[data-node]')].find((el) => el.dataset.node === id)

export function ZoomButtons({ zoom, fit, className = '' }: { zoom: (by: number) => void; fit: () => void; className?: string }) {
  return (
    <div className={'gzoom seg ' + className} role="group" aria-label="Zoom">
      <button type="button" aria-label="Zoom out" onClick={() => zoom(0.8)}>
        <Icon name="minus" />
      </button>
      <button type="button" aria-label="Zoom in" onClick={() => zoom(1.25)}>
        <Icon name="plus" />
      </button>
      <button type="button" onClick={fit}>
        <Icon name="fit" /> Fit
      </button>
    </div>
  )
}
