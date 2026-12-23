// Layout of the graph canvas (spec 11.1): where the cards go and how the
// lines between them run, computed every time from the graph and the size
// of the cards, never saved. The domains the document rests on are in a row
// at the top, the plan tree is below, each parent centred over its
// children. Lines are right-angled and run through the free space: a card
// is an obstacle, so a line never passes behind one.
import type { Graph, GraphEdge, GraphNode } from './api'

export const GAP_X = 64
export const GAP_Y = 76
/** Cards side by side before a row wraps. */
export const PER_ROW = 4
/** A level shows this many nodes, then "+N more". */
export const MORE_LIMIT = 40

/** What is open: cards, the steps under goals, the steps of a card under
 * no goal, the terms of a domain, and the lists shown in full. */
export interface Expansion {
  cards: string[]
  goals: string[]
  steps: string[]
  terms: string[]
  more: string[]
}

export const emptyExpansion = (): Expansion => ({ cards: [], goals: [], steps: [], terms: [], more: [] })

export interface Size {
  w: number
  h: number
}
export interface Box extends Size {
  x: number
  y: number
}
export type Point = [number, number]

const isTree = (e: GraphEdge) => e.kind === 'parent' || e.kind === 'domain-parent'

export const cardItems = (g: Graph, card: string, kind: GraphNode['kind']): GraphNode[] => g.nodes.filter((n) => n.card === card && n.kind === kind)

/** stepTree says what each goal and step opens into: the steps of the same
 * document that realize it. A step that realizes two is under both. */
export function stepTree(g: Graph): Map<string, GraphNode[]> {
  const byId = new Map(g.nodes.map((n) => [n.id, n]))
  const out = new Map<string, GraphNode[]>()
  for (const n of g.nodes) {
    if (n.kind !== 'step') continue
    for (const e of g.edges) {
      if (e.from !== n.id || (e.kind !== 'realizes' && e.kind !== 'step-realizes')) continue
      if (byId.get(e.to)?.card !== n.card) continue
      const l = out.get(e.to) ?? []
      if (!l.includes(n)) out.set(e.to, [...l, n])
    }
  }
  return out
}

/** under is a node and everything below it in the step tree, once each. */
export function under(tree: Map<string, GraphNode[]>, id: string): string[] {
  const out: string[] = []
  const walk = (x: string) => {
    if (out.includes(x)) return
    out.push(x)
    for (const s of tree.get(x) ?? []) walk(s.id)
  }
  walk(id)
  return out
}

/** goalsLeadingTo are the goals whose steps include step. */
export function goalsLeadingTo(g: Graph, step: string): string[] {
  const tree = stepTree(g)
  return g.nodes.filter((n) => n.kind === 'goal' && under(tree, n.id).includes(step)).map((n) => n.id)
}

/** looseSteps are a card's steps under no goal that no other step is over. */
export function looseSteps(g: Graph, card: string): GraphNode[] {
  const inside = new Set([...stepTree(g).values()].flat().map((n) => n.id))
  return cardItems(g, card, 'step').filter((n) => !inside.has(n.id))
}

