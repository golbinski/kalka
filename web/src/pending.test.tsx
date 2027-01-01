// Pending implementation in the app (spec 6.21): what each item says, the
// owner's links, the hand edits of a release, and what was not told.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { api, type Doc, type DomainEdits, type Entry, type InvariantRow, type Pending } from './api'
import { GlossaryBlock, ImplementedPanel, InvariantBlock, InvariantsPanel, linkerOf } from './Aids'
import { ImplementedDialog } from './Issue'
import { itemDef, termDef } from './markdown'
import { HandEdits, PendingLine, PlanGoals, RetiredPanel, SinceLine } from './Pending'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

let host: HTMLDivElement
let root: Root
beforeEach(() => {
  HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
    this.open = true
  }
  HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) {
    this.open = false
  }
  host = document.createElement('div')
  document.body.appendChild(host)
  root = createRoot(host)
})
afterEach(() => {
  act(() => root.unmount())
  host.remove()
  vi.restoreAllMocks()
})

const plan = { kalka_id: 'b'.repeat(32), team: 'parcels', version: 3, title: 'Online renewals', doc: 'parcels/renewals.md' }
const changed: Pending = { case: 'change', plan, until: 'A loan is renewed at most twice' }
const row = (id: string, line: number, more: Partial<InvariantRow>): InvariantRow => ({ ref: id, id, statement: `Rule ${id}`, line, resolved: true, guarded_by: [], gaps: [], section: 'rules', ...more })
const doc = (own: boolean, more: object = {}): Doc =>
  ({
    rel: 'parcels/loans-domain.md',
    entries: [],
    traces: [],
    invariants: [row('L1', 3, {}), row('L2', 4, { pending: changed, from: [{ ...plan, case: 'change' }] }), row('L3', 5, { from: [{ ...plan, case: 'new', linked: true, implemented: '2026-12-02T10:00:00Z' }] })],
    block_terms: [{ term: 'renewal', definition: 'Another loan period', line: 9 }],
    term_standing: { 'loans#renewal': { pending: { case: 'new', plan }, from: [{ ...plan, case: 'new' }] } },
    glossary: { state: 'held', terms: [{ term: 'renewal', definition: 'Another loan period', domain: 'loans', line: 9 }] },
    domain: { name: 'loans', team: 'parcels', version: 4, versions: [], can_adopt: own, ...more },
  }) as unknown as Doc
const button = (label: string) => [...document.querySelectorAll('button')].find((b) => (b.getAttribute('aria-label') ?? b.textContent) === label)
const settle = () => act(async () => {})

// kalka: kalka.documents#pending-from-the-log
it('says under an item what is pending, what holds until then, and where it comes from', async () => {
  act(() => root.render(<InvariantBlock doc={doc(false)} line={1} end={8} source="" />))
  const [l1, l2, l3] = [...host.querySelectorAll('.inv-card')]
  expect(l1.querySelector('.item-from')).toBeNull()
  expect(l2.textContent).toContain('pending implementation by Online renewals')
  expect(l2.textContent).toContain('Until then: A loan is renewed at most twice')
  expect(l3.textContent).not.toContain('pending')
  expect(l3.textContent).toContain('brought by Online renewals, added at the adoption, implemented 2026-12-02')
  expect(l2.textContent!.match(/Online renewals/g)).toHaveLength(1) // named once
  expect(l2.querySelector('a')?.getAttribute('href')).toContain('renewals.md')
  expect(host.querySelector('.item-acts')).toBeNull() // only the owner links
  act(() => root.render(<GlossaryBlock doc={doc(false)} line={8} end={12} source="" />))
  expect(host.textContent).toContain('pending implementation')
  // On hover, where the item is read from another document too.
  const link = linkerOf(doc(false))
  expect(itemDef(link.items!.get('L2'))).toContain('Pending implementation, by “Online renewals”\nUntil then: A loan is renewed at most twice')
  expect(termDef(link.terms!.terms[0])).toContain('Pending implementation')
})

