// @vitest-environment jsdom
// The graph canvas (spec 6.18, 11.1): layout, expansion and the open-items
// panel, on the library sample as kalka graph --json prints it.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, type Doc, type Graph, type GraphEdge, type GraphNode } from './api'
import { within } from './Canvas'
import { DocBar } from './DocNav'
import fixture from './graph.fixture.json'
import { fitView, GraphPage, loadExpansion, saveExpansion } from './Graph'
import { connections, emptyExpansion, linkWires, MORE_LIMIT, placeCards, placeLabels, stepTree, structureWires, under, type Box, type Wire } from './graphLayout'
;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

// kalka graph prints no rel; the app's graph says where each card is held.
const g = { ...(fixture as unknown as Graph) }
g.nodes = g.nodes.map((n) => (n.id === 'plan:3e9b7a60-1f24-4d8e-b0c5-7a2d91e4f803' ? { ...n, rel: 'return-creates-hold.md', scope: 'lending' } : n))
const FOCUS = 'plan:3e9b7a60-1f24-4d8e-b0c5-7a2d91e4f803'
const doc = {
  path: '/f/library/return-creates-hold.md',
  rel: 'return-creates-hold.md',
  kalka_id: '3e9b7a60-1f24-4d8e-b0c5-7a2d91e4f803',
  title: 'Return creates a hold and notifies the queue head',
  role: 'owner',
  self: 'marek@example.org',
  rev: '',
  sections: [],
  headings: [],
  entries: [],
  problems: [],
  invariants: [],
  glossary: { state: 'none', terms: [] },
  scope: 'lending',
  traces: [],
  refs: {},
} as unknown as Doc

function memStorage(): Storage {
  const m = new Map<string, string>()
  return {
    get length() {
      return m.size
    },
    clear: () => m.clear(),
    getItem: (k) => m.get(k) ?? null,
    key: (i) => [...m.keys()][i] ?? null,
    removeItem: (k) => void m.delete(k),
    setItem: (k, v) => void m.set(k, String(v)),
  }
}

const EPIC = 'plan:8d1c0f2a-4b7e-4c39-9a51-2e6f0b3d7c11'
const LIBRARY = 'domain:library@v2'
const RESERVATIONS = 'domain:library.reservations@v1'

/** crossings are the lines that pass through a card. */
function crossings(wires: Wire[], boxes: Map<string, Box>): string[] {
  const out: string[] = []
  for (const w of wires)
    w.points.slice(1).forEach((p, i) => {
      const q = w.points[i]
      for (const [id, c] of boxes)
        if (Math.max(p[0], q[0]) > c.x && Math.min(p[0], q[0]) < c.x + c.w && Math.max(p[1], q[1]) > c.y && Math.min(p[1], q[1]) < c.y + c.h) out.push(`${w.from} → ${w.to} through ${id}`)
    })
  return out
}

function overlaps(boxes: Map<string, Box>): string[] {
  const l = [...boxes]
  return l.flatMap(([a, p], i) => l.slice(i + 1).flatMap(([b, q]) => (p.x < q.x + q.w && q.x < p.x + p.w && p.y < q.y + q.h && q.y < p.y + p.h ? [`${a} over ${b}`] : [])))
}

const middle = (b: Box) => b.x + b.w / 2
const plan = (id: string): GraphNode => ({ id, kind: 'plan', band: 'plan', title: id })
const domain = (id: string): GraphNode => ({ id, kind: 'domain', band: 'domain', domain: id, title: id })
const graph = (nodes: GraphNode[], edges: GraphEdge[]): Graph => ({ focus: nodes[0].id, title: '', nodes, edges, open: [] })

describe('the canvas', () => {
  it('keeps some of the drawing in sight however far it is moved', () => {
    const box = { x: 0, y: 0, w: 1000, h: 800 }
    const area = { w: 600, h: 400 }
    expect(within({ x: -50, y: -60, s: 1 }, box, area)).toEqual({ x: -50, y: -60, s: 1 })
    expect(within({ x: -5000, y: 5000, s: 1 }, box, area)).toEqual({ x: -880, y: 280, s: 1 })
    expect(within({ x: 5000, y: -5000, s: 0.1 }, box, area)).toEqual({ x: 500, y: 0, s: 0.1 })
  })
})

