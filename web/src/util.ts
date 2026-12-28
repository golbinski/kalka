import { useEffect, useState } from 'react'

const fmt = new Intl.DateTimeFormat(undefined, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })

// localTime shows an entry timestamp in local time; the file keeps UTC.
export function localTime(utc: string): string {
  const d = new Date(utc)
  return isNaN(d.getTime()) ? utc : fmt.format(d)
}

/** The views of one scope (spec 11.1): list is its start pane. */
export type ScopedView = 'list' | 'team' | 'trash'
const scopedViews: ScopedView[] = ['team', 'trash']

/** Where an open document lies: the id of its project folder, else in
 * Personal or a team (spec 14.1). */
interface Placed {
  place?: string
}

/** folderScope is the scope of a project folder that the app opened. No
 * team's name holds a slash. */
export const folderScope = (id: string) => 'p/' + id

/** folderID is the id of the project folder a scope names, or ''. */
export const folderID = (scope: string) => (scope.startsWith('p/') ? scope.slice(2) : '')

// The place of the open document. Its links and its requests name the
// folder, so they never reach a document of the same path elsewhere.
let place = ''
export const openPlace = () => place
export function setOpenPlace(id: string) {
  place = id
}
/** root starts an address in a place. */
const root = (at: string) => (at ? '#/p/' + encodeURIComponent(at) + '/' : '#/')

/** The sections of Settings, in the order of its menu (spec 11.1). */
export const settingsSections = ['general', 'sync', 'storage', 'plugins', 'agents'] as const
export type SettingsSection = (typeof settingsSections)[number]
export const settingsHref = (s?: SettingsSection) => '#/settings' + (s ? '/' + s : '')

export type Route =
  /** scope is the route's `#/t/<scope>/`; '' when the route names none. */
  | { view: ScopedView; scope: string }
  | ({ view: 'doc'; path: string; version?: number } & Placed)
  /** The graph canvas: by kalka_id in a scope, or by path for a document with none. */
  | ({ view: 'graph'; scope: string; id?: string; path?: string } & Placed)
  | ({ view: 'trace'; path: string; index: number; node?: string } & Placed)
  /** index counts from 0, the address from 1. */
  | ({ view: 'walkthrough'; path: string; index: number; stop?: string } & Placed)
  /** section is undefined where the address names none. */
  | { view: 'settings'; section?: SettingsSection }
  /** Needs you: every team at once (spec 11.3). */
  | { view: 'needs' }
  | { view: 'join'; token: string }

function decode(s: string): string | null {
  try {
    return decodeURIComponent(s)
  } catch {
    return null
  }
}

