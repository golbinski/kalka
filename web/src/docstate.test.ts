import { describe, expect, it } from 'vitest'
import type { Doc, TeamDocState } from './api'
import { docState, type DocState } from './docstate'
import { inProject, readOnly } from './readonly'

const doc = (team?: Partial<TeamDocState>, more: Partial<Doc> = {}): Doc =>
  ({
    path: '/f/lending/renewals.md',
    rel: 'lending/renewals.md',
    title: 'Renewals',
    role: team ? 'reviewer' : 'owner',
    self: 'ola@library.example',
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
    team: team && { team: 'lending', held: true, version: 2, releaser: 'jan@library.example', ...team },
    ...more,
  }) as Doc

const texts = (s: DocState) => s.facts.map((f) => f.text)

describe('docState', () => {
  it('asks the owner to release unreleased edits', () => {
    const s = docState(doc({ releaser: 'ola@library.example', can_act: true, unreleased: true }))
    expect(texts(s)).toEqual(['You own it', 'Version 2', 'Edits not released yet'])
    expect(s.facts[2]).toMatchObject({ flag: true, title: expect.stringMatching(/as version 3/) })
    expect(s.head + s.sub).toBe('')
    expect(s.primary).toBe('release')
  })
  it('tells a reviewer who owns it', () => {
    const s = docState(doc({}))
    expect(texts(s)).toEqual(['Jan owns it', 'Version 2'])
    expect(s.primary).toBe('')
    // Edits in a copy that is not yours are flagged, with no release.
    expect(docState(doc({ unreleased: true }))).toMatchObject({ facts: [{}, {}, { text: 'Your copy has edits', flag: true }], primary: '' })
  })
  it('says where the approval of the version stands', () => {
    const v = (approval: Doc['approval']) => texts(docState(doc({}, { approval })))[1]
    expect(v({ state: 'draft' } as Doc['approval'])).toBe('Version 2, waiting for approval')
    expect(v({ state: 'approved', version: 2 } as Doc['approval'])).toBe('Version 2 approved')
    expect(v({ state: 'approved', version: 1 } as Doc['approval'])).toBe('Version 2, approved as version 1')
    expect(v({ state: 'changed', version: 1 } as Doc['approval'])).toBe('Version 2, changed since version 1 was approved')
  })
  it('offers Publish for a blueprint not shared yet', () => {
    const s = docState(doc(undefined, { scope: 'personal' }))
    expect(texts(s)).toEqual(['You own it', 'Only on this computer'])
    expect(s.primary).toBe('publish')
    // A structural error blocks; any other error only asks first.
    expect(docState(doc(undefined, { problems: [{ rule: 'kalka-id-invalid', id: 'DOC05', severity: 'blocking', message: 'x' }] })).primary).toBe('')
    expect(docState(doc(undefined, { problems: [{ rule: 'unknown-step', id: 'MODEL04', severity: 'error', message: 'x' }] })).primary).toBe('publish')
  })
  it('offers Publish for a note never sent, which has no kalka_id yet', () => {
    // The daemon gives such a note the local role; Personal is yours alone.
    const s = docState(doc(undefined, { role: 'local', scope: 'personal' }))
    expect(texts(s)).toEqual(['You own it', 'Only on this computer'])
    expect(s.primary).toBe('publish')
  })
  it('puts problems in place of the state', () => {
    expect(docState(doc({ disputed: true, team_owner: true }))).toMatchObject({ tone: 'warn', primary: 'choose' })
    expect(docState(doc({ disputed: true })).primary).toBe('')
    expect(docState(doc({ owner_not_member: true, team_owner: true }))).toMatchObject({ tone: 'danger', head: 'No owner: jan is no longer a member' })
    expect(docState(doc({}, { transfer: { moving_to: 'parcels' } })).head).toBe('Being moved to parcels')
  })
  it('says that the latest version has not arrived, and offers no release over it', () => {
    const s = docState(doc({ releaser: 'ola@library.example', can_act: true, unreleased: true, text_missing: true }))
    expect(s).toMatchObject({ tone: 'warn', head: 'Version 2 has not arrived here yet', primary: '' })
    // An owner chosen since may go on with the text at hand.
    expect(docState(doc({ can_act: true, unreleased: true, text_missing: true, reassigned_to: 'ola@library.example' })).primary).toBe('release')
  })
  it('says a change of owner is pending', () => {
    expect(docState(doc({ reassigned_to: 'ola@library.example' })).sub).toMatch(/Changing owner to you/)
  })
  it('reads a project folder\'s document, with no action', () => {
    const d = doc(undefined, { role: 'reader', scope: 'project', owner: 'jan@library.example', self: '' })
    const s = docState(d)
    expect(texts(s)).toEqual(['Jan owns it'])
    expect(texts(docState({ ...d, owner: undefined }))).toEqual(['No owner named in the file'])
    expect(s.primary).toBe('')
    expect(inProject(d) && readOnly(d)).toBe(true)
    expect(readOnly(doc(undefined, { domain: { viewing: 2 } as Doc['domain'] }))).toBe(true)
    expect(readOnly(doc())).toBe(false)
  })
})
