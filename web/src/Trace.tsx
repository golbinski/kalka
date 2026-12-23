// Trace view (spec 11.1, 6.10): a trace block as lanes side by side, the
// divergences the daemon computed, on a canvas, and a panel over it with
// those differences or the details of a step. Layout is computed in
// traceLayout.ts; nothing is saved.
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { GuardsList, invariantOf, Linked, LinkContext, linkerOf, showItem, termFor, useLink } from './Aids'
import { ownNodes } from './Goals'
import { useCanvas, ZoomButtons } from './Canvas'
import { arrowHead, wirePath } from './graphLayout'
import { Icon } from './icons'
import type { Doc, Entry, RefView, Trace, TraceNode, TraceProblem } from './api'
import { Composer, EntryCard } from './Review'
import { inProject, readOnly } from './readonly'
import { clampWidth, DEFAULT_PANEL, loadWidth, saveWidth, widePreset } from './panelWidth'
import { RefBox, RefLayer } from './refs'
import { ASSUME_LINE, CARD_W, groupDivs, layout, usesContracts, type Edge, type Grouped, type Layout } from './traceLayout'
import { termDef } from './markdown'
import { plural, traceHref } from './util'

const NEUTRAL = new Set(['unresolved', 'stale'])
// The contract classes. Three come from requires, ensures, ends and changes;
// partly-reached comes from the flow and the goals. It asks and finds no fault,
// so it leaves its step unmarked.
const CONTRACT = new Set(['unestablished', 'dropped', 'unguarded-change', 'partly-reached'])
const QUESTION = 'partly-reached'

// graphDivs are the divergences from the block shown on a node.
function graphDivs(t: Trace, id: string): Grouped[] {
  return groupDivs(t.divergences.filter((d) => d.node === id && !NEUTRAL.has(d.class)))
}

// changed is what the unguarded changes of one step are about: the
// invariants, and the terms changed, without a domain qualifier.
function changed(d: Grouped): { invariants: string[]; terms: string[] } {
  const all = d.merged ?? [d]
  return {
    invariants: [...new Set(all.map((x) => x.names?.[0] ?? ''))].filter(Boolean),
    terms: [...new Set(all.flatMap((x) => (x.names ?? []).slice(1).map((n) => n.slice(n.indexOf('#') + 1))))],
  }
}

// laneOf is the lane of a node, or "".
function laneAt(t: Trace, id: string): string {
  return t.nodes?.find((n) => n.id === id)?.lane ?? ''
}

// badgeText is a divergence on a node, in words a reader knows (spec
// 6.10): the class names stay in the spec and --json.
export function badgeText(d: Grouped, t?: Trace): string {
  const lanes = t?.lanes ?? []
  const lane = t ? laneAt(t, d.node) : ''
  const next = lanes[lanes.indexOf(lane) + 1] ?? 'the next lane'
  switch (d.class) {
    case 'implementation-only':
      return `${lane || 'this lane'} only`
    case 'unrealized':
      return `no ${next} yet`
    case 'merged':
      return `does ${(d.nodes ?? []).join(' + ')}`
    case 'expanded':
      return `split into ${(d.nodes ?? []).join(' + ')}`
    case 'scattered':
      return 'split, not adjacent'
    case 'reordered':
      return 'out of order'
    case 'skipped':
      return `skips ${d.lane}`
    case 'unestablished':
      return `${(d.names ?? []).join(', ')} missing on some routes`
    case 'dropped':
      return `${d.lane} drops ${(d.names ?? []).join(', ')}`
    case 'unguarded-change': {
      const c = changed(d)
      return `changes ${c.terms.join(', ')}: ${c.invariants.length === 1 ? c.invariants[0] : `${c.invariants.length} rules`} not guarded`
    }
    case 'partly-reached':
      return `${(d.names ?? []).join(', ')} not reached on every route?`
    case 'stale':
      return 'link changed'
    case 'unresolved':
      return d.detail === 'resolving…' ? 'resolving…' : 'link not opened'
    default:
      return d.class
  }
}

// refLabel is how a node shows its reference: the plugin's title when it
// resolved, else the payload.
function refLabel(ref: string, r?: RefView): string {
  if (r?.ok && r.title) return r.title
  return r?.payload || ref
}

// nodeEntries are the top-level entries anchored to a step or a condition
// of this block; one on a condition counts at the step that first names it.
export function nodeEntries(doc: Doc, t: Trace, id?: string): Entry[] {
  if (!t.section) return []
  const at = new Map<string, string>((t.conditions ?? []).map((c) => [c.name, c.node]))
  for (const n of t.nodes ?? []) at.set(n.id, n.id)
  return doc.entries.filter((e) => e.section === t.section && e.node && at.has(e.node) && (!id || at.get(e.node) === id) && !e.reply_to)
}

/** What a picked difference lights up: its steps and its conditions. */
export interface Highlight {
  nodes: Set<string>
  conditions: Set<string>
}

export function highlightOf(d: Grouped): Highlight {
  const about = d.class === 'unestablished' || d.class === 'dropped' ? (d.names ?? []) : []
  return { nodes: new Set([d.node, ...(d.nodes ?? [])]), conditions: new Set(about) }
}

// TermChip is a term a step changes, with its definition on hover and, in
// the panel, on focus. On a card it is part of the button, so not focusable.
function TermChip({ value, focusable, className, children }: { value: string; focusable?: boolean; className?: string; children: React.ReactNode }) {
  const found = termFor(useLink(), value)
  const cls = [className, found ? 'term' : '', found?.alias ? 'alias' : ''].filter(Boolean).join(' ')
  return (
    <span
      className={cls}
      tabIndex={found && focusable ? 0 : undefined}
      data-term={found?.term.term}
      data-def={found && termDef(found.term, found.alias)}
      title={found ? undefined : `${value}: not in the glossary`}
    >
      {children}
    </span>
  )
}

