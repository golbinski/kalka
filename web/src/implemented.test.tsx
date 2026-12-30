// @vitest-environment jsdom
// The mark of an implemented plan (spec 6.8): who is offered it and when, what
// the dialog releases, and what a release says before it ends the mark.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, type Doc } from './api'
import { DocHeader } from './DocHeader'
import { implementRole } from './Issue'

let host: HTMLDivElement
let root: Root
beforeEach(() => {
  // jsdom has no modal dialogs.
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

const doc = (more: Partial<Doc> = {}, team: Partial<NonNullable<Doc['team']>> = {}, change = 'new'): Doc =>
  ({
    path: '/f/parcels/redelivery.md',
    rel: 'parcels/redelivery.md',
    title: 'Redelivery',
    owner: 'ewa@parcels.example',
    role: 'owner',
    self: 'ewa@parcels.example',
    sections: [],
    headings: [],
    entries: [],
    problems: [],
    invariants: [],
    glossary: { state: 'none', terms: [] },
    scope: 'parcels',
    traces: [{ lanes: ['business'], nodes: [{ id: 'B1', change: change || undefined }], findings: [], edges: [] }],
    refs: {},
    approval: { state: 'approved', version: 1 },
    team: { team: 'parcels', held: true, version: 1, releaser: 'ewa@parcels.example', can_act: true, ...team },
    ...more,
  }) as unknown as Doc

const MARKED = { implemented: '2026-11-20T10:00:00Z' }
const render = (d: Doc) => act(async () => root.render(<DocHeader doc={d} reload={() => {}} />))
const click = async (label: string) => {
  const b = [...document.querySelectorAll('button')].find((x) => x.textContent?.startsWith(label))
  if (!b) throw new Error('no button ' + label)
  await act(async () => b.click())
}

describe('who is offered the mark', () => {
  it('is the owner of an approved plan that changes something, without edits', () => {
    expect(implementRole(doc())).toBe('owner')
    expect(implementRole(doc({ approval: { state: 'changed', version: 1 } }))).toBe('')
    expect(implementRole(doc({ approval: { state: 'draft' } }))).toBe('')
    expect(implementRole(doc({}, { unreleased: true }))).toBe('')
    expect(implementRole(doc({ archived: MARKED.implemented }))).toBe('')
    // A map of a system is no work.
    expect(implementRole(doc({}, {}, ''))).toBe('')
    expect(implementRole(doc({ team: undefined, scope: 'personal' }))).toBe('')
  })
  it('is a team owner, who takes the plan over', () => {
    expect(implementRole(doc({ role: 'reviewer' }, { can_act: false, team_owner: true }))).toBe('take-over')
    expect(implementRole(doc({ role: 'reviewer' }, { can_act: false }))).toBe('')
  })
})

describe('the mark in the header', () => {
  it('is set after a dialog that says what happens', async () => {
    const mark = vi.spyOn(api, 'implement').mockResolvedValue({ implemented: true })
    await render(doc())
    await click('More')
    await click('Mark as implemented…')
    expect(document.body.textContent).toContain('Releases version 2; the approval stays.')
    expect(mark).not.toHaveBeenCalled()
    await act(async () => document.querySelector<HTMLElement>('dialog [data-action="doc.implemented"]')!.click())
    expect(mark).toHaveBeenCalledWith('parcels/redelivery.md', true, false)
  })
  it('is shown, and taken away without a dialog', async () => {
    const mark = vi.spyOn(api, 'implement').mockResolvedValue({ implemented: false })
    await render(doc(MARKED))
    expect(host.querySelector('.badge')!.textContent).toBe('implemented')
    await click('More')
    await click('Take the implemented mark away')
    expect(mark).toHaveBeenCalledWith('parcels/redelivery.md', false, false)
  })
  // kalka: kalka.documents#implemented-is-approved
  it('is said to end before a release that ends it', async () => {
    await render(doc({ ...MARKED, mark_ends: true }, { unreleased: true }))
    await click('Release v2')
    expect(host.textContent).toContain('it is no longer marked as implemented')
    await render(doc({ ...MARKED }, { unreleased: true }))
    expect(host.textContent).not.toContain('no longer marked')
  })
})
