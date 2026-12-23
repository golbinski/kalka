// The graph canvas (spec 6.18, 11.1): the lens around the open document,
// drawn. Read-only and computed: the graph is kalka graph's, the places of
// the cards and the lines are graphLayout's, and only what is open is kept,
// in the page's storage, per focus. Everything in order is drawn quietly;
// what needs a person stands out, and a list names it.
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { invElementId } from './Aids'
import { api, type Doc, type Graph, type GraphNode, type GoalState, type IssueView, type OpenItem, type Trace } from './api'
import { ApprovalBadge } from './approval'
import { STATUS_LABEL } from './groups'
import { StateBadge } from './Goals'
import {
  arrowHead,
  cardItems,
  connections,
  emptyExpansion,
  goalsLeadingTo,
  linkWires,
  looseSteps,
  MORE_LIMIT,
  placeCards,
  placeLabels,
  stepTree,
  structureWires,
  under,
  wirePath,
  type Box,
  type Expansion,
  type Wire,
} from './graphLayout'
import { Icon, type IconName } from './icons'
import { badgeText } from './Trace'
import { groupDivs } from './traceLayout'
import { atHref, docHref, graphHref, localTime, plural, traceHref } from './util'

const STORE = 'kalka.graph.'

/** loadExpansion is what was open last time on this focus; the default
 * opens the focus to its items. A storage failure gives the default. */
export function loadExpansion(focus: string, storage?: Storage): Expansion {
  try {
    const raw = (storage ?? globalThis.localStorage).getItem(STORE + focus)
    if (raw) {
      const v = JSON.parse(raw) as Partial<Expansion>
      return { ...emptyExpansion(), ...v }
    }
  } catch {
    /* the default */
  }
  return { ...emptyExpansion(), cards: [focus] }
}

export function saveExpansion(focus: string, e: Expansion, storage?: Storage): void {
  try {
    ;(storage ?? globalThis.localStorage).setItem(STORE + focus, JSON.stringify(e))
  } catch {
    /* not kept: the default next time */
  }
}

const toggle = (xs: string[], x: string) => (xs.includes(x) ? xs.filter((y) => y !== x) : [...xs, x])

/** stepTrace is enough of a trace for badgeText to word a step's divergence. */
function stepTrace(g: Graph, n: GraphNode): Trace {
  const nodes = g.nodes.filter((s) => s.card === n.card && s.kind === 'step' && s.trace === n.trace).map((s) => ({ id: s.item, lane: s.lane }))
  return { lanes: n.lanes ?? [], nodes } as unknown as Trace
}

const MARKER_WORDS: Record<string, string> = {
  unguarded: 'no trace step guards it',
  deviation: 'a deviation',
  'block-errors': 'a block has errors and was not read',
  ambiguous: 'ambiguous: two documents claim this domain version',
  inconsistent: 'inconsistent ancestor versions on two paths',
  'not-here': 'not here',
  archived: 'archived',
}

/** openText is an open item in words. */
export function openText(g: Graph, o: OpenItem): string {
  const n = g.nodes.find((x) => x.id === o.node)
  if (n?.kind === 'step') {
    const d = groupDivs(n.divergences ?? []).find((x) => x.class === o.kind)
    if (d) return `step ${n.item}: ${badgeText(d, stepTrace(g, n))}`
  }
  return o.text
}

/** flagsOf is what is said at an item, in words: loud where it needs a
 * person, quiet where it depends on the reader, as a link not opened does. */
function flagsOf(g: Graph, n: GraphNode): { text: string; loud: boolean }[] {
  const open = new Set(g.open.filter((o) => o.node === n.id).map((o) => o.kind))
  const out = (n.markers ?? []).filter((m) => !m.startsWith('divergence:')).map((m) => ({ text: MARKER_WORDS[m] ?? m, loud: true }))
  for (const d of groupDivs(n.divergences ?? [])) out.push({ text: badgeText(d, stepTrace(g, n)), loud: open.has(d.class) })
  if (open.has('unclaimed')) out.push({ text: 'nothing realizes it yet', loud: true })
  return out
}

const KIND_WORD: Record<GraphNode['kind'], string> = { domain: 'Domain', plan: 'Blueprint', goal: 'Goal', invariant: 'Invariant', term: 'Term', step: 'Step' }

/** itemIcon: a step of the last lane is code, one above it a step. */
function itemIcon(n: GraphNode): IconName {
  if (n.kind === 'step') return n.lanes && n.lanes.length > 0 && n.lanes[n.lanes.length - 1] === n.lane ? 'code' : 'step'
  return n.kind === 'plan' ? 'blueprint' : n.kind
}

/** domainLabel names a domain node, at its version when it has one. */
function domainLabel(n: GraphNode): string {
  return n.version ? `${n.domain}@v${n.version}` : (n.domain ?? '')
}

const issueKey = (n: GraphNode) => (n.issue ?? '').replace(/^[a-z][a-z0-9-]*:/, '')

