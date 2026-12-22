import { describe, expect, it } from 'vitest'
import type { Doc, TeamDocState } from './api'
import { docState } from './docstate'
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

describe('docState', () => {
  it('asks the owner to release unreleased edits', () => {
    const s = docState(doc({ releaser: 'ola@library.example', can_act: true, unreleased: true }))
    expect(s.head).toBe('You own this · version 2 is with lending')
    expect(s.sub).toMatch(/as version 3/)
    expect(s.primary).toBe('release')
  })
  it('tells a reviewer who owns it', () => {
    const s = docState(doc({}))
    expect(s.head).toBe('jan owns this · you are reviewing version 2')
    expect(s.primary).toBe('')
  })
  it('offers Publish for a blueprint not shared yet', () => {
    expect(docState(doc(undefined, { scope: 'personal' }))).toMatchObject({ head: 'Yours · only on this computer', primary: 'publish' })
    // A structural error blocks; any other error only asks first.
    expect(docState(doc(undefined, { problems: [{ rule: 'F003', severity: 'blocking', message: 'x' }] })).primary).toBe('')
    expect(docState(doc(undefined, { problems: [{ rule: 'T013', severity: 'error', message: 'x' }] })).primary).toBe('publish')
  })
  it('offers Publish for a note never sent, which has no kalka_id yet', () => {
    // The daemon gives such a note the local role; Personal is yours alone.
    expect(docState(doc(undefined, { role: 'local', scope: 'personal' }))).toMatchObject({ head: 'Yours · only on this computer', primary: 'publish' })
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
    expect(s.head).toBe('In the project folder · jan owns it')
    expect(s.sub).toMatch(/pull request/)
    expect(s.primary).toBe('')
    expect(inProject(d) && readOnly(d)).toBe(true)
    expect(readOnly(doc(undefined, { domain: { viewing: 2 } as Doc['domain'] }))).toBe(true)
    expect(readOnly(doc())).toBe(false)
  })
})