// kalka: kalka.documents#links-by-owner
it('lets the owner link, unlink and say for a plan that it is built', async () => {
  const link = vi.spyOn(api, 'link').mockResolvedValue({})
  vi.spyOn(api, 'linkPlans').mockResolvedValue([{ kalka_id: 'x1', title: 'Desk limits' }])
  const built = vi.spyOn(api, 'implementedFor').mockResolvedValue({ implemented: true })
  act(() => root.render(<InvariantBlock doc={doc(true)} line={1} end={8} source="" />))
  const menu = async (item: string, label: string) => {
    act(() => button(`The plan of ${item}`)!.click())
    await act(async () => [...document.querySelectorAll<HTMLElement>('.menu-item')].find((b) => b.textContent!.startsWith(label))!.click())
  }
  await menu('L2', 'Mark as implemented')
  expect(built).toHaveBeenCalledWith('parcels/loans-domain.md', plan.kalka_id, true)
  await menu('L3', 'Unlink')
  expect(link).toHaveBeenLastCalledWith('parcels/loans-domain.md', 'L3', '')
  await menu('L1', 'Link to a plan…')
  await settle()
  const select = document.querySelector('dialog select') as HTMLSelectElement
  expect(select.value).toBe('') // nothing is chosen for them
  expect((button('Link') as HTMLButtonElement).disabled).toBe(true)
  act(() => {
    select.value = 'x1'
    select.dispatchEvent(new Event('change', { bubbles: true }))
  })
  await act(async () => button('Link')!.click())
  expect(link).toHaveBeenLastCalledWith('parcels/loans-domain.md', 'L1', 'x1')
})

it('shows hand edits before a release, keeps the plans chosen, and writes nothing', async () => {
  const edits: DomainEdits = {
    edits: [
      { name: 'L1', kind: 'invariant', case: 'change', now: 'invariant L1: At most six loans', was: 'invariant L1: At most ten loans' },
      { name: 'L4', kind: 'invariant', case: 'new', now: 'invariant L4: The desk sees every loan' },
      { name: 'L3', kind: 'invariant', case: 'retire', was: 'invariant L3: One loan at a time', plan: 'x2' },
    ],
    plans: [
      { kalka_id: 'x1', title: 'Desk limits', adopted: true },
      { kalka_id: 'x2', title: 'Night desk' },
    ],
  }
  const link = vi.spyOn(api, 'link').mockResolvedValue({})
  const links = vi.fn()
  const show = async (key: number, plans = edits.plans) => {
    vi.spyOn(api, 'domainEdits').mockResolvedValue({ edits: edits.edits, plans })
    act(() => root.render(<HandEdits key={key} doc={doc(true)} onLinks={links} />))
    await settle()
  }
  await show(1)
  expect(host.textContent).toContain('Changed by hand since version 4')
  const selects = [...host.querySelectorAll('select')]
  expect(selects.map((s) => [s.value, s.required])).toEqual([
    ['', false],
    ['', false],
    ['x2', false],
  ])
  expect([...host.querySelectorAll('.linediff')].map((d) => [...d.children].map((l) => l.textContent))).toEqual([
    ['− invariant L1: At most ten loans', '+ invariant L1: At most six loans'],
    ['+ invariant L4: The desk sees every loan'],
    ['− invariant L3: One loan at a time'],
  ])
  await act(async () => button('All to “Desk limits”')!.click())
  expect(links).toHaveBeenLastCalledWith(['L1', 'L4', 'L3'].map((item) => ({ item, plan: 'x1' })))
  expect(button('All to “Desk limits”')).toBeUndefined()
  const pick = (i: number, v: string) =>
    act(() => {
      const s = host.querySelectorAll('select')[i]
      s.value = v
      s.dispatchEvent(new Event('change', { bubbles: true }))
    })
  // What the domain says already is no choice.
  pick(0, '')
  pick(2, 'x2')
  expect(links).toHaveBeenLastCalledWith([{ item: 'L4', plan: 'x1' }])
  pick(2, '')
  expect(links).toHaveBeenLastCalledWith([{ item: 'L4', plan: 'x1' }, { item: 'L3', plan: '' }])
  expect(link).not.toHaveBeenCalled()
  // All to one plan only when exactly one was adopted.
  await show(2, edits.plans.map((p) => ({ ...p, adopted: false })))
  expect(host.textContent).not.toContain('All to')
  await show(3, edits.plans.map((p) => ({ ...p, adopted: true })))
  expect(host.textContent).not.toContain('All to')
  // Nothing by hand, or no plan it could belong to: not a word.
  await show(4, [])
  expect(host.textContent).toBe('')
})

