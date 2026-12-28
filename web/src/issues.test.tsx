// Issues in the page (spec 10.5, 11.1): grouping the tree by parent issue
// or status, offered only with a plugin's
// capability; archived documents; the issue chip and the export control.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, type BlueprintInfo, type Doc, type IssuesView, type IssueView } from './api'
import { DocBar } from './DocNav'
import { groupOptions, groupRows, levels, loadGroupBy, loadShowArchived, saveGroupBy, saveShowArchived, usable } from './groups'
import { Tree, type TreeProps } from './Tree'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

const TEAM = 'parcel-ops'
const row = (rel: string, more: Partial<BlueprintInfo> = {}): BlueprintInfo => ({
  path: '/f/parcel-ops/' + rel,
  rel,
  title: rel.replace(/\.md$/, ''),
  entries: 0,
  errors: 0,
  modified: '2026-11-01T10:00:00Z',
  ...more,
})

const epic = { issue: 'DEV-90', title: 'Failed-delivery handling', type: 'Epic', url: 'https://jira.example/browse/DEV-90' }
const initiative = { issue: 'DEV-12', title: 'Last-mile reliability', type: 'Initiative', url: 'https://jira.example/browse/DEV-12' }
const view = (key: string, meta?: Partial<NonNullable<IssueView['meta']>>): IssueView => ({
  issue: 'jira:' + key,
  scheme: 'jira',
  payload: key,
  caps: { meta: true, hierarchy: true, export: { attachment: true, comment: true } },
  meta: meta ? { issue: key, ok: true, ...meta } : undefined,
})
const issues: IssuesView = {
  caps: { meta: true, hierarchy: true, export: true },
  issues: {
    'jira:DEV-123': view('DEV-123', { title: 'Redelivery', status: { name: 'In Progress', category: 'in_progress' }, parents: [epic, initiative] }),
    'jira:DEV-140': view('DEV-140', { title: 'Locker pickup', status: { name: 'Done', category: 'done' }, parents: [epic, initiative] }),
    'jira:DEV-150': view('DEV-150', { title: 'Address change', status: { name: 'To Do', category: 'todo' }, parents: [] }),
    'jira:DEV-999': { ...view('DEV-999'), meta: { issue: 'DEV-999', ok: false, error: 'not found or no permission' } },
  },
}
const list = [
  row('redelivery.md', { issue: 'jira:DEV-123', activity: '2026-11-09T10:00:00Z', approval: 'approved', approved_version: 2 }),
  row('notes.md', { activity: '2026-11-08T10:00:00Z', approval: 'draft' }),
  row('lockers.md', { issue: 'jira:DEV-140', activity: '2026-11-07T10:00:00Z', approval: 'changed', approved_version: 1 }),
  row('gone.md', { issue: 'jira:DEV-999', activity: '2026-11-06T10:00:00Z', approval: 'draft' }),
  row('address.md', { issue: 'jira:DEV-150', activity: '2026-11-05T10:00:00Z', approval: 'approved', approved_version: 1 }),
  row('old-plan.md', { issue: 'jira:DEV-123', archived: true, activity: '2026-11-04T10:00:00Z' }),
]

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
const throwing = {
  getItem: () => {
    throw new Error('denied')
  },
  setItem: () => {
    throw new Error('denied')
  },
  removeItem: () => {
    throw new Error('denied')
  },
}

