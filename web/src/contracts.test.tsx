// @vitest-environment jsdom
// Contracts in traces (docs/trace.md 3, 5.5): contract lines and assumptions
// in the diagram, findings in the keywords of the file, a condition followed
// through the trace, and comments on one.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Divergence, Doc, Entry, RouteStep, Trace, TraceNode } from './api'
import { divCard, highlightOf, nodeEntries, routeBox, TracePage } from './Trace'
import { cardFinding, cardNeed, cardsOf, contractLines, finding, findingText } from './traceCard'
import { CARD_H, CARD_W, groupDivs, HEAD_H, layout, ROW } from './traceLayout'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

const n = (id: string, lane: string, extra: Partial<TraceNode> = {}): TraceNode => ({ id, lane, text: 'step ' + id, line: 0, ...extra })

const unguarded = (node: string, ref: string): Divergence => ({ class: 'unguarded-change', node, names: [ref, 'loan'] })

const trace: Trace = {
  index: 0,
  line: 1,
  source: '',
  section: 'returns',
  graph: 5,
  lanes: ['business', 'code'],
  nodes: [
    n('B1', 'business', { ensures: ['returned'], next: [{ to: 'B2' }] }),
    n('B2', 'business', { requires: ['returned', 'queued'], ensures: ['notified'], goals: ['G1'] }),
    n('C1', 'code', { realizes: ['B1'], changes: ['library#loan'], ensures: ['returned'], next: [{ to: 'C2' }] }),
    n('C2', 'code', { realizes: ['B2'] }),
  ],
  conditions: [
    { name: 'returned', text: 'the loan is closed', text_node: 'B1', text_by: 'ensures', node: 'B1', line: 2 },
    { name: 'queued', text: 'the title has an open reservation', text_node: 'B2', text_by: 'requires', node: 'B2', line: 5 },
    { name: 'notified', node: 'B2', line: 6 },
  ],
  assumes: [{ lane: 'business', conditions: ['queued'] }],
  warnings: [{ rule: 'changes-unknown-term', id: 'MODEL08', line: 3, message: 'no such term' }],
  notes: [
    { rule: 'condition-without-text', id: 'MODEL29', line: 6, message: 'condition notified has no text' },
    { rule: 'condition-without-text', id: 'MODEL29', line: 7, message: 'condition told has no text' },
  ],
  divergences: [
    { class: 'unestablished', node: 'C2', nodes: ['C1'], names: ['returned'], route: [{ step: 'C1' }, { step: 'C2', by: 'next' }] },
    { class: 'dropped', node: 'B2', nodes: ['C2'], lane: 'code', names: ['notified'] },
    unguarded('C1', 'L3'),
    unguarded('C1', 'library#L4'),
    { class: 'partly-reached', node: 'B2', route: [{ step: 'B1' }, { step: 'C4', by: 'next' }] },
  ],
}

const plain: Trace = {
  ...trace,
  nodes: trace.nodes!.map(({ requires, ensures, changes, ...rest }) => rest),
  conditions: undefined,
  assumes: undefined,
  divergences: [],
}

const entry = (id: string, node: string): Entry =>
  ({ id, node, section: 'returns', anchor: 'returns#' + node, kind: 'comment', author: 'ada@example.org', timestamp: '2026-12-01T10:00:00Z', body: 'About ' + node, valid: true }) as unknown as Entry

const doc = {
  rel: 'returns.md',
  title: 'Returns',
  role: 'owner',
  scope: 'personal',
  kind: 'blueprint',
  entries: [entry('e1', 'queued')],
  headings: [],
  problems: [],
  refs: {},
  traces: [trace],
  invariants: [{ ref: 'L3', id: 'L3', statement: 'A closed loan is never reopened', resolved: true, gaps: [], guarded_by: [], line: 1 }],
  glossary: { state: 'held', terms: [{ term: 'loan', definition: 'A copy lent to a member', domain: 'library', line: 1, rules: [{ ref: 'library#L4', statement: 'A loan has one copy' }] }] },
} as unknown as Doc

