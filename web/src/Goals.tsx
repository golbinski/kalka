// The plan graph in the document view (spec 6.18, 11.1): a goals block
// drawn as goals, each with what realizes it: goals of this document or
// of the documents below, and trace steps of the first lane. kalka says
// only what is written; "unclaimed" shows only where something is meant
// to realize the goal (P010), never on the acceptance level.
import type { ReactNode } from 'react'
import { CodeWithNote, ItemRefLink, Linked } from './Aids'
import type { Doc, GoalNode, GoalState } from './api'
import { goalNodes } from './goalTree'
import { docHref, plural } from './util'

const STATE: Record<GoalState, { label: string; title: string; tone: string }> = {
  unclaimed: { label: 'unclaimed', title: 'Nothing realizes it yet', tone: 'div' },
  claimed: { label: 'claimed', title: 'A goal or a trace step realizes it', tone: 'outline' },
}

export function StateBadge({ state }: { state?: GoalState }) {
  const s = state ? STATE[state] : undefined
  if (!s) return null
  return (
    <span className={'tbadge goal-state ' + s.tone} title={s.title}>
      {s.label}
    </span>
  )
}

/** unrealized: the goal is unclaimed where something is meant to
 * realize it, as P010 says. */
export function unrealized(doc: Doc, n: GoalNode): boolean {
  return n.kind === 'goal' && n.state === 'unclaimed' && doc.problems.some((p) => p.rule === 'P010' && p.node === n.id)
}

/** shownState is the badge a goal gets: claimed, or unclaimed where P010
 * says so; nothing on the acceptance level. */
const shownState = (doc: Doc, n: GoalNode): GoalState | undefined => (n.state === 'claimed' || unrealized(doc, n) ? n.state : undefined)

/** ownNodes are the document's own goals in the plan view's tree, at the
 * top level and under its own goals, each once: a goal realizing two own
 * goals is under both. */
export function ownNodes(doc: Doc): GoalNode[] {
  const out = new Map<string, GoalNode>()
  // Below a goal of the document, the first time it comes.
  const first = (n: GoalNode) => {
    if (!n.own || n.kind !== 'goal' || out.has(n.id)) return false
    out.set(n.id, n)
    return true
  }
  for (const _ of goalNodes(doc.plan?.goals ?? [], first));
  return [...out.values()]
}

const nodeKey = (n: GoalNode) => (n.doc ?? '') + ' ' + n.kind + ' ' + n.id

/** fullNodes are the goals of the tree where it lists their claimants. */
function fullNodes(ns: GoalNode[]): Map<string, GoalNode> {
  const out = new Map<string, GoalNode>()
  for (const n of goalNodes(ns)) if (n.kind === 'goal' && !n.repeat && !out.has(nodeKey(n))) out.set(nodeKey(n), n)
  return out
}

// How many levels of other documents' goals a card draws below its goal.
const DRAWN_LEVELS = 32

/** claimants is the tree of what claims a goal, from other documents. A
 * goal met again (drawn) says that it is shown above, and one below the last
 * level drawn that there is more. It is a function, not
 * a component, so that the block draws it in order in one go. */
function claimants(doc: Doc, nodes: GoalNode[], full: Map<string, GoalNode>, drawn: Set<string>, level = 1): ReactNode {
  const rels = new Map((doc.plan?.children ?? []).map((c) => [c.kalka_id || 'file:' + c.rel, c.rel]))
  if (nodes.length === 0) return null
  return (
    <ul className="plain goal-claimants">
      {nodes.map((n) => {
        const rel = n.doc ? rels.get(n.doc) : undefined
        const where = (n.issue ? n.issue.replace(/^[a-z]+:/, '') + ' ' : '') + (n.title ?? '')
        const below = (full.get(nodeKey(n))?.claimants ?? []).filter((c) => !c.own || !n.own)
        const again = drawn.has(nodeKey(n))
        drawn.add(nodeKey(n))
        return (
          <li key={nodeKey(n)}>
            {n.state === 'claimed' && <StateBadge state={n.state} />} {n.kind === 'step' && <span className="muted small">step</span>} <span className="mono">{n.id}</span> <Linked text={n.text} />{' '}
            {!n.own && (
              <span className="muted small">
                · {rel ? <a href={docHref(rel)}>{where}</a> : where}
              </span>
            )}
            {below.length > 0 && (again || level >= DRAWN_LEVELS) ? (
              <span className="muted small"> · {again ? 'shown above' : 'more below'}</span>
            ) : (
              claimants(doc, below, full, drawn, level + 1)
            )}
          </li>
        )
      })}
    </ul>
  )
}

/** GoalsBlock draws a goals block of the body: each goal a
 * comment anchor, with its state; a block with no items read stays code. */
export function GoalsBlock({
  doc,
  line,
  end,
  source,
  onComment,
}: {
  doc: Doc
  line: number
  end: number
  source: string
  onComment?: (anchor: string) => void
}) {
  const items = ownNodes(doc).filter((n) => (n.line ?? 0) > line && (n.line ?? 0) < end)
  if (items.length === 0) return <CodeWithNote source={source} />
  const full = fullNodes(doc.plan?.goals ?? [])
  const drawn = new Set<string>()
  return (
    <div className="goals-block">
      {items.map((n) => {
        const anchor = n.section ? `${n.section}#${n.id}` : ''
        const notes = anchor ? doc.entries.filter((e) => e.anchor === anchor && e.kind !== 'release' && e.kind !== 'budded').length : 0
        const others = (n.claimants ?? []).filter((c) => !c.own && c.kind === 'goal')
        const steps = (n.claimants ?? []).filter((c) => c.own && c.kind === 'step')
        return (
          <div key={n.kind + n.id} className={'goal-card ' + n.kind} id={'goal-' + n.id}>
            <div className="row center">
              <span className="muted small">Goal</span>
              <span className="mono b">{n.id}</span>
              <StateBadge state={shownState(doc, n)} />
              {(n.realizes ?? []).length > 0 && (
                <span className="muted small">
                  realizes{' '}
                  {n.realizes!.map((r, i) => (
                    <span key={r}>
                      {i > 0 && ', '}
                      <ItemRefLink doc={doc} refName={r} />
                    </span>
                  ))}
                </span>
              )}
              <span className="grow" />
              {notes > 0 && <span className="muted small">{plural(notes, 'comment')}</span>}
              {onComment && anchor && (
                <button type="button" className="link small" onClick={() => onComment(anchor)} aria-label={`Comment on ${n.kind} ${n.id}`}>
                  + Comment
                </button>
              )}
            </div>
            <div className="goal-text">
              <Linked text={n.text} />
            </div>
            {steps.length > 0 && <div className="small muted">Realized by trace step {steps.map((c) => c.id).join(', ')}</div>}
            {claimants(doc, others, full, drawn)}
          </div>
        )
      })}
    </div>
  )
}
