// Trace layout (spec 6.10: divergences come from Go, layout is
// presentation and lives here). Lanes are columns, most abstract on the
// left; flow runs top to bottom on a grid of rows.
//
// - The most abstract lane takes one row per node, in flow order.
// - A lower-lane node sits level with the first node it realizes, and a
//   node realizing several stretches to the last of them (C3 in the
//   mockup). It never moves above the node before it in its own lane.
// - A node realizing nothing takes the row after its predecessor; a row is
//   inserted for it in the lanes to its left and left empty there: the
//   flow arrow across it already joins the steps on either side.
// - next edges have no cycles (the daemon refuses them); back edges, which
//   return to an earlier step, take no part in the order and are drawn
//   around the right side of the lane.
// - Lines are right-angled and run through the free space, as the graph's
//   do: a card is an obstacle. The steps that realize one step share the
//   line that leaves it.
// - A label at the side of a lane makes the lane wider, so it has a place.
// - A row is as tall as its fullest card, CARD_H at least; what a card needs
//   is traceCard's to say. A lane's assumptions make room above the first row.
//
// Nothing is saved: the same block always gives the same picture.
import type { Divergence, Trace, TraceNode } from './api'
import { route, segments, type Box, type Point, type Port, type Used } from './graphLayout'

export const ROW = 136 // row pitch
export const CARD_H = 88
export const LANE_W = 440
export const CARD_W = 360
export const LANE_GAP = 48
export const PAD_X = 40 // card inset inside its lane
export const HEAD_H = 48 // lane title band above the first row

export const ASSUME_LINE = 18 // one line of a lane's assumptions

/** A divergence, or the unguarded changes of one step taken together. */
export type Grouped = Divergence & { merged?: Divergence[] }

/** groupDivs puts the unguarded-change records of a step into one: a
 * common term can be mentioned by many invariants. */
export function groupDivs(divs: Divergence[]): Grouped[] {
  const out: Grouped[] = []
  const at = new Map<string, number>()
  for (const d of divs) {
    const i = d.class === 'unguarded-change' ? at.get(d.node) : undefined
    if (i === undefined) {
      if (d.class === 'unguarded-change') at.set(d.node, out.length)
      out.push(d)
    } else out[i] = { ...out[i], merged: [...(out[i].merged ?? [out[i]]), d] }
  }
  return out
}

export interface Placed {
  node: TraceNode
  lane: number
  row: number // first row
  end: number // last row (> row when stretched)
  x: number
  y: number
  h: number
}

export interface Edge {
  kind: 'flow' | 'back' | 'realizes'
  from: string
  to: string
  label?: string
  points: Point[]
  at?: Box // where the label goes
}

const SIDE_LABEL = 116 // the widest label beside a lane
const LABEL_LINE = 16

export interface Layout {
  width: number
  height: number
  lanes: { name: string; x: number; w: number }[]
  head: number // where the first row starts
  placed: Map<string, Placed>
  edges: Edge[]
}

// flowOrder orders a lane's nodes along their next edges; ties fall back
// to the order in the block. next has no cycles in a valid block; should
// one arrive, the earliest remaining node is taken.
export function flowOrder(nodes: TraceNode[]): TraceNode[] {
  const ids = new Set(nodes.map((n) => n.id))
  const indeg = new Map(nodes.map((n) => [n.id, 0]))
  for (const n of nodes) for (const x of n.next ?? []) if (ids.has(x.to)) indeg.set(x.to, indeg.get(x.to)! + 1)
  const pos = new Map(nodes.map((n, i) => [n.id, i]))
  const byId = new Map(nodes.map((n) => [n.id, n]))
  const out: TraceNode[] = []
  const done = new Set<string>()
  const ready = nodes.filter((n) => indeg.get(n.id) === 0).map((n) => n.id)
  while (out.length < nodes.length) {
    if (ready.length === 0) {
      // A cycle: take the earliest remaining node.
      const rest = nodes.find((n) => !done.has(n.id))!
      ready.push(rest.id)
    }
    ready.sort((a, b) => pos.get(a)! - pos.get(b)!)
    const id = ready.shift()!
    if (done.has(id)) continue
    done.add(id)
    const n = byId.get(id)!
    out.push(n)
    // Depth first along the flow keeps a run of steps together.
    const next: string[] = []
    for (const x of n.next ?? []) {
      if (!ids.has(x.to) || done.has(x.to)) continue
      indeg.set(x.to, indeg.get(x.to)! - 1)
      if (indeg.get(x.to) === 0) next.push(x.to)
    }
    ready.unshift(...next)
  }
  return out
}

