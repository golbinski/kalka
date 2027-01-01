// Adoption in the app (spec 6.21): a domain's proposals with their states,
// Decide… for the owner only, and the decision sent per item.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { api, type Doc, type Entry, type ProposalView } from './api'
import { GlossaryBlock } from './Aids'
import { EntryCard } from './Review'
import { DomainStart } from './Team'
import { DocHeader } from './DocHeader'
import { AdoptFromDialog, AskDomainsDialog, DecidedPanel, Foundings, proposalState, Proposals } from './Proposals'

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

const open: ProposalView = {
  id: 'a'.repeat(32),
  author: 'courier@parcels.example',
  at: '2026-12-01T10:00:00Z',
  proposal: {
    target: 'loans',
    source_team: 'parcels',
    source_id: 'b'.repeat(32),
    source_version: 2,
    items: [
      { kind: 'invariant', name: 'N1', case: 'new', hash: '1', text: 'invariant N1: Online and desk renewals give the same due date' },
      { kind: 'invariant', name: 'loans#L3', case: 'retire', hash: '2', text: 'retires L3' },
    ],
  },
  outcome: '',
  open: true,
  source_rel: 'parcels/renewals.md',
  source_title: 'Online renewals',
}
const decided: ProposalView = { ...open, id: 'c'.repeat(32), open: false, outcome: 'partial', stamped: 3, decision: { re: open.id, on: 2, items: [{ name: 'N1', adopted: true, as: 'L4' }, { name: 'loans#L3', adopted: false, reason: 'the desk still uses it' }] } }

const doc = (canAdopt: boolean): Doc =>
  ({ rel: 'parcels/loans-domain.md', domain: { name: 'loans', team: 'parcels', version: 2, versions: [], proposals: [decided, open], can_adopt: canAdopt } }) as unknown as Doc

it('words the states', () => {
  expect(proposalState(open)).toBe('open')
  expect(proposalState(decided)).toBe('partial, released in v3')
  expect(proposalState({ ...decided, stamped: undefined })).toBe('partial, not released yet')
  expect(proposalState({ ...open, open: false, superseded: 'x' })).toBe('superseded')
})

it('lists the proposals; only the owner decides', async () => {
  await act(async () =>
    root.render(
      <>
        <Proposals doc={doc(false)} reload={() => {}} />
        <DecidedPanel doc={doc(false)} />
      </>,
    ),
  )
  expect(host.textContent).toContain('1 open')
  expect(host.textContent).toContain('adopted as L4')
  expect(host.textContent).toContain('declined: the desk still uses it')
  expect(host.querySelector('[data-action="domain.adopt"]')).toBeNull()
  await act(async () => root.render(<Proposals doc={doc(true)} reload={() => {}} />))
  const spy = vi.spyOn(api, 'adopt').mockResolvedValue({ path: '', decision: 'd', outcome: 'partial', adopted: {}, declined: [] })
  await act(async () => (host.querySelector('[data-action="domain.adopt"]') as HTMLButtonElement).click())
  const decline = [...document.querySelectorAll('fieldset')][1].querySelectorAll('input[type=radio]')[1] as HTMLInputElement
  await act(async () => decline.click())
  await act(async () => (document.querySelector('form button[type=submit]') as HTMLButtonElement).click())
  expect(spy).toHaveBeenCalledWith('parcels/loans-domain.md', open.id, { N1: '' }, { 'loans#L3': '' })
})

// kalka: kalka.language#one-text-can-hold
it('tells the owner what another open plan wants, before they choose', async () => {
  const d = doc(true)
  const plan = { title: 'Longer loans', doc: 'parcels/longer.md' }
  d.domain!.proposals = [{ ...open, others: { N1: { would_be_changed_by: [{ ...plan, text: 'Desk renewals give a later due date' }], would_be_retired_by: [plan] } } }]
  await act(async () => root.render(<Proposals doc={d} reload={() => {}} />))
  await act(async () => (host.querySelector('[data-action="domain.adopt"]') as HTMLButtonElement).click())
  const [n1, l3] = [...document.querySelectorAll('fieldset')]
  expect(n1.textContent).toContain('Another open plan wants something else. Only one can hold.')
  expect(n1.textContent).toContain('would be changed by Longer loansDesk renewals give a later due date')
  expect(n1.textContent).toContain('would be retired by Longer loans')
  expect(n1.querySelector('a')!.target).toBe('_blank')
  expect(l3.textContent).not.toContain('Another open plan')
})

