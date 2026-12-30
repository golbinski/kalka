// The tree and the document bar (spec 11.1): which rows there are and what
// they say, closing, filtering, the keyboard, the actions of a row, and the
// tree over the page of a narrow window.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, type BlueprintInfo, type Doc, type DomainRow, type SeedRow, type Team } from './api'
import { DocBar } from './DocNav'
import { sectionOf, sectionOfRow } from './section'
import { TreeBeside, TreeOver, type TreeProps } from './Tree'
import { loadClosed, loadHidden, matching, pathTo, rowHref, rowsOf, saveClosed, saveHidden, severalDomains, treeOf, IMPLEMENTED, type TreeInput, type TreeNode } from './treeModel'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

const TEAM = 'parcel-ops'
const doc = (rel: string, more: Partial<Doc> = {}): Doc =>
  ({
    path: '/f/parcel-ops/' + rel, rel, title: rel.replace(/\.md$/, ''), role: 'owner', self: 'ola@parcels.example', rev: '', sections: [], headings: [], entries: [], problems: [],
    invariants: [], glossary: { state: 'none', terms: [] }, scope: TEAM, traces: [], refs: {}, ...more,
  }) as Doc
const row = (rel: string, more: Partial<BlueprintInfo> = {}): BlueprintInfo => ({
  path: '/f/parcel-ops/' + rel, rel, title: rel.replace(/\.md$/, ''), entries: 0, errors: 0, modified: '2026-11-01T10:00:00Z', ...more,
})
const domainInfo = { name: 'delivery', team: TEAM, versions: [] } as unknown as Doc['domain']
const seedInfo = { parent: 'p' }

describe('sectionOf', () => {
  it('says the same of an open document and of its row', () => {
    const kinds = [
      { doc: doc('redelivery.md'), row: row('redelivery.md'), is: 'list' },
      { doc: doc('lockers.md', { seed: seedInfo }), row: row('lockers.md', { seed: true }), is: 'seeds' },
      { doc: doc('d.md', { domain: domainInfo }), row: row('d.md', { domain: 'delivery' }), is: 'domains' },
      // Two files with one id, and a domain with no valid name.
      { doc: doc('d.md', { domain: domainInfo, duplicate: true }), row: row('d.md', { domain: 'delivery', duplicate: true }), is: 'list' },
      { doc: doc('d.md', { domain: { ...domainInfo!, name: '' } }), row: row('d.md'), is: 'list' },
    ]
    for (const k of kinds) expect([sectionOf(k.doc), sectionOfRow(k.row, TEAM)]).toEqual([k.is, k.is])
    // Personal has no Domains.
    expect(sectionOf(doc('d.md', { domain: domainInfo, scope: 'personal' }))).toBe('list')
    expect(sectionOfRow(row('d.md', { domain: 'delivery' }), 'personal')).toBe('list')
  })
})

const domains = [
  { team: TEAM, rel: 'delivery-domain.md', title: 'Delivery', domain: 'delivery', open: 0, versions: [] },
  { team: TEAM, rel: 'night.md', title: 'Night', domain: 'delivery.night', extends: 'parcel-ops/delivery', open: 0, versions: [] },
] as unknown as DomainRow[]
const domainFiles = domains.map((d) => row(d.rel, { title: d.title, domain: d.domain }))
const say = (n: TreeNode): string => n.label + (n.under.length ? '(' + n.under.map(say).join(' ') + ')' : '')
const shape = (list: BlueprintInfo[], more: Partial<TreeInput> = {}) => treeOf({ scope: TEAM, list, ...more }).map(say)