function cardLabel(n: GraphNode): string {
  if (n.kind === 'domain') return domainLabel(n)
  const key = issueKey(n)
  return key ? `${key} ${n.title ?? ''}` : (n.title ?? '')
}

function cardHref(n: GraphNode): string {
  if (!n.rel) return ''
  return n.kept ? docHref(n.rel, n.version) : docHref(n.rel)
}

/** itemHref opens an item in the document or the trace view. */
function itemHref(card: GraphNode | undefined, n: GraphNode): { href: string; label: string } | null {
  if (!card?.rel) return null
  if (n.kind === 'step' && n.trace) return { href: traceHref(card.rel, n.trace - 1) + '?node=' + encodeURIComponent(n.item ?? ''), label: 'Open in Trace' }
  const at = n.kind === 'goal' ? 'goal-' + n.item : n.kind === 'invariant' ? invElementId(n.item ?? '') : ''
  const version = card.kept ? card.version : undefined
  return { href: at ? atHref(card.rel, at, version) : docHref(card.rel, version), label: 'Open in Document' }
}

/** What a card and its rows need of the page. */
interface Ctx {
  g: Graph
  tree: Map<string, GraphNode[]>
  exp: Expansion
  selected: string
  /** The other ends of the selected node's connections. */
  linked: Set<string>
  onSelect: (id: string) => void
  /** Opens or closes something of card, which stays where it is on screen. */
  onExpand: (e: Expansion, card: string) => void
}

function Row({ c, n, path = [] }: { c: Ctx; n: GraphNode; path?: string[] }) {
  const steps = (c.tree.get(n.id) ?? []).filter((s) => !path.includes(s.id))
  const goal = n.kind === 'goal'
  const open = !goal || c.exp.goals.includes(n.id)
  const all = under(c.tree, n.id).length - 1
  return (
    <>
      <button
        type="button"
        data-node={n.id}
        className={'gitem kind-' + n.kind + (c.selected === n.id ? ' selected' : c.linked.has(n.id) ? ' linked' : '')}
        aria-pressed={c.selected === n.id}
        onClick={() => c.onSelect(n.id)}
      >
        <Icon name={itemIcon(n)} />
        <span className="gitem-text">
          {n.kind === 'term' ? <b>{n.item}</b> : <span className="gid">{n.item}</span>} {n.text}
          {flagsOf(c.g, n).map(({ text, loud }) => (
            <span key={text} className={loud ? 'gflag' : 'gquiet'}>
              {loud && <Icon name="attention" />}
              {text}
            </span>
          ))}
        </span>
        <span className="gitem-end">
          {(n.threads ?? 0) > 0 && (
            <span className="gcount muted small" title={plural(n.threads!, 'thread')}>
              {n.threads}
            </span>
          )}
          {(n.new ?? 0) > 0 && <span className="gdot" title="New since you last looked" />}
        </span>
      </button>
      {steps.length > 0 && open && (
        <div className="gkids">
          {steps.map((s) => (
            <Row key={s.id} c={c} n={s} path={[...path, n.id]} />
          ))}
        </div>
      )}
      {goal && steps.length > 0 && (
        <button type="button" className="gtoggle" aria-expanded={open} onClick={() => c.onExpand({ ...c.exp, goals: toggle(c.exp.goals, n.id) }, n.card!)}>
          <Icon name={open ? 'up' : 'right'} />
          {open ? 'Hide steps' : plural(all, 'step')}
        </button>
      )}
    </>
  )
}

/** Rows are a list of items, the first of them when there are many. */
function Rows({ c, card, list, name }: { c: Ctx; card: string; list: GraphNode[]; name: string }) {
  const key = moreKey(card, name)
  const all = list.length <= MORE_LIMIT || c.exp.more.includes(key)
  return (
    <>
      {(all ? list : list.slice(0, MORE_LIMIT)).map((n) => (
        <Row key={n.id} c={c} n={n} />
      ))}
      {!all && (
        <button type="button" className="gtoggle" onClick={() => c.onExpand({ ...c.exp, more: [...c.exp.more, key] }, card)}>
          +{list.length - MORE_LIMIT} more
        </button>
      )}
    </>
  )
}
const moreKey = (card: string, name: string) => card + ' ' + name