it('keeps on top only what waits', async () => {
  const at = (n: number, p: Partial<ProposalView> = {}): ProposalView => ({ ...decided, id: String(n).repeat(32), at: `2026-12-0${n}T10:00:00Z`, ...p })
  const show = (proposals: ProposalView[], can = true) =>
    act(async () => {
      const d = doc(can)
      d.domain!.proposals = proposals
      root.render(
        <>
          <Proposals doc={d} reload={() => {}} />
          <DecidedPanel doc={d} />
        </>,
      )
    })
  const top = () => host.querySelector('section.proposals')
  const side = () => host.querySelector('details.side-fold') as HTMLDetailsElement
  await show([at(1), at(2, { outcome: 'declined', stamped: undefined }), at(3)])
  expect(top()).toBeNull()
  expect(side().open).toBe(false)
  expect(side().querySelector('.side-count')!.textContent).toBe('3')
  expect([...side().querySelectorAll('.muted.small')].map((s) => s.textContent)).toEqual(['2026-12-03', '2026-12-02', '2026-12-01'])
  // A decision to release waits for the owner, for nobody else.
  await show([at(1), at(2, { stamped: undefined })])
  expect(top()!.textContent).toContain('partial, not released yet')
  expect(top()!.querySelector('h3')!.textContent!.trim()).toBe('Proposals')
  expect(side().querySelector('.side-count')!.textContent).toBe('1')
  await show([at(1), at(2, { stamped: undefined })], false)
  expect(top()).toBeNull()
  expect(side().textContent).toContain('partial, not released yet')
  await show([open])
  expect(side()).toBeNull()
})

it('lists founding requests; only an owner of the target team answers', async () => {
  const req = { ...open, proposal: { ...open.proposal, target: 'parcels/loans.night', found: 'parcels/loans@v2' } }
  const d = (can: boolean) => ({ rel: 'parcels/night.md', foundings: [{ ...req, can_answer: can }] }) as unknown as Doc
  await act(async () => root.render(<Foundings doc={d(false)} reload={() => {}} />))
  expect(host.textContent).toContain('parcels/loans.night, parent parcels/loans@v2')
  expect(host.querySelector('[data-action="domain.found"]')).toBeNull()
  const spy = vi.spyOn(api, 'found').mockResolvedValue({ decision: 'd', domain: 'loans.night', team: 'parcels', path: '/f/Personal/loans.night-domain.md' })
  await act(async () => root.render(<Foundings doc={d(true)} reload={() => {}} />))
  await act(async () => (host.querySelector('[data-action="domain.found"]') as HTMLButtonElement).click())
  expect(spy).toHaveBeenCalledWith('parcels/night.md', open.id, false, '')
  expect(host.textContent).toContain('is in Personal, unpublished')
})

/** type sets an input's value as a person typing would. */
async function type(el: HTMLInputElement, v: string) {
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(el, v)
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })
}

it('declines a founding request with a reason, and keeps the dialog on a refusal', async () => {
  const req = { ...open, can_answer: true, proposal: { ...open.proposal, target: 'parcels/loans.night', found: 'parcels/loans@v2' } }
  const spy = vi.spyOn(api, 'found').mockRejectedValueOnce(new Error('answered already')).mockResolvedValue({ decision: 'd', domain: 'loans.night', team: 'parcels' })
  await act(async () => root.render(<Foundings doc={{ rel: 'parcels/night.md', foundings: [req] } as unknown as Doc} reload={() => {}} />))
  await act(async () => ([...host.querySelectorAll('button')].find((b) => b.textContent === 'Decline…') as HTMLButtonElement).click())
  expect(spy).not.toHaveBeenCalled()
  await type(document.querySelector('[aria-label="Reason"]')!, ' the night desk closes ')
  const submit = () => act(async () => (document.querySelector('form button[type=submit]') as HTMLButtonElement).click())
  await submit()
  expect(document.querySelector('form')!.textContent).toContain('answered already')
  await submit()
  expect(spy).toHaveBeenLastCalledWith('parcels/night.md', open.id, true, 'the night desk closes')
  expect(document.querySelector('form')).toBeNull()
})

it('adopts from a blueprint that was not proposed', async () => {
  const src = (n: string) => ({ kalka_id: n, rel: n + '.md', title: 'Plan ' + n, version: 1, items: [{ ...open.proposal.items[0], name: n }] })
  vi.spyOn(api, 'adoptSources').mockResolvedValue([src('A'), src('B')])
  const spy = vi.spyOn(api, 'adoptFrom').mockResolvedValue({ path: '', decision: 'd', outcome: 'adopted', adopted: {}, declined: [] })
  const done = vi.fn()
  await act(async () => root.render(<AdoptFromDialog doc={doc(true)} onClose={() => {}} onDone={done} />))
  const pick = document.querySelector('select')!
  await act(async () => {
    pick.value = 'B'
    pick.dispatchEvent(new Event('change', { bubbles: true }))
  })
  await type(document.querySelector('[aria-label="Name for B"]')!, 'L9')
  await act(async () => (document.querySelector('form button[type=submit]') as HTMLButtonElement).click())
  expect(spy).toHaveBeenCalledWith('parcels/loans-domain.md', 'B', { B: 'L9' }, {})
  expect(done).toHaveBeenCalled()
})

it('says when there is nothing to adopt from', async () => {
  vi.spyOn(api, 'adoptSources').mockResolvedValue([])
  await act(async () => root.render(<AdoptFromDialog doc={doc(true)} onClose={() => {}} onDone={() => {}} />))
  expect(document.body.textContent).toContain('No approved blueprint held here')
})

