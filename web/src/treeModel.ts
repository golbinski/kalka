// The tree (spec 11.1): every document of a scope in one place. This is its
// pure part: which rows there are, what each says, how they are sorted,
// grouped, filtered and closed.
import type { BlueprintInfo, DomainRow, IssuesView, SeedRow, WaitingItem } from './api'
import { groupRows, levels, NO_GROUPS, type GroupChoice } from './groups'
import { keyOf, lastTrace } from './place'
import { SECTION_LABEL, sectionOfRow, type Section } from './section'
import { docHref, folderID, plural, traceHref } from './util'

export type SortBy = 'title' | 'activity'

/** TreeDoc is a document as its row shows it. */
export interface TreeDoc {
  info: BlueprintInfo
  section: Section
  /** Comments not seen yet, or something that waits for you. */
  needs: boolean
  /** What is wrong with the file, a sentence each. */
  faults: string[]
  seed?: SeedRow
  domain?: DomainRow
}

/** TreeNode is a row with what lies under it: a part, a group or a
 * document. The key says what a closed row is remembered by. */
export interface TreeNode {
  key: string
  label: string
  doc?: TreeDoc
  /** Of a group by issue: its page in the tracker. */
  url?: string
  under: TreeNode[]
}

export interface TreeInput {
  scope: string
  list: BlueprintInfo[]
  seeds?: SeedRow[]
  domains?: DomainRow[]
  waiting?: WaitingItem[]
  /** Files that lie in the team's folder and are not shared, with the reason. */
  notShared?: { rel: string; reason: string }[]
  /** The open document, listed also when it is archived. */
  open?: string
  archived?: boolean
  sort?: SortBy
  group?: GroupChoice
  issues?: IssuesView
}

function faultsOf(b: BlueprintInfo, reason?: string): string[] {
  const out: string[] = []
  if (b.parse_error) out.push(b.parse_error)
  if (b.errors > 0) out.push(plural(b.errors, 'error'))
  if (b.duplicate) out.push('same kalka_id as another file')
  if (reason) out.push('Not shared: ' + reason.replace(/^not shared: /, ''))
  return out
}

/** built: marked as implemented; an archived plan is only archived. */
const built = (b: BlueprintInfo) => !!b.implemented && !b.archived

/** IMPLEMENTED is the part of the plans that are built, closed at first. */
export const IMPLEMENTED = 'part:implemented'

const nodeKey = (b: BlueprintInfo) => (b.kalka_id && !b.duplicate ? b.kalka_id.toLowerCase() : b.rel)
export const titleOf = (b: BlueprintInfo) => b.title || b.rel
const when = (b: BlueprintInfo) => b.activity ?? b.modified

/** nest puts each row below the one parent names, and keeps the order. A
 * row whose parent is not listed, or that leads back to itself, is at the
 * top. */
function nest(docs: TreeDoc[], parent: (d: TreeDoc) => TreeDoc | undefined): TreeNode[] {
  const nodes = new Map(docs.map((d) => [d, docNode(d)]))
  const top: TreeNode[] = []
  for (const d of docs) {
    const seen = new Set([d])
    let up = parent(d)
    for (let p = up; p; p = parent(p)) {
      if (seen.has(p)) {
        up = undefined
        break
      }
      seen.add(p)
    }
    ;((up && nodes.get(up)?.under) ?? top).push(nodes.get(d)!)
  }
  return top
}
const docNode = (d: TreeDoc): TreeNode => ({ key: nodeKey(d.info), label: titleOf(d.info), doc: d, under: [] })

/** treeOf is the whole tree: Blueprints, Implemented, Seeds and Domains, without the
 * parts that are empty. */
export function treeOf(x: TreeInput): TreeNode[] {
  const waits = new Set((x.waiting ?? []).flatMap((w) => (w.path ? [w.path] : [])))
  const reasons = new Map((x.notShared ?? []).map((n) => [n.rel, n.reason]))
  const seeds = new Map((x.seeds ?? []).map((s) => [s.rel, s]))
  const domains = new Map((x.domains ?? []).map((d) => [d.rel, d]))
  const by = x.sort === 'activity' ? (a: TreeDoc, b: TreeDoc) => when(b.info).localeCompare(when(a.info)) : () => 0
  const docs = x.list
    .filter((b) => x.archived || !b.archived || b.rel === x.open)
    .map(
      (b): TreeDoc => ({
        info: b,
        section: sectionOfRow(b, x.scope),
        needs: (b.new ?? 0) > 0 || waits.has(b.path),
        faults: faultsOf(b, reasons.get(b.rel)),
        seed: seeds.get(b.rel),
        domain: domains.get(b.rel),
      }),
    )
    .sort((a, b) => by(a, b) || titleOf(a.info).localeCompare(titleOf(b.info), undefined, { numeric: true, sensitivity: 'base' }) || a.info.rel.localeCompare(b.info.rel))
  const of = (s: Section) => docs.filter((d) => d.section === s)
  const domainDocs = of('domains')
  const blueprints = of('list')
  const done = blueprints.filter((d) => built(d.info)).sort((a, b) => b.info.implemented!.localeCompare(a.info.implemented!))
  const part = (s: Section, under: TreeNode[]): TreeNode => ({ key: 'part:' + s, label: SECTION_LABEL[s], under })
  return [
    part('list', plans(blueprints.filter((d) => !built(d.info)), x, domainDocs)),
    { key: IMPLEMENTED, label: 'Implemented', under: done.map(docNode) },
    part('seeds', of('seeds').map(docNode)),
    part('domains', domainTree(domainDocs)),
  ].filter((p) => p.under.length > 0)
}

