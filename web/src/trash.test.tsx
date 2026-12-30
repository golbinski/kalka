// The Trash, earlier copies, the folder that is gone and the key that is
// gone (spec 14.2, 8.1).
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, ApiError, type Doc, type Status, type Team, type TrashItem, type WaitingItem } from './api'
import { copyLabel, EarlierCopiesDialog } from './Copies'
import { FolderBanner } from './Folder'
import { KeyGone } from './KeyGone'
import { lineDiff } from './linediff'
import { Needs } from './Needs'
import { resolveScope, switcherRows, waitingRows } from './scope'
import { SettingsPage } from './Settings'
import { keptText, TrashPage } from './Trash'
import { Tree } from './Tree'
import { parseRoute, scopeHref } from './util'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

let host: HTMLDivElement
let root: Root
beforeEach(() => {
  // jsdom has no dialog methods.
  HTMLDialogElement.prototype.close = function () {
    this.removeAttribute('open')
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

const show = (e: React.ReactNode) => act(async () => root.render(e))
const buttons = (text: string) => [...host.querySelectorAll('button')].filter((b) => b.textContent === text)
const click = (b: HTMLElement) => act(async () => b.click())
const dialog = () => host.querySelector('dialog')!
const inDialog = (text: string) => [...dialog().querySelectorAll('button')].find((b) => b.textContent === text)!

const item = (more: Partial<TrashItem> = {}): TrashItem => ({ id: 'a1', what: 'deleted', title: 'Hold notices', rel: 'personal/holds.md', at: '2026-12-20T10:00:00Z', can_restore: true, ...more })

describe('Trash', () => {
  it('is below the documents of the tree only when something is in it', async () => {
    for (const n of ['seeds', 'domains', 'waiting'] as const) vi.spyOn(api, n).mockResolvedValue([])
    const tree = (trash: number) => <Tree scope="personal" where="Personal" list={[]} trash={trash} reloadKey={0} self="" reload={() => {}} />
    await show(tree(0))
    expect(host.querySelector('a')).toBeNull()
    await show(tree(3))
    expect(host.querySelector('a')!.textContent).toBe('Trash · 3')
    expect(host.querySelector('a')!.getAttribute('href')).toBe('#/t/personal/trash')
    expect(parseRoute(scopeHref('lending', 'trash'))).toEqual({ view: 'trash', scope: 'lending' })
  })

  it('says what happened and until when, and shows the text of a row', async () => {
    vi.spyOn(api, 'trash').mockResolvedValue([
      item({ until: '2027-01-19T10:00:00Z' }),
      item({ id: 'b2', what: 'team', title: 'Loans', by: 'ewa@library.example', can_restore: false }),
    ])
    vi.spyOn(api, 'trashText').mockResolvedValue({ ...item(), text: 'A hold is kept for a week.' })
    await show(<TrashPage scope="lending" where="lending" self="ola@library.example" tick={0} />)
    const rows = [...host.querySelectorAll('.trash-row')].map((r) => r.textContent!)
    expect(rows[0]).toContain('deleted from the folder')
    expect(rows[0]).toContain(keptText('2027-01-19T10:00:00Z'))
    expect(rows[1]).toContain('deleted for the team by ewa')
    expect(rows[1]).toContain('kept until you delete it')
    expect(buttons('Restore')).toHaveLength(1)
    await click(buttons('Hold notices')[0])
    expect(host.querySelector('.trash-text')!.textContent).toBe('A hold is kept for a week.')
  })

  it('asks before Delete for good', async () => {
    vi.spyOn(api, 'trash').mockResolvedValue([item()])
    const del = vi.spyOn(api, 'trashDelete').mockResolvedValue({})
    await show(<TrashPage scope="personal" where="Personal" self="ola@library.example" tick={0} />)
    await click(buttons('Delete for good…')[0])
    expect(del).not.toHaveBeenCalled()
    expect(dialog().textContent).toContain('Delete “Hold notices” for good?')
    await click(inDialog('Delete for good'))
    expect(del).toHaveBeenCalledWith('a1')
  })

  it('says before Restore that a deleted team document comes back as a new one', async () => {
    vi.spyOn(api, 'trash').mockResolvedValue([item({ what: 'team', new_id: true, children: ['Overdue reminders'] })])
    const restore = vi.spyOn(api, 'trashRestore').mockResolvedValue({ title: 'Hold notices', what: 'team', rel: 'lending/holds.md' })
    await show(<TrashPage scope="lending" where="lending" self="ola@library.example" tick={0} />)
    await click(buttons('Restore')[0])
    expect(restore).not.toHaveBeenCalled()
    expect(dialog().textContent).toContain('It comes back as a new document, and its review log starts again.')
    expect(dialog().textContent).toContain('Overdue reminders')
    await click(inDialog('Restore'))
    expect(restore).toHaveBeenCalledWith('a1')
    expect(host.querySelector('[role=status] a')!.getAttribute('href')).toBe('#/doc/lending%2Fholds.md')
  })
})

describe('earlier copies', () => {
  const doc = { rel: 'lending/holds.md', scope: 'lending', role: 'owner' } as Doc
  const copies = { path: '/f/lending/holds.md', rel: 'lending/holds.md', can_restore: true, copies: [{ date: '2026-12-20', at: '2026-12-20T10:00:00Z' }] }

  it('compares lines', () => {
    expect(lineDiff('a\nb\nc\n', 'a\nx\nc\n').map((l) => l.op + ':' + l.text)).toEqual(['same:a', 'earlier:b', 'now:x', 'same:c'])
  })

  it('shows what differs from now and restores', async () => {
    vi.spyOn(api, 'earlierCopies').mockResolvedValue(copies)
    vi.spyOn(api, 'earlierText').mockResolvedValue({ text: 'Holds\nKept a week.\n', now: 'Holds\nKept a day.\n' })
    const restore = vi.spyOn(api, 'earlierRestore').mockResolvedValue({ title: 'Holds', what: 'earlier' })
    const done = vi.fn()
    await show(<EarlierCopiesDialog doc={doc} onClose={() => {}} onRestored={done} />)
    await click(host.querySelector<HTMLElement>('.earlier-day')!)
    expect(host.querySelector('.diff-earlier')!.textContent).toBe('+ Kept a week.')
    expect(host.querySelector('.diff-now')!.textContent).toBe('− Kept a day.')
    expect(host.textContent).toContain('kept as an earlier copy first')
    expect(host.textContent).toContain('unreleased edit, and the review stays')
    await click(buttons('Restore')[0])
    expect(restore).toHaveBeenCalledWith('lending/holds.md', '2026-12-20')
    expect(done).toHaveBeenCalled()
  })

  it('offers no Restore to who does not own it, and says when there are none', async () => {
    const list = vi.spyOn(api, 'earlierCopies').mockResolvedValue({ ...copies, can_restore: false })
    vi.spyOn(api, 'earlierText').mockResolvedValue({ text: 'a', now: 'b' })
    await show(<EarlierCopiesDialog doc={doc} onClose={() => {}} onRestored={() => {}} />)
    await click(host.querySelector<HTMLElement>('.earlier-day')!)
    expect(buttons('Restore')).toHaveLength(0)
    list.mockResolvedValue({ ...copies, copies: [] })
    await show(<EarlierCopiesDialog key="2" doc={doc} onClose={() => {}} onRestored={() => {}} />)
    expect(host.textContent).toContain('No earlier copies yet.')
  })
})

describe('Keep copies for', () => {
  it('asks with the sentence of needs-yes, then sends yes', async () => {
    vi.spyOn(api, 'settings').mockResolvedValue({ keep_copies: '45' })
    vi.spyOn(api, 'summary').mockRejectedValue(new Error('none'))
    vi.spyOn(api, 'about').mockRejectedValue(new Error('none'))
    vi.spyOn(api, 'update').mockRejectedValue(new Error('none'))
    vi.spyOn(api, 'plugins').mockRejectedValue(new Error('none'))
    vi.spyOn(api, 'agents').mockRejectedValue(new Error('none'))
    const apply = vi
      .spyOn(api, 'applySettings')
      .mockRejectedValueOnce(new ApiError('Keeping copies for 7 days removes 4 copies that cannot be brought back then', 409, 'needs-yes'))
      .mockResolvedValue({ keep_copies: '7' })
    await show(<SettingsPage tick={0} section="storage" back="#/needs" status={{ email: 'ola@library.example', folder: '/f', rendezvous: 'peerjs-cloud' } as Status} />)
    const select = [...host.querySelectorAll('select')].find((s) => s.getAttribute('aria-label') === 'Keep copies for')!
    expect([...select.options].map((o) => o.value)).toEqual(['45', '7', '30', '90', '365', 'forever', 'off'])
    await act(async () => {
      select.value = '7'
      select.dispatchEvent(new Event('change', { bubbles: true }))
    })
    expect(dialog().textContent).toContain('removes 4 copies')
    await click(inDialog('Remove them'))
    expect(apply).toHaveBeenLastCalledWith({ keep_copies: '7', yes: true })
    expect(host.querySelector('dialog')).toBeNull()
  })
})

describe('a team whose folder is gone', () => {
  const team = (name: string, gone?: boolean) => ({ team: name + '-hash', name, waiting: 0, gone }) as Team

  it('stays in the switcher and is not the default', () => {
    const teams = [team('lib', true), team('returns')]
    expect(switcherRows(teams, 'lib').map((r) => r.label)).toEqual(['Personal', 'lib: its folder is gone', 'returns'])
    expect(resolveScope('', '', teams)).toBe('returns')
    expect(resolveScope('', 'lib', teams)).toBe('lib')
  })

  it('waits in Needs you with Restore and Delete for good', () => {
    const it_: WaitingItem = { kind: 'team-gone', team: 'h', team_name: 'lib', at: '', target: '#/needs', title: 'lib', trash: 'a1', message: 'the folder of lib is gone' }
    expect(waitingRows([it_])[0]).toMatchObject({ buttons: ['restore', 'delete'], group: 'decide', kind: 'Folder gone' })
  })
})

describe('the folder is away', () => {
  const status = { folder: '/f', folder_away: true, copies: 2 } as Status

  it('tries again, restores after asking, and takes another folder', async () => {
    const look = vi.spyOn(api, 'lookFolder').mockResolvedValue({})
    const restore = vi.spyOn(api, 'trashRestore').mockResolvedValue({ title: '/f', what: 'folder' })
    const use = vi.spyOn(api, 'useFolder').mockResolvedValue({})
    await show(<FolderBanner status={status} reload={() => {}} />)
    expect(host.textContent).toContain('The folder /f is not there. Nothing is written until it is back.')
    await click(buttons('Try again')[0])
    expect(look).toHaveBeenCalled()
    await click(buttons('Restore everything')[0])
    expect(restore).not.toHaveBeenCalled()
    expect(dialog().textContent).toContain('2 documents')
    await click(inDialog('Restore 2 documents'))
    expect(restore).toHaveBeenCalledWith('folder')
    await click(buttons('Choose another folder…')[0])
    const input = host.querySelector('input')!
    await act(async () => {
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(input, '/g')
      input.dispatchEvent(new Event('input', { bubbles: true }))
    })
    await click(buttons('Use this folder')[0])
    expect(use).toHaveBeenCalledWith('/g')
  })

  it('has nothing to restore without copies', async () => {
    await show(<FolderBanner status={{ ...status, copies: 0 }} reload={() => {}} />)
    expect(buttons('Restore everything')).toHaveLength(0)
  })
})

describe('the key is gone', () => {
  it('names the teams and asks before making a new key', async () => {
    const make = vi.spyOn(api, 'newKey').mockRejectedValue(new Error('no room'))
    const status = { setup: true, key_gone: true, teams: [{ name: 'lending', owners: ['ewa@library.example'] }, { name: 'returns', owners: [] }] } as unknown as Status
    await show(<KeyGone status={status} />)
    expect(host.textContent).toContain("This computer's key is gone")
    expect(host.textContent).toContain('an owner (ewa@library.example) has to remove you and invite you again')
    expect(host.textContent).toContain('returns: nobody can invite you back.')
    await click(buttons('Go on with a new key')[0])
    expect(make).not.toHaveBeenCalled()
    await click(inDialog('Make a new key'))
    expect(make).toHaveBeenCalled()
    expect(host.textContent).toContain('no room')
  })
})

describe('Recent notices', () => {
  it('restores what is still in the Trash', async () => {
    for (const f of ['waiting', 'unread', 'joins', 'transfers'] as const) vi.spyOn(api, f).mockResolvedValue([])
    vi.spyOn(api, 'trash').mockResolvedValue([item(), item({ id: 'c3', can_restore: false })])
    const notice = (id: string) => ({ kind: 'trashed', title: '', message: `${id} was deleted`, trash: [id], at: '2026-12-20T10:00:00Z' })
    const restore = vi.fn()
    await show(<Needs idle={null} reloadKey={0} notices={[notice('a1'), notice('b2'), notice('c3')]} onUndo={() => {}} onRestore={restore} />)
    expect(buttons('Restore')).toHaveLength(1)
    await click(buttons('Restore')[0])
    expect(restore).toHaveBeenCalledWith(['a1'], '#/t/personal/trash')
  })
})

describe('copyLabel', () => {
  it('has the time, and the seconds, only where two would be the same', () => {
    const copies = ['2026-12-20T09:15:10', '2026-12-20T09:15:40', '2026-12-20T11:00:00', '2026-12-21T09:15:10'].map((at) => ({ date: at, at }))
    const names = copies.map((c) => copyLabel(c, copies))
    expect(new Set(names).size).toBe(4)
    expect(names.map((n) => (n.match(/:/g) ?? []).length)).toEqual([2, 2, 1, 0])
  })
})