/** layout places a trace; need is the height the card of a step needs. */
export function layout(t: Trace, need: (n: TraceNode) => number = () => CARD_H): Layout {
  const lanes = t.lanes ?? []
  const nodes = t.nodes ?? []
  const placed = new Map<string, Placed>()

  const put = (n: TraceNode, lane: number, row: number, end: number) =>
    placed.set(n.id, { node: n, lane, row, end, x: 0, y: 0, h: 0 })

  lanes.forEach((name, li) => {
    const mine = flowOrder(nodes.filter((n) => n.lane === name))
    let prevEnd = -1
    for (const n of mine) {
      const targets = (n.realizes ?? []).map((r) => placed.get(r)).filter((p): p is Placed => !!p)
      let row: number
      let end: number
      if (li === 0 || targets.length === 0) {
        row = prevEnd + 1
        end = row
        if (li > 0) {
          // Insert a row in the lanes to the left, unless nothing there
          // starts at or below it.
          const shift = [...placed.values()].some((p) => p.lane < li && p.end >= row)
          if (shift) {
            for (const p of placed.values()) {
              if (p.lane >= li) continue
              if (p.row >= row) {
                p.row++
                p.end++
              } else if (p.end >= row) p.end++
            }
          }
        }
      } else {
        row = Math.max(prevEnd + 1, Math.min(...targets.map((p) => p.row)))
        end = Math.max(row, ...targets.map((p) => p.end))
      }
      put(n, li, row, end)
      prevEnd = end
    }
  })

  // Straight down when nothing in the lane sits between the two steps.
  const straight = (p: Placed, q: Placed) => q.row > p.end && ![...placed.values()].some((o) => o.lane === p.lane && o.row > p.end && o.end < q.row)
  // A lane with a label at its side has room for it there.
  const at: { name: string; x: number; w: number }[] = []
  lanes.forEach((name, li) => {
    const labelled = [...placed.values()].some(
      (p) => p.lane === li && ((p.node.next ?? []).some((x) => x.label && placed.has(x.to) && !straight(p, placed.get(x.to)!)) || (p.node.back ?? []).some((x) => x.label)),
    )
    const before = at[li - 1]
    at.push({ name, x: before ? before.x + before.w + LANE_GAP : 0, w: LANE_W + (labelled ? SIDE_LABEL + 16 : 0) })
  })
  let rows = 0
  for (const p of placed.values()) rows = Math.max(rows, p.end + 1)

  // A card over several rows that needs more than they give grows its last.
  const heights: number[] = Array(Math.max(rows, 1)).fill(CARD_H)
  for (const p of [...placed.values()].sort((a, b) => a.end - a.row - (b.end - b.row))) {
    let have = (p.end - p.row) * (ROW - CARD_H)
    for (let r = p.row; r <= p.end; r++) have += heights[r]
    const more = need(p.node) - have
    if (more > 0) heights[p.end] += more
  }
  const assumed = Math.max(0, ...(t.assumes ?? []).map((a) => a.conditions.length))
  const head = assumed > 0 ? HEAD_H + (assumed + 1) * ASSUME_LINE : HEAD_H
  const tops: number[] = []
  let y = head
  for (const h of heights) {
    tops.push(y)
    y += h + (ROW - CARD_H)
  }
  for (const p of placed.values()) {
    p.x = at[p.lane].x + PAD_X
    p.y = tops[p.row]
    p.h = tops[p.end] + heights[p.end] - tops[p.row]
  }

  const edges = draw([...placed.values()], placed, straight, (r) => tops[r] + heights[r] / 2)
  const last = at[at.length - 1]
  return {
    // A label may stand further out than its line.
    width: Math.max(last ? last.x + last.w : 0, ...edges.flatMap((e) => [...e.points.map((p) => p[0] + 12), e.at ? e.at.x + e.at.w + 8 : 0])),
    height: Math.max(y - (ROW - CARD_H) + 24, ...edges.map((e) => (e.at ? e.at.y + e.at.h + 8 : 0))),
    lanes: at,
    head,
    placed,
    edges,
  }
}