/** placeCards puts every card of the graph, given how large each is drawn. */
export function placeCards(g: Graph, size: (id: string) => Size): Map<string, Box> {
  const out = new Map<string, Box>()
  const cards = g.nodes.filter((n) => !n.card)
  const plans = cards.filter((n) => n.band === 'plan')
  const domains = cards.filter((n) => n.band === 'domain')
  const kids = new Map<string, string[]>()
  const hasParent = new Set<string>()
  const ids = new Set(cards.map((n) => n.id))
  for (const e of g.edges) {
    if (!isTree(e) || e.marker === 'cycle' || !ids.has(e.from) || !ids.has(e.to) || hasParent.has(e.to)) continue
    kids.set(e.from, [...(kids.get(e.from) ?? []), e.to])
    hasParent.add(e.to)
  }

  interface Block extends Size {
    put: (x: number, y: number) => void
  }
  const rows = (blocks: Block[]): Block => {
    const lines: Block[][] = []
    blocks.forEach((b, i) => {
      if (i % PER_ROW === 0) lines.push([])
      lines[lines.length - 1].push(b)
    })
    const width = (l: Block[]) => l.reduce((a, b) => a + b.w + GAP_X, -GAP_X)
    const height = (l: Block[]) => Math.max(0, ...l.map((b) => b.h))
    const w = Math.max(0, ...lines.map(width))
    return {
      w,
      h: Math.max(0, lines.reduce((a, l) => a + height(l) + GAP_Y, -GAP_Y)),
      put(x, y) {
        for (const l of lines) {
          let at = x + (w - width(l)) / 2
          for (const b of l) {
            b.put(at, y)
            at += b.w + GAP_X
          }
          y += height(l) + GAP_Y
        }
      },
    }
  }
  const seen = new Set<string>()
  const one = (id: string): Block => {
    const s = size(id)
    return { ...s, put: (x, y) => void out.set(id, { x, y, ...s }) }
  }
  const tree = (id: string): Block => {
    seen.add(id)
    const top = one(id)
    const below = rows((kids.get(id) ?? []).filter((k) => !seen.has(k)).map(tree))
    if (below.w === 0) return top
    const w = Math.max(top.w, below.w)
    return {
      w,
      h: top.h + GAP_Y + below.h,
      put(x, y) {
        top.put(x + (w - top.w) / 2, y)
        below.put(x + (w - below.w) / 2, y + top.h + GAP_Y)
      },
    }
  }
  const trees = (nodes: GraphNode[]): Block => {
    const roots = nodes.filter((n) => !hasParent.has(n.id)).map((n) => tree(n.id))
    // What only a loop reaches starts a tree of its own.
    for (const n of nodes) if (!seen.has(n.id)) roots.push(tree(n.id))
    return rows(roots)
  }

  if (plans.length === 0) {
    trees(domains).put(0, 0)
    return out
  }
  // The domains in one row, each after the one it extends.
  const order: string[] = []
  const walk = (id: string) => {
    if (order.includes(id)) return
    order.push(id)
    for (const k of kids.get(id) ?? []) walk(k)
  }
  for (const n of domains) if (!hasParent.has(n.id)) walk(n.id)
  for (const n of domains) walk(n.id)
  const top = rows(order.map(one))
  const main = trees(plans)
  const w = Math.max(top.w, main.w)
  top.put((w - top.w) / 2, 0)
  main.put((w - main.w) / 2, top.h > 0 ? top.h + GAP_Y : 0)
  return out
}

export type Side = 'u' | 'd' | 'l' | 'r'
export interface Port {
  x: number
  y: number
  side: Side
}
const OUT: Record<Side, Point> = { u: [0, -1], d: [0, 1], l: [-1, 0], r: [1, 0] }
/** A drawn piece of a line, and the line it belongs to. */
export type Used = [number, number, number, number, string]

const STUB = 20
const CLEAR = 9
const TURN = 45
/** Where a line meets the side of a card: level with its icon. */
const HEAD_Y = 31

/** route finds the cheapest right-angled way between two ports: short, few
 * turns, clear of every card, not along another line and rarely across one. */
