// Settings in sections (spec 11.1): their addresses, what leads to them and
// back, the marks of the menu, and the search.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { setBackend } from './api'
import { App } from './App'
import { noticeHref } from './notify'
import { openedFrom, parseRoute } from './util'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

const wire = { status: {} as object, update: {} as object, gh: 'ready' }
const applied: unknown[] = []
const SETTINGS = { paused: false, notifications: true, start_at_login: true, start_at_login_available: true, keep_running_on_close: true, snapshot_zip: true, keep_copies: '30', auto_update: true }
const answers = (path: string): unknown => {
  if (path === '/api/status') return { email: 'ida@library.example', online: true, folder: '/x', rendezvous: 'wss://kalka.library.example', fingerprint: 'ab:cd', ...wire.status }
  if (path === '/api/settings') return SETTINGS
  if (path === '/api/update') return { checks: true, state: 'current', current: '1.0.0', ...wire.update }
  if (path === '/api/about') return { version: '1.0.0', wire_protocol: 1, plugin_protocol: 1 }
  if (path === '/api/summary') return { waiting: { total: 0 }, pushes: 0, peers_online: 1, peers_known: 2, online: true }
  if (path === '/api/plugins')
    return { dirs: {}, plugins: ['jira', 'gh'].map((s) => ({ scheme: s, name: 'kalka-plugin-' + s, source: 'bundled', shadowed: [], capabilities: { settings: { apply: true } } })) }
  if (path.startsWith('/api/plugins/jira')) return { status: { state: 'needs-setup', message: 'Not set up' }, fields: [], can: {} }
  if (path.startsWith('/api/plugins/gh')) return { status: { state: wire.gh, message: 'GitHub' }, fields: [], can: {} }
  if (path === '/api/agents') return { tools: [{ id: 'claude', name: 'Claude Code', state: 'not-connected', connect: ['claude x'] }], check_after_edit: false, folder: '/a' }
  if (path.startsWith('/api/doc?'))
    return {
      path: '/x/a.md', rel: 'a.md', title: 'A plan', role: 'owner', self: '', rev: '', sections: [], headings: [], entries: [], problems: [], invariants: [], kind: 'blueprint', keys: {},
      glossary: { state: 'none', terms: [] }, scope: 'personal', traces: [], refs: {},
    }
  return []
}

let host: HTMLDivElement
let root: Root
const settle = () => act(async () => void (await new Promise((r) => setTimeout(r, 0))))
const go = async (hash: string) => {
  const oldURL = location.href
  location.hash = hash
  await act(async () => void window.dispatchEvent(new HashChangeEvent('hashchange', { oldURL, newURL: location.href })))
  await settle()
  await settle()
}
const start = async (hash: string) => {
  location.hash = hash
  await settle() // the browser tells of a change of address later
  host = document.body.appendChild(document.createElement('div'))
  root = createRoot(host)
  await act(async () => root.render(<App />))
  await settle()
  await settle()
}
const sections = () => [...host.querySelectorAll<HTMLElement>('[data-section]')]
const shown = () => sections().filter((x) => !x.hidden).map((x) => x.dataset.section)
const field = () => host.querySelector<HTMLInputElement>('.set-menu input')!
const type = async (text: string) => {
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(field(), text)
    field().dispatchEvent(new Event('input', { bubbles: true }))
  })
  await settle()
}
const found = () => [...host.querySelectorAll('.set-hits > div')].map((d) => d.querySelector('div')!.textContent + ': ' + [...d.querySelectorAll('a')].map((a) => a.textContent).join(', '))
const key = (el: Element, k: string) => act(async () => void el.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true })))