it('lists retired items, implemented plans, and those since the last release', () => {
  const d = doc(true, {
    retired: [{ kind: 'invariant', name: 'L5', pending: { case: 'retire', plan: { kalka_id: 'c'.repeat(32), team: 'parcels' }, until_not_here: 2 } }],
    implemented: [{ ...plan, implemented: '2026-12-02T10:00:00Z' }],
    implemented_since: [{ rel: 'a.md', title: 'Online renewals' }, { rel: 'b.md', title: 'Night desk' }],
  })
  act(() =>
    root.render(
      <>
        <RetiredPanel doc={d} open />
        <ImplementedPanel doc={d} />
        <SinceLine doc={d} />
      </>,
    ),
  )
  expect(host.textContent).toContain('L5retirement pending implementation by a plan of parcels that is not here')
  expect(host.textContent).toContain('Until then the text of v2 holds, which is not here.')
  expect(host.textContent).toContain('Implemented plans')
  expect(host.textContent).toContain('2 plans were implemented since version 4: Online renewals, Night desk')
})

it('shows goals to read, and what a domain was not told', async () => {
  act(() => root.render(<PlanGoals goals={[{ id: 'G1', text: 'Copies are back sooner' }]} />))
  expect(host.textContent).toContain('G1 Copies are back sooner')
  expect(host.querySelectorAll('input, button, select').length).toBe(0)

  const done = vi.fn()
  const plain = { ...doc(false), domain: undefined, team: { version: 3 } } as unknown as Doc
  const mark = vi.spyOn(api, 'implement').mockResolvedValue({ implemented: true, domains: [{ node: 'loans', domain: 'parcels/loans', mark: true, proposal: 'e1' }] })
  act(() => root.render(<ImplementedDialog doc={plain} takeOver={false} onClose={() => {}} onDone={done} />))
  await act(async () => button('Mark as implemented')!.click())
  expect(done).toHaveBeenCalledTimes(1) // all told: nothing more to read
  mark.mockResolvedValue({ implemented: true, domains: [{ node: 'loans', domain: 'parcels/loans', mark: true, skipped: 'you are not in parcels' }] })
  act(() => root.render(<ImplementedDialog key="2" doc={plain} takeOver={false} onClose={() => {}} onDone={done} />))
  await act(async () => button('Mark as implemented')!.click())
  expect(done).toHaveBeenCalledTimes(1)
  expect(document.querySelector('dialog')!.textContent).toContain('parcels/loans: not told: you are not in parcels')
})

it('words the entries of the log, and why one is ignored', () => {
  const e = (kind: string, pending: Entry['pending']): Entry => ({ id: 'e1', kind, author: 'olga@example.org', timestamp: '2026-12-02T10:00:00Z', anchor: '', rev: '', body: '', valid: true, pending })
  const say = (kind: string, p: Entry['pending']) => {
    act(() => root.render(<PendingLine e={e(kind, p)} />))
    return host.textContent
  }
  expect(say('linked', { item: 'L9', plan: 'b', plan_title: 'Desk limits', ignored: 'only dana links' })).toMatch(/^Linked L9 to Desk limits · .* · ignored: only dana links$/)
  expect(say('linked', { item: 'L9', undone: true })).toMatch(/^Unlinked L9 {1,2}· /)
  expect(say('implemented', { undone: true, plan: 'b', plan_title: 'Desk limits' })).toMatch(/^No longer implemented: Desk limits · /)
})

// kalka: kalka.language#would-be-changed-is-said
it('says under an item which plan would change it, and to what', () => {
  const d = doc(false)
  d.invariants = [row('L1', 3, { would_be_changed_by: [{ ...plan, text: 'Ten loans, or twelve' }] }), row('L2', 4, {})]
  act(() => root.render(<InvariantBlock doc={d} line={1} end={8} source="" />))
  const [l1, l2] = [...host.querySelectorAll('.inv-card')]
  expect(l1.textContent).toContain('would be changed by Online renewalsTen loans, or twelve')
  expect(l1.querySelector('a')?.getAttribute('href')).toContain('renewals.md')
  expect(l2.querySelector('.item-from')).toBeNull()
  act(() => root.render(<InvariantsPanel doc={d} open />))
  expect(host.textContent).toContain('would be changed')
})