describe('graph layout', () => {
  const size = (id: string) => (id === FOCUS ? { w: 372, h: 320 } : { w: 300, h: 110 })

  it('puts the domains on top, then the plan path down to the document, the same every time', () => {
    const b = placeCards(g, size)
    const [lib, res, epic, story] = [LIBRARY, RESERVATIONS, EPIC, FOCUS].map((id) => b.get(id)!)
    expect(lib.y).toBe(res.y)
    expect(lib.x).toBeLessThan(res.x)
    expect(epic.y).toBeGreaterThan(res.y + res.h)
    expect(story.y).toBeGreaterThan(epic.y + epic.h)
    expect(middle(story)).toBe(middle(epic))
    expect([...placeCards(g, size)]).toEqual([...b])
  })
  it('centres a parent over its children, and wraps a long row', () => {
    const kids = ['a', 'b', 'c', 'd', 'e', 'f'].map(plan)
    const b = placeCards(graph([plan('top'), ...kids], kids.map((k) => ({ from: 'top', to: k.id, kind: 'parent' }))), size)
    expect(b.get('a')!.y).toBe(b.get('d')!.y)
    expect(b.get('e')!.y).toBeGreaterThan(b.get('d')!.y + b.get('d')!.h)
    expect(middle(b.get('top')!)).toBe((middle(b.get('a')!) + middle(b.get('d')!)) / 2)
    expect(overlaps(b)).toEqual([])
  })
  it('draws a domain on its own as a tree', () => {
    const b = placeCards(graph([domain('l'), domain('l.a'), domain('l.b')], [{ from: 'l', to: 'l.a', kind: 'domain-parent' }, { from: 'l', to: 'l.b', kind: 'domain-parent' }]), size)
    expect(b.get('l.a')!.y).toBeGreaterThan(b.get('l')!.y + 110)
    expect(b.get('l.a')!.y).toBe(b.get('l.b')!.y)
  })
  it('places every card when parents form a loop', () => {
    const e: GraphEdge[] = [{ from: 'a', to: 'b', kind: 'parent' }, { from: 'b', to: 'a', kind: 'parent', marker: 'cycle' }]
    const gr = graph([plan('a'), plan('b')], e)
    const b = placeCards(gr, size)
    expect(b.size).toBe(2)
    const w = structureWires(gr, b)
    expect(w.map((x) => x.label)).toEqual([undefined, 'loop'])
    expect(crossings(w, b)).toEqual([])
  })
  it('reads downwards: from a domain and a parent to the document, never through a card', () => {
    const b = placeCards(g, size)
    const w = structureWires(g, b)
    expect(w.map((x) => `${x.kind} ${x.from} ${x.to}`)).toEqual([`domain-parent ${LIBRARY} ${RESERVATIONS}`, `parent ${EPIC} ${FOCUS}`, `pin ${RESERVATIONS} ${EPIC}`])
    expect(crossings(w, b)).toEqual([])
  })
  it('draws a pin a plan above makes too only for the selected card', () => {
    const again: Graph = { ...g, edges: [...g.edges, { from: FOCUS, to: RESERVATIONS, kind: 'pin' }] }
    const b = placeCards(again, size)
    const pins = (sel?: string) => structureWires(again, b, sel).filter((w) => w.kind === 'pin').map((w) => w.to)
    expect(pins()).toEqual([EPIC])
    expect(pins(FOCUS)).toEqual([EPIC, FOCUS])
    expect(crossings(structureWires(again, b, FOCUS), b)).toEqual([])
  })
  it('keeps lines and labels off the cards, whatever the graph and the sizes', { timeout: 30_000 }, () => {
    // The same graphs on every run.
    let seed = 7
    const rnd = (n: number) => (seed = (seed * 48271) % 2147483647) % n
    for (let round = 0; round < 40; round++) {
      const domains = Array.from({ length: 1 + rnd(5) }, (_, i) => domain('d' + i))
      const plans = Array.from({ length: 2 + rnd(9) }, (_, i) => plan('p' + i))
      const items = [...domains, ...plans].map((c): GraphNode => ({ id: c.id + '/x', kind: c.kind === 'plan' ? 'goal' : 'invariant', card: c.id, item: 'x' }))
      const edges: GraphEdge[] = [
        ...domains.slice(1).map((d, i): GraphEdge => ({ from: 'd' + rnd(i + 1), to: d.id, kind: 'domain-parent' })),
        ...plans.slice(1).map((p, i): GraphEdge => ({ from: 'p' + rnd(i + 1), to: p.id, kind: 'parent' })),
        ...plans.filter(() => rnd(2)).map((p): GraphEdge => ({ from: p.id, to: 'd' + rnd(domains.length), kind: 'pin' })),
        ...plans.slice(1).map((p): GraphEdge => ({ from: p.id + '/x', to: 'p0/x', kind: 'realizes' })),
        ...plans.map((p): GraphEdge => ({ from: p.id + '/x', to: `d${rnd(domains.length)}/x`, kind: 'guards' })),
      ]
      const gr = graph([...domains, ...plans, ...items], edges)
      const sizes = new Map([...domains, ...plans].map((c) => [c.id, { w: rnd(2) ? 300 : 372, h: 90 + rnd(500) }]))
      const b = placeCards(gr, (id) => sizes.get(id)!)
      expect(overlaps(b)).toEqual([])
      const st = structureWires(gr, b, 'p1')
      const li = linkWires(connections(gr, 'p0/x'), b, (id) => ({ card: id.slice(0, -2), y: b.get(id.slice(0, -2))!.y + 60 }), st)
      expect(li.length).toBe(plans.length)
      const all = placeLabels([...li, ...st], b)
      expect(crossings(all, b)).toEqual([])
      for (const w of all) if (w.at) expect([...b.values()].some((c) => w.at![0] > c.x && w.at![0] < c.x + c.w && w.at![1] > c.y && w.at![1] < c.y + c.h)).toBe(false)
    }
  })
  it('opens a goal into the steps that realize it, down to the code', () => {
    const tree = stepTree(g)
    expect(under(tree, FOCUS + '/goal:AC1')).toEqual([FOCUS + '/goal:AC1', FOCUS + '/step:1:B3', FOCUS + '/step:1:C4'])
  })
  it('connects a goal to what it realizes and to what its steps guard', () => {
    expect(connections(g, FOCUS + '/goal:AC2').map((e) => [e.kind, e.to])).toEqual([
      ['realizes', EPIC + '/goal:G2'],
      ['guards', RESERVATIONS + '/invariant:R1'],
    ])
  })
  it('opens on the document, readable, and fits everything when asked', () => {
    const b = placeCards(g, (id) => ({ ...size(id), h: 500 }))
    const area = { w: 900, h: 600 }
    const v = fitView(b, FOCUS, area)
    const f = b.get(FOCUS)!
    expect(v.s).toBe(0.74)
    expect(f.y * v.s + v.y).toBeGreaterThan(0)
    expect((f.y + f.h) * v.s + v.y).toBeLessThan(area.h)
    const all = fitView(b, FOCUS, area, true)
    for (const c of b.values()) {
      expect(c.x * all.s + all.x).toBeGreaterThanOrEqual(0)
      expect(c.y * all.s + all.y).toBeGreaterThanOrEqual(0)
      expect((c.y + c.h) * all.s + all.y).toBeLessThanOrEqual(area.h)
    }
  })
})

