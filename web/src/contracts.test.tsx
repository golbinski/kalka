// @vitest-environment jsdom
// Contracts in traces (docs/trace.md 3, 5.5): chips and assumptions in the
// diagram, the four contract differences in words, and comments on a
// condition.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Divergence, Doc, Entry, Trace, TraceNode } from './api'
import { badgeText, divCard, nodeEntries, TracePage } from './Trace'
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
    { name: 'returned', text: 'the loan is closed', node: 'B1', line: 2 },
    { name: 'queued', text: 'the title has an open reservation', node: 'B2', line: 5 },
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

  it('makes room for chips, badges and assumptions, without overlap', () => {
    const l = layout(trace)
    expect(l.head).toBeGreaterThan(HEAD_H)
    const [b1, b2] = [l.placed.get('B1')!, l.placed.get('B2')!]
    expect(b1.y).toBe(l.head)
    // Three chips, two differences and the comment line.
    expect(b2.h).toBeGreaterThanOrEqual(68 + 6 * 22)
    expect(b2.y).toBe(b1.y + b1.h + (ROW - CARD_H))
  })

  it('counts a condition a step ends as a chip', () => {
    const ends = plain.nodes!.map((x) => (x.id === 'B1' ? { ...x, ends: ['returned'] } : x))
    expect(layout({ ...plain, nodes: ends }).placed.get('B1')!.h).toBeGreaterThan(layout(plain).placed.get('B1')!.h)
  })

  it('grows the last row of a stretched card that needs more', () => {
    const t: Trace = {
      ...plain,
      nodes: [n('B1', 'business', { next: [{ to: 'B2' }] }), n('B2', 'business'), n('C1', 'code', { realizes: ['B1', 'B2'], ensures: Array.from({ length: 12 }, (_, i) => 'c' + i) })],
    }
    const l = layout(t)
    expect(l.placed.get('C1')!.h).toBeGreaterThanOrEqual(68 + 13 * 22)
    expect(l.placed.get('B1')!.h).toBeLessThan(ROW)
    expect(l.placed.get('B2')!.y + l.placed.get('B2')!.h).toBe(l.placed.get('C1')!.y + l.placed.get('C1')!.h)
  })
})