// Chips are a step's needs, gives, ends and changes on its card, one a line.
function Chips({ t, n, lit }: { t: Trace; n: TraceNode; lit?: Set<string> }) {
  const text = (name: string) => t.conditions?.find((c) => c.name === name)?.text
  const cond = (word: string, name: string) => (
    <span key={word + name} className={'tchip' + (lit?.has(name) ? ' hl' : '')} title={`${word} ${name}${text(name) ? `: ${text(name)}` : ''}`}>
      <span className="tchip-text">
        {word} <b>{name}</b>
      </span>
    </span>
  )
  return (
    <span className="tchips">
      {(n.requires ?? []).map((c) => cond('needs', c))}
      {(n.ensures ?? []).map((c) => cond('gives', c))}
      {(n.ends ?? []).map((c) => cond('ends', c))}
      {(n.changes ?? []).map((v) => (
        <TermChip key={v} value={v} className="tchip">
          <span className="tchip-text">
            changes <b>{v.slice(v.indexOf('#') + 1)}</b>
          </span>
        </TermChip>
      ))}
    </span>
  )
}

function NodeCard({
  t,
  p,
  doc,
  selected,
  onSelect,
  lit,
  dim,
  contracts,
}: {
  t: Trace
  p: Layout['placed'] extends Map<string, infer V> ? V : never
  doc: Doc
  selected: boolean
  lit?: Highlight
  dim: boolean
  contracts: boolean
  onSelect?: (id: string) => void
}) {
  const n = p.node
  const divs = graphDivs(t, n.id)
  const neutral = t.divergences.filter((d) => d.node === n.id && NEUTRAL.has(d.class))
  const ref = n.ref ? doc.refs[n.ref] : undefined
  const comments = nodeEntries(doc, t, n.id).length
  const cls = [
    'tnode',
    divs.some((d) => d.class !== QUESTION) ? 'div' : '',
    n.change ? 'chg-' + n.change : '',
    selected ? 'selected' : '',
    onSelect ? '' : 'static',
    contracts ? 'contracts' : '',
    lit?.nodes.has(n.id) ? 'hl' : '',
    dim ? 'dim' : '',
  ]
    .filter(Boolean)
    .join(' ')
  const style = { left: p.x, top: p.y, width: CARD_W, height: p.h }
  const body = (
    <span className="tnode-in">
      <span className="tnode-title">
        <span className="tid">{n.id}</span> <b>{n.text}</b>
      </span>
      {n.ref && (
        <span className={'tref' + (ref?.ok ? '' : ' unresolved')} title={ref?.ok ? n.ref : `${n.ref}: ${ref?.error ?? 'not resolved'}`}>
          {refLabel(n.ref, ref)}
        </span>
      )}
      {contracts && <Chips t={t} n={n} lit={lit?.conditions} />}
      <span className="tbadges">
        {n.change && <span className={'tbadge chg chg-' + n.change}>{n.change}</span>}
        {divs.map((d, i) => (
          <span key={i} className={'tbadge ' + (d.class === QUESTION ? 'outline' : 'div')} title={contracts ? badgeText(d, t) : undefined}>
            {d.class !== QUESTION && <Icon name="attention" />}
            {badgeText(d, t)}
          </span>
        ))}
        {neutral.map((d, i) => (
          <span key={'n' + i} className="tbadge outline" title={d.detail}>
            {badgeText(d, t)}
          </span>
        ))}
        {comments > 0 && <span className="tbadge count">{plural(comments, 'comment')}</span>}
      </span>
    </span>
  )
  if (!onSelect)
    return (
      <div className={cls} style={style}>
        {body}
      </div>
    )
  return (
    <button type="button" data-node={n.id} className={cls} style={style} onClick={() => onSelect(n.id)} aria-pressed={selected}>
      {body}
    </button>
  )
}

/** chain is a step, what it carries out and what carries it out, all the way
 * up and down. */
export function chain(t: Trace, id: string): Set<string> {
  const nodes = t.nodes ?? []
  const out = new Set([id])
  const walk = (x: string, next: (x: string) => string[]) => {
    for (const y of next(x)) {
      if (out.has(y)) continue
      out.add(y)
      walk(y, next)
    }
  }
  walk(id, (x) => nodes.find((n) => n.id === x)?.realizes ?? [])
  walk(id, (x) => nodes.filter((n) => n.realizes?.includes(x)).map((n) => n.id))
  return out
}

