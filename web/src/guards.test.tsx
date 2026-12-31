// @vitest-environment jsdom
// Who guards an invariant, across the plans held (spec 6.15, 11.1): on its
// card, beside the document and in the graph.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { InvariantBlock, InvariantsPanel, linkerOf } from './Aids'
import { api, type Doc, type Graph, type Guard } from './api'
import { GraphPage } from './Graph'
;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

let host: HTMLElement
let root: Root
beforeEach(() => {
  host = document.body.appendChild(document.createElement('div'))
  root = createRoot(host)
})
afterEach(() => {
  act(() => root.unmount())
  host.remove()
  vi.restoreAllMocks()
})

const step = (plan: number, node: string, more: Partial<Guard> = {}): Guard => ({ trace: 0, node, text: 'Lend it', doc: `plans/p${plan}.md`, title: `Plan ${plan}`, ...more })
const doc = (guarded_by: Guard[], more: Partial<Doc> = {}) =>
  ({
    rel: 'loans.md',
    entries: [],
    problems: [],
    traces: [],
    glossary: { state: 'none', terms: [] },
    domain: { name: 'loans' },
    invariants: [{ ref: 'L1', id: 'L1', statement: 'One loan at a time', resolved: true, gaps: [], guarded_by, line: 3 }],
    ...more,
  }) as unknown as Doc
const card = (d: Doc) => act(async () => root.render(<InvariantBlock doc={d} line={1} end={9} source="" />))
const panel = (d: Doc) => act(async () => root.render(<InvariantsPanel doc={d} open />))
const links = (at: ParentNode = host) => [...at.querySelectorAll('a')].map((a) => [a.textContent, a.getAttribute('href')])

it('lists the steps of other plans on the card, plan by plan', async () => {
  await card(doc([step(1, 'C1'), step(1, 'C2', { trace: 1, removed: true }), step(2, 'S3', { pinned: 'loans@v1' })]))
  expect(host.querySelector('.guard-plans .kw')!.textContent).toBe('guarded by')
  expect(links()).toEqual([
    ['Plan 1', '#/doc/plans%2Fp1.md'],
    ['C1 Lend it', '#/trace/plans%2Fp1.md/1?node=C1'],
    ['C2 Lend it', '#/trace/plans%2Fp1.md/2?node=C2'],
    ['Plan 2', '#/doc/plans%2Fp2.md'],
    ['S3 Lend it', '#/trace/plans%2Fp2.md/1?node=S3'],
  ])
  expect(host.textContent).toContain('(removed)')
  expect(host.textContent).toContain('Plan 2 (loans@v1)')
  expect(host.querySelector('details')).toBeNull()
})

it('shows three plans, and the rest on request', async () => {
  await card(doc([1, 2, 3, 4, 5].map((n) => step(n, 'C1'))))
  const more = host.querySelector('details')!
  expect(more.open).toBe(false)
  expect(more.querySelector('summary')!.textContent).toBe('and 2 more plans')
  expect(links(more).length).toBe(4)
  expect(links().length).toBe(10)
})

it('says nothing on the card when no step guards it, and does beside a domain', async () => {
  await card(doc([]))
  expect(host.textContent).not.toMatch(/guard/)
  await panel(doc([]))
  expect(host.textContent).toContain('guarded by no step held here')
  expect(host.querySelector('.flag')).toBeNull()
  expect(host.querySelector('.side-count')!.textContent).toBe('1')
  await panel(doc([step(1, 'C1'), step(1, 'C2'), step(2, 'S3')]))
  expect(host.textContent).toContain('guarded by 3 steps in 2 plans')
})

it('says apart, on a closed line, which steps of implemented plans guarded it', async () => {
  const d = doc([])
  d.invariants[0].guarded_when_built_by = [step(1, 'C1'), step(1, 'C5')]
  await card(d)
  const line = host.querySelector('details')!
  expect(line.open).toBe(false)
  expect(line.querySelector('summary')!.textContent).toBe('guarded when built by 2 steps in 1 plan')
  expect(links(line)).toEqual([
    ['Plan 1', '#/doc/plans%2Fp1.md'],
    ['C1 Lend it', '#/trace/plans%2Fp1.md/1?node=C1'],
    ['C5 Lend it', '#/trace/plans%2Fp1.md/1?node=C5'],
  ])
  expect(host.querySelector('.kw')?.textContent ?? '').not.toBe('guarded by')
  await panel(d)
  expect(host.textContent).toContain('guarded when built by 2 steps in 1 plan')
  expect(host.textContent).not.toContain('guarded by no step')
  d.invariants[0].guarded_by = [step(2, 'S3')]
  await panel(d)
  expect(host.textContent).toContain('guarded by 1 step in 1 plan · guarded when built by 2 steps in 1 plan')
})

it("keeps a plan's own steps and its gap apart from other plans", async () => {
  const d = doc([step(1, 'C1')], { domain: undefined })
  d.invariants[0].gaps = ['unguarded']
  await card(d)
  expect(host.textContent).toContain('No step of this plan guards it')
  expect(links().length).toBe(2)
  expect(linkerOf(d).items!.get('L1')!.state).toBe('not guarded')
  await panel(doc([{ trace: 0, node: 'B1', text: 'Own' }, step(1, 'C1')], { domain: undefined }))
  expect(host.textContent).toContain('B1 guards it · guarded by 1 step in 1 plan')
})

it('lists in the graph the steps of plans that are not drawn', async () => {
  const g = {
    focus: 'd',
    title: 'Loans',
    nodes: [
      { id: 'd', kind: 'domain', band: 'domain', domain: 'loans', title: 'Loans', rel: 'loans.md', focus: true },
      { id: 'd/invariant:L1', kind: 'invariant', card: 'd', item: 'L1', text: 'One loan at a time', guarded_by: [step(1, 'C1'), step(2, 'S3', { pinned: 'loans@v1' })], guarded_when_built_by: [step(3, 'C4')] },
    ],
    edges: [],
    open: [],
  } as unknown as Graph
  vi.spyOn(api, 'graph').mockResolvedValue({ graph: g, rel: 'loans.md' })
  await act(async () => root.render(<GraphPage doc={doc([])} />))
  const item = [...host.querySelectorAll<HTMLElement>('.gcard .gitem')].find((e) => e.textContent!.includes('L1'))!
  await act(async () => item.click())
  const list = host.querySelector('.glinks')!
  expect(list.querySelector('.kw')!.textContent).toBe('guarded by')
  expect(links(list)).toEqual([
    ['C1 Lend itPlan 1', '#/trace/plans%2Fp1.md/1?node=C1'],
    ['S3 Lend itPlan 2 (loans@v1)', '#/trace/plans%2Fp2.md/1?node=S3'],
  ])
  const built = host.querySelectorAll('.glinks')[1]
  expect(built.querySelector('.kw')!.textContent).toBe('guarded when built by')
  expect(links(built)).toEqual([['C4 Lend itPlan 3', '#/trace/plans%2Fp3.md/1?node=C4']])
})