function plans(docs: TreeDoc[], x: TreeInput, domains: TreeDoc[]): TreeNode[] {
  const choice = x.group ?? NO_GROUPS
  const byID = new Map(docs.flatMap((d) => (d.info.kalka_id && !d.info.duplicate ? [[d.info.kalka_id.toLowerCase(), d] as const] : [])))
  // An approval state differs along a branch, so it makes flat lists; what
  // a tracker says groups the rows at the top, with their branches.
  const rows = choice.by === 'approval' ? docs.map(docNode) : nest(docs, (d) => (d.info.parent ? byID.get(d.info.parent.toLowerCase()) : undefined))
  if (choice.by === 'none') return rows
  if (choice.by === 'domain') return byDomain(rows, domains)
  const issues = x.issues?.issues ?? {}
  const label = levels(issues)[choice.level - 1]?.label
  const groups = groupRows(rows.map((node) => ({ node, issue: node.doc!.info.issue, approval: node.doc!.info.approval })), choice, issues, label)
  return groups.map((g) => ({ key: 'group:' + g.key, label: g.label, url: g.url, under: g.rows.map((r) => r.node) }))
}

/** domainNamed finds a domain by the name a document gives it. Outside a
 * team a domain names none, and answers for any. */
function domainNamed(rows: DomainRow[], name: string): DomainRow | undefined {
  return rows.find((d) => name === (d.team ? d.team + '/' : '') + d.domain) ?? rows.find((d) => !d.team && name.slice(name.indexOf('/') + 1) === d.domain)
}

function domainTree(docs: TreeDoc[]): TreeNode[] {
  const rows = docs.flatMap((d) => d.domain ?? [])
  const up = (d: TreeDoc) => (d.domain?.extends ? domainNamed(rows, d.domain.extends) : undefined)
  return nest(docs, (d) => {
    const p = up(d)
    return p && docs.find((x) => x.domain === p)
  })
}

/** byDomain puts the plans at the top, with those below them, under the
 * domain they name first: the domains in the order of the tree, then those
 * that are not here by name, then the plans that name none. */
function byDomain(rows: TreeNode[], domains: TreeDoc[]): TreeNode[] {
  const held = domains.flatMap((d) => d.domain ?? [])
  const under = new Map<string, TreeNode[]>()
  for (const r of rows) {
    const name = r.doc!.info.domains?.[0] ?? ''
    const key = (name && domainNamed(held, name)?.rel) || name
    under.set(key, [...(under.get(key) ?? []), r])
  }
  const group = (key: string, label: string): TreeNode[] => {
    const l = under.get(key)
    under.delete(key)
    return l ? [{ key: 'group:domain:' + key, label, under: l }] : []
  }
  const inOrder = (nodes: TreeNode[]): TreeNode[] => nodes.flatMap((n) => [...group(n.doc!.info.rel, n.label), ...inOrder(n.under)])
  const known = inOrder(domainTree(domains))
  const without = group('', 'No domain')
  return [...known, ...[...under.keys()].sort().flatMap((name) => group(name, name)), ...without]
}

/** severalDomains: the plans of a scope lead to more than one domain at the
 * top, as when a folder holds the plans of several projects. */
export function severalDomains(list: BlueprintInfo[], domains: DomainRow[]): boolean {
  const top = (name: string): string => {
    const seen = new Set<DomainRow>()
    for (;;) {
      const d = domainNamed(domains, name)
      if (!d) return name
      if (!d.extends || seen.has(d)) return d.rel
      seen.add(d)
      name = d.extends
    }
  }
  return new Set(list.filter((b) => !b.archived && !built(b) && !b.domain && !b.seed).flatMap((b) => (b.domains ?? []).map(top))).size > 1
}

/** matching keeps the rows a filter names, by title, file, issue or owner,
 * and the rows above them. */