// TraceDiagram draws one valid block. scale shrinks it; onSelect makes the
// nodes buttons. The lines of active stand out, and what the selected step
// has nothing to do with is dimmed.
export function TraceDiagram({
  t,
  doc,
  scale = 1,
  selected,
  active,
  onSelect,
  lit,
}: {
  t: Trace
  doc: Doc
  scale?: number
  selected?: string
  active?: string
  lit?: Highlight
  onSelect?: (id: string) => void
}) {
  const l = useMemo(() => layout(t), [t])
  const contracts = usesContracts(t)
  const on = useMemo(() => active && chain(t, active), [t, active])
  const near = useMemo(() => selected && chain(t, selected), [t, selected])
  const wire = (e: Edge) => {
    const lights = on && (e.kind === 'realizes' ? on.has(e.from) && on.has(e.to) : e.from === active || e.to === active)
    return 'twire is-' + e.kind + (lights ? ' on' : on ? ' off' : '')
  }
  const text = (name: string) => t.conditions?.find((c) => c.name === name)?.text
  return (
    <div className="tdiagram-outer" style={{ width: l.width * scale, height: l.height * scale }}>
      <div className="tdiagram" style={{ width: l.width, height: l.height, transform: `scale(${scale})` }}>
        {l.lanes.map((ln) => (
          <div key={ln.name} className="tlane" style={{ left: ln.x, width: ln.w, height: l.height }}>
            <div className="tlane-name">{ln.name.toUpperCase()}</div>
            {(t.assumes ?? [])
              .filter((a) => a.lane === ln.name)
              .map((a) => (
                <div key={a.lane} className="tassumes" role="group" aria-label={`The ${a.lane} lane assumes`} style={{ lineHeight: `${ASSUME_LINE}px` }}>
                  <b>Assumes</b>
                  {a.conditions.map((c) => (
                    <div key={c} className="tassume" title={text(c) ? `${c}: ${text(c)}` : c}>
                      <span className="mono">{c}</span>
                      {text(c) && `: ${text(c)}`}
                    </div>
                  ))}
                </div>
              ))}
          </div>
        ))}
        <svg className="tedges" width={l.width} height={l.height} aria-hidden="true">
          {l.edges.map((e, i) => (
            <g key={i} className={wire(e)}>
              <path d={wirePath(e.points, e.kind !== 'realizes')} />
              {e.kind === 'realizes' ? <circle cx={e.points[e.points.length - 1][0]} cy={e.points[e.points.length - 1][1]} r={4} /> : <polygon points={arrowHead(e.points)} />}
            </g>
          ))}
        </svg>
        {[...l.placed.values()].map((p) => (
          <NodeCard key={p.node.id} t={t} p={p} doc={doc} selected={selected === p.node.id} onSelect={onSelect} lit={lit} contracts={contracts} dim={!!near && !near.has(p.node.id) && !lit?.nodes.has(p.node.id)} />
        ))}
        {l.edges.map(
          (e, i) =>
            e.at && (
              <div key={i} className={'tedge-label ' + wire(e)} title={e.label} style={{ left: e.at.x, top: e.at.y, width: e.at.w, maxHeight: e.at.h }}>
                {e.label}
              </div>
            ),
        )}
      </div>
    </div>
  )
}

// TraceInvalid shows a block that failed validation as code with the
// errors beside it (spec 6.10).
export function TraceInvalid({ t }: { t: Trace }) {
  return (
    <div className="tinvalid">
      <pre>
        <code>{t.source}</code>
      </pre>
      <div className="tinvalid-errors">
        <b>This trace block is not valid</b>
        <ProblemList items={t.errors ?? []} />
        <span className="muted small">It is shown as code. It does not block syncing.</span>
      </div>
    </div>
  )
}

function ProblemList({ items }: { items: TraceProblem[] }) {
  return (
    <ul>
      {items.map((e, i) => (
        <li key={i}>
          <span className="mono">{e.code}</span> line {e.line}
          {e.node ? `, node ${e.node}` : ''}: {e.message}
        </li>
      ))}
    </ul>
  )
}

// TraceWarnings lists what looks wrong in a valid block.
export function TraceWarnings({ t }: { t: Trace }) {
  const w = t.warnings ?? []
  if (w.length === 0) return null
  return (
    <div className="twarnings">
      <b>{plural(w.length, 'warning')} on this trace</b>
      <ProblemList items={w} />
    </div>
  )
}

// TraceNotes are facts worth a look that are not mistakes.
export function TraceNotes({ t }: { t: Trace }) {
  const notes = t.notes ?? []
  if (notes.length === 0) return null
  return (
    <div className="tnotes muted small">
      <b>Notes</b>
      <ProblemList items={notes} />
    </div>
  )
}

/** differText says how many places of a trace ask for a look, or ''. */
const differText = (found: Grouped[]): string =>
  found.length === 0 ? '' : found.some((d) => CONTRACT.has(d.class)) ? `${plural(found.length, 'place')} to look at` : plural(found.length, 'place differs', 'places differ')

function counts(t: Trace, doc: Doc, differences = true): string {
  const nodes = t.nodes ?? []
  const links = nodes.reduce((a, n) => a + (n.realizes?.length ?? 0), 0)
  const stale = t.divergences.filter((d) => d.class === 'stale').length
  const shown = groupDivs(t.divergences.filter((d) => !NEUTRAL.has(d.class)))
  const found = shown.some((d) => CONTRACT.has(d.class)) ? `${shown.length} to look at` : plural(t.graph, 'difference')
  const parts = [plural(nodes.length, 'step'), plural(links, 'link')]
  if (differences) parts.push(found)
  if (stale) parts.push(plural(stale, 'changed link'))
  const c = nodeEntries(doc, t).length
  if (c) parts.push(plural(c, 'comment'))
  return parts.join(' · ')
}

// TraceInline is the block in the document, as wide as the page. A step
// under the pointer lights up its lines.
export function TraceInline({ t, doc }: { t: Trace; doc: Doc }) {
  const box = useRef<HTMLDivElement>(null)
  // Never so small that a step cannot be read: a wide trace scrolls.
  const [scale, setScale] = useState(0.75)
  const [active, setActive] = useState<string>()
  useEffect(() => {
    const el = box.current
    if (!el || !t.nodes) return
    const w = layout(t).width
    const fit = () => setScale(Math.max(0.72, Math.min(1, (el.clientWidth - 24) / w)))
    fit()
    const ro = new ResizeObserver(fit)
    ro.observe(el)
    return () => ro.disconnect()
  }, [t])
  if (!t.nodes) return <TraceInvalid t={t} />
  const href = traceHref(doc.rel, t.index)
  const differ = differText(groupDivs(t.divergences.filter((d) => !NEUTRAL.has(d.class))))
  return (
    <figure className="tinline">
      <figcaption>
        <b>Trace</b>
        <span className="muted">{counts(t, doc, false)}</span>
        {differ && (
          <span className="flag">
            <Icon name="attention" /> {differ}
          </span>
        )}
        <a href={href}>Open trace view</a>
      </figcaption>
      <div
        className="tinline-scroll"
        ref={box}
        onPointerOver={(e) => setActive((e.target as HTMLElement).closest<HTMLElement>('[data-node]')?.dataset.node)}
        onPointerLeave={() => setActive(undefined)}
      >
        <TraceDiagram t={t} doc={doc} scale={scale} active={active} onSelect={(id) => (location.hash = href + '?node=' + encodeURIComponent(id))} />
      </div>
      <TraceWarnings t={t} />
      <TraceNotes t={t} />
    </figure>
  )
}