function Card({ c, n, issue, dim }: { c: Ctx; n: GraphNode; issue?: IssueView; dim: boolean }) {
  const { g, exp } = c
  const items = (k: GraphNode['kind']) => cardItems(g, n.id, k)
  const [goals, invariants, terms, steps] = [items('goal'), items('invariant'), items('term'), items('step')]
  const loose = looseSteps(g, n.id)
  const looseCount = new Set(loose.flatMap((s) => under(c.tree, s.id))).size
  const has = goals.length + invariants.length + terms.length + steps.length > 0
  const expanded = !n.placeholder && has && exp.cards.includes(n.id)
  const only = goals.length + invariants.length === 0
  const showSteps = only || exp.steps.includes(n.id)
  const showTerms = only || exp.terms.includes(n.id)
  const mark = (m: string) => (n.markers ?? []).includes(m)
  const cls = ['gcard', 'doc-' + (n.kind === 'domain' ? 'domain' : 'blueprint'), n.focus && 'focus', n.placeholder && 'placeholder', mark('archived') && 'archived', c.selected === n.id && 'selected', dim && 'dim']
    .filter(Boolean)
    .join(' ')
  const talk = [
    (n.prose ?? 0) > 0 && plural(n.prose!, 'comment') + ' in prose',
    (n.general ?? 0) > 0 && plural(n.general!, 'general comment'),
    (n.orphaned ?? 0) > 0 && plural(n.orphaned!, 'comment') + ' on removed sections',
  ].filter(Boolean) as string[]
  const chips = [
    n.placeholder && <span key="p" className="tbadge outline">not here</span>,
    issue?.meta?.ok && issue.meta.status && (
      <span key="i" className={'tbadge outline issue-status ' + issue.meta.status.category} title={`${issue.payload} in the tracker: ${STATUS_LABEL[issue.meta.status.category] ?? ''}`}>
        {issue.meta.status.name || STATUS_LABEL[issue.meta.status.category]}
      </span>
    ),
    mark('archived') && <span key="a" className="tbadge outline">archived</span>,
    mark('ambiguous') && <span key="m" className="tbadge div">ambiguous</span>,
    mark('inconsistent') && <span key="v" className="tbadge div">inconsistent versions</span>,
    mark('block-errors') && <span key="b" className="tbadge danger">block errors</span>,
    (n.errors ?? 0) > 0 && <span key="e" className="tbadge danger">{plural(n.errors!, 'error')}</span>,
    (n.warnings ?? 0) > 0 && <span key="w" className="tbadge outline">{plural(n.warnings!, 'warning')}</span>,
    (n.new ?? 0) > 0 && <span key="n" className="gnew">{n.new} new</span>,
  ].filter(Boolean)
  const counts: [IconName, GraphNode[], string][] = [
    ['goal', goals, 'goal'],
    ['invariant', invariants, 'invariant'],
    ['term', terms, 'term'],
    ['step', steps, 'step'],
  ]
  return (
    <div className={cls} data-card={n.id}>
      <button type="button" className="gcard-head" data-node={n.id} aria-pressed={c.selected === n.id} onClick={() => c.onSelect(n.id)}>
        <span className="gtile">
          <Icon name={n.kind === 'domain' ? 'domain' : 'blueprint'} />
        </span>
        <span className="gcard-name">
          <span className="gcard-kind">
            <b>{KIND_WORD[n.kind]}</b>
            {n.focus && <span className="sr-only">, this document</span>}
            {n.kind === 'domain' && !n.placeholder && <span className="mono">{domainLabel(n)}</span>}
            {n.issue && <span className="mono">{issueKey(n)}</span>}
            {!n.placeholder && <ApprovalBadge a={n.approval} small />}
            {n.owner && <span>{n.owner.split('@')[0]}</span>}
          </span>
          <span className="gcard-title">{n.placeholder && n.kind === 'domain' ? domainLabel(n) : n.title || domainLabel(n)}</span>
          {chips.length > 0 && <span className="gcard-chips small">{chips}</span>}
          {talk.length > 0 && <span className="muted small">{talk.join(' · ')}</span>}
        </span>
      </button>
      {expanded && (
        <div className="gcard-items">
          <Rows c={c} card={n.id} list={goals} name="goals" />
          {invariants.length > 0 && <div className="gcard-sub">Invariants</div>}
          <Rows c={c} card={n.id} list={invariants} name="invariants" />
          {terms.length > 0 && !only && (
            <button type="button" className="gtoggle flush" aria-expanded={showTerms} onClick={() => c.onExpand({ ...exp, terms: toggle(exp.terms, n.id) }, n.id)}>
              <Icon name={showTerms ? 'up' : 'right'} />
              {showTerms ? 'Hide' : 'Show'} {plural(terms.length, 'term')}
            </button>
          )}
          {showTerms && <Rows c={c} card={n.id} list={terms} name="terms" />}
          {loose.length > 0 && !only && (
            <button type="button" className="gtoggle flush" aria-expanded={showSteps} onClick={() => c.onExpand({ ...exp, steps: toggle(exp.steps, n.id) }, n.id)}>
              <Icon name={showSteps ? 'up' : 'right'} />
              {showSteps ? 'Hide' : 'Show'} {plural(looseCount, 'step')} {goals.length > 0 ? 'under no goal' : ''}
            </button>
          )}
          {showSteps && <Rows c={c} card={n.id} list={loose} name="steps" />}
        </div>
      )}
      {has && !n.placeholder && (
        <button
          type="button"
          className="gcard-open"
          aria-expanded={expanded}
          aria-label={`${expanded ? 'Close' : 'Open'} ${n.title || domainLabel(n)}`}
          onClick={() => c.onExpand({ ...exp, cards: toggle(exp.cards, n.id) }, n.id)}
        >
          {expanded ? (
            <span>Close</span>
          ) : (
            counts
              .filter(([, l]) => l.length > 0)
              .map(([icon, l, word]) => (
                <span key={word}>
                  <Icon name={icon} />
                  {plural(l.length, word)}
                </span>
              ))
          )}
          {!expanded && (n.open ?? 0) > 0 && (
            <span className="gflag" title={plural(n.open!, 'place') + (n.open === 1 ? ' needs' : ' need') + ' attention'}>
              <Icon name="attention" />
              {n.open}
            </span>
          )}
          <span className="grow" />
          <Icon name={expanded ? 'up' : 'down'} />
        </button>
      )}
    </div>
  )
}