/** draw runs every line of the trace; middle is the middle of a row. */
function draw(all: Placed[], placed: Map<string, Placed>, straight: (p: Placed, q: Placed) => boolean, middle: (row: number) => number): Edge[] {
  const cards: Box[] = all.map((p) => ({ x: p.x, y: p.y, w: CARD_W, h: p.h }))
  interface Plan extends Omit<Edge, 'points'> {
    a: () => Port
    b: () => Port
    group: string
    long: number
  }
  const plans: Plan[] = []
  // Where lines meet the sides of a card: in the middle of a row what is on
  // that row, above it what comes from above, below it the rest, apart.
  const ends = new Map<string, string[]>()
  const end = (p: Placed, side: 'l' | 'r', row: number, dir: -1 | 0 | 1, key: string): (() => Port) => {
    const slot = [p.node.id, side, row, dir].join(' ')
    const list = ends.get(slot) ?? []
    ends.set(slot, list)
    if (!list.includes(key)) list.push(key)
    return () => {
      const room = (row === p.row && row === p.end ? p.h : CARD_H) / 2 - 8
      const step = Math.min(16, room / list.length)
      return { x: side === 'r' ? p.x + CARD_W : p.x, y: middle(row) + dir * step * (list.indexOf(key) + 1), side }
    }
  }
  for (const p of all) {
    const from = p.node.id
    for (const [kind, list] of [['flow', p.node.next ?? []], ['back', p.node.back ?? []]] as const)
      list.forEach((x, i) => {
        const q = placed.get(x.to)
        if (!q) return
        const key = [kind, from, x.to, i].join(' ')
        const down = kind === 'flow' && straight(p, q)
        const [a, b]: [() => Port, () => Port] = down
          ? [() => ({ x: p.x + CARD_W / 2, y: p.y + p.h, side: 'd' }), () => ({ x: q.x + CARD_W / 2, y: q.y, side: 'u' })]
          : [end(p, 'r', p.end, q.row > p.row || q === p ? 1 : -1, key), end(q, 'r', q.row, q.row > p.row || q === p ? -1 : 1, key)]
        plans.push({ kind, from, to: x.to, label: x.label, a, b, group: key, long: down ? 0 : 1 + Math.abs(q.row - p.row) })
      })
    // From the realized step's right to the realizer's left: straight where
    // they share a row. One step's realizers share its line.
    for (const r of p.node.realizes ?? []) {
      const q = placed.get(r)
      if (!q) continue
      const out = Math.min(Math.max(p.row, q.row), q.end)
      const into = Math.min(Math.max(out, p.row), p.end)
      const group = 'realizes ' + r + ' ' + out
      plans.push({
        kind: 'realizes',
        from,
        to: r,
        a: end(q, 'r', out, 0, 'realizes'),
        b: end(p, 'l', into, Math.sign(out - into) as -1 | 0 | 1, group),
        group,
        long: 1000 * (p.lane - q.lane) + Math.abs(out - into),
      })
    }
  }
  plans.sort((x, y) => x.long - y.long)
  const used: Used[] = []
  const labels: Box[] = []
  const lines = new Map<Plan, Edge>()
  for (const w of plans) {
    const [a, b] = [w.a(), w.b()]
    // Round the labels where there is a way, through a card never.
    const r = route([...cards, ...labels], a, b, used, w.group) ?? route(cards, a, b, used, w.group)
    if (!r) continue
    used.push(...segments(r.points, w.group))
    const e: Edge = { kind: w.kind, from: w.from, to: w.to, label: w.label, points: r.points }
    if (w.label) {
      e.at = labelBox(w.label, r.points, a.side === 'd', [...cards, ...labels], all.map((p) => middle(p.row)))
      if (a.side !== 'd') labels.push(e.at)
    }
    lines.set(w, e)
  }
  return plans.flatMap((w) => lines.get(w) ?? [])
}

/** labelBox is beside the line: its longest upright piece, where the label
 * covers no other and is not level with a step's middle, where lines leave. */
function labelBox(label: string, points: Point[], down: boolean, taken: Box[], middles: number[]): Box {
  const upright = points.slice(1).map((p, i) => ({ x: p[0], lo: Math.min(p[1], points[i][1]), hi: Math.max(p[1], points[i][1]) }))
  const l = upright.reduce((a, b) => (b.hi - b.lo > a.hi - a.lo ? b : a))
  const long = label.length * 6.8 + 10
  const max = down ? CARD_W / 2 : SIDE_LABEL
  const w = Math.min(long, max)
  const h = Math.min(down ? 2 : 4, Math.ceil(long / (max - 14))) * LABEL_LINE
  const mid = (l.lo + l.hi) / 2 - h / 2
  const x = l.x + 8
  const bad = (y: number) =>
    taken.filter((b) => x < b.x + b.w && x + w > b.x && y < b.y + b.h && y + h > b.y).length * 4 + middles.filter((m) => m > y - 6 && m < y + h + 6).length + (y < l.lo || y + h > l.hi ? 2 : 0)
  const steps = down ? [mid] : Array.from({ length: 41 }, (_, i) => mid + (i % 2 ? 1 : -1) * Math.ceil(i / 2) * 12)
  return { x, y: steps.reduce((a, b) => (bad(b) < bad(a) ? b : a)), w, h }
}