function node(t: Trace, id: string): TraceNode | undefined {
  return t.nodes?.find((n) => n.id === id)
}

function nodeName(t: Trace, id: string): string {
  const n = node(t, id)
  return n ? `${id} ${n.text}` : id
}

// DivCard explains one divergence in words, using the block's own lane
// names (spec 6.10: nothing hard-coded about "business").
export function divCard(t: Trace, d: Grouped, doc?: Doc): { head: string; title: string; text: string; items?: { ref: string; statement?: string }[] } {
  const n = node(t, d.node)
  const lanes = t.lanes ?? []
  const li = lanes.indexOf(n?.lane ?? '')
  const why = n?.why ? ` Why: ${n.why}.` : ''
  const names = (ids?: string[]) => (ids ?? []).map((x) => nodeName(t, x))
  const id = d.node
  const k = (d.nodes ?? []).length
  const count = (x: number) => ['', 'One', 'Two', 'Three', 'Four', 'Five'][x] ?? String(x)
  switch (d.class) {
    case 'implementation-only':
      return { head: `${cap(n?.lane ?? '')} only · ${id}`, title: n?.text ?? id, text: `No ${lanes.slice(0, li).join(' or ')} step describes this.${why}` }
    case 'unrealized':
      return { head: `No ${lanes.slice(li + 1).join(' or ')} for this step · ${id}`, title: n?.text ?? id, text: `Nothing in ${lanes.slice(li + 1).join(' or ')} carries this out yet.${why}` }
    case 'merged':
      return {
        head: `${count(k)} ${d.lane} steps, one ${n?.lane} step · ${id}`,
        title: n?.text ?? id,
        text: `${names(d.nodes).join(' and ')}, in ${d.lane}, are one ${n?.lane} step: they cannot change independently.${why}`,
      }
    case 'expanded':
      return {
        head: `One ${n?.lane} step, ${count(k).toLowerCase()} ${d.lane} steps · ${id}`,
        title: n?.text ?? id,
        text: `${plural(k, d.lane + ' step')} carry this out: ${names(d.nodes).join(', ')}.`,
      }
    case 'scattered': {
      const r = d.nodes ?? []
      const x = r[r.length - 1]
      return {
        head: `Its ${d.lane} steps are apart in the flow · ${id}`,
        title: n?.text ?? id,
        text: `In ${d.lane}, ${nodeName(t, x)} runs between the steps for this (${r.slice(0, -1).join(', ')}).`,
      }
    }
    case 'skipped':
      return {
        head: `Skips ${d.lane} · ${id}`,
        title: n?.text ?? id,
        text: `${names(d.nodes).join(', ')} carr${k === 1 ? 'ies' : 'y'} this out directly; no ${d.lane} step stands between them.`,
      }
    case 'reordered': {
      const [b, early, late] = d.nodes ?? []
      return {
        head: `Different order in ${n?.lane} and ${d.lane} · ${id}, ${b}`,
        title: `${n?.text ?? id} / ${node(t, b)?.text ?? b}`,
        text: `${id} comes before ${b} in ${n?.lane}, but in ${d.lane} ${early} (for ${b}) runs before ${late} (for ${id}).`,
      }
    }
    case 'unestablished': {
      const c = (d.names ?? [])[0] ?? d.detail ?? ''
      const ends = (d.nodes ?? []).filter((x) => node(t, x)?.ends?.includes(c) && node(t, x)?.change !== 'removed')
      const starts = (d.nodes ?? []).filter((x) => !ends.includes(x))
      return {
        head: `Not on every route · ${id}`,
        title: n?.text ?? id,
        text: `${id} needs ${withText(t, c)}. ${[
          starts.length > 0 && `The ${n?.lane} lane provides it, but not on the way from ${names(starts).join(' or ')}.`,
          ends.length > 0 && `${names(ends).join(' and ')} end${ends.length === 1 ? 's' : ''} it before.`,
        ]
          .filter(Boolean)
          .join(' ')}`,
      }
    }
    case 'dropped':
      return {
        head: `Not all of it is provided in ${d.lane} · ${id}`,
        title: n?.text ?? id,
        text: `Every link exists, but part of what the step promises is not provided below: ${names(d.nodes).join(', ')}, in ${d.lane}, give${k === 1 ? 's' : ''} no ${(d.names ?? []).map((c) => withText(t, c)).join(' and no ')}.`,
      }
    case 'unguarded-change': {
      const c = changed(d)
      const rules = c.invariants.length
      return {
        head: `Changes ${c.terms.join(', ')} without guarding ${rules === 1 ? 'a rule' : 'rules'} · ${id}`,
        title: n?.text ?? id,
        text: `${rules === 1 ? 'A rule mentions' : `${rules} rules mention`} what this step changes, and it does not list ${rules === 1 ? 'it' : 'them'} under guards.`,
        items: c.invariants.map((ref) => ({ ref, statement: statementOf(doc, ref) })),
      }
    }
    case 'partly-reached': {
      const g = (d.names ?? []).join(', ')
      return { head: `A question · ${id}`, title: n?.text ?? id, text: `${g} is not reached when the flow ends at ${(d.nodes ?? []).join(' or ')}. Intended?` }
    }
    case 'stale':
      return { head: `The linked lines changed since this plan was written · ${id}`, title: n?.text ?? id, text: d.detail ?? '' }
    default:
      return { head: `${d.class} · ${id}`, title: n?.text ?? id, text: d.detail ?? '' }
  }
}

