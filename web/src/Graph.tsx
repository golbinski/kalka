// The graph canvas (spec 6.18, 11.1): the lens around the open document,
// drawn. Read-only and computed: the graph is kalka graph's, the places of
// the cards and the lines are graphLayout's, and only what is open is kept,
// in the page's storage, per focus. Everything in order is drawn quietly;
// what needs a person stands out, and a list names it.
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { guardHref, invElementId } from './Aids'
import { api, type Doc, type Graph, type GraphNode, type GoalState, type IssueView, type OpenItem, type Trace } from './api'
import { ApprovalBadge } from './approval'
import { STATUS_LABEL } from './groups'
import { byNode, useCanvas, ZoomButtons, type View } from './Canvas'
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
import { findingText, loud as isLoud } from './traceCard'
import { groupDivs } from './traceLayout'
import { atHref, docHref, graphHref, localTime, plural, traceHref } from './util'
import { attentionText, COMPARES, GUARDED_BY, GUARDED_WHEN_BUILT_BY, NO_FINDINGS, QUIET, tally } from './words'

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

/** stepTrace is enough of a trace for findingText to word a step's divergence. */
function stepTrace(g: Graph, n: GraphNode): Trace {
  const nodes = g.nodes.filter((s) => s.card === n.card && s.kind === 'step' && s.trace === n.trace).map((s) => ({ id: s.item, lane: s.lane, ref: s.ref }))
  return { lanes: n.lanes ?? [], nodes } as unknown as Trace
}

const MARKER_WORDS: Record<string, string> = {
  unguarded: 'invariant-unguarded: no step of this plan guards it',
  deviation: 'a deviation',
  'block-errors': 'a block has errors and was not read',
  ambiguous: 'ambiguous: two documents claim this domain version',
  inconsistent: 'inconsistent ancestor versions on two paths',
  'not-here': 'not here',
  archived: 'archived',
  implemented: 'implemented',
}

/** openIn are the open items in words, each finding of a step once, as the
 * trace view has them. */
export function openIn(g: Graph): OpenItem[] {
  const seen = new Set<string>()
  return g.open.flatMap((o) => {
    const n = g.nodes.find((x) => x.id === o.node)
    if (n?.kind !== 'step') return [o]
    const key = o.node + ' ' + o.kind
    if (seen.has(key)) return []
    seen.add(key)
    const of = groupDivs(n.divergences ?? []).filter((d) => d.class === o.kind)
    return of.length === 0 ? [o] : of.map((d) => ({ ...o, text: `step ${n.item}: ${findingText(d, stepTrace(g, n))}` }))
  })
}

/** flagsOf is what is said at an item, in words: loud where it needs a
 * person, quiet where it only asks or depends on the reader, as a link not
 * opened does. */
