// Trace view (spec 11.1, 6.10): a trace block as lanes side by side, the
// divergences the daemon computed, and a side panel with node details.
// Layout is computed in traceLayout.ts; nothing is saved.
import { useEffect, useMemo, useRef, useState } from 'react'
import { GuardsList, invariantOf, Linked, LinkContext, linkerOf, showItem, termFor, useLink } from './Aids'
import { ownNodes } from './Goals'
import type { Doc, Entry, RefView, Trace, TraceNode, TraceProblem } from './api'
import { Composer, EntryCard } from './Review'
import { inProject, readOnly } from './readonly'
import { clampWidth, DEFAULT_PANEL, loadWidth, saveWidth, widePreset } from './panelWidth'
import { RefBox, RefLayer } from './refs'
import { ASSUME_LINE, CARD_W, groupDivs, layout, usesContracts, type Grouped, type Layout } from './traceLayout'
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
  contracts,
}: {
  t: Trace
  p: Layout['placed'] extends Map<string, infer V> ? V : never
  doc: Doc
  selected: boolean
  lit?: Highlight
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
    <button type="button" className={cls} style={style} onClick={() => onSelect(n.id)} aria-pressed={selected}>
      {body}
    </button>
  )
}

// TraceDiagram draws one valid block. scale shrinks it; onSelect makes the
// nodes buttons.
export function TraceDiagram({
  t,
  doc,
  scale = 1,
  selected,
  onSelect,
  lit,
}: {
  t: Trace
  doc: Doc
  scale?: number
  selected?: string
  lit?: Highlight
  onSelect?: (id: string) => void
}) {
  const l = useMemo(() => layout(t), [t])
  const contracts = usesContracts(t)
  const text = (name: string) => t.conditions?.find((c) => c.name === name)?.text
  return (
    <div className="tdiagram-outer" style={{ width: l.width * scale, height: l.height * scale }}>
      <div className="tdiagram" style={{ width: l.width, height: l.height, transform: `scale(${scale})` }}>
        {l.lanes.map((ln) => (
          <div key={ln.name} className="tlane" style={{ left: ln.x, width: 440, height: l.height }}>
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
          <defs>
            <marker id="tarrow" orient="auto" markerWidth="8" markerHeight="8" refX="4" refY="4">
              <path d="M0 0 L8 4 L0 8 Z" className="tarrow-head" />
            </marker>
          </defs>
          {l.edges.map((e, i) => (
            <path key={i} d={e.d} className={'t' + e.kind} markerEnd={e.kind === 'realizes' ? undefined : 'url(#tarrow)'} />
          ))}
        </svg>
        {l.edges
          .filter((e) => e.label)
          .map((e, i) => (
            <div key={i} className="tedge-label" style={{ left: e.lx, top: (e.ly ?? 0) - 8 }}>
              {e.label}
            </div>
          ))}
        {[...l.placed.values()].map((p) => (
          <NodeCard key={p.node.id} t={t} p={p} doc={doc} selected={selected === p.node.id} onSelect={onSelect} lit={lit} contracts={contracts} />
        ))}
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

function counts(t: Trace, doc: Doc): string {
  const nodes = t.nodes ?? []
  const links = nodes.reduce((a, n) => a + (n.realizes?.length ?? 0), 0)
  const stale = t.divergences.filter((d) => d.class === 'stale').length
  const shown = groupDivs(t.divergences.filter((d) => !NEUTRAL.has(d.class)))
  const found = shown.some((d) => CONTRACT.has(d.class)) ? `${shown.length} to look at` : plural(t.graph, 'difference')
  const parts = [plural(nodes.length, 'step'), plural(links, 'link'), found]
  if (stale) parts.push(plural(stale, 'changed link'))
  const c = nodeEntries(doc, t).length
  if (c) parts.push(plural(c, 'comment'))
  return parts.join(' · ')
}

// TraceInline is the reduced block in the linear review.
export function TraceInline({ t, doc }: { t: Trace; doc: Doc }) {
  const box = useRef<HTMLDivElement>(null)
  // Never so small that a step cannot be read: a wide trace scrolls.
  const [scale, setScale] = useState(0.75)
  useEffect(() => {
    const el = box.current
    if (!el || !t.nodes) return
    const w = layout(t).width
    const fit = () => setScale(Math.max(0.72, Math.min(0.9, el.clientWidth / w)))
    fit()
    const ro = new ResizeObserver(fit)
    ro.observe(el)
    return () => ro.disconnect()
  }, [t])
  if (!t.nodes) return <TraceInvalid t={t} />
  const href = traceHref(doc.rel, t.index)
  return (
    <figure className="tinline">
      <figcaption>
        <span className="muted small">
          Trace · {counts(t, doc)}
        </span>
        <a href={href}>Open trace view →</a>
      </figcaption>
      <div className="tinline-scroll" ref={box}>
        <TraceDiagram t={t} doc={doc} scale={scale} onSelect={(id) => (location.hash = href + '?node=' + encodeURIComponent(id))} />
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

function NodePanel({ t, doc, id, onClose, reload }: { t: Trace; doc: Doc; id: string; onClose: () => void; reload: () => void }) {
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
        <span className="grow" />
        <button type="button" className="icon" aria-label="Close panel" onClick={onClose}>
          ×
        </button>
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

const ZOOMS = [0.4, 0.5, 0.6, 0.75, 0.9, 1, 1.25, 1.5]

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

// TracePage is the full trace view of block `index`.
export function TracePage({ doc, index, nodeId, reload }: { doc: Doc; index: number; nodeId?: string; reload: () => void }) {
  const t = doc.traces[index]
  const [mode, setMode] = useState<'diagram' | 'source'>('diagram')
  const [scale, setScale] = useState(1)
  const [selected, setSelected] = useState<string | undefined>(nodeId)
  const area = useRef<HTMLDivElement>(null)
  // The difference picked in the summary, lit up in the diagram.
  const [picked, setPicked] = useState<Grouped>()
  const lit = useMemo(() => picked && highlightOf(picked), [picked])
  const select = (id?: string, d?: Grouped) => {
    setSelected(id)
    setPicked(d)
  }
  useEffect(() => select(nodeId), [nodeId, index])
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

  const fit = () => {
    if (!t?.nodes || !area.current) return
    const l = layout(t)
    const s = Math.min(1, (area.current.clientWidth - 32) / l.width)
    setScale(Math.max(0.3, Math.round(s * 100) / 100))
  }
  useEffect(fit, [index]) // eslint-disable-line react-hooks/exhaustive-deps

  if (!t) {
    return (
      <div className="page">
        <p className="muted">This blueprint has no trace block {index + 1}.</p>
      </div>
    )
  }
  const zoom = (dir: 1 | -1) => {
    const i = ZOOMS.findIndex((z) => z >= scale - 0.001)
    const j = Math.min(ZOOMS.length - 1, Math.max(0, (i < 0 ? ZOOMS.length - 1 : i) + dir))
    setScale(ZOOMS[j])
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
  return (
    <LinkContext.Provider value={link}>
    <div className="trace-page" style={{ '--trace-panel-w': `${pw}px` } as React.CSSProperties}>
      <h1 className="sr-only">Trace of “{doc.title}”</h1>
      <div className="trace-main">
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
            <div className="muted small">{t.nodes ? counts(t, doc) : 'not a valid trace'}</div>
          </div>
          <div className="seg" role="group" aria-label="Show">
            <button type="button" className={mode === 'diagram' ? 'on' : ''} onClick={() => setMode('diagram')} disabled={!t.nodes}>
              Diagram
            </button>
            <button type="button" className={mode === 'source' ? 'on' : ''} onClick={() => setMode('source')}>
              Source
            </button>
          </div>
        </div>
        <div className="trace-area" ref={area}>
          {!t.nodes ? (
            <TraceInvalid t={t} />
          ) : mode === 'source' ? (
            <pre className="trace-source">
              <code>{t.source}</code>
            </pre>
          ) : (
            <TraceDiagram t={t} doc={doc} scale={scale} selected={selected} lit={lit} onSelect={(id) => select(id === selected ? undefined : id)} />
          )}
        </div>
        {t.nodes && mode === 'diagram' && (
          <div className="trace-foot">
            <div className="seg">
              <button type="button" aria-label="Zoom in" onClick={() => zoom(1)}>
                +
              </button>
              <button type="button" aria-label="Zoom out" onClick={() => zoom(-1)}>
                −
              </button>
              <button type="button" onClick={fit}>
                Fit
              </button>
            </div>
            <div className="legend">
              <span>
                <b>→</b> flow within a lane
              </span>
              <span>
                <b>↺</b> back: the flow returns
              </span>
              <span>
                <span className="legend-dash">- - -</span> carries out
              </span>
              {t.nodes.some((n) => n.change) && (
                <span>
                  <span className="tbadge chg chg-new">new</span> <span className="tbadge chg chg-modified">modified</span>{' '}
                  <span className="tbadge chg chg-removed">removed</span> planned change
                </span>
              )}
              <span>
                <span className="legend-div">orange</span> where the lanes differ: a question for review
              </span>
              <span>click a step for details and comments</span>
            </div>
          </div>
        )}
      </div>
      {t.nodes && (
        <div className="trace-side" onClick={followItem} onKeyDown={followItem}>
          <Splitter width={pw} onSize={sized} />
          <RefLayer doc={doc} className="trace-panel">
            <div className="panel-bar">
              <button type="button" className="small" aria-pressed={pw >= widePreset(window.innerWidth)} onClick={() => sized(pw >= widePreset(window.innerWidth) ? DEFAULT_PANEL : widePreset(window.innerWidth))}>
                {pw >= widePreset(window.innerWidth) ? 'Narrow' : 'Widen'}
              </button>
            </div>
            {selected && node(t, selected) ? (
              <NodePanel t={t} doc={doc} id={selected} onClose={() => select(undefined)} reload={reload} />
            ) : (
              <Summary t={t} doc={doc} onSelect={select} />
            )}
          </RefLayer>
        </div>
      )}
    </div>
    </LinkContext.Provider>
  )
}