// withText is a condition with what it says, when the block says it.
function withText(t: Trace, name: string): string {
  const text = t.conditions?.find((c) => c.name === name)?.text
  return text ? `${name} (${text})` : name
}

// statementOf is an invariant's statement: from the matrix, else from a
// glossary term's rules.
function statementOf(doc: Doc | undefined, ref: string): string | undefined {
  const own = invariantOf(doc, ref)?.statement
  if (own) return own
  for (const term of doc?.glossary.terms ?? []) {
    const r = term.rules?.find((x) => x.ref === ref)
    if (r) return r.statement
  }
  return undefined
}

function Summary({ t, doc, onSelect }: { t: Trace; doc: Doc; onSelect: (id: string, d?: Grouped) => void }) {
  const lanes = t.lanes ?? []
  const first = lanes[0]
  const last = lanes[lanes.length - 1]
  const shown = groupDivs(t.divergences.filter((d) => !NEUTRAL.has(d.class)))
  const contract = shown.some((d) => CONTRACT.has(d.class))
  const links = t.divergences.filter((d) => d.class === 'stale')
  const unresolved = t.divergences.filter((d) => d.class === 'unresolved')
  // Steps expected to point at code: live steps of the last lane, except
  // new ones.
  const lastNodes = (t.nodes ?? []).filter((n) => n.lane === last && n.change !== 'removed' && n.change !== 'new')
  const reasons = new Map<string, string[]>()
  for (const d of unresolved) reasons.set(d.detail ?? '', [...(reasons.get(d.detail ?? '') ?? []), d.node])
  const by = [...new Set(Object.values(doc.refs).filter((r) => r.ok && r.plugin).map((r) => r.plugin))]
  // One lane tells a process once: there is nothing to compare.
  const one = lanes.length === 1
  return (
    <>
      <div>
        <div className="panel-title">
          {one
            ? contract
              ? `One lane: ${first}, ${plural(shown.length, 'place')} to look at`
              : `One lane: ${first}, told once`
            : shown.length === 0
              ? `${cap(lanes.slice(0, -1).join(', '))} and ${last} line up`
              : contract
                ? `${plural(shown.length, 'place')} to look at in ${lanes.slice(0, -1).join(', ')} and ${last}`
                : `${plural(shown.length, 'place')} where ${lanes.slice(0, -1).join(', ')} and ${last} differ`}
        </div>
        <div className="muted small">
          {one
            ? contract
              ? 'With one lane there is nothing to compare between lanes. kalka worked these out from the flow and what the steps say; they are questions for review, not errors. Click one for the step.'
              : 'With one lane there is nothing to compare, so kalka works out no differences. Add a lane below it to compare it with the code.'
            : contract
              ? 'kalka worked these out from the arrows and what the steps say. They are questions for review, not errors. Click one for the step.'
              : 'kalka worked these out from the arrows; the author did not write them. They are questions for review, not errors. Click one for the step.'}
        </div>
      </div>
      <TraceWarnings t={t} />
      <TraceNotes t={t} />
      {(t.assumes ?? []).map((a) => (
        <div key={a.lane} className="tsummary-assumes">
          <b>{cap(a.lane)} assumes</b>
          <ul>
            {a.conditions.map((name) => {
              const text = t.conditions?.find((c) => c.name === name)?.text
              return (
                <li key={name}>
                  <span className="mono">{name}</span>
                  {text && (
                    <>
                      : <Linked text={text} />
                    </>
                  )}
                </li>
              )
            })}
          </ul>
        </div>
      ))}
      {shown.map((d, i) => {
        const c = divCard(t, d, doc)
        return (
          <button key={i} type="button" className={'divcard' + (d.class === QUESTION ? ' neutral' : '')} onClick={() => onSelect(d.node, d)}>
            <span className="divcard-head">{c.head}</span>
            <span className="divcard-title">{c.title}</span>
            <span className="divcard-text">{c.text}</span>
            {c.items?.map((x) => (
              <span key={x.ref} className="divcard-text">
                <span className="mono">{x.ref}</span>
                {x.statement && `: ${x.statement}`}
              </span>
            ))}
          </button>
        )
      })}
      {(links.length > 0 || unresolved.length > 0) && <div className="group-title">Links</div>}
      {links.map((d, i) => {
        const c = divCard(t, d)
        return (
          <button key={'l' + i} type="button" className="divcard neutral" onClick={() => onSelect(d.node)}>
            <span className="divcard-head">{c.head}</span>
            <span className="divcard-title">{c.title}</span>
            <span className="divcard-text">{c.text}</span>
          </button>
        )
      })}
      {unresolved.length > 0 && (
        <div className="divcard neutral static">
          <span className="divcard-head">The link could not be opened · {unresolved.map((d) => d.node).join(', ')}</span>
          {[...reasons].map(([why, ids]) => (
            <span key={why} className="divcard-text">
              {ids.join(', ')}: {why}
            </span>
          ))}
        </div>
      )}
      <div className="hr" />
      <dl className="summary">
        {!one && (
          <>
            <div>
              <dt>{cap(last)} references resolved</dt>
          <dd>
            {lastNodes.filter((n) => !unresolved.some((d) => d.node === n.id)).length} of {lastNodes.length}
          </dd>
        </div>
        <div>
          <dt>
            {cap(first)} steps with no {last}
          </dt>
          <dd>{(t.nodes ?? []).filter((n) => n.lane === first && t.divergences.some((d) => d.class === 'unrealized' && d.node === n.id)).length}</dd>
        </div>
        <div>
          <dt>Steps out of order</dt>
          <dd>{t.divergences.filter((d) => d.class === 'reordered').length}</dd>
        </div>
          </>
        )}
        <div>
          <dt>Comments on this trace</dt>
          <dd>{nodeEntries(doc, t).length}</dd>
        </div>
      </dl>
      <div className="grow" />
      <div className="muted small">
        {by.length > 0 ? (
          <>
            References resolved on your machine by <span className="mono">{by.join(', ')}</span> with your own credentials.
          </>
        ) : (
          'No plugin on this machine resolved the references. They are shown as written.'
        )}
      </div>
    </>
  )
}