describe('layout with contracts', () => {
  it('is unchanged without them', () => {
    const l = layout(plain)
    expect(l.head).toBe(HEAD_H)
    for (const p of l.placed.values()) expect([p.y, p.h]).toEqual([HEAD_H + p.row * ROW, (p.end - p.row) * ROW + CARD_H])
    expect(l.height).toBe(HEAD_H + 2 * ROW - (ROW - CARD_H) + 24)
  })

  const drawn = (t: Trace, all: boolean) => {
    const cards = cardsOf(t, all, () => 0)
    return { cards, l: layout(t, (x) => cardNeed(t, x, cards.get(x.id)!)) }
  }

  it('makes room for lines, findings and assumptions, without overlap', () => {
    for (const all of [false, true]) {
      const { cards, l } = drawn(trace, all)
      expect(l.head).toBeGreaterThan(HEAD_H)
      for (const p of l.placed.values()) expect(p.h).toBeGreaterThanOrEqual(cardNeed(trace, p.node, cards.get(p.node.id)!))
      const [b1, b2] = [l.placed.get('B1')!, l.placed.get('B2')!]
      expect(b1.y).toBe(l.head)
      expect(b2.y).toBe(b1.y + b1.h + (ROW - CARD_H))
    }
    expect(drawn(trace, true).l.height).toBeGreaterThan(drawn(trace, false).l.height)
  })

  it('grows the last row of a stretched card that needs more', () => {
    const t: Trace = {
      ...plain,
      nodes: [n('B1', 'business', { next: [{ to: 'B2' }] }), n('B2', 'business'), n('C1', 'code', { realizes: ['B1', 'B2'], ensures: Array.from({ length: 12 }, (_, i) => 'c' + i) })],
    }
    const { l } = drawn(t, true)
    expect(l.placed.get('C1')!.h).toBeGreaterThanOrEqual(12 * 20)
    expect(l.placed.get('B1')!.h).toBeLessThan(ROW)
    expect(l.placed.get('B2')!.y + l.placed.get('B2')!.h).toBe(l.placed.get('C1')!.y + l.placed.get('C1')!.h)
  })
})

describe('what a card quotes', () => {
  const at = (id: string, all: boolean) => contractLines(trace, trace.nodes!.find((x) => x.id === id)!, all).map((l) => `${l.keyword} ${l.value}${l.text ? ': ' + l.text : ''}`)

  it('has every line, with the text where the file gives it', () => {
    expect(at('B1', true)).toEqual(['ensures returned: the loan is closed'])
    expect(at('B2', true)).toEqual(['requires returned', 'requires queued: the title has an open reservation', 'ensures notified'])
  })

  it('has by itself only the lines a finding is about', () => {
    expect(at('B1', false)).toEqual([])
    expect(at('B2', false)).toEqual(['ensures notified'])
    expect(at('C1', false)).toEqual(['changes library#loan'])
    const t: Trace = {
      ...trace,
      nodes: [n('B1', 'business', { ends: ['returned', 'other'], next: [{ to: 'B2' }] }), n('B2', 'business', { requires: ['returned', 'queued'] })],
      divergences: [{ class: 'unestablished', node: 'B2', nodes: ['B1'], names: ['returned'] }],
    }
    expect(t.nodes!.map((x) => contractLines(t, x, false).map((l) => l.keyword + ' ' + l.value))).toEqual([['ends returned'], ['requires returned']])
  })
})