describe('Settings', () => {
  beforeEach(() => {
    vi.stubGlobal('localStorage', { getItem: () => null, setItem: () => {}, removeItem: () => {} })
    window.innerWidth = 1200
    Object.assign(wire, { status: {}, update: {}, gh: 'ready' })
    applied.length = 0
    setBackend({
      send: async (method, path, body) => {
        if (method !== 'GET') applied.push(typeof body === 'string' ? JSON.parse(body) : body)
        return { status: 200, text: JSON.stringify(answers(path)) }
      },
      events: (_on, onState) => {
        onState(true)
        return () => {}
      },
    })
  })
  afterEach(() => {
    act(() => root.unmount())
    host.remove()
    location.hash = ''
    vi.unstubAllGlobals()
  })

  it('has an address for each section', async () => {
    expect(parseRoute('#/settings/storage')).toEqual({ view: 'settings', section: 'storage' })
    expect(parseRoute('#/settings/nowhere')).toEqual({ view: 'settings', section: 'general' })
    expect(parseRoute(noticeHref({ kind: 'update', message: '' } as never))).toEqual({ view: 'settings', section: 'general' })
    await start('#/settings')
    expect(shown()).toEqual(['general'])
    for (const x of ['sync', 'storage', 'plugins', 'agents', 'general']) {
      await go('#/settings/' + x)
      expect(shown()).toEqual([x])
      expect(host.querySelector('.set-menu [aria-current="page"]')!.getAttribute('href')).toBe('#/settings/' + x)
    }
  })

  it('has every setting, each in its section', async () => {
    await start('#/settings')
    const all = sections().map((x) => x.dataset.section + ': ' + [...x.querySelectorAll<HTMLElement>('[data-setting]')].map((e) => e.dataset.setting).join(', '))
    expect(all).toEqual([
      'general: Email, Folder, Check setup, Notifications, Start at login, Install updates automatically, Version',
      'sync: Pause sync, Server',
      'storage: Keep copies for, Keep released versions in one archive per document',
      'plugins: Mark my plans as implemented when their ticket is done, kalka-plugin-jira, kalka-plugin-gh',
      'agents: Claude Code, Check files after each edit, Agent guide',
    ])
    // What warns is in sight, not behind More.
    const more = [...host.querySelectorAll('details')].map((d) => d.textContent).join()
    expect(host.textContent).toContain('they have to invite you again')
    expect(more).not.toContain('invite you again')
  })

  it('finds a setting by its name or its text, in every section', async () => {
    await start('#/settings')
    const look = async (text: string) => {
      await type(text)
      return found()
    }
    expect(await look('zip')).toEqual(['Storage: Keep released versions in one archive per document'])
    expect(await look('SERVER')).toContain('Team sync: Server')
    expect(await look('login')).toContain('General: Start at login')
    expect(await look('jira')).toEqual(['Plugins: kalka-plugin-jira'])
    expect(await look('claude')).toContain('Agents: Claude Code')
    expect(await look('login teammates')).toEqual(['General: Start at login'])
    expect(host.querySelector<HTMLElement>('.set-menu nav')!.hidden).toBe(true)
    expect(await look('nothing like it')).toEqual([])
    expect(host.querySelector('.set-hits')!.textContent).toBe('No setting has this in its name or its text.')
    await key(field(), 'Escape')
    expect(field().value).toBe('')
    expect(host.querySelector<HTMLElement>('.set-menu nav')!.hidden).toBe(false)
    expect(location.hash).toBe('#/settings') // Escape in the field only empties it
  })

  it('leads a hit to the setting, with the focus on it, also behind More', async () => {
    await start('#/settings')
    await type('snapshots')
    const a = host.querySelector<HTMLAnchorElement>('.set-hits a')!
    await act(async () => a.click())
    await go('#/settings/storage')
    expect(shown()).toEqual(['storage'])
    const row = host.querySelector('[data-setting^="Keep released"]')!
    expect(row.classList.contains('found')).toBe(true)
    expect(row.querySelector('details')!.open).toBe(true)
    expect(document.activeElement).toBe(row.querySelector('input'))
    await act(async () => (document.activeElement as HTMLInputElement).click())
    expect(applied).toEqual([{ snapshot_zip: false }])
    await settle()
    expect(document.activeElement).toBe(row.querySelector('input'))
  })

  it('goes back to the open document, with × and with Escape', async () => {
    await start('#/doc/a.md')
    await go('#/settings')
    await go('#/settings/agents')
    expect(host.querySelector('.set-body .set-close')!.getAttribute('href')).toBe('#/doc/a.md')
    field().focus()
    await key(field(), 'Escape')
    expect(location.hash).toBe('#/settings/agents')
    field().blur()
    await key(document.body, 'Escape')
    expect(location.hash).toBe('#/doc/a.md')
  })

  it('was opened from the address before it, and only when it was opened', () => {
    const at = (h: string) => 'http://127.0.0.1:7717/' + h
    expect(openedFrom(at('#/trace/a.md/1?node=C2'), '#/settings')).toBe('#/trace/a.md/1?node=C2')
    // From one document to the next, the first is not the way back.
    expect(openedFrom(at('#/doc/b.md'), '#/doc/a.md')).toBe('')
    expect(openedFrom(at('#/settings/sync'), '#/settings/agents')).toBe('')
    expect(openedFrom(undefined, '#/settings')).toBe('')
  })

  it('leads to the start pane when it was opened first', async () => {
    await start('#/settings/sync')
    expect(host.querySelector('.set-close')!.getAttribute('href')).toBe('#/needs')
  })

  it('marks a section that needs something, and no other', async () => {
    await start('#/settings')
    const marks = () => [...host.querySelectorAll('.set-menu nav a')].filter((a) => a.querySelector('.set-dot')).map((a) => a.textContent)
    // A plugin that was never set up needs nothing, nor does a tool that is not connected.
    expect(marks()).toEqual([])
    act(() => root.unmount())
    host.remove()
    Object.assign(wire, { gh: 'error', update: { state: 'ready', latest: '1.0.1' }, status: { online: false, error: 'connection refused' } })
    await start('#/settings/sync')
    expect(marks()).toEqual(['General: an update is ready', 'Team sync: the server cannot be reached', 'Plugins: a plugin has a problem'])
    const says = host.querySelector('[data-section="sync"]')!
    expect(says.textContent).toContain('Cannot reach the server at wss://kalka.library.example. kalka keeps trying.')
    expect(says.querySelector('details')!.textContent).toContain('connection refused')
  })

  it('is a menu, then a section, on a narrow window', async () => {
    window.innerWidth = 600
    await start('#/settings')
    expect(shown()).toEqual([])
    expect(host.querySelector<HTMLElement>('.set-menu')!.hidden).toBe(false)
    await go('#/settings/storage')
    expect(shown()).toEqual(['storage'])
    expect(host.querySelector<HTMLElement>('.set-menu')!.hidden).toBe(true)
    expect([...host.querySelectorAll('.set-body a')].find((a) => a.textContent === 'Back to Settings')!.getAttribute('href')).toBe('#/settings')
  })
})
