import { useCallback, useEffect, useRef, useState } from 'react'
import { act } from './actions'
import {
  api,
  ApiError,
  events,
  type BlueprintInfo,
  type Doc,
  type Entry,
  type IssuesView,
  type Join,
  type Notice,
  type ProjectEntry,
  type Status,
  type Project,
  type Summary,
  type Team, type UpdateStatus } from './api'
import { PublishDialog, SeedDialog } from './Dialogs'
import { noticeHref, notifyNotice, permission, requestPermission } from './notify'
import { SettingsPage } from './Settings'
import { GraphPage } from './Graph'
import { blocking } from './diag'
import { inProject } from './readonly'
import { Review } from './Review'
import { Setup } from './Views'
import { JoinScreen } from './Join'
import { WalkthroughPage } from './Walkthrough'
import { GoneTeam, TrashPage, useTrash } from './Trash'
import { FolderBanner } from './Folder'
import { KeyGone } from './KeyGone'
import { TracePage } from './Trace'
import { TeamPage } from './Team'
import { Switcher } from './Switcher'
import { Needs } from './Needs'
import { SyncChip } from './Sync'
import { inDesktopWindow } from './shell'
import { findTeam, PERSONAL, PROJECT, rememberedScope, rememberScope, resolveScope, scopeLabel } from './scope'
import { GoneFolder, ProjectBar } from './Projects'
import { DocBar, DocumentsButton } from './DocNav'
import { Begin, Quiet, Start } from './Start'
import type { DocView } from './treeModel'
import { Tree, TreeBeside, TreeOver, useWide, type TreeProps } from './Tree'
import { setPlacesOf } from './place'
import { UpdateBanner, Updating } from './Updating'
import { folderID, folderScope, openedFrom, scopeHref, setOpenPlace, useRoute } from './util'
import { About, ProjectNote, type Viewer } from './Viewer'

type Toast = { id: number; text: string; href: string; restore?: string[]; undo?: string }