describe('findings in the keywords of the file', () => {
  const d = groupDivs(trace.divergences)

  it('groups the unguarded changes of a step', () => {
    expect(d.map((x) => x.class)).toEqual(['unestablished', 'dropped', 'unguarded-change', 'partly-reached'])
    expect(findingText(d[2], trace)).toBe('unguarded-change loan: add guards for 2 invariants?')
    expect(findingText(trace.divergences[2], trace)).toBe('unguarded-change loan: add guards L3?')
    expect(divCard(trace, d[2], doc).items).toEqual([
      { ref: 'L3', statement: 'A closed loan is never reopened' },
      { ref: 'library#L4', statement: 'A loan has one copy' },
    ])
  })

  it('leads with the class', () => {
    const say = (x: Partial<Divergence>) => findingText({ node: 'B1', ...x } as Divergence, trace)
    expect(findingText(d[0], trace)).toBe('unestablished returned: not true on C1 → C2')
    expect(findingText(d[1], trace)).toBe('dropped notified: no step in code ensures it')
    expect(findingText(d[3], trace)).toBe('partly-reached: B1 → C4 ends without a goal')
    expect(say({ class: 'implementation-only' })).toBe('implementation-only: realizes no step above')
    expect(say({ class: 'unrealized' })).toBe('unrealized: no step below realizes it')
    expect(say({ class: 'merged', nodes: ['J3', 'J4'] })).toBe('merged: realizes J3 and J4')
    expect(say({ class: 'expanded', nodes: ['K2', 'K3'] })).toBe('expanded: realized by K2 and K3')
    expect(say({ class: 'scattered', nodes: ['K2', 'K5', 'K4'] })).toBe('scattered: K4 runs between K2 and K5')
    expect(say({ class: 'reordered', nodes: ['B2', 'C1', 'C2'], lane: 'code' })).toBe('reordered: before B2 here, after it in code')
    expect(say({ class: 'skipped', lane: 'service' })).toBe('skipped: no step in service between')
    expect(say({ class: 'unresolved' })).toBe('unresolved: no ref')
    expect(say({ class: 'stale' })).toBe('stale: ref changed')
    expect(finding(d[0], trace).name).toBe('unestablished')
  })

  it('explains each at length', () => {
    expect(divCard(trace, d[0]).head).toBe('unestablished returned · C2')
    const said = (nodes: TraceNode[], route: RouteStep[]) => divCard({ ...trace, nodes, assumes: [] }, { ...d[0], node: route[route.length - 1].step, route }).text
    const next = (step: string): RouteStep => ({ step, by: 'next' })
    const [s1, s2, s3, s4] = [n('S1', 'code'), n('S2', 'code', { ensures: ['returned'] }), n('S3', 'code'), n('S4', 'code', { requires: ['returned'] })]
    expect(said([s1, s2, s3, s4], [{ step: 'S1' }, next('S3'), next('S4')])).toBe('S4 `requires` returned (the loan is closed). S1 → S3 → S4 gets there without it. S2 `ensures` it, and is not on this route.')
    expect(said([s4, s2, { ...s3, ensures: ['returned'] }], [{ step: 'S4' }])).toBe('S4 `requires` returned (the loan is closed). S4 starts code without it. S2 and S3 `ensures` it, and are not on this route.')
    // A step on the route that ends it is the reason, whatever comes after.
    const loop: RouteStep[] = [{ step: 'S2' }, next('S4'), next('S3'), { step: 'S4', by: 'back' }]
    expect(said([s2, s4, { ...s3, ends: ['returned'] }], loop)).toBe('S4 `requires` returned (the loan is closed). On S2 → S4 → S3 → `back` S4, S3 `ends` it.')
    // One that ends what was not true is no reason.
    expect(said([{ ...s1, ends: ['returned'] }, s2, s4], [{ step: 'S1' }, next('S4')])).toContain('S1 → S4 gets there without it. S2')
    expect(divCard(trace, d[1]).text).toBe('B2 `ensures` notified. In code, B2 is realized by C2 step C2, and no step of these `ensures` it.')
    const assumed: Divergence = { class: 'assumed', node: 'B2', nodes: ['B1'], lane: 'business', names: ['queued'] }
    expect(divCard(trace, assumed)).toEqual({
      head: 'assumed queued · B2',
      title: 'step B2',
      text: 'A question: B2 `requires` queued (the title has an open reservation), and no step of lane business makes it true. Is a step missing? If it is true before the lane begins, write `requires queued` on B1.',
    })
    expect(divCard(trace, { ...assumed, nodes: ['B1', 'B3'] }).text).toContain('on B1 and B3, on each of them.')
    expect(contractLines({ ...trace, divergences: [assumed] }, trace.nodes![1], false).map((l) => l.keyword + ' ' + l.value)).toEqual(['requires queued'])
    expect(highlightOf(trace, assumed)).toMatchObject({ question: true, nodes: new Set(['B2', 'B1']), conditions: new Set(['queued']) })
    expect(divCard(trace, d[3]).text).toBe('A question: on B1 → C4, no step `realizes` a goal. Is that intended?')
  })
})