it('says a proposal and its answer in words, not as they are stored', async () => {
  const e = (x: Partial<Entry>): Entry => ({ id: 'e', kind: 'comment', author: 'ewa@parcels.example', timestamp: '2026-12-01T10:00:00Z', anchor: '', rev: '', body: 'raw · hash:d4ccc40f', valid: true, ...x })
  const show = async (x: Partial<Entry>) => {
    await act(async () => root.render(<EntryCard e={e(x)} replies={new Map()} byId={new Map()} />))
    expect(host.textContent).not.toContain('hash')
    return host.textContent
  }
  const p = { ...open.proposal, source_title: 'Online renewals', source_rel: 'parcels/renewals.md' }
  expect(await show({ kind: 'proposal', proposal: p })).toContain('Proposed 2 items from Online renewals v2: N1, loans#L3')
  expect(await show({ kind: 'proposal', proposal: { ...p, target: 'parcels/loans.night', found: 'parcels/loans@v2' } })).toContain('Asked to found parcels/loans.night with 2 items')
  expect(await show({ kind: 'decision', decision: decided.decision })).toContain('adopted N1 as L4 · declined loans#L3: the desk still uses it')
  const no = (name: string, reason?: string) => ({ name, adopted: false, reason })
  expect(await show({ kind: 'decision', decision: { re: 'x', founded: '-', items: [no('N1', 'too early'), no('N2', 'too early')] } })).toContain('Decided: declined N1, N2: too early')
  expect(await show({ kind: 'decision', decision: { re: 'x', on: 1, items: [no('N1', 'too early'), no('N2')] } })).toContain('declined N1 (too early), N2 ·')
})

it('draws a glossary block for a domain; an unreadable one stays code', async () => {
  const d = { glossary: { state: 'held', terms: [] }, block_terms: [{ term: 'night locker', definition: 'Opens late', for: 'loans.night', line: 12 }] } as unknown as Doc
  await act(async () => root.render(<GlossaryBlock doc={d} line={10} end={13} source="for loans.night" />))
  expect(host.textContent).toContain('for loans.night')
  expect(host.textContent).not.toContain('cannot read')
  await act(async () => root.render(<GlossaryBlock doc={d} line={20} end={23} source="term" />))
  expect(host.textContent).toContain('cannot read this block')
})

it('asks the domains again for what was not proposed', async () => {
  const d = { rel: 'parcels/night.md', unproposed: [{ node: 'loans', domain: 'parcels/loans', items: 2 }, { node: 'routes', skipped: 'desk/routes@v1 is not held here' }] } as unknown as Doc
  const spy = vi.spyOn(api, 'proposeBlueprint').mockResolvedValue([{ node: 'loans', domain: 'parcels/loans', items: 2, proposal: 'p' }, { node: 'routes', skipped: 'desk/routes@v1 is not held here' }, { node: 'x', skipped: 'nothing new', up_to_date: true }])
  const close = vi.fn()
  const done = vi.fn()
  await act(async () => root.render(<AskDomainsDialog doc={d} onClose={close} onDone={done} />))
  const text = () => document.querySelector('form')!.textContent
  expect(text()).toContain('parcels/loans: 2 items not proposed yet')
  expect(text()).toContain('routes: desk/routes@v1 is not held here')
  await act(async () => (document.querySelector('form button[type=submit]') as HTMLButtonElement).click())
  expect(spy).toHaveBeenCalledWith('parcels/night.md')
  expect(text()).toContain('parcels/loans: 2 items proposed')
  expect(text()).not.toContain('nothing new')
  await act(async () => (document.querySelector('form button[type=button]') as HTMLButtonElement).click())
  expect(done).toHaveBeenCalled()
  expect(close).not.toHaveBeenCalled()
})

it('offers it in the menu only while something is left', async () => {
  const d = (unproposed?: unknown[]) =>
    ({ path: '/f/parcels/night.md', rel: 'parcels/night.md', title: 'Night', role: 'owner', owner: 'ewa@parcels.example', self: 'ewa@parcels.example', scope: 'parcels', sections: [], headings: [], entries: [], problems: [], invariants: [], glossary: { state: 'none', terms: [] }, traces: [], refs: {}, unproposed, team: { team: 'parcels', held: true, version: 1, releaser: 'ewa@parcels.example', can_act: true } }) as unknown as Doc
  const menu = async (doc: Doc, key: string) => {
    await act(async () => root.render(<DocHeader key={key} doc={doc} reload={() => {}} />))
    await act(async () => ([...host.querySelectorAll('button')].find((b) => b.textContent?.startsWith('More')) as HTMLButtonElement).click())
    return document.body.textContent
  }
  expect(await menu(d([{ node: 'loans', items: 1 }]), 'a')).toContain('Ask the domains again…')
  expect(await menu(d(), 'b')).not.toContain('Ask the domains again…')
})

it('offers a small domain to start from, in typed blocks', async () => {
  await act(async () => root.render(<DomainStart team="desk" />))
  const text = host.querySelector('pre')!.textContent
  expect(text).toMatch(/^---\nkalka_kind: domain\n/)
  expect(text).toContain('```glossary\nterm copy: ')
  expect(text).toContain('```invariants\ninvariant one-loan: ')
})