describe('the rows of the tree', () => {
  const b = (id: string, parent?: string, more: Partial<BlueprintInfo> = {}) => row(id + '.md', { kalka_id: id, parent, ...more })
  it('has the parts that are not empty, each in the order of the titles', () => {
    expect(shape([row('b10.md'), row('b2.md'), row('A.md'), row('s.md', { seed: true }), ...domainFiles], { domains })).toEqual(['Blueprints(A b2 b10)', 'Seeds(s)', 'Domains(Delivery(Night))'])
    expect(shape([row('b.md')])).toEqual(['Blueprints(b)'])
    expect(shape([row('old.md', { activity: '2026-11-02T10:00:00Z' }), row('new.md', { activity: '2026-11-03T10:00:00Z' })], { sort: 'activity' })).toEqual(['Blueprints(new old)'])
  })
  it('lists the plans that are built apart, latest first, and an archived one with the archived', () => {
    const done = (day: string) => ({ implemented: `2026-11-${day}T10:00:00Z` })
    const list = [b('epic', undefined, done('02')), b('open', 'epic'), b('a', 'epic', done('01')), b('z', 'epic', done('03')), b('old', undefined, { ...done('04'), archived: true })]
    expect(shape(list)).toEqual(['Blueprints(open)', 'Implemented(z epic a)'])
    expect(shape(list, { archived: true })).toEqual(['Blueprints(old open)', 'Implemented(z epic a)'])
    // Closed at first, and it stays as the person left it.
    const kept = new Map<string, string>()
    const storage = { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v), removeItem: (k: string) => void kept.delete(k) }
    expect(rowsOf(treeOf({ scope: TEAM, list }), loadClosed(TEAM, storage)).map((r) => r.node.label)).toEqual(['Blueprints', 'open', 'Implemented'])
    saveClosed(TEAM, new Set(), storage)
    expect([...loadClosed(TEAM, storage)]).toEqual([])
    saveClosed(TEAM, new Set([IMPLEMENTED]), storage)
    expect([...loadClosed(TEAM, storage)]).toEqual([IMPLEMENTED])
    expect(kept.size).toBe(0)
  })
  it('puts a plan under the plan above it, and a subdomain under its domain', () => {
    expect(shape([b('leaf', 'story'), b('story', 'EPIC'), b('epic'), b('alone', 'not-here')])).toEqual(['Blueprints(alone epic(story(leaf)))'])
    // A loop hides nothing, and neither does an archived parent.
    expect(shape([b('a', 'b'), b('b', 'a'), b('c', 'c')])).toEqual(['Blueprints(a b c)'])
    const old = [b('old', undefined, { archived: true }), b('kid', 'old')]
    expect(shape(old)).toEqual(['Blueprints(kid)'])
    expect(shape(old, { archived: true })).toEqual(['Blueprints(old(kid))'])
    // The open document is listed, archived or not.
    expect(shape(old, { open: 'old.md' })).toEqual(['Blueprints(old(kid))'])
    // Two files with one id: neither is the parent.
    expect(shape([b('p', undefined, { duplicate: true }), b('kid', 'p')])).toEqual(['Blueprints(kid p)'])
    // A project folder's domains name no team, and answer for any.
    expect(shape(domainFiles, { scope: 'p/x', domains: domains.map((d) => ({ ...d, team: '' })) })).toEqual(['Domains(Delivery(Night))'])
  })
  it('lists the plans flat under each approval state', () => {
    const l = [b('epic', undefined, { approval: 'approved' }), b('kid', 'epic', { approval: 'draft' })]
    expect(shape(l, { group: { by: 'approval', level: 1 } })).toEqual(['Blueprints(Draft(kid) Approved(epic))'])
    expect(shape(l)).toEqual(['Blueprints(epic(kid))'])
  })
  it('puts the plans under their domains, in the order of the domains', () => {
    const by = { group: { by: 'domain' as const, level: 1 }, domains }
    const l = [
      b('alone'), b('early', undefined, { domains: ['parcel-ops/delivery.night'] }), b('late', undefined, { domains: ['parcel-ops/delivery', 'parcel-ops/delivery.night'] }),
      b('kid', 'late'), b('lost', undefined, { domains: ['depot/racks'] }),
    ]
    // The plans below a plan stay there, a domain that is not here has its
    // name, and the plans without one are last.
    expect(shape([...l, ...domainFiles], by)).toEqual(['Blueprints(Delivery(late(kid)) Night(early) depot/racks(lost) No domain(alone))', 'Domains(Delivery(Night))'])
  })
  it('knows a folder with the plans of several projects', () => {
    const of = (...names: string[]) => names.map((n, i) => b('p' + i, undefined, { domains: [n] }))
    const bare = domains.map((d) => ({ ...d, team: '' }))
    // A subdomain counts as its domain at the top.
    expect(severalDomains(of('delivery', 'delivery.night', 'parcel-ops/delivery'), bare)).toBe(false)
    expect(severalDomains([...of('delivery'), b('alone')], bare)).toBe(false)
    expect(severalDomains(of('delivery.night', 'racks'), bare)).toBe(true)
    const loop = [{ ...bare[0], extends: 'delivery.night' }, bare[1]]
    expect(severalDomains(of('delivery', 'delivery'), loop)).toBe(false)
  })
  it('keeps the rows above a match, and drops the rest', () => {
    const t = treeOf({ scope: TEAM, list: [b('epic'), b('kid', 'epic', { issue: 'jira:DEV-7', owner: 'ewa@parcels.example' }), b('other')] })
    for (const text of ['KID', 'kid.md', 'dev-7', 'ewa', 'kid dev']) expect(matching(t, text).map(say)).toEqual(['Blueprints(epic(kid))'])
    expect(matching(t, 'nowhere')).toEqual([])
    expect(matching(t, ' ')).toBe(t)
  })
  it('says on a closed row that one below it needs you', () => {
    const t = treeOf({ scope: TEAM, list: [b('epic'), b('kid', 'epic', { new: 1 })] })
    const dots = (...closed: string[]) => rowsOf(t, new Set(closed)).map((r) => [r.node.label, r.needs])
    expect(dots()).toEqual([['Blueprints', false], ['epic', false], ['kid', true]])
    expect(dots('epic')).toEqual([['Blueprints', false], ['epic', true]])
    expect(dots('part:list')).toEqual([['Blueprints', true]])
    expect(pathTo(t, 'kid.md')).toEqual(['part:list', 'epic'])
    expect(pathTo(t, 'x.md')).toBeNull()
  })
  it('opens a document in the trace view when it has traces, in its own place', () => {
    expect(rowHref(TEAM, { rel: 'a.md', traces: 2 }, 'trace')).toBe('#/trace/a.md/1')
    expect(rowHref(TEAM, { rel: 'a.md' }, 'trace')).toBe('#/doc/a.md')
    expect(rowHref('p/abc', { rel: 'a.md', traces: 2 }, 'graph')).toBe('#/p/abc/doc/a.md')
  })
})