describe('contract differences in words', () => {
  const d = groupDivs(trace.divergences)

  it('groups the unguarded changes of a step', () => {
    expect(d.map((x) => x.class)).toEqual(['unestablished', 'dropped', 'unguarded-change', 'partly-reached'])
    expect(badgeText(d[2], trace)).toBe('changes loan: 2 rules not guarded')
    expect(badgeText(trace.divergences[2], trace)).toBe('changes loan: L3 not guarded')
    const c = divCard(trace, d[2], doc)
    expect(c.items).toEqual([
      { ref: 'L3', statement: 'A closed loan is never reopened' },
      { ref: 'library#L4', statement: 'A loan has one copy' },
    ])
  })

  it('words each class', () => {
    expect(badgeText(d[0], trace)).toBe('returned missing on some routes')
    expect(badgeText(d[1], trace)).toBe('code drops notified')
    expect(badgeText(d[3], trace)).toBe('G1 not reached on every route?')
    expect(divCard(trace, d[0]).text).toBe('C2 needs returned (the loan is closed). The code lane provides it, but not on the way from C1 step C1.')
    // A step that ends the condition is said to, whatever else misses it.
    const ended: Trace = { ...trace, nodes: trace.nodes!.map((x) => (x.id === 'C1' ? { ...x, ensures: [], ends: ['returned'] } : x)) }
    expect(divCard(ended, d[0]).text).toBe('C2 needs returned (the loan is closed). C1 step C1 ends it before.')
    expect(divCard(trace, d[1]).text).toContain('Every link exists, but part of what the step promises is not provided below: C2 step C2, in code, gives no notified.')
    expect(divCard(trace, d[3]).text).toBe('G1 is not reached when the flow ends at C4. Intended?')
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
  const card = (id: string) => all('button.tnode').find((b) => b.querySelector('.tid')!.textContent === id)!
  const click = (el: Element) => act(async () => (el as HTMLElement).click())
  const divcard = (words: string) => all('.divcard').find((b) => b.textContent!.includes(words))!

  it('shows chips, assumptions, and notes apart from warnings', () => {
    expect([...card('B2').querySelectorAll('.tchip')].map((c) => c.textContent)).toEqual(['needs returned', 'needs queued', 'gives notified'])
    const changes = card('C1').querySelector('.tchip.term')!
    expect(changes.textContent).toBe('changes loan')
    expect(changes.getAttribute('data-def')).toContain('A copy lent to a member')
    expect(changes.getAttribute('tabindex')).toBeNull()
    expect(host.querySelector('.tassumes')!.textContent).toBe('Assumesqueued: the title has an open reservation')
    expect(host.querySelector('.tsummary-assumes')!.textContent).toContain('Business assumes')
    expect(host.querySelector('.twarnings')!.textContent).toContain('1 warning on this trace')
    expect(host.querySelector('.tnotes')!.textContent).toContain('T027')
    expect(host.querySelector('.twarnings')!.textContent).not.toContain('T027')
    expect(host.textContent).toContain('4 places to look at in business and code')
  })

  it('counts a comment on a condition at the step that names it first', () => {
    expect(nodeEntries(doc, trace, 'B2').map((e) => e.id)).toEqual(['e1'])
    expect(card('B2').textContent).toContain('1 comment')
  })

  it('lights up a picked difference until something else is picked', async () => {
    await click(divcard('Not on every route'))
    expect(all('.tnode.hl').map((e) => e.querySelector('.tid')!.textContent).sort()).toEqual(['C1', 'C2'])
    expect(all('.tchip.hl').map((e) => e.textContent).sort()).toEqual(['gives returned', 'gives returned', 'needs returned'])
    await click(card('B1'))
    expect(all('.hl')).toHaveLength(0)
    await click(card('B1'))
    await click(divcard('Not all of it'))
    expect(all('.tnode.hl')).toHaveLength(2)
    await click(host.querySelector('button[aria-label="Close panel"]')!)
    expect(all('.hl')).toHaveLength(0)
  })

  it('lists needs and gives, and takes a comment on a condition', async () => {
    await click(card('B2'))
    const panel = host.querySelector('.trace-panel')!
    expect(panel.textContent).toContain('Needs:')
    expect(panel.textContent).toContain('queued: the title has an open reservation')
    expect(panel.querySelector('.entry')!.textContent).toContain('on condition queued')
    expect(panel.querySelector('.anchor-fixed')!.textContent).toBe('on step B2')
    await click(panel.querySelector('button[aria-label="Comment on condition queued"]')!)
    expect(panel.querySelector('.anchor-fixed')!.textContent).toBe('on condition queued')
  })

  it('opens and closes the list, and names what is in it', async () => {
    const button = host.querySelector('.gopen')!
    expect(button.textContent).toBe('4 places to look at · 1 warning')
    expect(host.querySelector('.trace-panel')).not.toBeNull()
    await click(button)
    expect(host.querySelector('.trace-panel')).toBeNull()
    // A step opens the panel by itself; the button goes back to the list.
    await click(card('B1'))
    expect(all('.divcard')).toHaveLength(0)
    await click(button)
    expect(all('.divcard').length).toBeGreaterThan(0)
  })

  it('dims what a selected step has nothing to do with', async () => {
    await click(card('B1'))
    expect(all('.tnode.dim').map((e) => e.querySelector('.tid')!.textContent).sort()).toEqual(['B2', 'C2'])
    expect(host.querySelectorAll('g.twire.is-realizes.on')).toHaveLength(1)
    await click(card('B1'))
    expect(all('.tnode.dim')).toHaveLength(0)
  })

  it('keeps a comment being written when the drawing is clicked', async () => {
    await click(card('B2'))
    const text = host.querySelector('textarea')!
    text.value = 'Half a thought'
    await click(host.querySelector('.graph-area')!)
    expect(host.querySelector('textarea')).toBe(text)
  })
})
