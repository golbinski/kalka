// The tree (spec 11.1): the documents of the scope, always beside the page.
// One Tab stop; the arrows move in it. A row shows at most three marks, and
// says the rest in its details, on hover and on keyboard focus.
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { approvalText } from './approval'
import { api, type BlueprintInfo, type DomainRow, type IssuesView, type SeedRow, type Team, type WaitingItem } from './api'
import { PublishDialog } from './Dialogs'
import { groupOptions, levels, loadGroupBy, loadShowArchived, NO_GROUPS, saveGroupBy, saveShowArchived, STATUS_LABEL, usable, type GroupChoice } from './groups'
import { KindIcon } from './icons'
import { Menu, MenuList, type MenuItem } from './Menu'
import { Modal } from './Modal'
import { isFolder, PERSONAL, shortName } from './scope'
import { SECTION_KIND } from './section'
import { DomainStart } from './Team'
import {
  loadClosed,
  loadHidden,
  loadSort,
  matching,
  NARROW,
  pathTo,
  rowHref,
  rowsOf,
  saveClosed,
  saveHidden,
  saveSort,
  severalDomains,
  titleOf,
  treeOf,
  type DocView,
  type SortBy,
  type TreeDoc,
  type TreeRow,
} from './treeModel'
import { ago, scopeHref, scrollWithin } from './util'

export interface TreeProps {
  scope: string
  where: string
  /** null while they are read. */
  list: BlueprintInfo[] | null
  team?: Team
  /** The open document, and the view it is open in. */
  open?: string
  view?: DocView
  /** The page of the scope that is open, for the rows below the documents. */
  page?: 'team' | 'trash'
  /** How many texts lie in the scope's Trash. */
  trash?: number
  issues?: IssuesView
  reloadKey: number
  /** The files are as old as their download, as from GitHub. */
  undated?: boolean
  self: string
  reload: () => void
  /** A row was chosen: the tree over a page closes. */
  onChosen?: () => void
}

/** HOVER is how long the pointer rests on a row before its details come. */
const HOVER = 400

/** useWide: the window has room for the tree beside the page. */
export function useWide(): boolean {
  const [wide, setWide] = useState(() => window.innerWidth >= NARROW)
  useEffect(() => {
    const f = () => setWide(window.innerWidth >= NARROW)
    window.addEventListener('resize', f)
    return () => window.removeEventListener('resize', f)
  }, [])
  return wide
}

/** TreeBeside is the tree at the left edge of a wide window, which « hides. */
export function TreeBeside(props: TreeProps) {
  const [hidden, setHidden] = useState(loadHidden)
  const toggle = () => {
    saveHidden(!hidden)
    setHidden(!hidden)
  }
  const label = hidden ? 'Show the documents' : 'Hide the documents'
  return (
    <aside className={'tree-beside' + (hidden ? ' hidden' : '')}>
      <div className="tree-held">
        {!hidden && <Tree {...props} />}
        <button type="button" className="icon tree-toggle" aria-expanded={!hidden} aria-label={label} title={label} onClick={toggle}>
          {hidden ? '»' : '«'}
        </button>
      </div>
    </aside>
  )
}

/** TreeOver is the tree over the page of a narrow window. It closes on a
 * choice, on Escape and on a tap beside it. */
export function TreeOver({ onClose, ...props }: TreeProps & { onClose: () => void }) {
  const box = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const d = box.current
    const from = document.activeElement as HTMLElement | null
    try {
      d?.showModal()
    } catch {
      d?.setAttribute('open', '')
    }
    d?.querySelector<HTMLElement>('[role="treeitem"][tabindex="0"]')?.focus()
    return () => from?.focus?.()
  }, [])
  return (
    <dialog
      ref={box}
      className="tree-over"
      aria-label={`Documents in ${props.where}`}
      onCancel={(e) => {
        e.preventDefault()
        onClose()
      }}
      onClick={(e) => e.target === e.currentTarget && onClose()}
    >
      <div className="tree-over-body">
        <Tree {...props} onChosen={onClose} />
      </div>
    </dialog>
  )
}

