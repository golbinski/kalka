// A project folder is one more scope of the window (spec 14.1): its
// addresses and its requests name it, and those of the teams never do.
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
  asked: [] as string[],
  tell: (() => {}) as (type: string, data: string) => void,
  folder: { status: 200, body: { project: { name: 'depot', dir: '/work/depot' } } as object },
}
const doc = (title: string, scope: string, role: string) => ({
  path: '/x/a.md', rel: 'a.md', title, role, self: '', rev: '', sections: [], headings: [], entries: [], problems: [], invariants: [], kind: 'blueprint', keys: {},
  glossary: { state: 'none', terms: [] }, scope, traces: [], refs: {},
})
const answers = (path: string): unknown => {
  const [, folder, rest] = path.match(/^\/p\/([^/]+)(\/.*)$/) ?? ['', '', path]
  if (rest === '/api/status') return folder ? wire.folder.body : { email: 'ida@library.example', online: true, folder: '/x', rendezvous: 'peerjs-cloud' }
  if (rest.startsWith('/api/doc?')) return folder ? doc('In the folder', 'project', 'reader') : doc('In the team', 'lending', 'viewer')
  if (rest === '/api/plugins') return { dirs: {}, plugins: [] }
  if (rest === '/api/agents') return { tools: [] }
  if (rest === '/api/projects') return [{ id: A, name: 'depot', dir: '/work/depot' }]
  if (rest === '/api/teams') return [{ team: 'hash', name: 'lending', waiting: 1, members: [] }]
  if (rest === '/api/summary') return { waiting: { total: 2 }, state: 'ok', peers: [] }
  if (rest.startsWith('/api/blueprints')) return [{ path: '/x/a.md', rel: 'a.md', title: 'A', entries: 0, errors: 0, modified: '2026-11-01T10:00:00Z' }]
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
    window.innerWidth = 1200
    wire.asked = []
    wire.folder = { status: 200, body: { project: { name: 'depot', dir: '/work/depot' } } }
    setBackend({
      send: async (method, path) => {
        wire.asked.push(method + ' ' + path)
        const code = path === `/p/${A}/api/status` ? wire.folder.status : path.startsWith('/p/' + B) ? 404 : 200
        return { status: code, text: JSON.stringify(code === 404 ? { error: 'unknown', kind: 'project-unknown' } : answers(path)) }
      },
      events: (on, onState) => {
        wire.tell = on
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

  it('changes to a folder and back without loading the page again', async () => {
    expect(scope()).toContain('depot')
    expect(scope()).toContain('read only')
    expect(wire.asked).toContain(`GET /p/${A}/api/blueprints`)
    // The teams are still there: the state of sync, the count, Settings.
    expect(host.querySelector('.settings-link')).not.toBeNull()
    expect(host.querySelector('header .count')?.textContent).toBeTruthy()
    await go('#/t/lending/')
    expect(scope()).toContain('lending')
    expect(scope()).not.toContain('read only')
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
    expect(host.textContent).toContain('Needs you')
    expect(wire.asked).toContain('GET /api/waiting')
    await go('#/settings')
    expect(host.querySelector('.settings-link.active')).not.toBeNull()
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