export function route(cards: Box[], a: Port, b: Port, used: Used[] = [], group = ''): { points: Point[]; cost: number } | null {
  const s: Point = [a.x + OUT[a.side][0] * STUB, a.y + OUT[a.side][1] * STUB]
  const t: Point = [b.x + OUT[b.side][0] * STUB, b.y + OUT[b.side][1] * STUB]
  const xs = new Set([s[0], t[0], (s[0] + t[0]) / 2])
  const ys = new Set([s[1], t[1], (s[1] + t[1]) / 2])
  for (const c of cards)
    for (const o of [STUB, STUB + 12, STUB + 24]) {
      xs.add(c.x - o).add(c.x + c.w + o)
      ys.add(c.y - o).add(c.y + c.h + o)
    }
  const X = [...xs].sort((p, q) => p - q)
  const Y = [...ys].sort((p, q) => p - q)
  const W = X.length

  const free = (x1: number, y1: number, x2: number, y2: number) =>
    !cards.some(
      (c) => Math.max(x1, x2) > c.x - CLEAR && Math.min(x1, x2) < c.x + c.w + CLEAR && Math.max(y1, y2) > c.y - CLEAR && Math.min(y1, y2) < c.y + c.h + CLEAR,
    )
  const others = used.filter((u) => u[4] !== group)
  const overlap = (p1: number, p2: number, q1: number, q2: number) => Math.min(Math.max(p1, p2), Math.max(q1, q2)) - Math.max(Math.min(p1, p2), Math.min(q1, q2))
  const extra = (x1: number, y1: number, x2: number, y2: number) => {
    let sum = 0
    const flat = y1 === y2
    for (const [ux1, uy1, ux2, uy2] of others) {
      const uflat = uy1 === uy2
      if (flat === uflat) {
        const near = flat ? Math.abs(uy1 - y1) < 8 : Math.abs(ux1 - x1) < 8
        const along = near ? (flat ? overlap(x1, x2, ux1, ux2) : overlap(y1, y2, uy1, uy2)) : 0
        if (along > 0) sum += along * 4 + 40
      } else if ((flat ? overlap(x1, x2, ux1, ux1) : overlap(ux1, ux2, x1, x1)) >= 0 && (flat ? overlap(uy1, uy2, y1, y1) : overlap(y1, y2, uy1, uy1)) >= 0) sum += 60
    }
    return sum
  }

  // A* over grid points, each with the direction the line arrives in; what
  // is left is at least the straight distance.
  const left = (i: number, j: number) => Math.abs(X[i] - t[0]) + Math.abs(Y[j] - t[1])
  const key = (i: number, j: number, flat: number) => (j * W + i) * 2 + flat
  const dist = new Float64Array(W * Y.length * 2).fill(Infinity)
  const prev = new Int32Array(W * Y.length * 2).fill(-1)
  const done = new Uint8Array(W * Y.length * 2)
  const heap: [number, number][] = []
  const push = (k: number, d: number, from: number) => {
    if (d >= dist[k]) return
    dist[k] = d
    prev[k] = from
    const cell = k >> 1
    let i = heap.push([d + left(cell % W, Math.floor(cell / W)), k]) - 1
    while (i > 0) {
      const up = (i - 1) >> 1
      if (heap[up][0] <= heap[i][0]) break
      ;[heap[up], heap[i]] = [heap[i], heap[up]]
      i = up
    }
  }
  const pop = (): [number, number] => {
    const first = heap[0]
    const last = heap.pop()!
    if (heap.length > 0) {
      heap[0] = last
      for (let i = 0; ; ) {
        let c = 2 * i + 1
        if (c >= heap.length) break
        if (c + 1 < heap.length && heap[c + 1][0] < heap[c][0]) c++
        if (heap[i][0] <= heap[c][0]) break
        ;[heap[i], heap[c]] = [heap[c], heap[i]]
        i = c
      }
    }
    return first
  }
  const flat = (side: Side) => (OUT[side][0] !== 0 ? 1 : 0)
  const goal = key(X.indexOf(t[0]), Y.indexOf(t[1]), flat(b.side))
  push(key(X.indexOf(s[0]), Y.indexOf(s[1]), flat(a.side)), 0, -1)
  let cost = -1
  while (heap.length > 0) {
    const k = pop()[1]
    if (done[k]) continue
    done[k] = 1
    const d = dist[k]
    if (k === goal) {
      cost = d
      break
    }
    const f = k & 1
    const cell = k >> 1
    const i = cell % W
    const j = (cell - i) / W
    push(k ^ 1, d + TURN, k)
    for (const q of [-1, 1]) {
      const i2 = f ? i + q : i
      const j2 = f ? j : j + q
      if (i2 < 0 || j2 < 0 || i2 >= W || j2 >= Y.length || done[key(i2, j2, f)] || !free(X[i], Y[j], X[i2], Y[j2])) continue
      push(key(i2, j2, f), d + Math.abs(X[i] - X[i2]) + Math.abs(Y[j] - Y[j2]) + extra(X[i], Y[j], X[i2], Y[j2]), k)
    }
  }
  if (cost < 0) return null
  const all: Point[] = [[b.x, b.y]]
  for (let k = goal; k !== -1; k = prev[k]) {
    const cell = k >> 1
    all.push([X[cell % W], Y[(cell - (cell % W)) / W]])
  }
  all.push([a.x, a.y])
  all.reverse()
  const points: Point[] = []
  for (const p of all) {
    const [m, l] = [points[points.length - 2], points[points.length - 1]]
    if (l && l[0] === p[0] && l[1] === p[1]) continue
    if (m && ((m[0] === l[0] && l[0] === p[0]) || (m[1] === l[1] && l[1] === p[1]))) points.pop()
    points.push(p)
  }
  return { points, cost }
}