/** Links are the ends of an item's connections, in words: the drawn lines
 * for one who cannot see them. */
function Links({ g, id, onGo }: { g: Graph; id: string; onGo: (id: string) => void }) {
  const mine = new Set(under(stepTree(g), id))
  const groups = new Map<string, Set<string>>()
  for (const e of connections(g, id)) {
    const out = mine.has(e.from)
    const word = e.kind === 'guards' ? (out ? 'Guards' : 'Guarded by') : out ? 'Realizes' : 'Realized by'
    groups.set(word, (groups.get(word) ?? new Set()).add(out ? e.to : e.from))
  }
  return (
    <>
      {[...groups].map(([word, ids]) => (
        <div key={word} className="glinks">
          <h4>{word}</h4>
          {[...ids].map((x) => {
            const n = g.nodes.find((y) => y.id === x)
            const card = g.nodes.find((y) => y.id === n?.card)
            if (!n) return null
            return (
              <button key={x} type="button" className={'gitem kind-' + n.kind} onClick={() => onGo(x)}>
                <Icon name={itemIcon(n)} />
                <span className="gitem-text">
                  <span className="gid">{n.item}</span> {n.text}
                  {card && <span className="muted small block">{cardLabel(card)}</span>}
                </span>
              </button>
            )
          })}
        </div>
      ))}
    </>
  )
}

function Detail({ g, doc, id, onFocus, onGo }: { g: Graph; doc: Doc; id: string; onFocus: (n: GraphNode) => void; onGo: (id: string) => void }) {
  const n = g.nodes.find((x) => x.id === id)
  if (!n) return null
  const card = n.card ? g.nodes.find((x) => x.id === n.card) : n
  const words = flagsOf(g, n).map((f) => f.text)
  if (!n.card) {
    const href = cardHref(n)
    return (
      <section className="gdetail" aria-label="Selected document">
        <div className="muted small">{KIND_WORD[n.kind]}{n.focus ? ' · this document' : ''}</div>
        <h3>{n.placeholder ? (n.kind === 'domain' ? domainLabel(n) : n.title) : cardLabel(n)}</h3>
        {n.placeholder ? (
          <p className="muted">Not held here: this copy does not have the document, so only what the reference says is known.</p>
        ) : (
          <>
            {n.owner && <div className="small">Owner {n.owner}</div>}
            {words.length > 0 && <div className="small">{words.join(' · ')}</div>}
            <div className="row center gap">
              {href && <a href={href}>Open in Document</a>}
              {!n.focus && n.rel && (
                <button type="button" onClick={() => onFocus(n)}>
                  Focus here
                </button>
              )}
            </div>
          </>
        )}
      </section>
    )
  }
  const link = itemHref(card, n)
  const threads = card?.focus && n.anchor ? doc.entries.filter((e) => e.anchor === n.anchor && e.kind !== 'release' && e.kind !== 'budded') : []
  return (
    <section className="gdetail" aria-label="Selected item">
      <div className="muted small">
        {KIND_WORD[n.kind]} {n.kind === 'step' && n.lane ? `· ${n.lane}` : ''} · {card ? cardLabel(card) : ''}
      </div>
      <h3>
        {n.kind !== 'term' && <span className="mono">{n.item} </span>}
        {n.kind === 'term' ? n.item : n.text}
      </h3>
      {n.kind === 'term' && <p>{n.text}</p>}
      {n.kind === 'goal' && n.state && (
        <div>
          <StateBadge state={n.state as GoalState} />
        </div>
      )}
      {n.kind === 'invariant' && n.state && (
        <div>
          <span className="tbadge outline">{n.state}</span>
        </div>
      )}
      {words.length > 0 && <div className="small">{words.join(' · ')}</div>}
      {n.ref && <div className="mono small">{n.ref}</div>}
      {(n.threads ?? 0) > 0 && <div className="small">{plural(n.threads!, 'thread')}</div>}
      {threads.length > 0 && (
        <ul className="plain gthreads">
          {threads.map((e) => (
            <li key={e.id} className={'small kind-' + e.kind}>
              <b>{e.author.split('@')[0]}</b> · {localTime(e.timestamp)}
              {e.kind === 'deviation' && <span className="tbadge div">deviation</span>}
              <div>{e.body.length > 240 ? e.body.slice(0, 240) + '…' : e.body}</div>
            </li>
          ))}
        </ul>
      )}
      <Links g={g} id={n.id} onGo={onGo} />
      {link && <a href={link.href}>{link.label}</a>}
    </section>
  )
}