export function Tree({ scope, where, list: listed, team, open, view, page, trash = 0, issues, reloadKey, undated, self, reload, onChosen }: TreeProps) {
  const personal = scope === PERSONAL
  const folder = isFolder(scope)
  const [seeds, setSeeds] = useState<SeedRow[]>([])
  const [domains, setDomains] = useState<DomainRow[]>()
  const [waiting, setWaiting] = useState<WaitingItem[]>([])
  // How a folder is grouped at first depends on its domains.
  const list = folder && !domains ? null : listed
  useEffect(() => {
    let live = true
    const none = () => {}
    if (!scope || !listed) return
    api.seeds(scope).then((l) => live && setSeeds(l), none)
    if (personal) setDomains([])
    else api.domains(scope).then((l) => live && setDomains(l), () => live && setDomains((l) => l ?? []))
    // Nothing waits in a project folder.
    if (folder) setWaiting([])
    else api.waiting(scope).then((l) => live && setWaiting(l), none)
    return () => {
      live = false
    }
  }, [scope, personal, folder, reloadKey, listed])

  // What the person chose for this scope. App gives each scope its own tree.
  const [closed, setClosedState] = useState(() => loadClosed(scope))
  const setClosed = useCallback(
    (change: (s: Set<string>) => Set<string>) =>
      setClosedState((s) => {
        const next = change(new Set(s))
        saveClosed(scope, next)
        return next
      }),
    [scope],
  )
  const [sort, setSort] = useState(() => loadSort(scope))
  const [group, setGroup] = useState(() => loadGroupBy(scope))
  const [archived, setArchived] = useState(() => loadShowArchived(scope))
  const [filter, setFilter] = useState('')

  const kind = folder ? 'folder' : personal ? 'personal' : 'team'
  const mixed = useMemo(() => folder && !!list && !!domains && severalDomains(list, domains), [folder, list, domains])
  const choice = usable(group ?? (mixed ? { by: 'domain', level: 1 } : NO_GROUPS), issues?.caps, kind)
  const tree = useMemo(
    () => treeOf({ scope, list: list ?? [], seeds, domains, waiting, notShared: team?.not_shared, open, archived, sort: undated ? 'title' : sort, group: choice, issues }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [scope, list, seeds, domains, waiting, team, open, archived, sort, undated, choice.by, choice.level, issues],
  )
  const filtering = filter.trim() !== ''
  // Everything a filter finds is in sight.
  const rows = rowsOf(matching(tree, filter), filtering ? new Set() : closed)

  // A document opened from elsewhere opens the rows above it, once.
  const way = open ? pathTo(tree, open) : null
  const shown = useRef('')
  useEffect(() => {
    if (!open || !way || shown.current === open) return
    shown.current = open
    if (way.some((k) => closed.has(k)))
      setClosed((s) => {
        way.forEach((k) => s.delete(k))
        return s
      })
  })
  const box = useRef<HTMLDivElement>(null)
  const scroller = useRef<HTMLDivElement>(null)
  const at = rows.findIndex((r) => r.node.doc?.info.rel === open)
  const openKey = at >= 0 ? rows[at].node.key : ''
  // Only the tree scrolls: the window has the document.
  useLayoutEffect(() => {
    const el = openKey && box.current?.querySelector<HTMLElement>('[aria-current="page"]')
    if (scroller.current && el) scrollWithin(scroller.current, el)
  }, [openKey, list === null])

  const [active, setActive] = useState('')
  const stop = rows.some((r) => r.node.key === active) ? active : openKey || (rows[0]?.node.key ?? '')
  const [told, setToldNow] = useState<{ key: string; x: number; y: number } | null>(null)
  const soon = useRef(0)
  const setTold = (t: { key: string; x: number; y: number } | null) => {
    clearTimeout(soon.current)
    setToldNow(t)
  }
  useEffect(() => () => clearTimeout(soon.current), [])
  const [acting, setActing] = useState<{ key: string; x: number; y: number } | null>(null)
  const [err, setErr] = useState('')
  const [publishing, setPublishing] = useState<BlueprintInfo | null>(null)
  const [starting, setStarting] = useState(false)

  const item = (key: string) => [...(box.current?.querySelectorAll<HTMLElement>('[role="treeitem"]') ?? [])].find((e) => e.dataset.key === key)
  const focus = (key: string) => {
    setActive(key)
    item(key)?.focus()
  }
  const toggle = (key: string) =>
    setClosed((s) => {
      if (!s.delete(key)) s.add(key)
      return s
    })
  const tell = (key: string, el: Element) => {
    const r = el.getBoundingClientRect()
    setTold({ key, x: r.right + 8, y: r.top })
  }
  // A pointer that only crosses the tree opens nothing. Once a row is
  // told, its neighbor follows at once.
  const tellSoon = (key: string, el: Element) => {
    if (told) return tell(key, el)
    clearTimeout(soon.current)
    soon.current = window.setTimeout(() => tell(key, el), HOVER)
  }

  const actionsOf = (d?: TreeDoc): MenuItem[] => {
    const out: MenuItem[] = []
    if (!d || folder) return out
    if (personal && d.faults.length === 0) out.push({ label: 'Publish to team…', action: 'doc.publish', onSelect: () => setPublishing(d.info) })
    if (d.seed?.mine)
      out.push({
        label: 'Turn into a blueprint',
        action: 'seed.promote',
        onSelect: () => {
          setErr('')
          api.promote(d.info.rel).then(reload, (e: Error) => setErr(e.message))
        },
      })
    return out
  }
  const offer = (key: string, x?: number, y?: number) => {
    const r = item(key)?.getBoundingClientRect()
    setTold(null)
    setActing({ key, x: x || (r?.left ?? 0) + 24, y: y || (r?.bottom ?? 0) })
  }

  const onKey = (e: React.KeyboardEvent) => {
    const i = rows.findIndex((r) => r.node.key === stop)
    const r = rows[i]
    if (!r || acting || e.altKey || e.ctrlKey || e.metaKey) return
    const move = (to?: TreeRow) => to && focus(to.node.key)
    if (e.key === 'ArrowDown') move(rows[i + 1])
    else if (e.key === 'ArrowUp') move(rows[i - 1])
    else if (e.key === 'Home') move(rows[0])
    else if (e.key === 'End') move(rows[rows.length - 1])
    else if (e.key === 'ArrowRight') {
      if (r.open === false) toggle(r.node.key)
      else if (r.open) move(rows[i + 1])
    } else if (e.key === 'ArrowLeft') {
      if (r.open && !filtering) toggle(r.node.key)
      else if (r.above) focus(r.above)
    } else if ((e.key === 'Enter' || e.key === ' ') && !r.node.doc) {
      if (!filtering) toggle(r.node.key)
    } else if (e.key === 'ContextMenu' || (e.key === 'F10' && e.shiftKey)) {
      if (actionsOf(r.node.doc).length > 0) offer(r.node.key)
    } else if (e.key === 'Escape' && told) setTold(null)
    else return
    e.preventDefault()
    e.stopPropagation()
  }

  // The menu of the tree.
  const archivedCount = (list ?? []).filter((b) => b.archived).length
  const options = groupOptions(issues?.caps, kind)
  const lv = levels(issues?.issues ?? {})
  const pick = (c: GroupChoice) => {
    setGroup(c)
    saveGroupBy(scope, c)
  }
  const by = (s: SortBy, label: string, head?: string): MenuItem => ({
    label,
    head,
    checked: sort === s,
    onSelect: () => {
      setSort(s)
      saveSort(scope, s)
    },
  })
  const menu: MenuItem[] = undated ? [] : [by('title', 'Title', 'Sort by'), by('activity', 'Last activity')]
  if (options.length > 1) {
    const g = (c: GroupChoice, label: string, head?: string): MenuItem => ({ label, head, checked: choice.by === c.by && (c.by !== 'parent' || choice.level === c.level), onSelect: () => pick(c) })
    menu.push(g({ by: 'none', level: 1 }, 'Nothing', 'Group by'))
    if (options.includes('domain')) menu.push(g({ by: 'domain', level: 1 }, 'Domain'))
    if (options.includes('approval')) menu.push(g({ by: 'approval', level: 1 }, 'Approval state'))
    if (options.includes('parent')) menu.push(...(lv.length > 0 ? lv : [{ level: 1, label: 'Parent issue' }]).map((l) => g({ by: 'parent', level: l.level }, l.label)))
    if (options.includes('status')) menu.push(g({ by: 'status', level: 1 }, 'Issue status'))
  }
  if (archivedCount > 0)
    menu.push({
      label: `Show archived (${archivedCount})`,
      sep: menu.length > 0,
      checked: archived,
      onSelect: () => {
        setArchived(!archived)
        saveShowArchived(scope, !archived)
      },
    })
  if (personal)
    menu.push({
      label: 'Open folder',
      sub: 'where the files of Personal are',
      sep: menu.length > 0,
      onSelect: () => {
        setErr('')
        api.openFolder('personal').then(
          () => {},
          (e: Error) => setErr(e.message),
        )
      },
    })
  if (scope && !personal && !folder) menu.push({ label: 'Start a domain…', sub: 'the words and rules your team shares', sep: menu.length > 0, onSelect: () => setStarting(true) })

  const toldRow = told && !acting ? rows.find((r) => r.node.key === told.key) : undefined
  const actingItems = acting ? actionsOf(rows.find((r) => r.node.key === acting.key)?.node.doc) : []
  const label = `Documents in ${where}`
  return (
    <div className="tree-pane">
      <div className="tree-tools">
        <input
          type="search"
          className="tree-filter"
          placeholder="Filter"
          aria-label="Filter the documents by title, file, issue or owner"
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Escape' && filter) {
              e.preventDefault()
              e.stopPropagation()
              setFilter('')
            } else if (e.key === 'ArrowDown' && rows.length > 0) {
              e.preventDefault()
              focus(rows[0].node.key)
            }
          }}
        />
        <Menu label="…" title="Sort, group and more" items={menu} className="tree-menu" />
      </div>
      {err && <div className="error-text small tree-says">{err}</div>}
      <div className="tree-scroll" ref={scroller} onScroll={() => setTold(null)}>
        <div role="tree" aria-label={label} ref={box} onKeyDown={onKey} onMouseLeave={() => setTold(null)} onBlur={() => setTold(null)}>
          {rows.map((r) => {
            const { node } = r
            const d = node.doc
            const current = !!d && d.info.rel === open
            const actions = actionsOf(d)
            const common = {
              role: 'treeitem',
              'data-key': node.key,
              'aria-level': r.depth + 1,
              'aria-expanded': r.open,
              'aria-describedby': toldRow?.node === node ? 'tree-details' : undefined,
              tabIndex: node.key === stop ? 0 : -1,
              onFocus: (e: React.FocusEvent) => {
                setActive(node.key)
                if (d && e.currentTarget.matches(':focus-visible')) tell(node.key, e.currentTarget)
              },
            }
            return (
              <div
                key={(r.above ?? '') + '/' + node.key}
                role="none"
                className={'tree-row' + (d ? '' : ' head') + (r.depth === 0 ? ' part' : '') + (current ? ' open' : '') + (d?.info.archived ? ' archived' : '')}
                style={{ paddingLeft: Math.max(0, r.depth - 1) * 14 }}
                onMouseEnter={(e) => (d ? tellSoon(node.key, e.currentTarget) : setTold(null))}
                onContextMenu={(e) => {
                  if (actions.length === 0) return
                  e.preventDefault()
                  offer(node.key, e.clientX, e.clientY)
                }}
              >
                {r.open === undefined ? (
                  <span className="tree-twist" />
                ) : (
                  <button type="button" className="tree-twist" tabIndex={-1} aria-hidden disabled={filtering} onClick={() => toggle(node.key)}>
                    {r.open ? '▾' : '▸'}
                  </button>
                )}
                {d ? (
                  <a {...common} href={rowHref(scope, d.info, view)} aria-current={current ? 'page' : undefined} onClick={onChosen}>
                    <KindIcon kind={SECTION_KIND[d.section]} />
                    <span className="tree-name">{node.label}</span>
                    {d.info.archived && <span className="sr-only">, archived</span>}
                    <Marks r={r} />
                  </a>
                ) : (
                  <div {...common} onClick={() => !filtering && toggle(node.key)}>
                    <span className="tree-name">{node.label}</span>
                    <Marks r={r} />
                  </div>
                )}
                {node.url && (
                  <a className="tree-act" href={node.url} target="_blank" rel="noopener noreferrer" tabIndex={-1} title="Open the issue" aria-label={'Open the issue ' + node.label}>
                    ↗
                  </a>
                )}
                {actions.length > 0 && (
                  <button type="button" className="tree-act" tabIndex={-1} aria-label={`Actions for ${node.label}`} title="Actions" onClick={() => offer(node.key)}>
                    …
                  </button>
                )}
              </div>
            )
          })}
        </div>
        {list && rows.length === 0 && <p className="muted small tree-says">{filtering ? 'No document has this in its title, file, issue or owner.' : 'No documents here.'}</p>}
        {((scope && !personal && !folder) || trash > 0) && (
          <nav className="tree-more" aria-label={`More in ${where}`}>
            {scope && !personal && !folder && (
              <a href={scopeHref(scope, 'team')} aria-current={page === 'team' ? 'page' : undefined} onClick={onChosen}>
                Team
              </a>
            )}
            {trash > 0 && (
              <a href={scopeHref(scope, 'trash')} aria-current={page === 'trash' ? 'page' : undefined} onClick={onChosen}>
                Trash · {trash}
              </a>
            )}
          </nav>
        )}
      </div>
      {toldRow?.node.doc && <Details d={toldRow.node.doc} issues={issues} undated={undated} self={self} shared={!personal && !folder} at={told!} />}
      {acting && actingItems.length > 0 && (
        <MenuList
          items={actingItems}
          style={{ position: 'fixed', left: acting.x, top: acting.y, right: 'auto' }}
          onClose={(back) => {
            setActing(null)
            if (back) focus(acting.key)
          }}
        />
      )}
      {publishing && <PublishDialog doc={{ rel: publishing.rel, title: titleOf(publishing) }} onClose={() => setPublishing(null)} onDone={reload} />}
      {starting && (
        <Modal title="Start a domain" onClose={() => setStarting(false)}>
          <DomainStart team={where} />
          <div className="row">
            <span className="grow" />
            <button type="button" onClick={() => setStarting(false)}>
              Close
            </button>
          </div>
        </Modal>
      )}
    </div>
  )
}

