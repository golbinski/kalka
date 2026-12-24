// @vitest-environment jsdom
// Contracts in traces (docs/trace.md 3, 5.5): contract lines and assumptions
// in the diagram, findings in the keywords of the file, a condition followed
// through the trace, and comments on one.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Divergence, Doc, Entry, Trace, TraceNode } from './api'
import { divCard, nodeEntries, TracePage } from './Trace'
import { cardNeed, cardsOf, contractLines, finding, findingText } from './traceCard'
import { CARD_H, groupDivs, HEAD_H, layout, ROW } from './traceLayout'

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
  warnings: [{ code: 'T026', line: 3, message: 'no such term' }],
  notes: [
    { code: 'T027', line: 6, message: 'condition notified has no text' },
    { code: 'T027', line: 7, message: 'condition told has no text' },
  ],
  divergences: [
    { class: 'unestablished', node: 'C2', nodes: ['C1'], names: ['returned'] },
    { class: 'dropped', node: 'B2', nodes: ['C2'], lane: 'code', names: ['notified'] },
    unguarded('C1', 'L3'),
    unguarded('C1', 'library#L4'),
    { class: 'partly-reached', node: 'B2', nodes: ['C4'], names: ['G1'] },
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
    expect(findingText(d[0], trace)).toBe('unestablished returned: not true on every route')
    expect(findingText(d[1], trace)).toBe('dropped notified: no step in code ensures it')
    expect(findingText(d[3], trace)).toBe('partly-reached G1: some routes end without it')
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
    expect(divCard(trace, d[0]).text).toBe('C2 `requires` returned (the loan is closed). A step in code `ensures` it, but not on every route from C1 step C1.')
    // A step that ends the condition is said to, whatever else misses it.
    const ended: Trace = { ...trace, nodes: trace.nodes!.map((x) => (x.id === 'C1' ? { ...x, ensures: [], ends: ['returned'] } : x)) }
    expect(divCard(ended, d[0]).text).toBe('C2 `requires` returned (the loan is closed). C1 step C1 `ends` it on a route to C2.')
    // A step a loop brings back without what it ended itself.
    const loop: Trace = { ...trace, nodes: trace.nodes!.map((x) => (x.id === 'C2' ? { ...x, ends: ['returned'] } : x)) }
    expect(divCard(loop, { ...d[0], nodes: ['C2'] }).text).toBe('C2 `requires` returned (the loan is closed). C2 `ends` it itself, and the flow comes back to C2 without it.')
    expect(divCard(trace, d[1]).text).toBe('B2 `ensures` notified. In code, B2 is realized by C2 step C2, and no step of these `ensures` it.')
    expect(divCard(trace, d[3]).text).toBe('A question: a route that ends at C4 has no step that `realizes` G1. Is that intended?')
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
    expect(host.querySelector('.tnotes')!.textContent).toContain('T027')
    expect(host.querySelector('.twarnings')!.textContent).not.toContain('T027')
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
    await click(card('B1').querySelector('button')!)
    expect(all('.hl')).toHaveLength(0)
    await click(card('B1').querySelector('button')!)
    await click(divcard('dropped'))
    expect(all('.tnode.hl')).toHaveLength(2)
    await click(host.querySelector('button[aria-label="Close panel"]')!)
    expect(all('.hl')).toHaveLength(0)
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

  it('keeps a comment being written when the drawing is clicked', async () => {
    await click(card('B2').querySelector('button')!)
    const text = host.querySelector('textarea')!
    text.value = 'Half a thought'
    await click(host.querySelector('.graph-area')!)
    expect(host.querySelector('textarea')).toBe(text)
  })
})
