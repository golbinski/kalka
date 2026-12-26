import { shortRef } from './traceCard'
import { describe, expect, it } from 'vitest'
import type { Trace, TraceNode } from './api'
import { chain } from './Trace'
import { CARD_W, flowOrder, layout, type Layout } from './traceLayout'

const n = (id: string, lane: string, extra: Partial<TraceNode> = {}): TraceNode => ({ id, lane, text: id, line: 0, ...extra })

// The spec's example block (spec 6.10), as the mockup draws it.
const spec: Trace = {
  index: 0,
  line: 1,
  source: '',
  divergences: [],
  graph: 0,
  lanes: ['business', 'code'],
  nodes: [
    n('B1', 'business', { next: [{ to: 'B2' }] }),
    n('B2', 'business', { next: [{ to: 'B3' }] }),
    n('B3', 'business', { next: [{ to: 'B4' }] }),
    n('B4', 'business'),
    n('C1', 'code', { realizes: ['B1'], next: [{ to: 'C2' }] }),
    n('C2', 'code', { next: [{ to: 'C3' }] }),
    n('C3', 'code', { realizes: ['B2', 'B3'], next: [{ to: 'C4' }] }),
    n('C4', 'code', { realizes: ['B4'] }),
  ],
}

const rows = (t: Trace) => {
  const l = layout(t)
  return Object.fromEntries([...l.placed.values()].map((p) => [p.node.id, p.row === p.end ? p.row : `${p.row}-${p.end}`]))
}