let host: HTMLDivElement
let root: Root
const render = async (el: React.ReactNode) => {
  await act(async () => root.render(el))
}
beforeEach(() => {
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
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('groupRows', () => {
  const names = (gs: { label: string; rows: BlueprintInfo[] }[]) => gs.map((g) => [g.label, g.rows.map((r) => r.rel)])
  it('groups by the nearest parent, with no parent, unavailable and no issue last', () => {
    const gs = groupRows(list.slice(0, 5), { by: 'parent', level: 1 }, issues.issues, 'Epic')
    expect(names(gs)).toEqual([
      ['DEV-90 · Failed-delivery handling', ['redelivery.md', 'lockers.md']],
      ['No epic', ['address.md']],
      ['Issue not available', ['gone.md']],
      ['No issue', ['notes.md']],
    ])
    expect(gs[0].url).toBe(epic.url)
  })
  it('groups by a higher level', () => {
    const gs = groupRows(list.slice(0, 5), { by: 'parent', level: 2 }, issues.issues)
    expect(gs[0].label).toBe('DEV-12 · Last-mile reliability')
  })
  it('groups by status category in a fixed order, keeping the order inside a group', () => {
    const gs = groupRows(list.slice(0, 5), { by: 'status', level: 1 }, issues.issues)
    expect(names(gs).map((g) => g[0])).toEqual(['To do', 'In progress', 'Done', 'Issue not available', 'No issue'])
  })
  it('treats an issue not fetched yet as unavailable', () => {
    const gs = groupRows([row('a.md', { issue: 'jira:DEV-7' })], { by: 'status', level: 1 }, {})
    expect(gs.map((g) => g.kind)).toEqual(['unavailable'])
  })
  it('names the levels by their most common issue type', () => {
    expect(levels(issues.issues)).toEqual([
      { level: 1, label: 'Epic' },
      { level: 2, label: 'Initiative' },
    ])
  })
})

describe('capabilities', () => {
  it('offers only what an installed plugin declares', () => {
    expect(groupOptions(undefined)).toEqual(['none', 'domain', 'approval'])
    expect(groupOptions(undefined, 'personal')).toEqual(['none'])
    expect(groupOptions(undefined, 'folder')).toEqual(['none', 'domain'])
    expect(groupOptions({ meta: true, hierarchy: false, export: false })).toEqual(['none', 'domain', 'approval', 'status'])
    expect(groupOptions(issues.caps)).toEqual(['none', 'domain', 'approval', 'parent', 'status'])
    // A remembered choice the plugins no longer allow falls back to
    // no groups.
    expect(usable({ by: 'parent', level: 2 }, { meta: true, hierarchy: false, export: false }).by).toBe('none')
    expect(usable({ by: 'approval', level: 1 }, undefined, 'personal').by).toBe('none')
  })
})

describe('the remembered choices', () => {
  it('round-trip per scope', () => {
    saveGroupBy(TEAM, { by: 'parent', level: 2 })
    saveShowArchived(TEAM, true)
    expect(loadGroupBy(TEAM)).toEqual({ by: 'parent', level: 2 })
    expect(loadGroupBy('personal')).toBeUndefined()
    expect(loadShowArchived(TEAM)).toBe(true)
    expect(loadShowArchived('personal')).toBe(false)
    localStorage.setItem('kalka.group-by.' + TEAM, '{"by":"rm -rf","level":-1}')
    expect(loadGroupBy(TEAM)).toBeUndefined()
    saveGroupBy(TEAM, { by: 'approval', level: 1 })
    expect(loadGroupBy(TEAM)?.by).toBe('approval')
    // Asked for no groups, where the default may be another.
    saveGroupBy(TEAM, { by: 'none', level: 1 })
    expect(loadGroupBy(TEAM)?.by).toBe('none')
  })
  it('fall back to defaults when storage throws', () => {
    expect(() => saveGroupBy(TEAM, { by: 'status', level: 1 }, throwing)).not.toThrow()
    expect(() => saveShowArchived(TEAM, true, throwing)).not.toThrow()
    expect(loadGroupBy(TEAM, throwing)).toBeUndefined()
    expect(loadShowArchived(TEAM, throwing)).toBe(false)
  })
})


describe('the tree', () => {
  const tree = (more: Partial<TreeProps> = {}) => <Tree scope={TEAM} where={TEAM} list={list} reloadKey={0} self="" reload={() => {}} {...more} />
  const rows = () => [...host.querySelectorAll('.tree-row')].map((r) => (r.classList.contains('head') ? '# ' : '') + r.querySelector('.tree-name')!.textContent)
  const offered = async () => {
    if (!host.querySelector('.tree-menu .menu-list')) await act(async () => host.querySelector<HTMLButtonElement>('.tree-menu > button')!.click())
    return [...host.querySelectorAll<HTMLButtonElement>('.tree-menu .menu-item')]
  }
  const choose = async (label: string) => {
    const b = (await offered()).find((x) => x.textContent!.startsWith(label))!
    await act(async () => b.click())
  }

  it('has no groups until they are asked for, and offers what the plugins allow', async () => {
    await render(tree())
    expect(rows()).toEqual(['# Blueprints', 'address', 'gone', 'lockers', 'notes', 'redelivery'])
    const labels = async () => (await offered()).map((b) => b.textContent)
    expect(await labels()).toEqual(['Title', 'Last activity', 'Nothing', 'Domain', 'Approval state', 'Show archived (1)', 'Start a domain…the words and rules your team shares'])
    await render(tree({ issues }))
    expect(await labels()).toEqual(expect.arrayContaining(['Epic', 'Initiative', 'Issue status']))
    expect((await offered()).filter((b) => b.getAttribute('aria-pressed') === 'true').map((b) => b.textContent)).toEqual(['Title', 'Nothing'])
  })
  it('groups by approval state, by parent and by status, and remembers the choice', async () => {
    await render(tree({ issues }))
    await choose('Approval state')
    expect(rows()).toEqual(['# Blueprints', '# Changed since approved', 'lockers', '# Draft', 'gone', 'notes', '# Approved', 'address', 'redelivery'])
    await choose('Epic')
    expect(rows()).toEqual(['# Blueprints', '# DEV-90 · Failed-delivery handling', 'lockers', 'redelivery', '# No epic', 'address', '# Issue not available', 'gone', '# No issue', 'notes'])
    expect(host.querySelector<HTMLAnchorElement>('a.tree-act')!.href).toBe(epic.url)
    expect(loadGroupBy(TEAM)).toEqual({ by: 'parent', level: 1 })
    await choose('Issue status')
    expect(rows()[1]).toBe('# To do')
    await choose('Last activity')
    await choose('Nothing')
    expect(rows()).toEqual(['# Blueprints', 'redelivery', 'notes', 'lockers', 'gone', 'address'])
  })
  it('has no groups in Personal without a plugin that declares them', async () => {
    await render(tree({ scope: 'personal' }))
    expect((await offered()).map((b) => b.textContent)).toEqual(['Title', 'Last activity', 'Show archived (1)', 'Open folderwhere the files of Personal are'])
  })
  it('hides archived documents until asked, but never the open one', async () => {
    await render(tree())
    expect(rows()).not.toContain('old-plan')
    await render(tree({ open: 'old-plan.md', view: 'doc' }))
    expect(host.querySelector('[aria-current="page"]')!.textContent).toBe('old-plan, archived')
    await render(tree())
    await choose('Show archived')
    expect(rows()).toContain('old-plan')
    expect(loadShowArchived(TEAM)).toBe(true)
  })
})

describe('the document bar', () => {
  const doc = (more: Partial<Doc>): Doc =>
    ({ path: '/f/parcel-ops/r.md', rel: 'r.md', title: 'Redelivery', role: 'owner', scope: TEAM, sections: [], headings: [], entries: [], problems: [], refs: {}, traces: [], ...more }) as unknown as Doc

  it('shows the raw key without a plugin', async () => {
    const iv: IssueView = { issue: 'jira:DEV-123', scheme: 'jira', payload: 'DEV-123' }
    await render(<DocBar doc={doc({ issue: iv })} view="doc" traceIndex={0} reload={() => {}} />)
    expect(host.querySelector('.issue-chip')!.textContent).toBe('DEV-123')
    expect(host.querySelector('.issue-chip a')).toBeNull()
    expect(host.querySelector('.docbar-export')).toBeNull()
  })
  it('shows title, status, parents and the export control', async () => {
    const iv = { ...issues.issues['jira:DEV-123'], stale: true, as_of: '2026-11-19T10:00:00Z' }
    iv.meta = { ...iv.meta!, url: 'https://jira.example/browse/DEV-123' }
    await render(
      <DocBar doc={doc({ issue: iv, export: { can: false, why: 'only a released version is exported' } })} view="doc" traceIndex={0} reload={() => {}} />,
    )
    const chip = host.querySelector('.issue-chip')!
    expect(chip.querySelector('a')!.getAttribute('href')).toBe('https://jira.example/browse/DEV-123')
    expect(chip.querySelector('.issue-title')!.textContent).toBe('Redelivery')
    expect(chip.querySelector('.issue-status.in_progress')!.textContent).toBe('In Progress')
    expect(chip.querySelector('.issue-asof')!.textContent).toMatch(/^as of /)
    expect([...host.querySelectorAll('.issue-parents li')].map((l) => l.textContent)).toEqual(['DEV-12', 'DEV-90'])
    const btn = host.querySelector<HTMLButtonElement>('.docbar-export')!
    expect(btn.disabled).toBe(true)
    expect(btn.title).toBe('only a released version is exported')
    expect(btn.dataset.action).toBe('doc.export')
  })
})