function flagsOf(g: Graph, n: GraphNode): { text: string; loud: boolean }[] {
  const open = new Set(g.open.filter((o) => o.node === n.id).map((o) => o.kind))
  const out = (n.markers ?? []).filter((m) => !m.startsWith('divergence:')).map((m) => ({ text: MARKER_WORDS[m] ?? m, loud: true }))
  for (const d of groupDivs((n.divergences ?? []).filter((d) => d.class !== QUIET))) out.push({ text: findingText(d, stepTrace(g, n)), loud: open.has(d.class) && isLoud(d) })
  if (open.has('unclaimed')) out.push({ text: 'goal-unclaimed: nothing realizes it yet', loud: true })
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

/** Hidden says beside a button that the items it would show have findings. */
function Hidden({ c, ids }: { c: Ctx; ids: string[] }) {
  const { places, questions } = tally(openIn(c.g).flatMap((o) => (ids.includes(o.node) ? [o.kind] : [])))
  return <Attention places={places} questions={questions} />
}

/** Attention is a mark with how many places need a person, and quietly how
 * many only ask. */
function Attention({ places, questions }: { places: number; questions: number }) {
  return (
    <>
      {places > 0 && (
        <span className="gflag" title={attentionText(places, 0)}>
          <Icon name="attention" />
          {places}
        </span>
      )}
      {questions > 0 && <span className="gquiet">{attentionText(0, questions)}</span>}
    </>
  )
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
          {!open && <Hidden c={c} ids={under(c.tree, n.id).slice(1)} />}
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
          <Hidden c={c} ids={list.slice(MORE_LIMIT).flatMap((n) => under(c.tree, n.id))} />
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
  const { places, questions } = tally(openIn(g).flatMap((o) => (o.card === n.id ? [o.kind] : [])))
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
    mark('implemented') && <span key="i" className="tbadge outline">implemented</span>,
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
              {!showSteps && <Hidden c={c} ids={loose.flatMap((s) => under(c.tree, s.id))} />}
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
          {!expanded && <Attention places={places} questions={questions} />}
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
    const built = g.nodes.find((n) => n.id === g.nodes.find((x) => x.id === e.from)?.card)?.markers?.includes('implemented')
    const word = e.kind === 'guards' ? (out ? 'guards' : built ? GUARDED_WHEN_BUILT_BY : GUARDED_BY) : out ? 'realizes' : 'realized by'
    groups.set(word, (groups.get(word) ?? new Set()).add(out ? e.to : e.from))
  }
  // The steps of plans that are not drawn: a domain can have a hundred.
  const node = g.nodes.find((n) => n.id === id)
  const away = new Map([
    [GUARDED_BY, node?.guarded_by ?? []],
    [GUARDED_WHEN_BUILT_BY, node?.guarded_when_built_by ?? []],
  ])
  for (const [word, steps] of away) if (steps.length > 0 && !groups.has(word)) groups.set(word, new Set())
  return (
    <>
      {[...groups].map(([word, ids]) => (
        <div key={word} className="glinks">
          <h4 className="kw">{word}</h4>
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
          {away.get(word)?.map((s) => (
            <a key={s.doc + ' ' + s.trace + ' ' + s.node} className="gitem kind-step" href={guardHref(s)}>
              <Icon name="step" />
              <span className="gitem-text">
                <span className="gid">{s.node}</span> {s.text}
                {s.removed && ' (removed)'}
                <span className="muted small block">
                  {s.title}
                  {s.pinned && ` (${s.pinned})`}
                </span>
              </span>
            </a>
          ))}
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
  for (const o of openIn(g)) {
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
              <li key={o.node + o.text}>
                <button type="button" className="link" onClick={() => onReveal(o)}>
                  {o.text}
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

/** In fit: room for the controls over the canvas, and the smallest scale a
 * document is opened at, so that its text can be read. */
const TOP = 60
const READABLE = 0.74

/** extent is the box round every card. */
function extent(boxes: Map<string, Box>): Box {
  const bs = [...boxes.values()]
  if (bs.length === 0) return { x: 0, y: 0, w: 0, h: 0 }
  const [x, y] = [Math.min(...bs.map((b) => b.x)), Math.min(...bs.map((b) => b.y))]
  return { x, y, w: Math.max(...bs.map((b) => b.x + b.w)) - x, h: Math.max(...bs.map((b) => b.y + b.h)) - y }
}

/** fitView shows everything when that can be read, else the focus and what
 * is around it; with all, everything however small. */
export function fitView(boxes: Map<string, Box>, focus: string, area: { w: number; h: number }, all = false): View {
  const f = boxes.get(focus) ?? [...boxes.values()][0]
  if (!f) return { x: 0, y: 0, s: 1 }
  const e = extent(boxes)
  const [x0, x1, y0, y1] = [e.x - 30, e.x + e.w + 30, e.y - 10, e.y + e.h + 10]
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
  const { places, questions } = useMemo(() => tally(g ? openIn(g).map((o) => o.kind) : []), [g])
  const [drawn, setDrawn] = useState<{ boxes: Map<string, Box>; structure: Wire[]; links: Wire[] }>({ boxes: new Map(), structure: [], links: [] })
  const focusRef = useRef('')
  // What was last placed: for which focus, and the card to keep in place.
  const placed = useRef<{ focus: string; boxes: Map<string, Box>; hold: string }>({ focus: '', boxes: new Map(), hold: '' })
  const { page, area, world, view, look, refit, zoom, bring, dragged, handlers, onFocus: onReach } = useCanvas({
    ready: !!g,
    fit: (size, all) => fitView(placed.current.boxes, focusRef.current, size, all),
    bounds: () => extent(placed.current.boxes),
    top: TOP,
  })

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
    if (last.focus !== g.focus) refit()
    else if (old && now) look({ ...view.current, x: view.current.x + (old.x - now.x) * view.current.s, y: view.current.y + (old.y - now.y) * view.current.s })
    const labelled = placeLabels([...links, ...structure], boxes)
    setDrawn({ boxes, links: labelled.slice(0, links.length), structure: labelled.slice(links.length) })
  }, [g, tree, exp, issues, selected, hovered, refit, look])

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
        {...handlers}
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
          onFocus={onReach}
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
          {g.open.length === 0 ? (
            <div className="gopen none" title={COMPARES}>
              <span aria-live="polite">{NO_FINDINGS}</span>
            </div>
          ) : (
            <button type="button" className={'gopen' + (places > 0 ? ' attention' : '')} aria-expanded={listing} onClick={() => setListing(!listing)}>
              {places > 0 && <Icon name="attention" />}
              <span aria-live="polite">{attentionText(places, questions)}</span>
              <Icon name={listing ? 'up' : 'down'} />
            </button>
          )}
          {listing && (
            <div className="gpanel">
              <OpenList g={g} onReveal={(o) => go(o.node)} />
            </div>
          )}
        </div>
        <ZoomButtons zoom={zoom} fit={() => refit(true)} className="gfloat" />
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
        {drawn.structure.length > 0 && (
          <span className="keep">
            <svg className="legend-arrow" aria-hidden="true">
              <path d="M0 5H19" />
              <polygon points="18,1 26,5 18,9" />
            </svg>
            <span>
              arrow: <span className="kw">kalka_parent</span>, from the parent to the document that names it
            </span>
          </span>
        )}
        <span className="grow" />
        <span>{g.alone ? 'This document is not part of a graph: it has no parent, no domain, no goals and no children.' : 'Select an item to see what it is connected to.'}</span>
      </div>
    </div>
  )
}