export function parseRoute(hash: string): Route {
  const [h, query] = hash.replace(/^#\/?/, '').split('?')
  const q = new URLSearchParams(query ?? '')
  if (h.startsWith('p/')) {
    // #/p/<id>/: a project folder, and below it the same as elsewhere.
    const i = h.indexOf('/', 2)
    const id = decode(i < 0 ? h.slice(2) : h.slice(2, i)) ?? ''
    const r = parseRoute(i < 0 ? '' : h.slice(i + 1) + (query === undefined ? '' : '?' + query))
    if (r.view === 'doc' || r.view === 'graph' || r.view === 'trace' || r.view === 'walkthrough') return { ...r, place: id }
    return { view: 'list', scope: folderScope(id) }
  }
  if (h.startsWith('doc/')) {
    const v = Number(q.get('v'))
    return { view: 'doc', path: decodeURIComponent(h.slice(4)), version: Number.isInteger(v) && v > 0 ? v : undefined }
  }
  if (h.startsWith('graph/')) return { view: 'graph', scope: '', path: decode(h.slice(6)) ?? '' }
  if (h.startsWith('trace/')) {
    const rest = h.slice(6)
    const i = rest.lastIndexOf('/')
    const index = Number(rest.slice(i + 1)) - 1
    return { view: 'trace', path: decodeURIComponent(rest.slice(0, i)), index: Number.isInteger(index) && index >= 0 ? index : 0, node: q.get('node') ?? undefined }
  }
  if (h.startsWith('walkthrough/')) {
    const [path, n, stop] = h.slice(12).split('/')
    const index = Number(n) - 1
    return { view: 'walkthrough', path: decode(path) ?? '', index: Number.isInteger(index) && index >= 0 ? index : 0, stop: (stop && decode(stop)) || undefined }
  }
  if (h.startsWith('t/')) {
    // #/t/<scope>/<view>; a team's old waiting list is Needs you.
    const [raw, view = '', id = ''] = h.slice(2).split('/')
    if (view === 'waiting') return { view: 'needs' }
    const scope = decode(raw) ?? ''
    if (view === 'graph' && id) return { view: 'graph', scope, id: decode(id) ?? '' }
    return { view: (scopedViews as string[]).includes(view) ? (view as ScopedView) : 'list', scope }
  }
  if ((scopedViews as string[]).includes(h)) return { view: h as ScopedView, scope: '' }
  if (h === 'settings') return { view: 'settings' }
  if (h.startsWith('settings/')) return { view: 'settings', section: settingsSections.find((s) => s === h.slice(9)) ?? 'general' }
  if (h === 'needs' || h === 'waiting') return { view: 'needs' }
  if (h === 'join' || h.startsWith('join/')) {
    return { view: 'join', token: decode(h.slice(5)) ?? '' }
  }
  return { view: 'list', scope: '' }
}

/** scopeHref is a view of a scope: a team's key, 'personal' or a project
 * folder's. */
export function scopeHref(scope: string, view: ScopedView = 'list'): string {
  if (folderID(scope)) return root(folderID(scope)) + (view === 'list' ? '' : view)
  return '#/t/' + encodeURIComponent(scope) + '/' + (view === 'list' ? '' : view)
}

// docHref names a document; version names a kept domain version (spec 6.12).
// It lies where the open document does, unless at says where.
export function docHref(rel: string, version?: number, at = place): string {
  return root(at) + 'doc/' + encodeURIComponent(rel) + (version ? '?v=' + version : '')
}

// graphHref is the graph canvas centred on a document: by kalka_id in its
// scope (spec 11.1), or by path when it has no id yet.
export function graphHref(d: { rel: string; kalka_id?: string; scope?: string }): string {
  if (d.kalka_id && d.scope) return root(place) + 't/' + encodeURIComponent(d.scope) + '/graph/' + encodeURIComponent(d.kalka_id)
  return root(place) + 'graph/' + encodeURIComponent(d.rel)
}

// atHref names a place in the document view: an entry, a section or an
// item, scrolled to and flashed.
export function atHref(rel: string, id: string, version?: number): string {
  return docHref(rel, version) + (version ? '&' : '?') + 'at=' + encodeURIComponent(id)
}

// traceHref names trace block `index` (0-based) of a blueprint; the URL
// counts from 1, as the view does.
export function traceHref(rel: string, index: number, at = place): string {
  return root(at) + 'trace/' + encodeURIComponent(rel) + '/' + (index + 1)
}

// walkthroughHref names walkthrough `index` (0-based) of a blueprint, and a
// stop of it; without one it opens at the first.
export function walkthroughHref(rel: string, index: number, stop?: string): string {
  return root(place) + 'walkthrough/' + encodeURIComponent(rel) + '/' + (index + 1) + (stop ? '/' + encodeURIComponent(stop) : '')
}

// moveTo changes the address without a new entry in the browser's history.
export function moveTo(href: string) {
  history.replaceState(null, '', href)
  window.dispatchEvent(new Event('hashchange'))
}

/** openedFrom is the address Settings was opened from, at a change of the
 * address that opened it; '' at any other. Such a change may be told after
 * the page is drawn, when the old address is no longer the last one. */
export function openedFrom(oldURL: string | undefined, now: string): string {
  const old = oldURL ? new URL(oldURL).hash : ''
  return old && parseRoute(now).view === 'settings' && parseRoute(old).view !== 'settings' ? old : ''
}

export function useRoute(): Route {
  const [route, setRoute] = useState(() => parseRoute(location.hash))
  useEffect(() => {
    const on = () => setRoute(parseRoute(location.hash))
    window.addEventListener('hashchange', on)
    return () => window.removeEventListener('hashchange', on)
  }, [])
  return route
}

export function plural(n: number, one: string, many = one + 's'): string {
  return `${n} ${n === 1 ? one : many}`
}

// joinHref is the join screen for what a user pasted, a link or a token;
// the daemon parses it (spec 19.7).
export function joinHref(input: string): string {
  return '#/join/' + encodeURIComponent(input.trim())
}

// setupFromInvite is what the setup form takes from an invite opened
// before setup (spec 11.1): the email, and the rendezvous as the form's
// two choices.
export function setupFromInvite(p: { email: string; rendezvous: string }): { email: string; mode: 'cloud' | 'server'; server: string } {
  if (p.rendezvous === 'peerjs-cloud') return { email: p.email, mode: 'cloud', server: '' }
  return { email: p.email, mode: 'server', server: p.rendezvous }
}

// warningOf is the warning a result carries: a removal or reassignment
// signed while no other member could be reached (spec 19.5).
export function warningOf(r: unknown): string {
  return r && typeof r === 'object' && 'warning' in r && typeof r.warning === 'string' ? r.warning : ''
}

const timeOnly = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit' })

// shortTime is a time of today as 11:02, any other as localTime does.
export function shortTime(utc: string, now = new Date()): string {
  const d = new Date(utc)
  if (isNaN(d.getTime())) return utc
  return d.toDateString() === now.toDateString() ? timeOnly.format(d) : fmt.format(d)
}

/** ago is a time as how long ago it was, for lists: "just now",
 * "12 min ago", "3 h ago", "yesterday", "4 days ago", then the date. */
export function ago(utc?: string, now = Date.now()): string {
  if (!utc) return '—'
  const t = new Date(utc).getTime()
  if (isNaN(t)) return '—'
  const min = Math.floor((now - t) / 60_000)
  if (min < 1) return 'just now'
  if (min < 60) return `${min} min ago`
  const h = Math.floor(min / 60)
  if (h < 24) return `${h} h ago`
  const d = Math.floor(h / 24)
  if (d === 1) return 'yesterday'
  if (d < 7) return `${d} days ago`
  return new Date(t).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: new Date(t).getFullYear() === new Date(now).getFullYear() ? undefined : 'numeric' })
}

/** scrollWithin scrolls box, and nothing around it, until el is in sight;
 * of one taller than the box, its top. */
export function scrollWithin(box: HTMLElement, el: HTMLElement): void {
  const [b, e] = [box.getBoundingClientRect(), el.getBoundingClientRect()]
  const [above, below] = [e.top - b.top - 8, e.bottom - b.bottom + 8]
  if (above < 0) box.scrollTop += above
  else if (below > 0) box.scrollTop += Math.min(above, below)
}