function cap(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1)
}

function NodePanel({ t, doc, id, reload }: { t: Trace; doc: Doc; id: string; reload: () => void }) {
  const n = node(t, id)
  const [replyTo, setReplyTo] = useState<Entry | null>(null)
  // The condition of this step a new comment is on, "" for the step.
  const [about, setAbout] = useState('')
  useEffect(() => {
    setAbout('')
    setReplyTo(null)
  }, [id])
  const [saves, setSaves] = useState(0)
  const byId = useMemo(() => new Map(doc.entries.map((e) => [e.id, e])), [doc])
  const replies = useMemo(() => {
    const m = new Map<string, Entry[]>()
    for (const e of doc.entries) if (e.reply_to) m.set(e.reply_to, [...(m.get(e.reply_to) ?? []), e])
    return m
  }, [doc])
  if (!n) return null
  const lanes = t.lanes ?? []
  const divs = groupDivs(t.divergences.filter((d) => d.node === id))
  const realizedBy = (t.nodes ?? []).filter((m) => m.realizes?.includes(id))
  const notes = nodeEntries(doc, t, id)
  // A reply stays on what its comment is on.
  const anchor = t.section ? `${t.section}#${replyTo?.node ?? (about || id)}` : ''
  const comment = anchor && !readOnly(doc)
  const conditions = (label: string, list?: string[]) =>
    list?.length ? (
      <div className="mt2">
        <b>{label}:</b>
        <ul className="plain tconds">
          {list.map((name) => {
            const c = t.conditions?.find((x) => x.name === name)
            const elsewhere = c && c.node !== id ? doc.entries.filter((e) => e.section === t.section && e.node === name && !e.reply_to).length : 0
            return (
              <li key={name}>
                <span className="mono">{name}</span>
                {c?.text && (
                  <>
                    : <Linked text={c.text} />
                  </>
                )}
                {elsewhere > 0 && (
                  <span className="muted small">
                    {' '}
                    · {plural(elsewhere, 'comment')} at {c!.node}
                  </span>
                )}
                {comment && (
                  <button
                    type="button"
                    className="link small"
                    aria-label={`Comment on condition ${name}`}
                    aria-pressed={about === name}
                    onClick={() => {
                      setReplyTo(null)
                      setAbout(name)
                    }}
                  >
                    + Comment
                  </button>
                )}
              </li>
            )
          })}
        </ul>
      </div>
    ) : null
  const li = lanes.indexOf(n.lane)
  return (
    <>
      <div className="row center">
        <span className="mono muted">
          {id} · {n.lane}
        </span>
        {divs.map((d, i) => (
          <span key={i} className={'tbadge ' + (NEUTRAL.has(d.class) || d.class === QUESTION ? 'outline' : 'div')} title={d.detail}>
            {badgeText(d, t)}
          </span>
        ))}
      </div>
      <div>
        <div className="panel-title big">
          <Linked text={n.text} />
        </div>
        {n.change && (
          <div className="mt6">
            <b>Change:</b> {CHANGE[n.change]}
          </div>
        )}
        {n.why && (
          <div className="mt6">
            <b>Why:</b> {n.why}
          </div>
        )}
        {(n.back ?? []).length > 0 && (
          <div className="mt2">
            <b>Returns to:</b> {(n.back ?? []).map((e) => nodeName(t, e.to) + (e.label ? ` (${e.label})` : '')).join(', ')}
          </div>
        )}
        {li > 0 && (
          <div className="mt2">
            <b>Carries out:</b>{' '}
            {n.realizes?.length ? n.realizes.map((r) => nodeName(t, r)).join(', ') : `nothing in the ${lanes.slice(0, li).join(' or ')} lane${li > 1 ? 's' : ''}.`}
          </div>
        )}
        {li < lanes.length - 1 && (
          <div className="mt2">
            <b>Carried out by:</b> {realizedBy.length ? realizedBy.map((m) => nodeName(t, m.id)).join(', ') : 'nothing yet.'}
          </div>
        )}
      </div>
      {conditions('Needs', n.requires)}
      {conditions('Gives', n.ensures)}
      {conditions('Ends', n.ends)}
      {(n.changes ?? []).length > 0 && (
        <div className="mt2">
          <b>Changes:</b>{' '}
          {n.changes!.map((v, i) => (
            <span key={v}>
              {i > 0 && ', '}
              <TermChip value={v} focusable>
                {v.slice(v.indexOf('#') + 1)}
              </TermChip>
            </span>
          ))}
        </div>
      )}
      <GuardsList doc={doc} guards={n.guards} />
      {(n.goals ?? []).length > 0 && (
        <div className="mt2">
          <b>Realizes:</b>{' '}
          {n.goals!.map((c, i) => {
            const g = ownNodes(doc).find((x) => x.id === c)
            return (
              <span key={c}>
                {i > 0 && ', '}
                <span className="mono">{c}</span>
                {g && <span className="muted"> ({g.text})</span>}
              </span>
            )
          })}
        </div>
      )}
      {n.ref && <RefBox info={doc.refs[n.ref]} raw={n.ref} />}
      {!inProject(doc) && <div className="hr" />}
      {!inProject(doc) && <div className="small b">{notes.length ? plural(notes.length, 'comment') + ' on this step' : 'No comments on this step yet'}</div>}
      {notes.map((e) => (
        <EntryCard key={e.id} e={e} replies={replies} byId={byId} onReply={readOnly(doc) ? undefined : setReplyTo} />
      ))}
      {readOnly(doc) ? null : anchor ? (
        <Composer
          key={`${anchor}/${replyTo?.id ?? ''}/${saves}`}
          doc={doc}
          draft={{ anchor, re: replyTo?.id }}
          lockAnchor
          onCancel={() => {
            setReplyTo(null)
            setAbout('')
          }}
          onSaved={() => {
            setReplyTo(null)
            setAbout('')
            setSaves((n) => n + 1)
            reload()
          }}
        />
      ) : (
        <div className="muted small">This block has no heading above it, so its steps cannot be commented on.</div>
      )}
    </>
  )
}