// An in-memory Storage: newer Node versions put a localStorage of their
// own in front of jsdom's, without its methods unless given a file.
function memStorage(): Storage {
  const m = new Map<string, string>()
  return {
    get length() {
      return m.size
    },
    clear: () => m.clear(),
    getItem: (k) => m.get(k) ?? null,
    key: (i) => [...m.keys()][i] ?? null,
    removeItem: (k) => void m.delete(k),
    setItem: (k, v) => void m.set(k, String(v)),
  }
}

let host: HTMLDivElement
let root: Root
const render = (el: React.ReactNode) => act(async () => root.render(el))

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
  vi.stubGlobal('localStorage', memStorage())
  window.innerWidth = 1200
  vi.spyOn(api, 'waiting').mockResolvedValue([])
  vi.spyOn(api, 'seeds').mockResolvedValue([])
  vi.spyOn(api, 'domains').mockResolvedValue([])
})
afterEach(() => {
  act(() => root.unmount())
  host.remove()
  location.hash = ''
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('the document bar', () => {
  it('names the plans above the document, and no part', async () => {
    const plan = { path: [{ kalka_id: 'e', rel: 'epic.md', title: 'Epic' }], children: [] } as unknown as Doc['plan']
    await render(<DocBar doc={doc('kid.md', { plan })} view="doc" traceIndex={0} />)
    expect([...host.querySelectorAll('.crumbs li')].map((l) => l.textContent)).toEqual(['Epic', 'kid'])
    expect(host.querySelector('.documents-button')).toBeNull()
  })
})

const list = [
  row('epic.md', { kalka_id: 'epic' }),
  row('kid.md', { kalka_id: 'kid', parent: 'epic', new: 2, traces: 1 }),
  row('zoo.md', { approval: 'approved', errors: 2, owner: 'ewa@parcels.example', version: 3, unreleased: true }),
]
const tree = (more: Partial<TreeProps> = {}) => <TreeBeside key={more.scope} scope={TEAM} where={TEAM} list={list} reloadKey={0} self="ola@parcels.example" reload={() => {}} {...more} />
const items = () => [...host.querySelectorAll<HTMLElement>('[role="treeitem"]')]
const names = () => items().map((i) => i.querySelector('.tree-name')!.textContent)
const stops = () => items().filter((i) => i.tabIndex === 0).map((i) => i.querySelector('.tree-name')!.textContent)
const focused = () => document.activeElement!.querySelector('.tree-name')?.textContent
const press = (key: string, more: KeyboardEventInit = {}) => act(async () => void document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...more })))
const type = async (text: string) => {
  const box = host.querySelector<HTMLInputElement>('.tree-filter')!
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(box, text)
    box.dispatchEvent(new Event('input', { bubbles: true }))
  })
  return box
}

