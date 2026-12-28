// An update that can be seen (spec 24.3).
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { setBackend, type UpdateStatus } from './api'
import { App } from './App'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

const MB = 1 << 20
const base: UpdateStatus = { current: '1.0.0', checks: true, latest: '1.0.1', state: 'ready', compatible: true, can_install: true }
let now: UpdateStatus = base
let tell: (type: string, data: unknown) => void
let line: (open: boolean) => void
const answers = (path: string): unknown => {
  if (path === '/api/status') return { email: 'ida@library.example', online: true, folder: '/x', rendezvous: 'peerjs-cloud' }
  if (path === '/api/settings') return { notifications: true, auto_update: true }
  if (path === '/api/update') return now
  if (path === '/api/summary') return { waiting: { total: 0 }, pushes: 0, peers_online: 0, peers_known: 0, online: true }
  if (path === '/api/plugins') return { dirs: {}, plugins: [] }
  if (path === '/api/agents') return { tools: [], check_after_edit: false, folder: '/a' }
  return []
}

let host: HTMLDivElement
let root: Root
const settle = () => act(async () => void (await new Promise((r) => setTimeout(r, 0))))
const start = async (hash = '') => {
  location.hash = hash
  await settle()
  host = document.body.appendChild(document.createElement('div'))
  root = createRoot(host)
  await act(async () => root.render(<App />))
  await settle()
  await settle()
}
const say = (u: Partial<UpdateStatus>) => act(async () => tell('update', (now = { ...base, ...u })))
const banner = () => [...host.querySelectorAll('.banner')].map((b) => b.textContent).find((t) => /kalka 1\.0|was updated/.test(t ?? ''))
const cover = () => host.querySelector('dialog.updating')

describe('an update', () => {
  beforeEach(() => {
    const kept = new Map<string, string>()
    vi.stubGlobal('localStorage', { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v), removeItem: (k: string) => void kept.delete(k) })
    now = base
    setBackend({
      send: async (_m, path) => ({ status: 200, text: JSON.stringify(answers(path)) }),
      events: (on, onState) => {
        tell = (t, d) => on(t as never, JSON.stringify(d))
        line = onState
        onState(true)
        return () => {}
      },
    })
  })
  afterEach(() => {
    vi.useRealTimers()
    act(() => root.unmount())
    host.remove()
    location.hash = ''
    vi.unstubAllGlobals()
  })

  it('says how much has arrived, on every page when kalka restarts after it', async () => {
    await start()
    await say({ state: 'downloading', restarts: true, done: 12.5 * MB, size: 33.2 * MB })
    expect(banner()).toContain('Downloading kalka 1.0.1. kalka restarts by itself when it is done.')
    expect(banner()).toContain('12 of 34 MB')
    const bar = host.querySelector('progress')!
    expect(bar.value / bar.max).toBeCloseTo(12.5 / 33.2)
    expect(cover()).toBeNull() // the person goes on working
  })

  it('downloads quietly in the background, and says so in Settings', async () => {
    await start('#/settings/general')
    await say({ state: 'downloading', done: 1 * MB, size: 0 })
    expect(banner()).toBeUndefined()
    const bar = host.querySelector('.set-update progress')!
    expect(bar.hasAttribute('value')).toBe(false) // the size is not known
  })

  it('covers the page while it is installed, until kalka is back', async () => {
    await start()
    await say({ state: 'installing', restarts: true })
    expect(cover()!.textContent).toContain('Updating kalka to 1.0.1')
    expect(cover()!.textContent).toContain('starts again by itself')
    await act(async () => line(false))
    expect(cover()).not.toBeNull()
    // The new kalka answers.
    now = { current: '1.0.1', checks: true, state: 'none', compatible: false, can_install: false, updated: true, updated_notes: 'https://x.example/v1.0.1' }
    await act(async () => line(true))
    await settle()
    expect(cover()).toBeNull()
    expect(banner()).toContain('kalka was updated to 1.0.1.')
  })

  it('gives the page back when the installation fails', async () => {
    await start()
    await say({ state: 'installing', restarts: true })
    await say({ state: 'ready' })
    expect(cover()).toBeNull()
  })

  it('says what to do when kalka stays away', async () => {
    await start()
    vi.useFakeTimers()
    await say({ state: 'installing' })
    await act(async () => vi.advanceTimersByTime(121_000))
    expect(cover()!.textContent).toContain('Open kalka again from its icon.')
  })

  it('names the new version until that is closed', async () => {
    now = { ...base, current: '1.0.1', state: 'none', updated: true, updated_notes: 'https://x.example/v1.0.1' }
    await start()
    expect(host.querySelector('.banner a')!.getAttribute('href')).toBe('https://x.example/v1.0.1')
    await act(async () => [...host.querySelectorAll<HTMLButtonElement>('.banner button')].find((b) => b.textContent === 'Close')!.click())
    expect(banner()).toBeUndefined()
    act(() => root.unmount())
    host.remove()
    await start()
    expect(banner()).toBeUndefined()
  })
})