const CHANGE: Record<string, string> = {
  new: 'the plan adds this step.',
  modified: 'the plan changes this step.',
  removed: 'the plan deletes this step; it is kept here where it is today, and takes no part in the differences.',
}

// Splitter is the drag handle on the left edge of the side panel; arrows
// resize it, a double click restores the default width.
function Splitter({ width, onSize }: { width: number; onSize: (w: number) => void }) {
  const max = Math.max(320, Math.floor(window.innerWidth * 0.75))
  return (
    <div
      className="trace-split"
      role="separator"
      aria-orientation="vertical"
      aria-label="Resize the side panel"
      aria-valuemin={320}
      aria-valuemax={max}
      aria-valuenow={width}
      tabIndex={0}
      title="Drag to resize, double-click to reset"
      onPointerDown={(e) => {
        e.preventDefault()
        const el = e.currentTarget
        el.setPointerCapture(e.pointerId)
        const x0 = e.clientX
        const w0 = width
        const move = (m: PointerEvent) => onSize(w0 + x0 - m.clientX)
        const up = () => {
          el.removeEventListener('pointermove', move)
          el.removeEventListener('pointerup', up)
          el.removeEventListener('pointercancel', up)
        }
        el.addEventListener('pointermove', move)
        el.addEventListener('pointerup', up)
        el.addEventListener('pointercancel', up)
      }}
      onDoubleClick={() => onSize(DEFAULT_PANEL)}
      onKeyDown={(e) => {
        const step = e.shiftKey ? 100 : 20
        if (e.key === 'ArrowLeft') onSize(width + step)
        else if (e.key === 'ArrowRight') onSize(width - step)
        else if (e.key === 'Home') onSize(320)
        else if (e.key === 'End') onSize(max)
        else return
        e.preventDefault()
      }}
    />
  )
}

/** The smallest scale a trace is opened at, so that a step can be read. */
const READABLE = 0.8
const EDGE = 12