describe('expansion state', () => {
  it('is kept per focus, and a storage failure gives the default', () => {
    const st = memStorage()
    expect(loadExpansion(FOCUS, st).cards).toEqual([FOCUS])
    saveExpansion(FOCUS, { ...emptyExpansion(), cards: [] }, st)
    expect(loadExpansion(FOCUS, st).cards).toEqual([])
    const broken = { getItem: () => { throw new Error('denied') }, setItem: () => { throw new Error('denied') } } as unknown as Storage
    expect(loadExpansion(FOCUS, broken).cards).toEqual([FOCUS])
    expect(() => saveExpansion(FOCUS, emptyExpansion(), broken)).not.toThrow()
  })
})

let host: HTMLDivElement
let root: Root
beforeEach(() => {
  host = document.createElement('div')
  document.body.appendChild(host)
  root = createRoot(host)
  vi.stubGlobal('localStorage', memStorage())
  Element.prototype.scrollIntoView = () => {}
  vi.spyOn(api, 'graph').mockResolvedValue({ graph: g, rel: doc.rel })
})
afterEach(() => {
  act(() => root.unmount())
  host.remove()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const render = async (el: React.ReactElement) => {
  await act(async () => root.render(el))
}
const button = (text: string) => [...host.querySelectorAll('button')].find((b) => b.textContent?.includes(text))!
const click = async (el: Element) => act(async () => (el as HTMLElement).click())
const node = (id: string) => [...host.querySelectorAll<HTMLButtonElement>('[data-node]')].find((b) => b.dataset.node === id)
const ids = (sel: string) => [...host.querySelectorAll<HTMLElement>(sel)].map((e) => e.dataset.node!.split(':').pop())

describe('the graph page', () => {
  it('lists what needs attention, in the Trace view’s words', async () => {
    await render(<GraphPage doc={doc} />)
    expect(button('3 places need attention').querySelector('[aria-live="polite"]')).toBeTruthy()
    await click(button('3 places need attention'))
    const panel = host.querySelector('[aria-labelledby="gopen-title"]')!
    expect([...panel.querySelectorAll('li')].map((li) => li.textContent)).toEqual(['goal G3: goal-unclaimed: nothing realizes it yet', 'step C2: implementation-only: realizes no step above', 'step C5: implementation-only: realizes no step above'])
  })
  it('says no more than "No findings" when nothing needs attention', async () => {
    vi.spyOn(api, 'graph').mockResolvedValue({ graph: { ...g, open: [] }, rel: doc.rel })
    await render(<GraphPage doc={doc} />)
    expect(host.querySelector('.gopen')!.textContent).toBe('No findings')
    expect(host.querySelector<HTMLElement>('.gopen')!.title).toContain('Whether the plan is right is for you to judge.')
  })
  it('opens AC1 into B3 and C4, and C4 into the Trace view', async () => {
    await render(<GraphPage doc={doc} />)
    expect(ids('.kind-goal')).toEqual(['AC1', 'AC2'])
    expect(host.querySelector('.kind-step')).toBeNull()
    await click(button('2 steps'))
    expect(ids('.kind-step')).toEqual(['B3', 'C4'])
    await click(node(FOCUS + '/step:1:C4')!)
    const open = [...host.querySelectorAll('.gdetail a')].find((a) => a.textContent === 'Open in Trace')!
    expect(open.getAttribute('href')).toBe('#/trace/return-creates-hold.md/1?node=C4')
  })
  it('marks the button that hides a finding, with how many', async () => {
    await render(<GraphPage doc={doc} />)
    const steps = button('under no goal')
    expect(steps.textContent).toMatch(/^Show \d+ steps under no goal2$/)
    expect(steps.querySelector('.gflag')!.getAttribute('title')).toBe('2 places need attention')
    await click(steps)
    expect(button('under no goal').querySelector('.gflag')).toBeNull()
    expect(button('2 steps').querySelector('.gflag')).toBeNull()
  })
  it('reaches every card and item from the keyboard, in reading order', async () => {
    await render(<GraphPage doc={doc} />)
    expect([...host.querySelectorAll('button.gcard-head .gcard-title')].map((t) => t.textContent)).toEqual([
      'Library',
      'Reservations',
      'Holds and notification on return',
      'Return creates a hold and notifies the queue head',
    ])
    const open = host.querySelector('[aria-label="Open Holds and notification on return"]')!
    expect(open.getAttribute('aria-expanded')).toBe('false')
    await click(open)
    expect(host.querySelector('[aria-label="Close Holds and notification on return"]')!.getAttribute('aria-expanded')).toBe('true')
    expect(node(EPIC + '/goal:G3')!.textContent).toContain('goal-unclaimed: nothing realizes it yet')
  })
  it('says what kind each card is, in a word beside its icon', async () => {
    await render(<GraphPage doc={doc} />)
    expect([...host.querySelectorAll('.gcard-kind b')].map((b) => b.textContent)).toEqual(['Domain', 'Domain', 'Blueprint', 'Blueprint'])
  })
  it('reveals an open item: the step under no goal is shown, selected and focused', async () => {
    await render(<GraphPage doc={doc} />)
    await click(button('3 places need attention'))
    await click(button('step C5'))
    expect(ids('.gitem.selected')).toEqual(['C5'])
    expect(document.activeElement).toBe(node(FOCUS + '/step:1:C5'))
  })
  it('says quietly what depends on the reader, and loudly what needs a person', async () => {
    const nodes = g.nodes.map((n) => (n.id === FOCUS + '/step:1:C5' ? { ...n, divergences: [...n.divergences!, { class: 'unresolved' as const, node: 'C5' }, { class: 'expanded' as const, node: 'C5', nodes: ['C6', 'C7'], lane: 'code' }] } : n))
    vi.spyOn(api, 'graph').mockResolvedValue({ graph: { ...g, nodes }, rel: doc.rel })
    await render(<GraphPage doc={doc} />)
    await click(button('steps under no goal'))
    const row = node(FOCUS + '/step:1:C5')!
    expect([...row.querySelectorAll('.gflag')].map((f) => f.textContent)).toEqual(['implementation-only: realizes no step above'])
    expect([...row.querySelectorAll('.gquiet')].map((f) => f.textContent)).toEqual(['unresolved: ref not opened'])
  })
  it('names the connections of a selected item, and goes to one', async () => {
    await render(<GraphPage doc={doc} />)
    await click(node(FOCUS + '/goal:AC2')!)
    expect([...host.querySelectorAll('.glinks')].map((l) => l.querySelector('h4')!.textContent + ' ' + l.querySelector('.gid')!.textContent)).toEqual(['realizes G2', 'guards R1'])
    // The library is not part of it.
    expect(host.querySelector(`[data-card="${LIBRARY}"]`)!.classList.contains('dim')).toBe(true)
    expect(host.querySelector(`[data-card="${RESERVATIONS}"]`)!.classList.contains('dim')).toBe(false)
    await click(host.querySelectorAll('.glinks button')[1])
    expect(ids('.gcard .gitem.selected')).toEqual(['R1'])
    expect(host.querySelector('.glinks h4')!.textContent).toBe('guarded by')
  })
  it('shows the first nodes of a long list, and a hidden one when something names it', async () => {
    const far = FOCUS + '/invariant:X' + (MORE_LIMIT + 4)
    const extra = Array.from({ length: MORE_LIMIT + 5 }, (_, i): GraphNode => ({ id: FOCUS + '/invariant:X' + i, kind: 'invariant', card: FOCUS, item: 'X' + i, text: 'x' }))
    const big: Graph = { ...g, nodes: [...g.nodes, ...extra], open: [{ node: far, card: FOCUS, kind: 'unguarded', text: 'the far one' }] }
    vi.spyOn(api, 'graph').mockResolvedValue({ graph: big, rel: doc.rel })
    await render(<GraphPage doc={doc} />)
    expect(ids('.kind-invariant').length).toBe(MORE_LIMIT)
    expect(button('+5 more')).toBeTruthy()
    await click(button('1 place needs attention'))
    await click(button('the far one'))
    expect(ids('.kind-invariant').length).toBe(MORE_LIMIT + 5)
    expect(document.activeElement).toBe(node(far))
  })
})

describe('the document bar', () => {
  it('has Document, Trace and Graph', async () => {
    await render(<DocBar doc={doc} scope="lending" view="graph" traceIndex={0} />)
    const tabs = [...host.querySelectorAll('[aria-label="Views"] > *')]
    expect(tabs.map((t) => t.textContent)).toEqual(['Document', 'Trace', 'Graph'])
    const graph = tabs[2] as HTMLAnchorElement
    expect(graph.getAttribute('href')).toBe('#/t/lending/graph/3e9b7a60-1f24-4d8e-b0c5-7a2d91e4f803')
    expect(graph.className).toBe('active')
  })
})