export interface Wire {
  /** The cards it joins, in the direction of its arrow. */
  from: string
  to: string
  kind: GraphEdge['kind']
  marker?: string
  dashed?: boolean
  points: Point[]
  label?: string
  /** Where the label goes, clear of every card. */
  at?: Point
}

export const segments = (w: Point[], group: string): Used[] => w.slice(1).map((p, i) => [w[i][0], w[i][1], p[0], p[1], group])

/** structureWires draws the tree and the domains plans rest on, read
 * downwards: from what a document rests on to the document. A pin to a
 * domain that a plan above pins too is left out unless its card is the
 * selected one. */
export function structureWires(g: Graph, boxes: Map<string, Box>, selected = ''): Wire[] {
  const cards = [...boxes.values()]
  const parent = new Map(g.edges.filter((e) => e.kind === 'parent' && e.marker !== 'cycle').map((e) => [e.to, e.from]))
  const inherited = (e: GraphEdge) => {
    const seen = new Set([e.from])
    for (let p = parent.get(e.from); p && !seen.has(p); p = parent.get(p)) {
      if (g.edges.some((x) => x.kind === 'pin' && x.from === p && x.to === e.to)) return true
      seen.add(p)
    }
    return false
  }
  const edges = g.edges
    .filter((e) => (isTree(e) || e.kind === 'pin') && boxes.has(e.from) && boxes.has(e.to) && e.from !== e.to)
    .filter((e) => e.kind !== 'pin' || e.from === selected || !inherited(e))
    .map((e) => (e.kind === 'pin' ? { ...e, from: e.to, to: e.from } : e))
  const beside = (e: GraphEdge) => boxes.get(e.to)!.y < boxes.get(e.from)!.y + boxes.get(e.from)!.h
  const used: Used[] = []
  const out: Wire[] = []
  for (const e of edges) {
    const a = boxes.get(e.from)!
    const b = boxes.get(e.to)!
    const into = edges.filter((x) => x.to === e.to && x.marker !== 'cycle' && beside(x) === beside(e))
    const shift = (into.indexOf(e) - (into.length - 1) / 2) * 28
    const right = b.x > a.x
    const [p, q]: [Port, Port] =
      e.marker === 'cycle'
        ? [
            { x: a.x + a.w, y: a.y + HEAD_Y, side: 'r' },
            { x: b.x + b.w, y: b.y + HEAD_Y, side: 'r' },
          ]
        : beside(e)
          ? [
              { x: right ? a.x + a.w : a.x, y: a.y + HEAD_Y, side: right ? 'r' : 'l' },
              { x: right ? b.x : b.x + b.w, y: b.y + HEAD_Y + shift, side: right ? 'l' : 'r' },
            ]
          : [
              { x: a.x + a.w / 2, y: a.y + a.h, side: 'd' },
              { x: b.x + b.w / 2 + shift, y: b.y, side: 'u' },
            ]
    const r = route(cards, p, q, used, e.from)
    if (!r) continue
    used.push(...segments(r.points, e.from))
    const label = e.marker === 'cycle' ? 'loop' : e.marker === 'parent-newer' ? 'newer parent' : e.kind === 'pin' ? 'used by' : undefined
    out.push({ from: e.from, to: e.to, kind: e.kind, marker: e.marker, dashed: e.dashed, points: r.points, label })
  }
  return out
}

/** connections are the realizes and guards links of a node, what is under
 * it included; for a card, of all it holds. */
export function connections(g: Graph, id: string): GraphEdge[] {
  const n = g.nodes.find((x) => x.id === id)
  if (!n) return []
  const mine = new Set(n.card ? under(stepTree(g), id) : g.nodes.filter((x) => x.card === id).map((x) => x.id))
  const card = new Map(g.nodes.map((x) => [x.id, x.card]))
  // What realizes a node of its own document is drawn under it, not linked.
  return g.edges.filter((e) => (e.kind === 'guards' || (e.kind === 'realizes' && card.get(e.from) !== card.get(e.to))) && (mine.has(e.from) || mine.has(e.to)))
}

/** linkWires draws connections between cards, from the row of each end;
 * where says the card and height an end is drawn at. */