describe('a route', () => {
  const long: Divergence = { class: 'unestablished', node: 'Step-9', names: ['returned'], route: Array.from({ length: 9 }, (_, i) => ({ step: 'Step-' + (i + 1), by: i > 7 ? 'back' : i > 0 ? 'next' : undefined })) }

  it('is cut in the middle on a card, and nowhere else', () => {
    expect(cardFinding(long, trace).says).toBe('not true on Step-1 → … → Step-8 → `back` Step-9')
    expect(finding(long, trace).says).toContain('Step-4')
    expect(cardFinding(trace.divergences[0], trace).says).toBe('not true on C1 → C2')
  })

  it('lights up its steps and edges, and names what the others do', () => {
    const t: Trace = { ...trace, nodes: [n('S1', 'code'), n('S2', 'code', { ensures: ['held'] }), n('S3', 'code', { ends: ['held'] }), n('S4', 'code', { requires: ['held'] })] }
    const at = (route: RouteStep[]) => highlightOf(t, { class: 'unestablished', node: 'S4', nodes: ['S1'], names: ['held'], route })
    const missed = at([{ step: 'S1' }, { step: 'S4', by: 'next' }])
    expect([[...missed.nodes], [...missed.route!.edges], [...missed.tags]]).toEqual([['S1', 'S4'], ['S1 next S4'], [['S4', ['requires']], ['S2', ['ensures']]]])
    const ended = at([{ step: 'S2' }, { step: 'S3', by: 'next' }, { step: 'S4', by: 'back' }])
    expect([[...ended.route!.edges], [...ended.tags]]).toEqual([['S2 next S3', 'S3 back S4'], [['S4', ['requires']], ['S3', ['ends']]]])
    expect(highlightOf(t, { class: 'dropped', node: 'S4', nodes: ['S1'] }).route).toBeUndefined()
  })
})