describe('the tree', () => {
  it('is there with no document open, and says its marks in words', async () => {
    await render(tree())
    expect(host.querySelector('[role="tree"]')!.getAttribute('aria-label')).toBe('Documents in ' + TEAM)
    expect(items().map((i) => i.textContent)).toEqual(['Blueprints', 'epic', 'kid, needs you', 'zoo, 2 problems✓, approved'])
    expect(items().map((i) => i.getAttribute('aria-level'))).toEqual(['1', '2', '3', '2'])
    expect([...host.querySelectorAll('.tree-more a')].map((a) => a.textContent)).toEqual(['Team'])
  })
  it('is one Tab stop, and the arrows move in it', async () => {
    await render(tree())
    expect(stops()).toEqual(['Blueprints'])
    items()[0].focus()
    const walk = async (...keys: string[]) => {
      for (const k of keys) await press(k)
      return focused()
    }
    expect(await walk('ArrowDown')).toBe('epic')
    expect(stops()).toEqual(['epic'])
    expect(await walk('ArrowRight')).toBe('kid')
    expect(await walk('ArrowLeft')).toBe('epic')
    expect(await walk('ArrowLeft')).toBe('epic')
    expect(names()).toEqual(['Blueprints', 'epic', 'zoo'])
    expect(document.activeElement!.getAttribute('aria-expanded')).toBe('false')
    expect(await walk('ArrowRight')).toBe('epic')
    expect(names()).toContain('kid')
    expect(await walk('End')).toBe('zoo')
    expect(await walk('ArrowDown')).toBe('zoo')
    expect(await walk('Home')).toBe('Blueprints')
    await press('Enter')
    expect(names()).toEqual(['Blueprints'])
  })
  it('remembers what is closed, and opens the way to a document opened from elsewhere', async () => {
    saveClosed(TEAM, new Set(['epic', 'part:list']))
    await render(tree())
    expect(names()).toEqual(['Blueprints'])
    await render(tree({ open: 'kid.md', view: 'doc' }))
    expect(names()).toContain('kid')
    expect(host.querySelector('[aria-current="page"] .tree-name')!.textContent).toBe('kid')
    expect(stops()).toEqual(['kid'])
    expect([...loadClosed(TEAM)]).toEqual([])
    // Once: whoever closes it then has it closed.
    await act(async () => host.querySelectorAll<HTMLElement>('button.tree-twist')[1].click())
    expect(names()).not.toContain('kid')
    // Another scope has its own.
    expect([...loadClosed('personal')]).toEqual([IMPLEMENTED])
    expect([...loadClosed(TEAM)]).toEqual(['epic'])
  })
  it('filters, also with the keyboard alone, and shows all again on Escape', async () => {
    saveClosed(TEAM, new Set(['epic']))
    await render(tree())
    const box = await type('kid')
    expect(names()).toEqual(['Blueprints', 'epic', 'kid'])
    box.focus()
    await press('ArrowDown')
    expect(focused()).toBe('Blueprints')
    await press('End')
    expect(focused()).toBe('kid')
    // A filter closes nothing for good.
    await press('ArrowLeft')
    expect(focused()).toBe('epic')
    box.focus()
    await press('Escape')
    expect(box.value).toBe('')
    expect(names()).toEqual(['Blueprints', 'epic', 'zoo'])
    await type('nowhere')
    expect(host.textContent).toContain('No document has this')
  })
  it('says the rest of a row in its details', async () => {
    vi.spyOn(HTMLElement.prototype, 'matches').mockReturnValue(true)
    await render(tree({ team: { not_shared: [{ rel: 'zoo.md', title: '', reason: 'not shared: it has no valid release' }] } as unknown as Team }))
    items()[0].focus()
    await press('End')
    const d = host.querySelector('[role="tooltip"]')!
    expect(document.activeElement!.getAttribute('aria-describedby')).toBe(d.id)
    for (const s of ['zoo.md', 'ewa', 'v3, approved', 'Last activity', 'Edited here, not released', '2 errors', 'Not shared: it has no valid release']) expect(d.textContent).toContain(s)
    await press('Escape')
    expect(host.querySelector('[role="tooltip"]')).toBeNull()
  })
  it('waits before it tells a row the pointer is on, and tells the next one at once', async () => {
    await render(tree())
    vi.useFakeTimers()
    try {
      const told = () => host.querySelector('[role="tooltip"] b')?.textContent
      const enter = (i: number, from: Element | null) => act(async () => void (from ? from.dispatchEvent(new MouseEvent('mouseout', { bubbles: true, relatedTarget: items()[i] })) : items()[i].dispatchEvent(new MouseEvent('mouseover', { bubbles: true }))))
      const pass = (ms: number) => act(async () => vi.advanceTimersByTime(ms))
      const docs = items().flatMap((e, i) => (e.tagName === 'A' ? [i] : []))
      await enter(docs[0], null)
      await pass(300)
      // Only passing: the wait begins again.
      await enter(docs[1], items()[docs[0]])
      await pass(300)
      expect(told()).toBeUndefined()
      await pass(100)
      expect(told()).toBe(items()[docs[1]].querySelector('.tree-name')!.textContent)
      await enter(docs[0], items()[docs[1]])
      expect(told()).toBe(items()[docs[0]].querySelector('.tree-name')!.textContent)
      const out = (e: Element) => act(async () => void e.dispatchEvent(new MouseEvent('mouseout', { bubbles: true, relatedTarget: document.body })))
      await out(items()[docs[0]])
      await pass(1000)
      expect(told()).toBeUndefined()
    } finally {
      vi.useRealTimers()
    }
  })
  it('offers a row its actions, by the keyboard and by the pointer', async () => {
    const seeds = [{ rel: 'lockers.md', title: 'lockers', kalka_id: 'l', mine: true, owner: 'ola@parcels.example' }] as SeedRow[]
    vi.spyOn(api, 'seeds').mockResolvedValue(seeds)
    const promote = vi.spyOn(api, 'promote').mockResolvedValue({ ok: true })
    const reload = vi.fn()
    await render(tree({ scope: 'personal', where: 'Personal', reload, list: [row('a.md'), row('bad.md', { errors: 1 }), row('lockers.md', { seed: true })] }))
    const offered = () => [...host.querySelectorAll('.tree-pane > .menu-list .menu-item')].map((x) => x.textContent)
    const actions = [...host.querySelectorAll('.tree-row')].map((r) => !!r.querySelector('button.tree-act'))
    expect(actions).toEqual([false, true, false, false, true])
    items()[0].focus()
    await press('End')
    await press('ContextMenu')
    expect(offered()).toEqual(['Publish to team…', 'Turn into a blueprint'])
    await press('Escape')
    expect(offered()).toEqual([])
    expect(focused()).toBe('lockers')
    await press('F10', { shiftKey: true })
    await press('ArrowDown')
    await act(async () => (document.activeElement as HTMLElement).click())
    expect(promote).toHaveBeenCalledWith('lockers.md')
    expect(reload).toHaveBeenCalled()
    // The browser's own menu stays where a row has no action.
    const right = (el: Element) => {
      const e = new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 5, clientY: 5 })
      act(() => void el.dispatchEvent(e))
      return e.defaultPrevented
    }
    expect(right(items()[2])).toBe(false)
    expect(right(items()[1])).toBe(true)
    expect(offered()).toEqual(['Publish to team…'])
  })
  it('asks a project folder for nothing that waits, and offers no action there', async () => {
    await render(tree({ scope: 'p/abc', where: 'depot' }))
    expect(api.domains).toHaveBeenCalledWith('p/abc')
    expect(api.waiting).not.toHaveBeenCalled()
    expect(host.querySelector('button.tree-act')).toBeNull()
    expect(host.querySelector('.tree-more')).toBeNull()
    expect(items()[1].getAttribute('href')).toBe('#/p/abc/doc/epic.md')
  })
  it('scrolls itself, never the window, to the open document', async () => {
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (this: HTMLElement) {
      const [top, bottom] = this.className === 'tree-scroll' ? [0, 200] : this.getAttribute('aria-current') === 'page' ? [300, 330] : [0, 0]
      return { top, bottom } as DOMRect
    })
    await render(tree({ open: 'zoo.md', view: 'doc' }))
    expect(host.querySelector('.tree-scroll')!.scrollTop).toBe(138)
  })
  it('can be hidden, says so, and remembers it', async () => {
    await render(tree())
    const toggle = () => host.querySelector<HTMLButtonElement>('.tree-toggle')!
    expect(toggle().getAttribute('aria-expanded')).toBe('true')
    await act(async () => toggle().click())
    expect(toggle().getAttribute('aria-label')).toBe('Show the documents')
    expect(items()).toEqual([])
    expect(loadHidden()).toBe(true)
  })
  it('lies over the page of a narrow window, and closes on a choice and on Escape', async () => {
    const close = vi.fn()
    await render(<TreeOver scope={TEAM} where={TEAM} list={list} reloadKey={0} self="" reload={() => {}} open="kid.md" view="doc" onClose={close} />)
    expect(focused()).toBe('kid')
    await act(async () => items()[3].click())
    expect(close).toHaveBeenCalledTimes(1)
    await act(async () => void host.querySelector('dialog')!.dispatchEvent(new Event('cancel', { cancelable: true })))
    expect(close).toHaveBeenCalledTimes(2)
  })
})

describe('what is remembered', () => {
  it('holds only for this page when storage throws', () => {
    const no = () => {
      throw new Error('SecurityError')
    }
    const broken = { getItem: no, setItem: no, removeItem: no }
    expect(loadHidden(broken)).toBe(false)
    expect([...loadClosed(TEAM, broken)]).toEqual([IMPLEMENTED])
    expect(() => saveHidden(true, broken)).not.toThrow()
    expect(() => saveClosed(TEAM, new Set(['a']), broken)).not.toThrow()
    const odd = { ...broken, getItem: () => '{"a":1}' }
    expect([...loadClosed(TEAM, odd)]).toEqual([IMPLEMENTED])
  })
})
