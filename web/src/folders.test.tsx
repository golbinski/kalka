// The window and its scopes (spec 11.1, 14.1). A project folder is one of
// them: its addresses and its requests name it, and those of the teams
// never do. Without a document there is the start pane.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, setBackend } from './api'
import { App } from './App'
import { docHref, graphHref, parseRoute, scopeHref, setOpenPlace, traceHref, walkthroughHref } from './util'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

const A = 'aaaaaaaaaaaa'
const B = 'bbbbbbbbbbbb'

describe('an address', () => {
  afterEach(() => setOpenPlace(''))
  it('names the folder of a document, and only then', () => {
    expect(parseRoute(`#/p/${A}/doc/a%2Fb.md?v=2`)).toEqual({ view: 'doc', path: 'a/b.md', version: 2, place: A })
    expect(parseRoute(`#/p/${A}/trace/a.md/2?node=C1`)).toMatchObject({ view: 'trace', path: 'a.md', index: 1, node: 'C1', place: A })
    expect(parseRoute(`#/p/${A}/t/project/graph/x`)).toMatchObject({ view: 'graph', id: 'x', place: A })
    expect(parseRoute(`#/p/${A}/`)).toEqual({ view: 'list', scope: 'p/' + A })
    expect(parseRoute(`#/p/${A}`)).toEqual({ view: 'list', scope: 'p/' + A })
    // A folder has no team, and nothing below it leads to one.
    for (const rest of ['team', 't/lending/team', 'settings', 'needs', 'p/' + B + '/']) expect(parseRoute(`#/p/${A}/${rest}`)).toMatchObject({ scope: 'p/' + A })
    expect(parseRoute('#/doc/a.md')).not.toHaveProperty('place')
  })
  it('is built for the place of the open document, or the one that is given', () => {
    const links = () => [docHref('a.md'), traceHref('a.md', 0), walkthroughHref('a.md', 0), graphHref({ rel: 'a.md' }), graphHref({ rel: 'a.md', kalka_id: 'x', scope: 'project' })]
    expect(links().every((h) => !h.startsWith('#/p/'))).toBe(true)
    setOpenPlace(A)
    expect(links().every((h) => h.startsWith(`#/p/${A}/`))).toBe(true)
    expect(docHref('a.md', undefined, '')).toBe('#/doc/a.md')
    expect(scopeHref('lending')).toBe('#/t/lending/')
    expect(scopeHref('p/' + B)).toBe(`#/p/${B}/`)
  })
})