export function matching(nodes: TreeNode[], text: string): TreeNode[] {
  const words = text.toLowerCase().split(/\s+/).filter(Boolean)
  if (words.length === 0) return nodes
  const hit = (d: TreeDoc) => {
    const s = [titleOf(d.info), d.info.rel, d.info.issue ?? '', d.info.owner ?? ''].join('\n').toLowerCase()
    return words.every((w) => s.includes(w))
  }
  const keep = (n: TreeNode): TreeNode[] => {
    const under = n.under.flatMap(keep)
    return under.length > 0 || (n.doc && hit(n.doc)) ? [{ ...n, under }] : []
  }
  return nodes.flatMap(keep)
}

/** TreeRow is a row as it is drawn: how deep, whether it can be closed and
 * is, and what it says of itself or of what it hides. */
export interface TreeRow {
  node: TreeNode
  depth: number
  /** undefined where nothing lies under it. */
  open?: boolean
  needs: boolean
  /** The key of the row above it. */
  above?: string
}

const anyNeeds = (n: TreeNode): boolean => !!n.doc?.needs || n.under.some(anyNeeds)

/** rowsOf are the rows in reading order, without those a closed one hides. */
export function rowsOf(nodes: TreeNode[], closed: ReadonlySet<string>, depth = 0, above?: string): TreeRow[] {
  return nodes.flatMap((node) => {
    const open = node.under.length === 0 ? undefined : !closed.has(node.key)
    const row = { node, depth, open, above, needs: open === false ? anyNeeds(node) : !!node.doc?.needs }
    return [row, ...(open ? rowsOf(node.under, closed, depth + 1, node.key) : [])]
  })
}

/** pathTo are the keys of the rows above a document. */
export function pathTo(nodes: TreeNode[], rel: string): string[] | null {
  for (const n of nodes) {
    if (n.doc?.info.rel === rel) return []
    const below = pathTo(n.under, rel)
    if (below) return [n.key, ...below]
  }
  return null
}

// What is remembered for each scope.
type Store = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>
const closedKey = (scope: string) => 'kalka.tree-closed.' + scope
const sortKey = (scope: string) => 'kalka.tree-sort.' + scope

// Implemented is closed until the person opens it, so being open is what is
// kept of it.
const OPENED = 'open:' + IMPLEMENTED

export function loadClosed(scope: string, storage?: Store): Set<string> {
  try {
    const v: unknown = JSON.parse((storage ?? globalThis.localStorage).getItem(closedKey(scope)) ?? '[]')
    const keys = new Set<string>(Array.isArray(v) ? v.filter((k) => typeof k === 'string') : [])
    if (!keys.delete(OPENED)) keys.add(IMPLEMENTED)
    return keys
  } catch {
    return new Set([IMPLEMENTED])
  }
}

export function saveClosed(scope: string, closed: ReadonlySet<string>, storage?: Store) {
  const keys = [...closed].filter((k) => k !== IMPLEMENTED)
  if (!closed.has(IMPLEMENTED)) keys.push(OPENED)
  keep(closedKey(scope), keys.length > 0 ? JSON.stringify(keys) : '', storage)
}

export function loadSort(scope: string, storage?: Store): SortBy {
  try {
    return (storage ?? globalThis.localStorage).getItem(sortKey(scope)) === 'activity' ? 'activity' : 'title'
  } catch {
    return 'title'
  }
}

export function saveSort(scope: string, by: SortBy, storage?: Store) {
  keep(sortKey(scope), by === 'title' ? '' : by, storage)
}

function keep(key: string, value: string, storage?: Store) {
  try {
    const st = storage ?? globalThis.localStorage
    if (value) st.setItem(key, value)
    else st.removeItem(key)
  } catch {
    // Not remembered; it still holds on this page.
  }
}

const HIDDEN = 'kalka.tree-hidden'

/** loadHidden: the person hid the tree, on every page. */
export function loadHidden(storage?: Store): boolean {
  try {
    return (storage ?? globalThis.localStorage).getItem(HIDDEN) === '1'
  } catch {
    return false
  }
}

export function saveHidden(hidden: boolean, storage?: Store) {
  keep(HIDDEN, hidden ? '1' : '', storage)
}

/** NARROW is the window width below which the tree has no place beside the
 * page; the desktop window opens at 1200, where it has. */
export const NARROW = 1000

/** The views a document opens in. */
export type DocView = 'doc' | 'trace' | 'graph' | 'walkthrough'

/** rowHref opens a document of a scope in the same view where it has one:
 * from a trace, the trace it was left in when it has any, else its document; from
 * the document, its graph or a walkthrough, its document. */
export function rowHref(scope: string, b: { rel: string; traces?: number }, view: DocView | '' = ''): string {
  if (view === 'trace' && (b.traces ?? 0) > 0) return traceHref(b.rel, lastTrace(keyOf(b.rel), b.traces ?? 0), folderID(scope))
  return docHref(b.rel, undefined, folderID(scope))
}