/** OpenList is what needs a person, grouped by document. */
function OpenList({ g, onReveal }: { g: Graph; onReveal: (o: OpenItem) => void }) {
  const groups: { card: GraphNode; items: OpenItem[] }[] = []
  for (const o of g.open) {
    let grp = groups.find((x) => x.card.id === o.card)
    if (!grp) {
      const card = g.nodes.find((x) => x.id === o.card)
      if (!card) continue
      grp = { card, items: [] }
      groups.push(grp)
    }
    grp.items.push(o)
  }
  return (
    <section aria-labelledby="gopen-title">
      <h2 id="gopen-title" className="gopen-title">
        In the documents held here
      </h2>
      {groups.map((grp) => (
        <div key={grp.card.id} className="gopen-group">
          <div className="small b">{cardLabel(grp.card)}</div>
          <ul className="plain">
            {grp.items.map((o) => (
              <li key={o.node + o.kind}>
                <button type="button" className="link" onClick={() => onReveal(o)}>
                  {openText(g, o)}
                </button>
              </li>
            ))}
          </ul>
        </div>
      ))}
    </section>
  )
}

/** LEGEND are the icons of the canvas in words. */
const LEGEND: [IconName, string, string][] = [
  ['domain', 'Domain', 'doc-domain'],
  ['blueprint', 'Blueprint', 'doc-blueprint'],
  ['goal', 'Goal', ''],
  ['invariant', 'Invariant', ''],
  ['term', 'Term', ''],
  ['step', 'Step', ''],
  ['code', 'Step in the code', ''],
  ['attention', 'Needs attention', 'attention'],
]

interface View {
  x: number
  y: number
  s: number
}

/** In fit: room for the controls over the canvas, and the smallest scale a
 * document is opened at, so that its text can be read. */
const TOP = 60
const READABLE = 0.74

/** fitView shows everything when that can be read, else the focus and what
 * is around it; with all, everything however small. */
export function fitView(boxes: Map<string, Box>, focus: string, area: { w: number; h: number }, all = false): View {
  const bs = [...boxes.values()]
  const f = boxes.get(focus) ?? bs[0]
  if (!f) return { x: 0, y: 0, s: 1 }
  const x0 = Math.min(...bs.map((b) => b.x)) - 30
  const x1 = Math.max(...bs.map((b) => b.x + b.w)) + 30
  const y0 = Math.min(...bs.map((b) => b.y)) - 10
  const y1 = Math.max(...bs.map((b) => b.y + b.h)) + 10
  const whole = Math.max(0.1, Math.min(1, (area.w - 16) / (x1 - x0), (area.h - TOP - 10) / (y1 - y0)))
  const s = all ? whole : Math.max(whole, Math.min(READABLE, (area.w - 24) / f.w))
  const axis = (lo: number, hi: number, room: number, a: number, b: number, pad: number) => {
    const free = room - pad
    if ((hi - lo) * s <= free) return pad + (free - (hi - lo) * s) / 2 - lo * s
    // The focus in the middle, its top in sight, and no empty edge.
    const p = (b - a) * s > free ? pad + 8 - a * s : pad + free / 2 - ((a + b) / 2) * s
    return Math.min(pad + 8 - lo * s, Math.max(room - 8 - hi * s, p))
  }
  return { s, x: axis(x0, x1, area.w, f.x, f.x + f.w, 0), y: axis(y0, y1, area.h, f.y, f.y + f.h, TOP) }
}

/** measure reads the size of every card as drawn. */
function measure(cards: HTMLElement): Map<string, { w: number; h: number }> {
  return new Map([...cards.querySelectorAll<HTMLElement>('[data-card]')].map((el) => [el.dataset.card!, { w: el.offsetWidth, h: el.offsetHeight }]))
}

const byNode = (root: HTMLElement, id: string) => [...root.querySelectorAll<HTMLElement>('[data-node]')].find((el) => el.dataset.node === id)

/** drawnAt is where a node is drawn: its row, else the goal or step it is
 * folded under, else its card's summary. */
function drawnAt(root: HTMLElement, g: Graph, tree: Map<string, GraphNode[]>, boxes: Map<string, Box>, id: string): { card: string; y: number } | null {
  const n = g.nodes.find((x) => x.id === id)
  const card = n?.card ?? id
  const el = [...root.querySelectorAll<HTMLElement>('[data-card]')].find((x) => x.dataset.card === card)
  const box = boxes.get(card)
  if (!el || !box) return null
  const row = byNode(el, id) ?? g.nodes.filter((x) => x.card === card && under(tree, x.id).includes(id)).map((x) => byNode(el, x.id)).find(Boolean) ?? el.querySelector<HTMLElement>('.gcard-open') ?? el
  let y = row === el ? el.offsetHeight / 2 : row.offsetHeight / 2
  for (let x: HTMLElement | null = row; x && x !== el; x = x.offsetParent as HTMLElement | null) y += x.offsetTop
  return { card, y: box.y + y }
}