describe('trace layout', () => {
  it('matches the mockup', () => {
    // B1 | C1; gap | C2; B2,B3 | C3 spanning both; B4 | C4.
    expect(rows(spec)).toEqual({ B1: 0, B2: 2, B3: 3, B4: 4, C1: 0, C2: 1, C3: '2-3', C4: 4 })
    const l = layout(spec)
    // Row 1 is left empty in the business lane: nothing is drawn there.
    expect([...l.placed.values()].filter((p) => p.lane === 0 && p.row <= 1 && p.end >= 1)).toEqual([])
    // C3 is as tall as B2 and B3 together, gap included.
    const c3 = l.placed.get('C3')!
    expect(c3.y).toBe(l.placed.get('B2')!.y)
    expect(c3.y + c3.h).toBe(l.placed.get('B3')!.y + l.placed.get('B3')!.h)
    expect(l.edges.filter((e) => e.kind === 'realizes')).toHaveLength(4)
    // B1 → B2 passes the gap, which is empty: a straight arrow.
    expect(l.edges.find((e) => e.from === 'B1')!.points).toHaveLength(2)
  })

  it('never moves a step above the one before it in its lane', () => {
    const t: Trace = {
      ...spec,
      nodes: [
        n('B1', 'business', { next: [{ to: 'B2' }] }),
        n('B2', 'business'),
        n('C1', 'code', { realizes: ['B2'], next: [{ to: 'C2' }] }),
        n('C2', 'code', { realizes: ['B1'] }),
      ],
    }
    expect(rows(t)).toEqual({ B1: 0, B2: 1, C1: 1, C2: 2 })
  })

  it('routes a flow arrow around steps it skips', () => {
    const t: Trace = {
      ...spec,
      nodes: [
        n('B1', 'business', { next: [{ to: 'B2', label: 'small' }, { to: 'B3', label: 'large' }] }),
        n('B2', 'business'),
        n('B3', 'business'),
        n('C1', 'code', { realizes: ['B1', 'B2', 'B3'] }),
      ],
    }
    const l = layout(t)
    const toB3 = l.edges.find((e) => e.to === 'B3')!
    expect(toB3.label).toBe('large')
    expect(toB3.points).toHaveLength(4)
  })

  it('places three lanes and is deterministic', () => {
    const t: Trace = {
      ...spec,
      lanes: ['business', 'service', 'code'],
      nodes: [
        n('B1', 'business'),
        n('S1', 'service', { realizes: ['B1'], next: [{ to: 'S2' }] }),
        n('S2', 'service'),
        n('K1', 'code', { realizes: ['S1'], next: [{ to: 'K2' }] }),
        n('K2', 'code', { realizes: ['S2'] }),
      ],
    }
    expect(rows(t)).toEqual({ B1: 0, S1: 0, S2: 1, K1: 0, K2: 1 })
    expect(JSON.stringify([...layout(t).placed])).toBe(JSON.stringify([...layout(t).placed]))
  })

  it('orders a lane along its flow, not the block order', () => {
    const order = flowOrder([n('X3', 'a'), n('X1', 'a', { next: [{ to: 'X2' }] }), n('X2', 'a', { next: [{ to: 'X3' }] })])
    expect(order.map((x) => x.id)).toEqual(['X1', 'X2', 'X3'])
  })

  it('draws back edges apart from the flow, and keeps the forward order', () => {
    const t: Trace = {
      ...spec,
      lanes: ['business', 'code'],
      nodes: [
        n('A1', 'business'),
        n('F1', 'code', { realizes: ['A1'], next: [{ to: 'F2' }] }),
        n('F2', 'code', { realizes: ['A1'], back: [{ to: 'F1', label: 'while pages remain' }, { to: 'F2' }] }),
      ],
    }
    expect(rows(t)).toEqual({ A1: 0, F1: 0, F2: 1 })
    const back = layout(t).edges.filter((e) => e.kind === 'back')
    expect(back.map((e) => [e.from, e.to, e.label])).toEqual([
      ['F2', 'F2', undefined],
      ['F2', 'F1', 'while pages remain'],
    ])
    expect(layout(t).edges.filter((e) => e.kind === 'flow')).toHaveLength(1)
  })

  /** The lines that pass through a step, and the side labels over one. */
  const through = (l: Layout) =>
    l.edges.flatMap((e) =>
      [...l.placed.values()].flatMap((c) => {
        const inside = (x1: number, y1: number, x2: number, y2: number) => x2 > c.x && x1 < c.x + CARD_W && y2 > c.y && y1 < c.y + c.h
        const line = e.points.slice(1).some((p, i) => {
          const q = e.points[i]
          return inside(Math.min(p[0], q[0]), Math.min(p[1], q[1]), Math.max(p[0], q[0]), Math.max(p[1], q[1]))
        })
        const label = e.at && inside(e.at.x, e.at.y, e.at.x + e.at.w, e.at.y + e.at.h)
        return line || label ? [`${e.kind} ${e.from} ${e.to} at ${c.node.id}`] : []
      }),
    )

  it('takes a link that skips a lane around the steps between', () => {
    const t: Trace = {
      ...spec,
      lanes: ['business', 'service', 'store'],
      nodes: [
        n('B1', 'business', { next: [{ to: 'B2' }] }),
        n('B2', 'business'),
        n('S1', 'service', { realizes: ['B1'], next: [{ to: 'S2' }] }),
        n('S2', 'service', { realizes: ['B1'], next: [{ to: 'S3' }] }),
        n('S3', 'service', { realizes: ['B1'] }),
        n('D1', 'store', { realizes: ['S1', 'S2'], next: [{ to: 'D2' }] }),
        n('D2', 'store', { realizes: ['B2'] }),
      ],
    }
    const l = layout(t)
    expect(l.edges).toHaveLength(10)
    expect(through(l)).toEqual([])
    // The three steps that realize B1 share the line that leaves it.
    const out = l.edges.filter((e) => e.to === 'B1').map((e) => e.points[0].join())
    expect(new Set(out).size).toBe(1)
  })

  it('draws no line and no label over a step, whatever the trace', { timeout: 30_000 }, () => {
    let seed = 7
    const rnd = (k: number) => (seed = (seed * 48271) % 2147483647) % k
    for (let round = 0; round < 40; round++) {
      const lanes = ['a', 'b', 'c'].slice(0, 1 + rnd(3))
      const nodes: TraceNode[] = []
      let links = 0
      lanes.forEach((lane, li) => {
        const count = 1 + rnd(6)
        const above = nodes.filter((x) => lanes.indexOf(x.lane) < li)
        for (let i = 0; i < count; i++) {
          const next = i + 1 < count ? [{ to: lane + (i + 1) }] : []
          if (i + 2 < count && rnd(3) === 0) next.push({ to: lane + (i + 2), label: 'when nothing is waiting' } as (typeof next)[0])
          const back = rnd(4) === 0 ? [{ to: lane + rnd(i + 1), label: 'while some remain' }] : []
          const realizes = [...new Set(above.filter(() => rnd(above.length) === 0).map((x) => x.id))]
          links += next.length + back.length + realizes.length
          nodes.push(n(lane + i, lane, { next, back, realizes }))
        }
      })
      const l = layout({ ...spec, lanes, nodes })
      expect(l.edges).toHaveLength(links)
      expect(through(l)).toEqual([])
      for (const e of l.edges) expect(!!e.label).toBe(!!e.at)
      for (const { at } of l.edges) if (at) expect([at.x + at.w <= l.width, at.y + at.h <= l.height]).toEqual([true, true])
    }
  })

  it('is wide enough for a label beside a line that runs far out', () => {
    // Nine steps with a line back from the last, as in sleep-when-idle.md.
    const ids = Array.from({ length: 9 }, (_, i) => 'C' + (i + 1))
    const skip: Record<string, string> = { C1: 'C3', C3: 'C5', C5: 'C9' }
    const l = layout({
      ...spec,
      lanes: ['code'],
      nodes: ids.map((id, i) =>
        n(id, 'code', { next: [ids[i + 1], skip[id]].filter(Boolean).map((to, k) => ({ to, label: k ? 'a longer way round' : 'yes' })), back: id === 'C9' ? [{ to: 'C1', label: 'always' }] : [] }),
      ),
    })
    const at = l.edges.find((e) => e.kind === 'back')!.at!
    expect(at.x + at.w).toBeLessThanOrEqual(l.width)
  })

  it('cuts a long reference at its start, at a /, and keeps the file and its lines', () => {
    const long = 'hc/api/management/commands/sendalerts.py#L135-L156'
    expect(shortRef(long)).toBe('…/management/commands/sendalerts.py#L135-L156')
    expect(shortRef('src/core/reactor.cc#L1-L2')).toBe('src/core/reactor.cc#L1-L2')
    // The file name stays whole, however long.
    expect(shortRef('a/b/' + 'x'.repeat(60) + '.go#L1')).toBe('…/' + 'x'.repeat(60) + '.go#L1')
    expect(shortRef('x'.repeat(60) + '.go')).toBe('x'.repeat(60) + '.go')
  })

  it('follows what a step realizes, and what it is realized by, all the way', () => {
    const t: Trace = {
      ...spec,
      lanes: ['a', 'b', 'c'],
      nodes: [n('A1', 'a'), n('A2', 'a'), n('B1', 'b', { realizes: ['A1'] }), n('B2', 'b', { realizes: ['A1', 'A2'] }), n('C1', 'c', { realizes: ['B1'] })],
    }
    expect([...chain(t, 'A1')].sort()).toEqual(['A1', 'B1', 'B2', 'C1'])
    expect([...chain(t, 'C1')].sort()).toEqual(['A1', 'B1', 'C1'])
  })
})