describe('the trace view with contracts', () => {
  let host: HTMLDivElement
  let root: Root
  beforeEach(async () => {
    vi.stubGlobal('localStorage', { getItem: () => null, setItem: () => {} })
    host = document.createElement('div')
    document.body.appendChild(host)
    root = createRoot(host)
    await act(async () => root.render(<TracePage doc={doc} index={0} reload={() => {}} />))
    await click(host.querySelector('.gopen')!)
  })
  afterEach(() => {
    act(() => root.unmount())
    host.remove()
    vi.unstubAllGlobals()
  })

  const all = (sel: string) => [...host.querySelectorAll<HTMLElement>(sel)]
  const card = (id: string) => all('.tnode').find((b) => b.querySelector('.tid')!.textContent === id)!
  const ids = (sel: string) => all(sel).map((e) => e.querySelector('.tid')!.textContent).sort()
  const quotes = (id: string) => [...card(id).querySelectorAll('.tline')].map((c) => c.textContent)
  const show = () => all('button').find((b) => b.textContent === 'Show contracts')!
  const click = (el: Element) => act(async () => (el as HTMLElement).click())
  const divcard = (words: string) => all('.divcard').find((b) => b.textContent!.includes(words))!

  it('quotes only what a finding is about, until told to show contracts', async () => {
    expect(quotes('B1')).toEqual([])
    expect(quotes('B2')).toEqual(['ensures notified'])
    expect(card('B2').querySelector('.tfinding')!.textContent).toBe('dropped notified: no step in code ensures it')
    const kept = vi.fn()
    vi.stubGlobal('localStorage', { getItem: () => null, setItem: kept })
    await click(show())
    expect(show().getAttribute('aria-pressed')).toBe('true')
    expect(kept).toHaveBeenCalledWith('kalka.trace.contracts', '1')
    expect(quotes('B1')).toEqual(['ensures returned: the loan is closed'])
    expect(quotes('B2')).toEqual(['requires returned', 'requires queued: the title has an open reservation', 'ensures notified'])
    const changes = card('C1').querySelector('.tline [data-def]')!
    expect(changes.textContent).toBe('library#loan')
    expect(changes.getAttribute('data-def')).toContain('A copy lent to a member')
  })

  it('shows assumptions, and notes apart from warnings', () => {
    expect(host.querySelector('.tassumes')!.textContent).toBe('Assumesqueued: the title has an open reservation')
    expect(host.querySelector('.tsummary-assumes')!.textContent).toContain('Assumes · business')
    expect(host.querySelector('.twarnings')!.textContent).toContain('1 warning on this trace')
    expect(host.querySelector('.tnotes')!.textContent).toContain('condition-without-text')
    expect(host.querySelector('.twarnings')!.textContent).not.toContain('condition-without-text')
    expect(host.querySelector('.panel-title')!.textContent).toBe('3 places need attention · 1 question')
  })

  it('follows a condition, until it is chosen again or Escape', async () => {
    await click(show())
    const name = () => [...card('B2').querySelectorAll('.cond')].find((b) => b.textContent === 'returned')!
    await click(name())
    expect(name().getAttribute('aria-pressed')).toBe('true')
    // Only the condition is chosen, not the step it stands on.
    expect(all('.tnode.selected')).toHaveLength(0)
    expect(ids('.tnode.hl')).toEqual(['B1', 'B2', 'C1'])
    expect(all('.tnode.hl:not(.follow)')).toHaveLength(0)
    expect(['B1', 'B2', 'C1'].map((id) => card(id).querySelector('.ttags')!.textContent)).toEqual(['ensures', 'requires', 'ensures'])
    expect(ids('.tnode.dim')).toEqual(['C2'])
    expect(host.querySelector('.glegend')!.textContent).toContain('returned: ensures B1, C1 · requires B2')
    await click(name())
    expect(all('.tnode.hl, .tnode.dim')).toHaveLength(0)
    await click(host.querySelector('.tassumes .cond')!)
    expect(ids('.tnode.hl')).toEqual(['B2'])
    await act(async () => {
      host.querySelector('.tassumes .cond')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    })
    expect(all('.tnode.hl')).toHaveLength(0)
  })

  it('counts a comment on a condition at the step that names it first', () => {
    expect(nodeEntries(doc, trace, 'B2').map((e) => e.id)).toEqual(['e1'])
    expect(card('B2').textContent).toContain('1 comment')
  })

  it('lights up a picked difference until something else is picked', async () => {
    await click(divcard('unestablished'))
    expect(all('.tnode.hl').map((e) => e.querySelector('.tid')!.textContent).sort()).toEqual(['C1', 'C2'])
    expect(all('g.twire.route')).toHaveLength(1)
    expect(all('g.twire').every((e) => e.matches('.route, .off'))).toBe(true)
    expect(ids('.tnode.dim')).toEqual(['B1', 'B2'])
    expect(card('C2').querySelector('.ttags')!.textContent).toBe('requires')
    await click(card('B1').querySelector('button')!)
    expect(all('.hl')).toHaveLength(0)
    await click(card('B1').querySelector('button')!)
    await click(divcard('dropped'))
    expect(all('.tnode.hl')).toHaveLength(2)
    await click(host.querySelector('button[aria-label="Close panel"]')!)
    expect(all('.hl')).toHaveLength(0)
  })

  it('knows the box round a route, its arrows included', () => {
    const l = layout(trace, () => CARD_H)
    const [c1, c2] = [l.placed.get('C1')!, l.placed.get('C2')!]
    const b = routeBox(l, highlightOf(trace, trace.divergences[0]))!
    expect(b).toEqual({ x: c1.x, y: c1.y, w: CARD_W, h: c2.y + c2.h - c1.y })
    // An arrow that runs beside the steps widens it.
    const e = l.edges.find((x) => x.from === 'C1' && x.to === 'C2')!
    e.points = [...e.points, [c1.x + CARD_W + 40, c1.y]]
    expect(routeBox(l, highlightOf(trace, trace.divergences[0]))!.w).toBe(CARD_W + 40)
    expect(routeBox(l, highlightOf(trace, trace.divergences[1]))).toBeNull()
  })
  it('scrolls the panel to the finding that was picked', async () => {
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (this: HTMLElement) {
      const [top, bottom] = this.classList.contains('trace-panel') ? [0, 200] : this.getAttribute('aria-pressed') === 'true' && this.classList.contains('divcard') ? [300, 360] : [0, 0]
      return { top, bottom, left: 0, right: 0, x: 0, y: top, width: 0, height: bottom - top } as DOMRect
    })
    await act(async () => [...host.querySelectorAll<HTMLElement>('.divcard')].find((b) => b.textContent?.startsWith('unestablished'))!.click())
    expect(host.querySelector('.trace-panel')!.scrollTop).toBe(168)
  })
  it('counts only what there is to count', async () => {
    const totals = () => [...host.querySelectorAll('.summary dt')].map((x) => x.textContent)
    expect(totals()).toEqual(['ref resolved in code', 'Comments on this trace'])
    const t = { ...trace, nodes: trace.nodes!.map((x) => (x.lane === 'code' ? { ...x, change: 'new' as const } : x)) }
    await act(async () => root.render(<TracePage key="none" doc={{ ...doc, entries: [], traces: [t] }} index={0} reload={() => {}} />))
    expect(totals()).toEqual([])
  })
  it('explains a finding beside its step, as the list does', async () => {
    const listed = divcard('unguarded-change').querySelectorAll('.divcard-text')
    const words = [...listed].map((x) => x.textContent)
    await click(divcard('unguarded-change'))
    const own = host.querySelector('.trace-panel .tfindings .divcard')!
    expect([...own.querySelectorAll('.divcard-text')].map((x) => x.textContent)).toEqual(words)
    expect(own.textContent).toContain('L3: A closed loan is never reopened')
    expect(own.getAttribute('aria-pressed')).toBe('true')
    await click(own)
    expect(host.querySelector('.trace-panel .tfindings .divcard')!.getAttribute('aria-pressed')).toBe('false')
    expect(all('.tnode.hl')).toHaveLength(0)
    // On the card, the hover has the invariant's text; a click picks it.
    const on = card('C1').querySelector<HTMLElement>('.tfinding')!
    expect(on.title).toContain('L3: A closed loan is never reopened')
    await click(on)
    expect(ids('.tnode.hl')).toEqual(['C1'])
    await click(on)
    expect(all('.tnode.selected')).toHaveLength(0)
  })

  it('lists every contract line of the step, and takes a comment on a condition', async () => {
    await click(card('B2').querySelector('button')!)
    const panel = host.querySelector('.trace-panel')!
    expect([...panel.querySelectorAll('.tattr-name')].map((x) => x.textContent)).toEqual(['realizes', 'realized by', 'requires', 'ensures'])
    expect(panel.textContent).toContain('queued: the title has an open reservation')
    expect(panel.querySelector('.entry')!.textContent).toContain('on condition queued')
    expect(panel.querySelector('.anchor-fixed')!.textContent).toBe('on step B2')
    await click(panel.querySelector('button[aria-label="Comment on condition queued"]')!)
    expect(panel.querySelector('.anchor-fixed')!.textContent).toBe('on condition queued')
  })

  it('opens and closes the list, and names what is in it', async () => {
    const button = host.querySelector('.gopen')!
    expect(button.textContent).toBe('3 places need attention · 1 question · 1 warning')
    expect(host.querySelector('.trace-panel')).not.toBeNull()
    await click(button)
    expect(host.querySelector('.trace-panel')).toBeNull()
    // A step opens the panel by itself; the button goes back to the list.
    await click(card('B1').querySelector('button')!)
    expect(all('.divcard')).toHaveLength(0)
    await click(button)
    expect(all('.divcard').length).toBeGreaterThan(0)
  })

  it('dims what a selected step has nothing to do with', async () => {
    await click(card('B1').querySelector('button')!)
    expect(all('.tnode.dim').map((e) => e.querySelector('.tid')!.textContent).sort()).toEqual(['B2', 'C2'])
    expect(host.querySelectorAll('g.twire.is-realizes.on')).toHaveLength(1)
    await click(card('B1').querySelector('button')!)
    expect(all('.tnode.dim')).toHaveLength(0)
  })

  it('counts the links by their keyword, and speaks of plugins only when there is a ref', async () => {
    expect(host.querySelector('.trace-head .small')!.textContent).toContain('4 steps · 2 realizes links')
    expect(host.querySelector('.trace-panel')!.textContent).not.toContain('No plugin on this machine')
    const t = { ...trace, nodes: trace.nodes!.map((x) => (x.id === 'C2' ? { ...x, realizes: undefined, ref: 'gh:a.go' } : x)) }
    await act(async () => root.render(<TracePage key="ref" doc={{ ...doc, traces: [t] }} index={0} reload={() => {}} />))
    expect(host.querySelector('.trace-head .small')!.textContent).toContain('· 1 realizes link ·')
    if (!host.querySelector('.trace-panel')) await click(host.querySelector('.gopen')!)
    expect(host.querySelector('.trace-panel')!.textContent).toContain('No plugin on this machine resolved a ref')
  })

  it('teaches the notation only when asked, from the keyboard too', async () => {
    const link = all('.glegend button').find((b) => b.textContent === 'How to read a trace')!
    expect(host.querySelector('.howto')).toBeNull()
    await click(link)
    const box = host.querySelector('.howto')!
    expect(document.activeElement).toBe(box)
    expect(box.querySelectorAll('li')).toHaveLength(5)
    expect(link.getAttribute('aria-expanded')).toBe('true')
    await act(async () => {
      box.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    })
    expect(host.querySelector('.howto')).toBeNull()
    expect(document.activeElement).toBe(link)
    expect(host.querySelector('.trace-panel')).not.toBeNull()
  })

  it('says no more than "No findings" when there are none', async () => {
    const none = { ...plain, warnings: undefined, notes: undefined }
    await act(async () => root.render(<TracePage key="none" doc={{ ...doc, traces: [none] }} index={0} reload={() => {}} />))
    const button = host.querySelector<HTMLElement>('.gopen')!
    expect(button.textContent).toBe('No findings')
    expect(button.title).toContain('Whether the plan is right is for you to judge.')
    expect(button.querySelectorAll('.icon-svg')).toHaveLength(1) // it opens the panel
    if (!host.querySelector('.trace-panel')) await click(button)
    expect(host.querySelector('.panel-title')!.textContent).toBe('No findings')
    expect(host.querySelector('.trace-panel')!.textContent).toContain('found nothing to point out.Whether the plan is right is for you to judge.')
  })

  it('says a lane with more detail only on the selected step, as plain text', async () => {
    const before = host.querySelector('.gopen')!.textContent
    const t: Trace = { ...trace, divergences: [...trace.divergences, { class: 'expanded', node: 'B1', nodes: ['C1', 'C2'], lane: 'code' }] }
    await act(async () => root.render(<TracePage key="detail" doc={{ ...doc, traces: [t] }} index={0} reload={() => {}} />))
    if (!host.querySelector('.trace-panel')) await click(host.querySelector('.gopen')!)
    expect(host.querySelector('.gopen')!.textContent).toBe(before)
    expect(host.querySelector('.trace-panel')!.textContent).not.toContain('B1 is realized by')
    expect(card('B1').querySelector('.tfinding')).toBeNull()
    expect(card('B1').textContent).not.toContain('expanded')
    expect(card('B1').classList.contains('div')).toBe(false)
    await click(card('B1').querySelector('button')!)
    const panel = host.querySelector('.trace-panel')!
    expect(panel.querySelector('p')!.textContent).toBe('B1 is realized by 2 steps in code: C1 step C1 and C2 step C2.')
    expect(panel.querySelector('.tfindings')).toBeNull()
  })

  it('keeps a comment being written when the drawing is clicked', async () => {
    await click(card('B2').querySelector('button')!)
    const text = host.querySelector('textarea')!
    text.value = 'Half a thought'
    await click(host.querySelector('.graph-area')!)
    expect(host.querySelector('textarea')).toBe(text)
  })
})