export function GraphPage({ doc }: { doc: Doc }) {
  const [g, setG] = useState<Graph | null>(null)
  const [issues, setIssues] = useState<Record<string, IssueView>>({})
  const [err, setErr] = useState('')
  const [exp, setExp] = useState<Expansion>(emptyExpansion)
  const [selected, setSelected] = useState('')
  const [hovered, setHovered] = useState('')
  const [reveal, setReveal] = useState('')
  const [listing, setListing] = useState(false)
  const [drawn, setDrawn] = useState<{ boxes: Map<string, Box>; structure: Wire[]; links: Wire[] }>({ boxes: new Map(), structure: [], links: [] })
  const focusRef = useRef('')
  const page = useRef<HTMLDivElement>(null)
  const area = useRef<HTMLDivElement>(null)
  const world = useRef<HTMLDivElement>(null)
  const view = useRef<View>({ x: 0, y: 0, s: 1 })
  // What was last placed: for which focus, and the card to keep in place.
  const placed = useRef<{ focus: string; boxes: Map<string, Box>; hold: string }>({ focus: '', boxes: new Map(), hold: '' })

  useEffect(() => {
    let live = true
    api.graph({ path: doc.rel }).then(
      (r) => {
        if (!live) return
        setG(r.graph)
        setIssues(r.issues ?? {})
        setErr('')
        if (focusRef.current !== r.graph.focus) {
          focusRef.current = r.graph.focus
          setExp(loadExpansion(r.graph.focus))
          setSelected('')
          setHovered('')
          setListing(false)
        }
      },
      (e: Error) => live && setErr(e.message),
    )
    return () => {
      live = false
    }
  }, [doc])

  const update = useCallback((e: Expansion, hold: string) => {
    placed.current.hold = hold
    setExp(e)
    if (focusRef.current) saveExpansion(focusRef.current, e)
  }, [])

  const look = useCallback((v: View) => {
    view.current = v
    if (world.current) world.current.style.transform = `translate(${v.x}px, ${v.y}px) scale(${v.s})`
    if (area.current) {
      area.current.style.backgroundPosition = `${v.x}px ${v.y}px`
      area.current.style.backgroundSize = `${24 * v.s}px ${24 * v.s}px`
    }
  }, [])
  const fit = useCallback(
    (all = false) => {
      const el = area.current
      if (el) look(fitView(placed.current.boxes, focusRef.current, { w: el.clientWidth, h: el.clientHeight }, all))
    },
    [look],
  )
  const zoom = useCallback(
    (by: number, at?: { x: number; y: number }) => {
      const el = area.current
      if (!el) return
      const v = view.current
      const c = at ?? { x: el.clientWidth / 2, y: el.clientHeight / 2 }
      const s = Math.min(1.6, Math.max(0.15, v.s * by))
      look({ s, x: c.x - ((c.x - v.x) * s) / v.s, y: c.y - ((c.y - v.y) * s) / v.s })
    },
    [look],
  )

  const tree = useMemo(() => (g ? stepTree(g) : new Map<string, GraphNode[]>()), [g])

  // The cards are drawn, then measured, placed and joined, before the page
  // is painted.
  useLayoutEffect(() => {
    const root = world.current
    if (!g || !root) return
    const sizes = measure(root)
    const boxes = placeCards(g, (id) => sizes.get(id) ?? { w: 0, h: 0 })
    const structure = structureWires(g, boxes, selected)
    const active = hovered || selected
    const links = linkWires(active ? connections(g, active) : [], boxes, (id) => drawnAt(root, g, tree, boxes, id), structure)
    const last = placed.current
    const old = last.boxes.get(last.hold)
    const now = boxes.get(last.hold)
    placed.current = { focus: g.focus, boxes, hold: '' }
    if (last.focus !== g.focus) fit()
    else if (old && now) look({ ...view.current, x: view.current.x + (old.x - now.x) * view.current.s, y: view.current.y + (old.y - now.y) * view.current.s })
    const labelled = placeLabels([...links, ...structure], boxes)
    setDrawn({ boxes, links: labelled.slice(0, links.length), structure: labelled.slice(links.length) })
  }, [g, tree, exp, issues, selected, hovered, fit, look])

  // A wheel moves the canvas, with Ctrl or ⌘ (or a pinch) it zooms; React's
  // own wheel listener cannot stop the page from scrolling.
  const ready = !!g
  useEffect(() => {
    const el = area.current
    if (!el) return
    const wheel = (e: WheelEvent) => {
      if ((e.target as Element).closest('.gfloat')) return
      e.preventDefault()
      const r = el.getBoundingClientRect()
      if (e.ctrlKey || e.metaKey) zoom(Math.exp(-e.deltaY * 0.01), { x: e.clientX - r.left, y: e.clientY - r.top })
      else look({ ...view.current, x: view.current.x - e.deltaX, y: view.current.y - e.deltaY })
    }
    el.addEventListener('wheel', wheel, { passive: false })
    // The page ends at the bottom of the window, whatever banners are above it.
    const reach = () => {
      const p = page.current
      if (p) p.style.height = `calc(100vh - ${Math.round(p.getBoundingClientRect().top + window.scrollY)}px)`
    }
    reach()
    const ro = typeof ResizeObserver === 'undefined' ? undefined : new ResizeObserver(() => fit())
    ro?.observe(el)
    const above = document.querySelector('.banners')
    const bo = above && ro ? new ResizeObserver(reach) : undefined
    if (above) bo?.observe(above)
    return () => {
      el.removeEventListener('wheel', wheel)
      ro?.disconnect()
      bo?.disconnect()
    }
  }, [ready, fit, look, zoom])

  /** bring moves the canvas so that a node is in sight, beside the panels. */
  const bring = useCallback(
    (id: string) => {
      const [el, a] = [world.current && byNode(world.current, id), area.current]
      if (!el || !a) return
      const [r, p] = [el.getBoundingClientRect(), a.getBoundingClientRect()]
      let [dx, dy] = [0, 0]
      if (r.left < p.left + 16) dx = p.left + 24 - r.left
      else if (r.right > p.right - 16) dx = p.right - 24 - r.right
      if (r.top < p.top + TOP) dy = p.top + TOP + 12 - r.top
      else if (r.bottom > p.bottom - 16) dy = p.bottom - 40 - r.bottom
      for (const f of a.querySelectorAll('.gpanel')) {
        const k = f.getBoundingClientRect()
        const covered = r.left + dx < k.right + 8 && r.right + dx > k.left && r.top + dy < k.bottom + 8 && r.bottom + dy > k.top - 8
        if (covered && k.right + 16 + r.width < p.right) dx = k.right + 16 - r.left
        else if (covered) dy = k.top - 20 - r.bottom
      }
      if (dx || dy) look({ ...view.current, x: view.current.x + dx, y: view.current.y + dy })
    },
    [look],
  )
  useEffect(() => {
    if (selected) bring(selected)
  }, [selected, bring])
  // Show and focus what a list or a connection named, once it is drawn.
  useEffect(() => {
    const el = reveal && world.current && byNode(world.current, reveal)
    if (!el) return
    bring(reveal)
    el.focus({ preventScroll: true })
    setReveal('')
  }, [reveal, drawn, bring])

  const drag = useRef<{ x: number; y: number; from: View; on: boolean } | null>(null)
  const dragged = useRef(false)

  if (err) return <div className="page"><div className="error-box">{err}</div></div>
  if (!g) return <div className="page muted">Loading the graph…</div>

  /** go opens what holds a node, selects it and moves to it. */
  const go = (id: string) => {
    const n = g.nodes.find((x) => x.id === id)
    if (!n) return
    const next = { ...exp }
    const add = (k: keyof Expansion, x: string) => {
      if (!next[k].includes(x)) next[k] = [...next[k], x]
    }
    if (n.card) {
      add('cards', n.card)
      let name = n.kind + 's'
      let list = cardItems(g, n.card, n.kind)
      let row = n.id
      if (n.kind === 'step') {
        const goal = goalsLeadingTo(g, n.id)[0]
        if (goal) {
          add('goals', goal)
          ;[name, list, row] = ['goals', cardItems(g, n.card, 'goal'), goal]
        } else {
          add('steps', n.card)
          list = looseSteps(g, n.card)
          row = list.find((s) => under(tree, s.id).includes(n.id))?.id ?? n.id
        }
      }
      if (n.kind === 'term') add('terms', n.card)
      if (list.findIndex((x) => x.id === row) >= MORE_LIMIT) add('more', moreKey(n.card, name))
    }
    update(next, n.card ?? id)
    setHovered('')
    setListing(false)
    setSelected(id)
    setReveal(id)
  }
  const onFocus = (n: GraphNode) => {
    location.hash = graphHref({ rel: n.rel ?? '', kalka_id: n.kalka_id, scope: n.scope }).slice(1)
  }

  const links = selected ? connections(g, selected) : []
  const linked = new Set(links.flatMap((e) => [e.from, e.to]))
  const cardOf = (id: string) => g.nodes.find((n) => n.id === id)?.card
  const lit = new Set([...linked].map(cardOf))
  lit.add(cardOf(selected))
  const c: Ctx = { g, tree, exp, selected, linked, onSelect: (id) => !dragged.current && setSelected(id === selected ? '' : id), onExpand: (e, card) => !dragged.current && update(e, card) }
  const cards = g.nodes.filter((n) => !n.card)
  const wires = [...drawn.structure.map((w) => ({ w, link: false })), ...drawn.links.map((w) => ({ w, link: true }))]
  const wireClass = (w: Wire, link: boolean) => ['gwire', link ? 'link-' + w.kind : 'struct', !link && drawn.links.length > 0 && 'back', w.dashed && 'dashed', w.marker].filter(Boolean).join(' ')

  return (
    <div
      className="graph-page"
      ref={page}
      onKeyDown={(e) => {
        if (e.key !== 'Escape') return
        if (listing) setListing(false)
        else setSelected('')
      }}
    >
      <div
        className="graph-area"
        ref={area}
        onPointerDown={(e) => {
          dragged.current = false
          if (e.button === 0 && !(e.target as Element).closest('.gfloat')) drag.current = { x: e.clientX, y: e.clientY, from: view.current, on: false }
        }}
        onPointerMove={(e) => {
          const d = drag.current
          if (!d) return
          const [dx, dy] = [e.clientX - d.x, e.clientY - d.y]
          if (!d.on && Math.hypot(dx, dy) < 5) return
          if (!d.on) {
            d.on = true
            dragged.current = true
            e.currentTarget.setPointerCapture(e.pointerId)
          }
          look({ ...d.from, x: d.from.x + dx, y: d.from.y + dy })
        }}
        onPointerUp={() => {
          drag.current = null
          // The click of this drag comes first.
          setTimeout(() => (dragged.current = false))
        }}
        onPointerCancel={() => (drag.current = null)}
        onClick={(e) => {
          if (dragged.current || (e.target as Element).closest('.gcard, .gfloat')) return
          setSelected('')
          setListing(false)
        }}
      >
        <div
          className="graph-world"
          ref={world}
          onMouseOver={(e) => setHovered((e.target as Element).closest<HTMLElement>('.gitem')?.dataset.node ?? '')}
          onMouseLeave={() => setHovered('')}
          onFocus={(e) => {
            const id = (e.target as HTMLElement).dataset.node
            if (id && !drag.current) bring(id)
          }}
        >
          <svg className="gwires" aria-hidden="true">
            {wires.map(({ w, link }) => (
              <g key={[w.from, w.to, w.kind, w.points[0]].join(' ')} className={wireClass(w, link)}>
                <path d={wirePath(w.points)} />
                <polygon points={arrowHead(w.points)} />
              </g>
            ))}
          </svg>
          {cards.map((n) => {
            const b = drawn.boxes.get(n.id)
            return (
              <div key={n.id} className="gplace" style={{ left: b?.x ?? 0, top: b?.y ?? 0 }}>
                <Card c={c} n={n} issue={n.issue ? issues[n.issue] : undefined} dim={!!cardOf(selected) && !lit.has(n.id)} />
              </div>
            )
          })}
          {wires.map(
            ({ w, link }) =>
              w.at && (
                <span key={[w.from, w.to, w.kind, w.at].join(' ')} className={'gwire-label ' + wireClass(w, link)} style={{ left: w.at[0], top: w.at[1] }}>
                  {w.label}
                </span>
              ),
          )}
        </div>
        <div className="gfloat gtop">
          <button type="button" className={'gopen' + (g.open.length > 0 ? ' attention' : '')} aria-expanded={g.open.length > 0 ? listing : undefined} disabled={g.open.length === 0} onClick={() => setListing(!listing)}>
            {g.open.length > 0 && <Icon name="attention" />}
            <span aria-live="polite">{g.open.length === 0 ? 'Nothing needs attention' : `${plural(g.open.length, 'place needs', 'places need')} attention`}</span>
            {g.open.length > 0 && <Icon name={listing ? 'up' : 'down'} />}
          </button>
          {listing && (
            <div className="gpanel">
              <OpenList g={g} onReveal={(o) => go(o.node)} />
            </div>
          )}
        </div>
        <div className="gfloat gzoom seg" role="group" aria-label="Zoom">
          <button type="button" aria-label="Zoom out" onClick={() => zoom(0.8)}>
            <Icon name="minus" />
          </button>
          <button type="button" aria-label="Zoom in" onClick={() => zoom(1.25)}>
            <Icon name="plus" />
          </button>
          <button type="button" onClick={() => fit(true)}>
            <Icon name="fit" /> Fit
          </button>
        </div>
        {selected && !listing && (
          <aside className="gfloat gpanel gselected" aria-label="Selected">
            <button type="button" className="icon gclose" aria-label="Close" onClick={() => setSelected('')}>
              <Icon name="close" />
            </button>
            <Detail g={g} doc={doc} id={selected} onFocus={onFocus} onGo={go} />
          </aside>
        )}
      </div>
      <div className="glegend">
        {LEGEND.map(([icon, word, cls]) => (
          <span key={word} className={cls}>
            <Icon name={icon} />
            {word}
          </span>
        ))}
        <span className="grow" />
        <span>{g.alone ? 'This document is not part of a graph: it has no parent, no domain, no goals and no children.' : 'Select an item to see what it is connected to.'}</span>
      </div>
    </div>
  )
}