/** App is kalka's page. viewer is set where kalka itself runs in the browser. */
export function App({ viewer }: { viewer?: Viewer }) {
  const route = useRoute()
  const [status, setStatus] = useState<Status | null>(null)
  const [fatal, setFatal] = useState<ApiError | null>(null)
  const [list, setList] = useState<BlueprintInfo[] | null>(null)
  const [read, setRead] = useState<{ key: string; doc: Doc } | null>(null)
  const [docErr, setDocErr] = useState('')
  const [publishing, setPublishing] = useState(false)
  const [seedFor, setSeedFor] = useState<{ from?: Entry } | null>(null)
  const [toasts, setToasts] = useState<Toast[]>([])
  const [live, setLive] = useState(true)
  const [teamTick, setTeamTick] = useState(0)
  const [trashTick, setTrashTick] = useState(0)
  // A text restored elsewhere, or deleted for good, takes its message along.
  const inTrash = useTrash('', trashTick, toasts.some((t) => t.restore)).items
  const shownToasts = toasts.filter((t) => !t.restore || !inTrash || t.restore.some((id) => inTrash.some((x) => x.id === id)))
  const [teams, setTeams] = useState<Team[] | null>(null)
  const [joins, setJoins] = useState<Join[]>([])
  const [summary, setSummary] = useState<Summary | null>(null)
  const [unreadCount, setUnreadCount] = useState(0)
  const [notices, setNotices] = useState<(Notice & { at: string })[]>([])
  const [remembered, setRemembered] = useState(rememberedScope)
  // alone: a page that shows one folder and nothing else (spec 14.1).
  const alone = status?.project
  const inDoc = route.view === 'doc' || route.view === 'trace' || route.view === 'walkthrough' || route.view === 'graph'
  const place = (!alone && 'place' in route && route.place) || ''
  // The links and requests of the document on screen lead to its place.
  setOpenPlace(inDoc ? place : '')
  setPlacesOf(alone ? JSON.stringify(alone.source ?? alone.dir) : place)
  const routeScope = place ? folderScope(place) : 'scope' in route ? route.scope : ''
  // A document of a team says which team only once it is read.
  const scope = alone ? PROJECT : inDoc && !routeScope && folderID(remembered) ? '' : resolveScope(routeScope, remembered, teams)
  // The notices of the teams stand everywhere but on the pages of a project
  // folder (spec 14.1). The address says so: Needs you and Settings keep the
  // folder as their scope, and are none of its pages.
  const ofTeams = !alone && !folderID(routeScope)
  // A project folder opened from the app is one more scope.
  const folder = alone ? '' : folderID(scope)
  const [folders, setFolders] = useState<ProjectEntry[]>([])
  const [opened, setOpened] = useState<{ id: string; project?: Project; err?: ApiError } | null>(null)
  const here = opened?.id === folder ? opened : null
  const project = alone ?? here?.project
  const inFolder = !!alone || !!folder
  const team = scope === PERSONAL || inFolder || !teams ? undefined : findTeam(scope, teams)
  const folderRef = useRef(folder)
  folderRef.current = folder
  // Nothing can be read while the team's folder, or the whole folder, is gone.
  const away = !!team?.gone || !!here?.err || (!inFolder && !!status?.folder_away)
  const scopeRef = useRef(scope)
  scopeRef.current = away ? '' : scope
  const [notifyPerm, setNotifyPerm] = useState(permission)
  const [notifyAsked, setNotifyAsked] = useState(() => {
    try {
      return localStorage.getItem('kalka.notify-dismissed') === '1'
    } catch {
      return false
    }
  })
  // The graph route names a document by kalka_id in a scope: where it is
  // held comes from the graph itself.
  const graphKey = route.view === 'graph' && route.id ? route.scope + '/' + route.id : ''
  const [graphRel, setGraphRel] = useState<{ key: string; rel: string } | null>(null)
  useEffect(() => {
    if (!graphKey || route.view !== 'graph' || !route.id) return
    api.graph({ team: route.scope, id: route.id }).then(
      (r) => setGraphRel({ key: graphKey, rel: r.rel }),
      (e: Error) => setDocErr(e.message),
    )
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [graphKey])
  const docPath =
    route.view === 'doc' || route.view === 'trace' || route.view === 'walkthrough'
      ? route.path
      : route.view === 'graph'
        ? (route.path ?? (graphRel?.key === graphKey ? graphRel.rel : ''))
        : ''
  const docVersion = route.view === 'doc' ? route.version : undefined
  // Which document is open: an answer about another one is dropped, also
  // about one of the same path in another place.
  const docKey = docPath && [place, docPath, docVersion ?? ''].join('\n')
  const doc = read?.key === docKey ? read.doc : null
  const want = { key: docKey, path: docPath, version: docVersion }
  const docRef = useRef(want)
  docRef.current = want
  const aloneRef = useRef(!!alone)
  aloneRef.current = !!alone
  // A dialog belongs to the document it was opened on.
  useEffect(() => setSeedFor(null), [docKey])

  const toast = (text: string, href = '', restore?: string[], undo?: string) => {
    const id = Date.now() + Math.random()
    setToasts((t) => [...t, { id, text, href, restore, undo }])
    if (restore) setTrashTick((n) => n + 1)
    // One with a button stays long enough to reach it.
    setTimeout(() => setToasts((t) => t.filter((x) => x.id !== id)), restore || undo ? 30000 : 8000)
  }
  const restoreAll = async (ids: string[], href: string) => {
    setToasts((l) => l.filter((x) => !x.restore?.some((id) => ids.includes(id))))
    let done = 0
    let failed = ''
    for (const id of ids) {
      try {
        await api.trashRestore(id)
        done++
      } catch (e) {
        failed = (e as Error).message
      }
    }
    toast(failed || (done === 1 ? 'Restored.' : `Restored ${done} documents.`), href)
    setTrashTick((n) => n + 1)
  }

  // undoMark takes the mark away that a standing order set (spec 6.8).
  const undoMark = async (path: string) => {
    setToasts((l) => l.filter((x) => x.undo !== path))
    setNotices((l) => l.filter((x) => x.kind !== 'marked' || x.path !== path))
    try {
      await api.implement(path, false)
      toast('No longer marked as implemented. Its ticket does not mark it again.')
    } catch (e) {
      toast((e as Error).message)
    }
  }

  const trash = useTrash(scope, trashTick, !!scope && !inFolder && !status?.setup && status !== null).items?.length ?? 0
  const wide = useWide()
  // The tree over the page, on a narrow window.
  const [over, setOver] = useState(false)
  useEffect(() => setOver(false), [docKey, route.view, wide])

  const loadStatus = useCallback(async () => {
    try {
      setStatus(await api.status())
      setFatal(null)
    } catch (e) {
      if (e instanceof ApiError) setFatal(e)
    }
  }, [])
  const loadList = useCallback(() => {
    const sc = scopeRef.current
    if (!sc) return
    api.blueprints(sc).then(
      (l) => scopeRef.current === sc && setList(l),
      () => {},
    )
  }, [])
  // What the reader's plugins say about the scope's issues (spec 10.5).
  const [issues, setIssues] = useState<IssuesView | undefined>(undefined)
  const loadIssues = useCallback(() => {
    const sc = scopeRef.current
    if (!sc) return
    api.issues(sc).then(
      (v) => scopeRef.current === sc && setIssues(v),
      () => {},
    )
  }, [])
  const loadTeams = useCallback(() => {
    api.teams().then(setTeams, () => {})
    api.joins().then(setJoins, () => {})
    api.summary().then(setSummary, () => {})
    api.unread().then(
      (l) => setUnreadCount(l.length),
      () => {},
    )
  }, [])
  const [update, setUpdate] = useState<UpdateStatus | null>(null)
  const loadUpdate = useCallback(() => void (aloneRef.current || api.update().then(setUpdate, () => {})), [])
  const readRef = useRef(read)
  readRef.current = read
  const loadDoc = useCallback(async () => {
    const { key, path, version } = docRef.current
    if (!path) return
    try {
      const d = await api.doc(path, version)
      if (docRef.current.key !== key) return
      setRead({ key, doc: d })
      setDocErr('')
      // What is on screen is read (Needs you, spec 11.3).
      if (!version && !aloneRef.current && !folderRef.current) api.markRead(path).catch(() => {})
    } catch (e) {
      if (docRef.current.key !== key) return
      // Its file moved, for one because the plan was marked by itself: go
      // where the document is now, in the same view.
      const last = readRef.current
      if (last?.key === key && last.doc.kalka_id && !version && !aloneRef.current && !folderRef.current) {
        const now = await api.blueprints().then((l) => l.find((b) => b.kalka_id === last.doc.kalka_id), () => undefined)
        if (docRef.current.key !== key) return
        // An address written by hand may have its slashes as they are.
        const from = [encodeURIComponent(path), path].find((x) => location.hash.includes(x))
        if (now && now.rel !== path && from) return location.replace(location.hash.replace(from, encodeURIComponent(now.rel)))
      }
      setDocErr((e as Error).message)
    }
  }, [])
  // The state of the open project folder: its name, or why it cannot be read.
  const loadFolder = useCallback(() => {
    const id = folderRef.current
    api.projects().then(setFolders, () => {})
    if (!id) return
    api.projectStatus(id).then(
      (st) => folderRef.current === id && setOpened({ id, project: st.project }),
      (e) => folderRef.current === id && e instanceof ApiError && setOpened({ id, err: e }),
    )
  }, [])

  useEffect(() => {
    loadStatus()
  }, [loadStatus])

  const ready = status !== null && !status.setup
  // The route's scope is remembered; opening a document switches to the
  // document's scope (spec 11.1).
  useEffect(() => {
    if (routeScope && !aloneRef.current) {
      rememberScope(routeScope)
      setRemembered(routeScope)
    }
  }, [routeScope])
  useEffect(() => {
    if (doc && !doc.domain?.viewing && doc.scope && !inProject(doc)) {
      rememberScope(doc.scope)
      setRemembered(doc.scope)
    }
  }, [doc])
  useEffect(() => {
    if (ready && !alone) loadTeams()
    if (ready) loadUpdate()
  }, [ready, alone, teamTick, loadTeams, loadUpdate])
  useEffect(() => {
    if (ready && !alone) loadFolder()
  }, [ready, alone, folder, loadFolder])
  // A folder that is gone is looked for until it is back.
  const gone = here?.err?.kind === 'project-gone'
  useEffect(() => {
    if (!gone) return
    const t = setInterval(loadFolder, 5000)
    return () => clearInterval(t)
  }, [gone, loadFolder])
  // One that was forgotten is not what kalka starts with.
  const unknown = here?.err?.kind === 'project-unknown'
  useEffect(() => {
    if (!unknown || routeScope) return
    rememberScope(PERSONAL)
    setRemembered('')
  }, [unknown, routeScope])
  useEffect(() => {
    setList(null)
    setIssues(undefined)
    if (ready) {
      loadList()
      loadIssues()
    }
  }, [ready, scope, away, loadList, loadIssues])
  useEffect(() => {
    if (!ready) return
    const about = (type: string, data: unknown) => {
      const p = (data as { path?: string } | undefined)?.path
      if (type === 'folder') loadList()
      if (type === 'folder' || type === 'issues') loadIssues()
      if (type === 'folder' || !p || p === docRef.current.path) loadDoc()
    }
    const stop = events(
      (type, data) => {
        switch (type) {
          case 'project': {
            // What happened in an open project folder (spec 14.1).
            const e = data as { id: string; type: string; data?: unknown }
            if (e.id !== folderRef.current) break
            if (e.type === 'gone') loadFolder()
            else if (e.type === 'folder' || e.type === 'refs' || e.type === 'issues') about(e.type, e.data)
            break
          }
          case 'update':
            setUpdate(data as UpdateStatus)
            break
          case 'trash':
            setTrashTick((n) => n + 1)
            break
          case 'folder':
            loadStatus()
            setTrashTick((n) => n + 1)
            if (!folderRef.current) about(type, data)
            api.unread().then(
              (l) => setUnreadCount(l.length),
              () => {},
            )
            break
          case 'status':
            loadStatus()
            setTeamTick((n) => n + 1)
            break
          case 'settings':
            loadStatus()
            setTeamTick((n) => n + 1)
            break
          case 'plugins':
            // A plugin's settings changed: Settings reloads its list.
            setTeamTick((n) => n + 1)
            break
          case 'notice': {
            const n = data as Notice
            if (!n) break
            setNotices((l) => [{ ...n, at: new Date().toISOString() }, ...l].slice(0, 10))
            if (!notifyNotice(n)) toast(n.message, noticeHref(n), n.kind === 'trashed' && n.trash?.length ? n.trash : undefined, n.kind === 'marked' ? n.path : undefined)
            break
          }
          case 'teams':
          case 'waiting':
            setTeamTick((n) => n + 1)
            break
          case 'issues':
          case 'refs':
            // A plugin answered about issues or references; with no path, its
            // settings changed and everything is asked again.
            if (!folderRef.current) about(type, data)
            break
        }
      },
      (open) => {
        setLive(open)
        // A restarted daemon has a new token: find out, so the page can
        // say how to get back in instead of going quiet.
        if (!open) loadStatus()
        if (open) {
          loadStatus()
          loadUpdate()
          if (!aloneRef.current) loadFolder()
          loadList()
          loadDoc()
        }
      },
    )
    return stop
  }, [ready, loadList, loadDoc, loadStatus, loadIssues, loadFolder])

  useEffect(() => {
    setDocErr('')
    if (ready && docKey) loadDoc()
  }, [docKey, ready, away, loadDoc])

  // Where Settings goes back to: the address before it, a chosen step too.
  const before = useRef('#/needs')
  useEffect(() => {
    if (route.view !== 'settings') before.current = location.hash || '#/needs'
  }, [route])
  useEffect(() => {
    const on = (e: HashChangeEvent) => {
      const from = openedFrom(e.oldURL, location.hash)
      if (from) before.current = from
    }
    window.addEventListener('hashchange', on)
    return () => window.removeEventListener('hashchange', on)
  }, [])

  useEffect(() => {
    const view: Record<string, string> = {
      team: 'Team',
      trash: 'Trash',
      settings: 'Settings',
      join: 'Join a team',
    }
    const what = doc && inDoc ? doc.title : (view[route.view] ?? '')
    document.title = what ? `${what} · kalka` : 'kalka'
  }, [route.view, inDoc, doc])

  if (fatal && (!status || fatal.kind === 'token')) {
    return (
      <div className="page narrow">
        <div className="brand-big">kalka</div>
        {fatal.kind === 'token' ? (
          <>
            <h1>{inDesktopWindow() ? 'kalka restarted' : 'Open kalka from its link'}</h1>
            {inDesktopWindow() ? (
              <p>Close this window and open kalka again from its icon.</p>
            ) : (
              <p>
                This page needs the one-time link that kalka opens when it starts. Run <code>kalka open</code> in a terminal, or open kalka from its icon.
              </p>
            )}
          </>
        ) : (
          <>
            <h1>kalka is not reachable</h1>
            <p>{fatal.message}</p>
          </>
        )}
      </div>
    )
  }
  if (!status) return <div className="page muted">Loading…</div>
  if (status.setup) return status.key_gone ? <KeyGone status={status} /> : <Setup status={status} />

  const shared = scope !== '' && scope !== PERSONAL && !inFolder
  // Two pages take the whole window; every other one has the tree beside it.
  const whole = !alone && (route.view === 'settings' || route.view === 'join')
  // What has no page here leads to the start pane.
  const page = route.view === 'team' && shared ? 'team' : route.view === 'trash' && scope && !inFolder ? 'trash' : undefined
  const start = !whole && !inDoc && !page
  // On a narrow window the tree is a page of its own, or over one.
  const bar = inDoc || (!wide && !!page)
  const folderName = project?.name ?? folders.find((f) => f.id === folder)?.name ?? 'Project folder'
  const where = inFolder ? folderName : scopeLabel(scope, teams ?? [])
  const needs = (summary?.waiting.total ?? 0) + unreadCount
  const tree: TreeProps = {
    scope,
    where,
    list: away ? null : list,
    team,
    open: inDoc ? (doc?.rel ?? docPath) : undefined,
    view: inDoc ? (route.view as DocView) : undefined,
    page,
    trash,
    issues,
    reloadKey: teamTick,
    undated: !!project?.source,
    self: status.email,
    reload: loadList,
  }

  return (
    <>
      <div className={'bars' + (bar ? ' in-doc' : '')}>
        <header className="top">
          {alone ? (
            <ProjectBar project={alone} />
          ) : (
            <Switcher teams={teams ?? []} joins={joins} scope={scope} where={where} folders={folders} onFolders={loadFolder} onCreated={loadTeams} />
          )}
          {!alone && needs > 0 && (
            <a href="#/needs" className="needs-link">
              <span className="needs-word">Needs you </span>
              <span className="count">{needs}</span>
            </a>
          )}
          <span className="grow" />
          {!alone && <SyncChip summary={summary} server={status.rendezvous} teams={teams ?? []} onChange={loadTeams} />}
          {!alone && (
            <a href="#/settings" className={'settings-link' + (route.view === 'settings' ? ' active' : '')} aria-current={route.view === 'settings' ? 'page' : undefined}>
              Settings
            </a>
          )}
          {viewer && <About {...viewer} />}
        </header>
        {inDoc && doc && <DocBar doc={doc} view={route.view as DocView} traceIndex={route.view === 'trace' ? route.index : 0} reload={loadDoc} onDocuments={wide ? undefined : () => setOver(true)} />}
        {bar && !(inDoc && doc) && (
          <nav className="docbar" aria-label="Page">
            {!wide && <DocumentsButton onClick={() => setOver(true)} />}
          </nav>
        )}
      </div>

      {update?.state === 'installing' && <Updating latest={update.latest} />}
      <div className="banners" role="status" aria-live="polite">
        {update && <UpdateBanner u={update} />}
        {project && (
          <ProjectNote source={project.source} samples={project.samples} viewer={viewer} />
        )}
        {!alone && status.folder_away && <FolderBanner status={status} reload={loadStatus} />}
        {!alone && status.copies_error && <div className="banner warn">kalka cannot keep copies of your texts: {status.copies_error}</div>}
        {ofTeams && status.notice && <div className="banner notice">{status.notice}</div>}
        {ofTeams && status.paused && (
          <div className="banner warn">
            Sync is paused: kalka is offline and nothing reaches your teammates until you resume. Your own work is kept and sent then.{' '}
            <button type="button" className="link" {...act('sync.pause')} onClick={() => api.setPaused(false).then(loadStatus, (e: Error) => toast(e.message))}>
              Resume sync
            </button>
          </div>
        )}
        {ofTeams && !status.online && !status.paused && (
          <div className="banner danger">
            Cannot reach your team's kalka server. Nothing is sent or received until it is back; kalka keeps trying.
            {status.error && (
              <details className="small">
                <summary>Details</summary>
                {status.error}
              </details>
            )}
          </div>
        )}
        {ofTeams && notifyPerm === 'default' && !notifyAsked && (
          <div className="banner notice">
            Turn on desktop notifications so you hear of comments and team changes while this tab is in the background.{' '}
            <button type="button" className="link" onClick={() => requestPermission().then(setNotifyPerm)}>
              Turn on
            </button>{' '}
            ·{' '}
            <button
              type="button"
              className="link"
              onClick={() => {
                setNotifyAsked(true)
                try {
                  localStorage.setItem('kalka.notify-dismissed', '1')
                } catch {
                  /* private window */
                }
              }}
            >
              Not now
            </button>
          </div>
        )}
        {!live && (
          <div className="banner danger">
            Lost the connection to kalka. Live updates resume when it is back
            {inDesktopWindow() ? '; if it does not come back, open kalka again from its icon.' : '.'}
          </div>
        )}
        {inDoc && doc?.mismatch && !doc.duplicate && <div className="banner warn">Not shared: {doc.mismatch.replace(/^not shared: /, '')}.</div>}
        {inDoc && doc?.duplicate && (
          <div className="banner warn">Another file in the folder has the same kalka_id. Publishing is refused until one is removed.</div>
        )}
        {inDoc && doc && !inFolder && blocking(doc).length > 0 && (
          <div className="banner warn">
            This blueprint has format errors and cannot be published:
            <ul>
              {blocking(doc).map((p, i) => (
                <li key={i}>
                  {p.line ? `line ${p.line}: ` : ''}
                  {p.message}
                </li>
              ))}
            </ul>
          </div>
        )}
      </div>

      <main className={whole ? undefined : 'scope-layout' + (bar ? ' in-doc' : '')}>
        {route.view === 'settings' && whole && <SettingsPage tick={teamTick} status={status} section={route.section} back={before.current} update={update} />}
        {route.view === 'join' && whole && (
          <JoinScreen
            token={route.token}
            status={status}
            reloadKey={teamTick}
            onResume={() => api.setPaused(false).then(loadStatus, (e: Error) => toast(e.message))}
          />
        )}
        {!whole && wide && <TreeBeside key={scope} {...tree} />}
        {!whole && (
          <div className="scope-main">
            {inDoc && !here?.err && (
              <>
                {docErr && (
                  <div className="page">
                    <div className="error-box">{docErr}</div>
                  </div>
                )}
                {route.view === 'doc' && doc && (
                  <Review
                    doc={doc}
                    activity={project?.source ? undefined : list?.find((b) => b.rel === doc.rel)}
                    reload={loadDoc}
                    onSeed={inFolder ? undefined : (e) => setSeedFor({ from: e })}
                    onPublish={inFolder ? undefined : () => setPublishing(true)}
                  />
                )}
                {route.view === 'graph' && doc && <GraphPage doc={doc} />}
                {route.view === 'trace' && doc && <TracePage doc={doc} index={route.index} nodeId={route.node} reload={loadDoc} />}
                {route.view === 'walkthrough' && doc && <WalkthroughPage doc={doc} index={route.index} stop={route.stop} reload={loadDoc} />}
              </>
            )}
            {page === 'team' && !team?.gone && <TeamPage self={status.email} team={scope} reloadKey={teamTick} list={list ?? []} />}
            {page === 'trash' && <TrashPage scope={scope} where={where} self={status.email} tick={trashTick} />}
            {(start || (inDoc && here?.err) || (page === 'team' && team?.gone)) && (
              <Start>
                {here?.err && <GoneFolder err={here.err} folder={folders.find((f) => f.id === folder)} onForgotten={() => (location.hash = scopeHref(PERSONAL))} />}
                {team?.gone && <GoneTeam t={team} />}
                {away && !team?.gone && !here?.err && <p className="empty">Your documents are shown again when the folder is back.</p>}
                {alone
                  ? list &&
                    !here?.err && (
                      <Quiet>
                        <Begin scope={scope} empty={list.length === 0} status={status} />
                      </Quiet>
                    )
                  : !(inDoc && here?.err) && (
                      <Needs
                        reloadKey={teamTick}
                        trashTick={trashTick}
                        notices={notices}
                        onUndo={undoMark}
          onRestore={restoreAll}
                        idle={list && !away && <Begin scope={scope} empty={list.length === 0} status={status} team={team} />}
                      />
                    )}
              </Start>
            )}
          </div>
        )}
        {/* What needs you first, then the tree. */}
        {start && !wide && !away && <Tree key={scope} {...tree} />}
        {over && !wide && <TreeOver key={scope} {...tree} onClose={() => setOver(false)} />}
      </main>

      {publishing && doc && (
        <PublishDialog
          doc={doc}
          onClose={() => setPublishing(false)}
          onDone={() => {
            loadDoc()
            loadList()
          }}
        />
      )}
      {seedFor && doc && (
        <SeedDialog
          doc={doc}
          from={seedFor.from}
          onClose={() => setSeedFor(null)}
          onDone={() => {
            loadDoc()
            loadList()
          }}
        />
      )}
      <div className="toasts" aria-live="polite">
        {shownToasts.map((t) =>
          t.restore ? (
            <div className="toast with-button" key={t.id}>
              <a href={t.href} onClick={() => setToasts((l) => l.filter((x) => x.id !== t.id))}>
                {t.text}
              </a>
              <button type="button" {...act('trash.restore')} onClick={() => restoreAll(t.restore!, t.href)}>
                Restore
              </button>
            </div>
          ) : t.undo ? (
            <div className="toast with-button" key={t.id}>
              <a href={t.href} onClick={() => setToasts((l) => l.filter((x) => x.id !== t.id))}>
                {t.text}
              </a>
              <button type="button" {...act('doc.implemented')} onClick={() => undoMark(t.undo!)}>
                Undo
              </button>
            </div>
          ) : t.href ? (
            <a className="toast" key={t.id} href={t.href} onClick={() => setToasts((l) => l.filter((x) => x.id !== t.id))}>
              {t.text}
            </a>
          ) : (
            <div className="toast" key={t.id}>
              {t.text}
            </div>
          ),
        )}
      </div>
    </>
  )
}
