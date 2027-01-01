// The document page (spec 11.1): the title once, terms underlined once in a
// section, the comments under their section, and the notes beside the text.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { api, type Doc } from './api'
import { DocHeader } from './DocHeader'
import { Review } from './Review'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

let host: HTMLDivElement
let root: Root
beforeEach(() => {
  host = document.createElement('div')
  document.body.appendChild(host)
  root = createRoot(host)
  vi.spyOn(api, 'rules').mockResolvedValue([])
})
afterEach(() => {
  act(() => root.unmount())
  host.remove()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const sec = (level: number, text: string, line: number, body: string) => ({ heading: { level, text, slug: text.toLowerCase(), line }, slugs: [text.toLowerCase()], line, markdown: `${'#'.repeat(level)} ${text}\n\n${body}\n` })
const doc = (more: Partial<Doc> = {}): Doc => {
  const sections = [sec(1, 'Renewals', 1, 'A loan ends. A loan is renewed.'), sec(2, 'Scope', 5, 'One loan, not a borrowing.'), sec(2, 'Plan', 9, 'Later.')]
  return {
    path: '/f/lending/r.md',
    rel: 'r.md',
    title: 'Renewals',
    role: 'owner',
    self: 'ola@library.example',
    scope: 'lending',
    rev: '1',
    sections,
    headings: sections.map((s) => s.heading),
    entries: [{ id: 'e1', kind: 'comment', author: 'jan@library.example', timestamp: '2026-11-01T10:00:00Z', body: 'Why one?', anchor: 'scope', section: 'scope', valid: true, sig: 'ok' }],
    problems: [{ rule: 'goal-unclaimed', id: 'MODEL36', severity: 'warning', message: 'goal G1: nothing realizes it' }],
    invariants: [{ ref: 'loans#I1', id: 'I1', domain: 'loans', statement: 'One loan at a time', line: 3, resolved: true, gaps: [], guarded_by: [{ trace: 0, node: 'S2' }, { trace: 0, node: 'S4', removed: true }] }],
    glossary: { state: 'held', ref: 'lending/loans@v1', terms: [{ term: 'loan', definition: 'One copy lent', aliases: ['borrowing'], line: 1 }] },
    traces: [],
    refs: {},
    team: { team: 'lending', held: true, version: 1, releaser: 'ola@library.example', can_act: true, unreleased: true },
    ...more,
  } as unknown as Doc
}
const show = (d: Doc) => act(async () => root.render(<Review doc={d} reload={() => {}} />))
const button = (text: string) => [...host.querySelectorAll('button')].find((b) => b.textContent === text)!

it('shows the title once, and underlines a term once in a section', async () => {
  await show(doc())
  expect([...host.querySelectorAll('h1')].map((h) => h.textContent)).toEqual(['Renewals'])
  const terms = [...host.querySelectorAll('.doc-text .term')].map((t) => [t.textContent, t.className, t.hasAttribute('tabindex')])
  expect(terms).toEqual([
    ['loan', 'term', true],
    ['loan', 'term again', false],
    ['loan', 'term', true],
    // The wrong word is marked every time.
    ['borrowing', 'term alias', true],
  ])
})

it('puts comments under their section, and takes one there', async () => {
  await show(doc())
  expect(host.querySelector('#s-scope .entry')!.textContent).toContain('Why one?')
  expect(host.querySelector('#s-plan .sec-notes')).toBeNull()
  await act(async () => (host.querySelector('[aria-label="Comment on “Plan”"]') as HTMLButtonElement).click())
  expect(host.querySelector('#s-plan .composer')).not.toBeNull()
})

it('notes beside the text say what is checked, guarded and meant', async () => {
  await show(doc())
  const side = host.querySelector('.doc-side')!
  expect([...side.querySelectorAll('.doc-contents a')].map((a) => a.textContent)).toEqual(['Scope1', 'Plan', 'General'])
  expect([...side.querySelectorAll('details')].map((d) => [d.querySelector('summary')!.textContent, d.open])).toEqual([
    ['Checks1 warning', true],
    ['Invariants1', true],
    ['Terms1', true],
  ])
  expect(side.textContent).toContain('S2 and S4 (removed) guard it')
  expect(side.textContent).not.toContain('One copy lent')
  await act(async () => button('loan').click())
  expect(side.querySelector('.term-def')!.textContent).toContain('One copy lentalias borrowing')
})

it('lists what uses a domain, and no comments in a project folder', async () => {
  const domain = { name: 'loans', team: '', version: 0, versions: [], children: ['lending/loans.night'], used_by: [{ kalka_id: '', rel: 'p.md', title: 'Drop box' }] }
  await show(doc({ role: 'reader', team: undefined, domain, entries: [] } as Partial<Doc>))
  expect(host.querySelector<HTMLAnchorElement>('.doc-side a[href="#/doc/p.md"]')!.textContent).toBe('Drop box')
  expect(host.querySelector('.doc-side')!.textContent).toContain('lending/loans.night')
  expect(host.querySelector('.doc-contents')!.textContent).toBe('ScopePlan')
  expect(host.querySelector('.add-note')).toBeNull()
})

it('asks for a note before releasing, and shows the errors first', async () => {
  const release = vi.spyOn(api, 'release').mockResolvedValue({} as never)
  await act(async () => root.render(<DocHeader doc={doc({ problems: [{ rule: 'unknown-step', id: 'MODEL04', severity: 'error', message: 'a step is named twice' }] })} reload={() => {}} />))
  await act(async () => button('Release v2…').click())
  expect(release).not.toHaveBeenCalled()
  expect(host.textContent).toContain('a step is named twice unknown-step (MODEL04)')
  await act(async () => button('Release v2 anyway').click())
  expect(release).toHaveBeenCalledWith('r.md', '', [])
})

it('counts what could not run as unchecked, by the name of the severity', async () => {
  await show(doc({ problems: [{ rule: 'domain-not-here', id: 'DOC24', severity: 'unchecked', message: 'loans is not here' }] }))
  const checks = [...host.querySelectorAll('details, section')].find((s) => s.textContent!.startsWith('Checks'))!
  expect(checks.textContent).toContain('1 unchecked')
  expect(checks.textContent).toContain('domain-not-here (DOC24)')
  expect(checks.textContent).not.toContain('not checked')
})

it('lists the other domains closed, and nothing when there are none', async () => {
  await show(doc({ other_domains: [{ name: 'parcels.returns', title: 'Returns', rel: 'returns.md' }] }))
  const fold = [...host.querySelectorAll('details')].find((d) => d.textContent?.includes('Other domains'))!
  expect(fold.open).toBe(false)
  expect(fold.querySelector('summary')!.textContent).toBe('Other domains1')
  expect(fold.querySelector('a')!.getAttribute('href')).toContain('returns.md')
  await show(doc({}))
  expect(host.textContent).not.toContain('Other domains')
})

it('says of every domain the plan names when a newer version is here', async () => {
  const ref = (domain: string, latest: number) => ({ ref: `lending/${domain}@v1`, team: 'lending', domain, version: 1, latest, rel: `${domain}.md`, held: true })
  const kept = new Map<string, string>()
  vi.stubGlobal('localStorage', { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v) })
  await show(doc({ domain_refs: [ref('loans', 1), ref('copies', 2), ref('members', 2)] }))
  const notes = () => [...host.querySelectorAll('.side-note')].map((n) => n.textContent)
  expect(notes()).toHaveLength(2)
  expect(notes()[0]).toContain('The copies domain has a newer version')
  // Dismissing one leaves the other, at the same version number.
  await act(async () => button('Dismiss').click())
  expect(notes()).toHaveLength(1)
  expect(notes()[0]).toContain('The members domain')
})