export function linkWires(edges: GraphEdge[], boxes: Map<string, Box>, where: (id: string) => { card: string; y: number } | null, structure: Wire[]): Wire[] {
  const cards = [...boxes.values()]
  const used = structure.flatMap((w) => segments(w.points, w.from))
  const seen = new Set<string>()
  const out: Wire[] = []
  for (const e of edges) {
    const a = where(e.from)
    const b = where(e.to)
    if (!a || !b || a.card === b.card) continue
    const group = [a.card, a.y, b.card, b.y, e.kind].join(' ')
    if (seen.has(group)) continue
    seen.add(group)
    const port = (p: { card: string; y: number }, side: Side): Port => {
      const c = boxes.get(p.card)!
      return { x: side === 'r' ? c.x + c.w : c.x, y: p.y, side }
    }
    let best: ReturnType<typeof route> = null
    for (const p of ['r', 'l'] as const)
      for (const q of ['r', 'l'] as const) {
        const r = route(cards, port(a, p), port(b, q), used, group)
        if (r && (!best || r.cost < best.cost)) best = r
      }
    if (!best) continue
    used.push(...segments(best.points, group))
    out.push({ from: a.card, to: b.card, kind: e.kind, points: best.points, label: e.kind === 'guards' ? 'guards' : 'realizes' })
  }
  return out
}

/** placeLabels puts each label on the longest piece of its line where it
 * covers no card and no other label; one with no such place is left out. */
export function placeLabels(wires: Wire[], boxes: Map<string, Box>): Wire[] {
  const taken = [...boxes.values()]
  return wires.map((w) => {
    if (!w.label) return w
    const hw = w.label.length * 3.8 + 11
    const at = w.points
      .slice(1)
      .map((p, i) => ({ x: (p[0] + w.points[i][0]) / 2, y: (p[1] + w.points[i][1]) / 2, l: Math.abs(p[0] - w.points[i][0]) + Math.abs(p[1] - w.points[i][1]) }))
      .sort((p, q) => q.l - p.l)
      .find((p) => !taken.some((b) => p.x + hw > b.x && p.x - hw < b.x + b.w && p.y + 12 > b.y && p.y - 12 < b.y + b.h))
    if (!at) return w
    taken.push({ x: at.x - hw, y: at.y - 12, w: hw * 2, h: 24 })
    return { ...w, at: [at.x, at.y] }
  })
}

const RADIUS = 12
const HEAD = 11

/** wirePath is a line with rounded corners, ending where its arrow starts,
 * or with arrow false at its last point. */
export function wirePath(points: Point[], arrow = true): string {
  const cut = arrow ? 8 : 0
  const [end, before] = [points[points.length - 1], points[points.length - 2]]
  const last = Math.hypot(end[0] - before[0], end[1] - before[1]) || 1
  const p = [...points.slice(0, -1), [end[0] - ((end[0] - before[0]) / last) * cut, end[1] - ((end[1] - before[1]) / last) * cut] as Point]
  let d = `M${p[0].join(' ')}`
  for (let i = 1; i < p.length - 1; i++) {
    const [a, b, c] = [p[i - 1], p[i], p[i + 1]]
    const la = Math.hypot(a[0] - b[0], a[1] - b[1])
    const lc = Math.hypot(c[0] - b[0], c[1] - b[1])
    const r = Math.min(RADIUS, la / 2, lc / 2)
    const on = (q: Point, l: number) => `${b[0] + ((q[0] - b[0]) / l) * r} ${b[1] + ((q[1] - b[1]) / l) * r}`
    d += `L${on(a, la)}Q${b.join(' ')} ${on(c, lc)}`
  }
  return d + `L${p[p.length - 1].join(' ')}`
}

/** arrowHead is the triangle at the end of a line. */
export function arrowHead(points: Point[]): string {
  const [[x, y], [px, py]] = [points[points.length - 1], points[points.length - 2]]
  const l = Math.hypot(x - px, y - py) || 1
  const [ux, uy] = [(x - px) / l, (y - py) / l]
  const bx = x - ux * HEAD
  const by = y - uy * HEAD
  return `${x - ux},${y - uy} ${bx - uy * 6},${by + ux * 6} ${bx + uy * 6},${by - ux * 6}`
}