/** Marks are the dot, the count and the check mark, each with its words. */
function Marks({ r }: { r: TreeRow }) {
  const d = r.node.doc
  const faults = d?.faults.length ?? 0
  return (
    <span className="tree-marks">
      {r.needs && (
        <span className="tree-dot">
          <span className="sr-only">{d?.needs ? ', needs you' : ', something below needs you'}</span>
        </span>
      )}
      {faults > 0 && (
        <span className="tree-faults">
          <span className="sr-only">, </span>
          {d!.info.errors > 1 ? d!.info.errors + faults - 1 : faults}
          <span className="sr-only">{faults === 1 && d!.info.errors < 2 ? ' problem' : ' problems'}</span>
        </span>
      )}
      {d?.info.approval === 'approved' && (
        <span className="tree-ok">
          <span aria-hidden>✓</span>
          <span className="sr-only">, approved</span>
        </span>
      )}
    </span>
  )
}

/** Details say what a row has no room for. */
function Details({ d, issues, undated, self, shared, at }: { d: TreeDoc; issues?: IssuesView; undated?: boolean; self: string; shared: boolean; at: { x: number; y: number } }) {
  const b = d.info
  const box = useRef<HTMLDivElement>(null)
  const [top, setTop] = useState(at.y)
  useLayoutEffect(() => {
    const h = box.current?.offsetHeight ?? 0
    setTop(Math.max(8, Math.min(at.y, window.innerHeight - h - 8)))
  }, [at.y, b.rel])
  const iv = b.issue ? issues?.issues[b.issue] : undefined
  const mine = !!b.owner && b.owner.toLowerCase() === self.toLowerCase()
  const changed = b.activity ?? b.modified
  const lines: [string, string][] = [['File', b.rel]]
  if (b.owner) lines.push(['Owner', mine ? 'you' : shortName(b.owner)])
  if (shared) lines.push(['Version', b.version ? `v${b.version}` + (b.approval ? ', ' + approvalText({ state: b.approval, version: b.approved_version }) : '') : 'not released'])
  else if (b.version) lines.push(['Version', `v${b.version}`])
  if (d.domain && d.domain.open > 0) lines.push(['Comments', `${d.domain.open} open`])
  if (!undated) lines.push(['Last activity', ago(changed)])
  if (b.issue) {
    const st = iv?.meta?.ok ? iv.meta.status : undefined
    lines.push(['Issue', [iv?.payload ?? b.issue, iv?.meta?.ok ? iv.meta.title : '', st ? st.name || STATUS_LABEL[st.category] : ''].filter(Boolean).join(' · ')])
  }
  if (d.seed?.parent) lines.push(['Split off from', d.seed.parent_title || d.seed.parent_rel || 'a blueprint that is not here'])
  const notes = [
    ...(b.new ? [`${b.new} new since you last looked`] : []),
    ...(b.unreleased ? [mine ? 'Edits not released yet' : 'Edited here, not released'] : []),
    ...(b.archived ? ['Archived'] : []),
    ...(b.implemented ? [`Implemented ${ago(b.implemented)}`] : []),
  ]
  return (
    <div ref={box} id="tree-details" role="tooltip" className="tree-details" style={{ left: at.x, top }}>
      <b>{titleOf(b)}</b>
      <dl>
        {lines.map(([k, v]) => (
          <div key={k}>
            <dt>{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
      </dl>
      {notes.map((n) => (
        <div key={n}>{n}</div>
      ))}
      {d.faults.map((f) => (
        <div key={f} className="warn-text">
          {f}
        </div>
      ))}
    </div>
  )
}