// TracePage is the full trace view of block `index`.
export function TracePage({ doc, index, nodeId, reload }: { doc: Doc; index: number; nodeId?: string; reload: () => void }) {
  const t = doc.traces[index]
  const [mode, setMode] = useState<'diagram' | 'source'>('diagram')
  const [selected, setSelected] = useState<string | undefined>(nodeId)
  const [hovered, setHovered] = useState('')
  const [listing, setListing] = useState(false)
  // The difference picked in the list, lit up in the diagram.
  const [picked, setPicked] = useState<Grouped>()
  const lit = useMemo(() => picked && highlightOf(picked), [picked])
  const select = useCallback((id?: string, d?: Grouped) => {
    setSelected(id)
    setPicked(d)
  }, [])
  useEffect(() => select(nodeId), [nodeId, index, select])
  const link = useMemo(() => linkerOf(doc), [doc])
  const [pw, setPw] = useState(() => clampWidth(loadWidth(), window.innerWidth))
  const sized = (w: number) => {
    const c = clampWidth(w, window.innerWidth)
    setPw(c)
    saveWidth(c)
  }
  // Keep the remembered width within the window as it shrinks.
  useEffect(() => {
    const f = () => setPw((w) => clampWidth(w, window.innerWidth))
    window.addEventListener('resize', f)
    return () => window.removeEventListener('resize', f)
  }, [])

  const l = useMemo(() => (t?.nodes ? layout(t) : undefined), [t])
  const drawn = mode === 'diagram' && !!l
  const at = selected && t && node(t, selected) ? selected : ''
  const open = listing || !!at
  // The panel is beside the drawing where both can be read, else over it.
  const beside = (w: number) => (w - pw - 3 * EDGE) / (l?.width ?? 1)
  const { page, area, world, refit, zoom, bring, dragged, handlers, onFocus } = useCanvas({
    ready: drawn,
    top: EDGE,
    keep: at,
    bounds: () => ({ x: 0, y: 0, w: l?.width ?? 0, h: l?.height ?? 0 }),
    fit: (a, all) => {
      if (!l) return null
      const wide = (a.w - 2 * EDGE) / l.width
      const w = open && beside(a.w) >= (all ? 0.3 : READABLE) ? beside(a.w) : wide
      const high = (a.h - 2 * EDGE) / l.height
      const s = Math.min(1, all ? Math.max(0.15, Math.min(w, high)) : Math.max(w, READABLE))
      return { s, x: Math.max(EDGE, w === wide ? (a.w - l.width * s) / 2 : 0), y: EDGE }
    },
  })
  // A trace opens at its top, with the list where there is room beside it.
  useLayoutEffect(() => {
    setListing(!!area.current && beside(area.current.clientWidth) >= READABLE)
  }, [index, drawn]) // eslint-disable-line react-hooks/exhaustive-deps
  useLayoutEffect(() => refit(), [index, drawn, refit])
  useEffect(() => {
    if (at) bring(at)
  }, [at, bring, drawn])

  if (!t) {
    return (
      <div className="page">
        <p className="muted">This blueprint has no trace block {index + 1}.</p>
      </div>
    )
  }
  const n = doc.traces.length
  // A linked reference goes to its item; one of this block opens here,
  // though the address already names it.
  const followItem = (e: React.MouseEvent | React.KeyboardEvent) => {
    if ('key' in e && e.key !== 'Enter') return
    const ref = (e.target as HTMLElement).closest('[data-item]')?.getAttribute('data-item')
    if (!ref) return
    const step = node(t, ref)?.id ?? t.conditions?.find((c) => c.name === ref)?.node
    if (step) select(step)
    else showItem(ref, link)
  }
  // A comment being written is not closed by a stray click or Escape.
  const writing = () => [...(area.current?.querySelectorAll('textarea') ?? [])].some((x) => x.value.trim() !== '')
  const found = groupDivs(t.divergences.filter((d) => !NEUTRAL.has(d.class)))
  const warned = t.warnings?.length ?? 0
  const wide = pw >= widePreset(window.innerWidth)
  const says = [
    differText(found),
    warned > 0 && plural(warned, 'warning'),
  ].filter(Boolean)
  return (
    <LinkContext.Provider value={link}>
      <div
        className="graph-page"
        ref={page}
        onKeyDown={(e) => {
          if (e.key !== 'Escape' || writing()) return
          if (at) select(undefined)
          else setListing(false)
        }}
      >
        <h1 className="sr-only">Trace of “{doc.title}”</h1>
        <div className="trace-head">
          <div>
            <div className="trace-title">
              {t.title ?? 'Trace'} <span className="muted normal">· trace {index + 1} of {n}</span>
              {n > 1 && (
                <span className="trace-nav">
                  <a href={index > 0 ? traceHref(doc.rel, index - 1) : undefined} aria-disabled={index === 0} aria-label="Previous trace">
                    ‹
                  </a>
                  <a href={index < n - 1 ? traceHref(doc.rel, index + 1) : undefined} aria-disabled={index === n - 1} aria-label="Next trace">
                    ›
                  </a>
                </span>
              )}
            </div>
            <div className="muted small">{l ? counts(t, doc, false) : 'not a valid trace'}</div>
          </div>
          <span className="grow" />
          {drawn && (
            <>
              <button
                type="button"
                className={'gopen' + (says.length > 0 ? ' attention' : '')}
                aria-expanded={listing && !at}
                onClick={() => {
                  setListing(!listing || !!at)
                  select(undefined)
                }}
              >
                {says.length > 0 && <Icon name="attention" />}
                {says.join(' · ') || 'About this trace'}
                <Icon name={listing && !at ? 'up' : 'down'} />
              </button>
              <ZoomButtons zoom={zoom} fit={() => refit(true)} />
            </>
          )}
          <div className="seg" role="group" aria-label="Show">
            <button type="button" className={mode === 'diagram' ? 'on' : ''} aria-pressed={mode === 'diagram'} onClick={() => setMode('diagram')} disabled={!l}>
              Diagram
            </button>
            <button type="button" className={mode === 'source' ? 'on' : ''} aria-pressed={mode === 'source'} onClick={() => setMode('source')}>
              Source
            </button>
          </div>
        </div>
        {!drawn ? (
          <div className="trace-text">
            {!l ? (
              <TraceInvalid t={t} />
            ) : (
              <pre className="trace-source">
                <code>{t.source}</code>
              </pre>
            )}
          </div>
        ) : (
          <>
            <div
              className="graph-area"
              ref={area}
              {...handlers}
              onClick={(e) => {
                if (!dragged.current && !(e.target as Element).closest('.tnode, .gfloat') && !writing()) select(undefined)
              }}
            >
              <div
                className="graph-world"
                ref={world}
                onMouseOver={(e) => setHovered((e.target as Element).closest<HTMLElement>('.tnode')?.dataset.node ?? '')}
                onMouseLeave={() => setHovered('')}
                onFocus={onFocus}
              >
                <TraceDiagram t={t} doc={doc} selected={at} active={hovered || at} lit={lit} onSelect={(id) => !dragged.current && select(id === selected ? undefined : id)} />
              </div>
              {open && (
                <aside className="gfloat gpanel trace-side" aria-label={at ? 'Selected step' : 'What to look at'} style={{ '--trace-panel-w': `${pw}px` } as React.CSSProperties} onClick={followItem} onKeyDown={followItem}>
                  <Splitter width={pw} onSize={sized} />
                  <RefLayer doc={doc} className="trace-panel">
                    <div className="panel-bar">
                      <button type="button" className="small panel-wide" aria-pressed={wide} onClick={() => sized(wide ? DEFAULT_PANEL : widePreset(window.innerWidth))}>
                        {wide ? 'Narrow' : 'Widen'}
                      </button>
                      <button type="button" className="icon" aria-label="Close panel" onClick={() => (at ? select(undefined) : setListing(false))}>
                        <Icon name="close" />
                      </button>
                    </div>
                    {at ? <NodePanel t={t} doc={doc} id={at} reload={reload} /> : <Summary t={t} doc={doc} onSelect={select} />}
                  </RefLayer>
                </aside>
              )}
            </div>
            <div className="glegend">
              <span>
                <span className="legend-line" /> flow within a lane
              </span>
              {t.nodes?.some((x) => x.back?.length) && (
                <span>
                  <span className="legend-line is-back" /> the flow returns
                </span>
              )}
              <span>
                <span className="legend-line is-realizes" /> carries out
              </span>
              <span className="attention">
                <Icon name="attention" /> the lanes differ here: a question for review
              </span>
              <span className="grow" />
              <span>Select a step for its details and comments.</span>
            </div>
          </>
        )}
      </div>
    </LinkContext.Provider>
  )
}