const wire = {
  empty: false,
  moved: '', // where a.md of the team went
  list: undefined as object[] | undefined,
  waiting: [] as object[],
  asked: [] as string[],
  status: {} as object, // what the daemon says beside its usual state
  update: {} as object,
  live: (() => {}) as (open: boolean) => void,
  tell: (() => {}) as (type: string, data: string) => void,
  folder: { status: 200, body: { project: { name: 'depot', dir: '/work/depot' } } as object },
}
const doc = (title: string, scope: string, role: string) => ({
  path: '/x/a.md', rel: 'a.md', title, role, self: '', rev: '', sections: [], headings: [], entries: [], problems: [], invariants: [], kind: 'blueprint', keys: {},
  glossary: { state: 'none', terms: [] }, scope, traces: [], refs: {},
})
const answers = (path: string): unknown => {
  const [, folder, rest] = path.match(/^\/p\/([^/]+)(\/.*)$/) ?? ['', '', path]
  if (rest === '/api/status') return folder ? wire.folder.body : { email: 'ida@library.example', online: true, folder: '/x', rendezvous: 'peerjs-cloud', ...wire.status }
  if (rest.startsWith('/api/doc?')) return folder ? doc('In the folder', 'project', 'reader') : { ...doc('In the team', 'lending', 'viewer'), kalka_id: 'k1', rel: wire.moved || 'a.md' }
  if (rest === '/api/update') return wire.update
  if (rest === '/api/plugins') return { dirs: {}, plugins: [] }
  if (rest === '/api/agents') return { tools: [] }
  if (rest.startsWith('/api/waiting')) return wire.waiting
  if (rest === '/api/samples') return { id: A }
  if (rest === '/api/projects') return [{ id: A, name: 'depot', dir: '/work/depot' }]
  if (rest === '/api/teams') return [{ team: 'hash', name: 'lending', waiting: 1, members: [] }]
  if (rest === '/api/summary') return { waiting: { total: 2 }, state: 'ok', peers: [] }
  if (rest.startsWith('/api/blueprints')) return wire.empty ? [] : (wire.list ?? [{ path: '/x/a.md', rel: 'a.md', title: 'A', entries: 0, errors: 0, modified: '2026-11-01T10:00:00Z' }])
  if (/^\/api\/teams\//.test(rest)) return { team: 'hash', name: 'lending', members: [], not_shared: [], teams: [] }
  if (rest.startsWith('/api/issues')) return { caps: {}, issues: {} }
  return []
}

let host: HTMLDivElement
let root: Root
const settle = () => act(async () => void (await new Promise((r) => setTimeout(r, 0))))
const go = async (hash: string) => {
  location.hash = hash
  await act(async () => void window.dispatchEvent(new HashChangeEvent('hashchange')))
  await settle()
  await settle()
}

describe('the window', () => {
  beforeEach(async () => {
    const kept = new Map<string, string>()
    vi.stubGlobal('localStorage', { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v), removeItem: (k: string) => void kept.delete(k) })
    vi.stubGlobal('Notification', { permission: 'default' })
    window.innerWidth = 1200
    wire.asked = []
    wire.empty = false
    wire.moved = ''
    wire.list = undefined
    wire.waiting = []
    wire.status = {}
    wire.update = {}
    wire.folder = { status: 200, body: { project: { name: 'depot', dir: '/work/depot' } } }
    setBackend({
      send: async (method, path) => {
        wire.asked.push(method + ' ' + path)
        const code = path === `/p/${A}/api/status` ? wire.folder.status : path.startsWith('/p/' + B) || (wire.moved && path.startsWith('/api/doc?path=a.md')) ? 404 : 200
        return { status: code, text: JSON.stringify(code === 404 ? { error: 'unknown', kind: 'project-unknown' } : answers(path)) }
      },
      events: (on, onState) => {
        wire.tell = on
        wire.live = onState
        onState(true)
        return () => {}
      },
    })
    location.hash = `#/p/${A}/`
    host = document.body.appendChild(document.createElement('div'))
    root = createRoot(host)
    await act(async () => root.render(<App />))
    await go(`#/p/${A}/`)
  })
  afterEach(() => {
    act(() => root.unmount())
    host.remove()
    location.hash = ''
    setOpenPlace('')
    vi.unstubAllGlobals()
  })
  const scope = () => host.querySelector('.switcher-button')!.textContent

  it('follows the open document when its file moves', async () => {
    await go('#/trace/a.md/1')
    wire.moved = 'implemented/a.md'
    wire.list = [{ path: '/x/implemented/a.md', rel: wire.moved, kalka_id: 'k1', title: 'A', entries: 0, errors: 0, modified: '2026-11-01T10:00:00Z' }]
    await act(async () => wire.tell('folder', '{}'))
    await settle()
    await settle()
    expect(location.hash).toBe('#/trace/implemented%2Fa.md/1')
    expect(host.querySelector('.error-box')).toBeNull()
  })

  it('changes to a folder and back without loading the page again', async () => {
    expect(scope()).toContain('depot')
    expect(scope()).toMatch(/^kalkaProject folder \w/)
    expect(host.textContent).not.toMatch(/read.only/i)
    expect(wire.asked).toContain(`GET /p/${A}/api/blueprints`)
    // The teams are still there: the state of sync, the count, Settings.
    expect(host.querySelector('.settings-link')).not.toBeNull()
    expect(host.querySelector('.needs-link')!.textContent).toBe('Needs you 2')
    await go('#/t/lending/')
    expect(scope()).toContain('lending')
    expect(scope()).not.toContain('Project folder')
    expect(wire.asked).toContain('GET /api/blueprints?team=lending')
  })
  // kalka: kalka.projects#own-place
  it('asks each place for its own document of the same path', async () => {
    wire.asked = []
    await go(`#/p/${A}/doc/a.md`)
    expect(host.textContent).toContain('In the folder')
    expect(wire.asked).toContain(`GET /p/${A}/api/doc?path=a.md`)
    // Whatever would change it goes to the folder too, which refuses it.
    await api.addEntry({ path: 'a.md', kind: 'comment', anchor: '', body: 'x' })
    await api.markRead('a.md')
    expect(wire.asked.filter((a) => /^\S+ \/api\/(doc\?|entries|read)/.test(a))).toEqual([])
    wire.asked = []
    await go('#/doc/a.md')
    expect(host.textContent).toContain('In the team')
    expect(host.textContent).not.toContain('In the folder')
    expect(wire.asked.filter((a) => a.includes('/p/') && a.includes('doc'))).toEqual([])
    expect(scope()).toContain('lending')
  })
  it('goes where a notification leads while a folder is open', async () => {
    await go(`#/p/${A}/doc/a.md`)
    wire.asked = []
    await go('#/needs')
    // The start pane, over all teams, with the folder still the scope.
    expect(host.querySelector('.start-name')!.textContent).toBe('kalka')
    expect(wire.asked).toContain('GET /api/waiting')
    expect(scope()).toContain('depot')
    await go('#/settings')
    expect(host.querySelector('.settings-link.active')).not.toBeNull()
  })
  // kalka: kalka.projects#no-team-notices
  it('shows the notices of the teams everywhere but in a folder', async () => {
    const everywhere = ['kalka was updated to 9.9.9', 'The folder', 'kalka cannot keep copies', 'Lost the connection to kalka']
    const teams = ['Public PeerJS cloud', "Cannot reach your team's kalka server", 'Turn on desktop notifications']
    const shown = (of: string[]) => of.filter((t) => [...host.querySelectorAll('.banners > *')].some((b) => b.textContent!.includes(t)))
    const offline = { online: false, notice: 'Public PeerJS cloud: a demo', folder_away: true, copies_error: 'the disk is full' }
    wire.status = offline
    wire.update = { current: '9.9.9', updated: '9.9.8', state: 'none' }
    await act(async () => wire.live(true))
    await settle()
    await act(async () => wire.live(false))
    await settle()
    // There and back; Needs you and Settings keep the folder as the scope.
    for (const at of [`#/p/${A}/doc/a.md`, '#/settings', `#/p/${A}/`, '#/needs', `#/p/${A}/trace/a.md/1`, '#/t/personal/', '#/join', '#/t/lending/', '#/doc/a.md']) {
      await go(at)
      expect([at, shown(everywhere)]).toEqual([at, everywhere])
      expect([at, shown(teams)]).toEqual([at, at.startsWith('#/p/') ? [] : teams])
      if (at.startsWith('#/p/')) expect(host.querySelector('.project-note')).not.toBeNull()
      // The state of sync is in the top bar wherever one is.
      expect(host.querySelector('.sync-chip')).not.toBeNull()
    }
    // Nothing else of a folder's own: one notice. And it set no Not now.
    wire.status = { ...offline, folder_away: false, copies_error: '', paused: true }
    wire.update = {}
    await act(async () => wire.live(true))
    await go(`#/p/${A}/doc/a.md`)
    expect([...host.querySelectorAll('.banners > *')].map((b) => b.className)).toEqual(['banner notice project-note'])
    await go('#/t/personal/')
    expect(shown(['Sync is paused', ...teams])).toEqual(['Sync is paused', teams[0], teams[2]])
  })
  it('leads the addresses of pages it had to the start pane', async () => {
    for (const old of ['#/t/lending/seeds', '#/t/lending/domains', '#/t/lending/waiting', '#/seeds', '#/']) {
      await go(old)
      expect(host.querySelector('.start-name')).not.toBeNull()
      expect(host.querySelectorAll('[role="tree"]')).toHaveLength(1)
      expect(host.textContent).toContain('Choose a document in the tree.')
    }
  })
  it('has the tree on every page of a scope, but for the two that take the window', async () => {
    const trees = async (hash: string) => {
      await go(hash)
      return host.querySelectorAll('[role="tree"]').length
    }
    expect([await trees('#/t/lending/'), await trees('#/t/lending/trash'), await trees('#/doc/a.md'), await trees('#/settings'), await trees('#/join')]).toEqual([1, 1, 1, 0, 0])
  })
  it('says how to begin in a scope without documents', async () => {
    wire.empty = true
    await go('#/t/personal/')
    expect(host.textContent).toContain('Nothing in Personal yet.')
    const button = [...host.querySelectorAll('.start button')].find((b) => b.textContent === 'Open samples')
    expect(button).toBeTruthy()
    await go('#/t/lending/')
    expect(host.textContent).toContain('No documents in lending yet.')
    await go(`#/p/${A}/`)
    expect(host.textContent).toContain('No kalka documents in this folder.')
  })
  it('says of the samples that a change goes into Personal, not into a repository', async () => {
    expect(host.querySelector('.project-note')!.textContent).toContain('Edit the files in the repository')
    wire.folder.body = { project: { name: 'samples', dir: '/c/samples', samples: true } }
    await go('#/t/personal/')
    await go(`#/p/${A}/`)
    expect(host.querySelector('.project-note')!.textContent).toMatch(/^Samples that come with kalka\. To change one, copy its file into Personal\./)
  })
  it('groups a folder with the plans of several projects by domain, until told otherwise', async () => {
    const heads = () => [...host.querySelectorAll('.tree-row.head')].map((r) => r.querySelector('.tree-name')!.textContent)
    const plan = (rel: string, domain: string) => ({ path: '/x/' + rel, rel, title: rel, entries: 0, errors: 0, modified: '2026-11-01T10:00:00Z', domains: [domain] })
    wire.list = [plan('a.md', 'racks'), plan('b.md', 'loans')]
    const again = async () => {
      await go('#/t/personal/')
      await go(`#/p/${A}/`)
    }
    await again()
    expect(heads()).toEqual(['Blueprints', 'loans', 'racks'])
    await act(async () => host.querySelector<HTMLButtonElement>('.tree-menu > button')!.click())
    await act(async () => [...host.querySelectorAll<HTMLButtonElement>('.tree-menu .menu-item')].find((b) => b.textContent === 'Nothing')!.click())
    expect(heads()).toEqual(['Blueprints'])
    await again()
    expect(heads()).toEqual(['Blueprints'])
  })
  it('is a quiet page with the mark while nothing needs you, and only then', async () => {
    const mark = () => host.querySelector('.begin > .begin-mark')
    for (const empty of [false, true])
      for (const at of ['#/t/personal/', '#/t/lending/', `#/p/${A}/`]) {
        wire.empty = empty
        await go(at)
        expect(mark()!.getAttribute('aria-hidden')).toBe('true')
        expect(host.querySelector('h1')!.textContent).toBe('kalka') // for screen readers
      }
    wire.waiting = [{ kind: 'handed', team: 'hash', team_name: 'lending', at: '2026-11-01T10:00:00Z', target: '#/doc/a.md', title: 'A', message: 'A is yours now' }]
    await go('#/t/personal/')
    await act(async () => wire.tell('waiting', '{}'))
    await settle()
    expect(host.querySelector('.needs-card')).not.toBeNull()
    expect(mark()).toBeNull()
    // A folder that is gone.
    wire.folder.status = 410
    await go(`#/p/${A}/`)
    expect(mark()).toBeNull()
  })
  it('opens the samples as a folder, from an empty Personal and from the switcher', async () => {
    const open = async (from: string) => {
      const b = [...host.querySelectorAll<HTMLButtonElement>(from + ' button')].find((x) => x.textContent === 'Open samples')!
      await act(async () => b.click())
      await go(location.hash)
    }
    wire.empty = true
    await go('#/t/personal/')
    await open('.start')
    expect(wire.asked).toContain('POST /api/samples')
    expect([location.hash, scope()]).toEqual([`#/p/${A}/`, expect.stringContaining('depot')])
    await go('#/t/lending/')
    await act(async () => host.querySelector<HTMLButtonElement>('.switcher-button')!.click())
    await open('.switcher')
    expect(location.hash).toBe(`#/p/${A}/`)
    expect(host.querySelector('.switcher-row')).toBeNull() // the switcher closed
  })
  it('has the tree as the page of a narrow window, and behind a button beside a document', async () => {
    const resize = (w: number) => act(async () => {
      window.innerWidth = w
      window.dispatchEvent(new Event('resize'))
    })
    await resize(390)
    await go('#/t/lending/')
    const parts = [...host.querySelector('main')!.children].map((c) => c.className)
    expect(parts).toEqual(['scope-main', 'tree-pane'])
    await go('#/doc/a.md')
    expect(host.querySelector('[role="tree"]')).toBeNull()
    await act(async () => host.querySelector<HTMLButtonElement>('.documents-button')!.click())
    expect(host.querySelector('dialog.tree-over [role="tree"]')).not.toBeNull()
    await go('#/t/lending/trash')
    expect(host.querySelector('dialog.tree-over')).toBeNull()
    expect(host.querySelector('.documents-button')).not.toBeNull()
  })
  it('hears of the folder that is open, and of no other', async () => {
    const lists = () => wire.asked.filter((a) => a === `GET /p/${A}/api/blueprints`).length
    const n = lists()
    await act(async () => wire.tell('project', JSON.stringify({ id: B, type: 'folder' })))
    await act(async () => wire.tell('folder', '{}'))
    expect(lists()).toBe(n)
    await act(async () => wire.tell('project', JSON.stringify({ id: A, type: 'folder' })))
    expect(lists()).toBe(n + 1)
  })
  it('says in its place that a folder is gone, and reads it again when it is back', async () => {
    wire.folder = { status: 410, body: { error: 'gone', kind: 'project-gone' } }
    await act(async () => wire.tell('project', JSON.stringify({ id: A, type: 'gone' })))
    await settle()
    expect(host.textContent).toContain('depot is not there')
    expect([...host.querySelectorAll('button')].map((b) => b.textContent)).toContain('Forget this folder')
    wire.folder = { status: 200, body: { project: { name: 'depot', dir: '/work/depot' } } }
    await act(async () => wire.tell('project', JSON.stringify({ id: A, type: 'gone' })))
    await settle()
    expect(host.textContent).not.toContain('is not there')
  })
  it('says one sentence about a folder it does not know', async () => {
    await go(`#/p/${B}/`)
    expect(host.textContent).toContain('kalka does not know this project folder')
  })
})
