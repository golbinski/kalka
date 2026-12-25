// The plan graph in the document view (spec 6.18, 11.1): a goals block
// drawn as goals, each with what realizes it: goals of this document or
// of the documents below, and trace steps of the first lane. kalka says
// only what is written; that nothing realizes a goal shows only where
// something is meant to (goal-unclaimed), never on the acceptance level.
import type { ReactNode } from 'react'
import { CodeWithNote, CommentButton, ItemRefLink, notesOn, useLinked } from './Aids'
import type { Doc, GoalNode, GoalState } from './api'
import type { Fact } from './docstate'
import { goalNodes } from './goalTree'
import { Icon } from './icons'
import { Kw } from './Kw'
import { atHref, plural } from './util'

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
 * realize it, as goal-unclaimed says. */
export function unrealized(doc: Doc, n: GoalNode): boolean {
  return n.kind === 'goal' && n.state === 'unclaimed' && doc.problems.some((p) => p.rule === 'goal-unclaimed' && p.node === n.id)
}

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

/** goalsFact sums up the document's goals for its header: how many nothing
 * realizes, where something is meant to. */
export function goalsFact(doc: Doc): Fact | undefined {
  if (!doc.plan || doc.domain) return undefined
  const own = ownNodes(doc)
  if (own.length === 0) return undefined
  const open = own.filter((n) => unrealized(doc, n)).length
  if (open > 0) return { icon: 'goal', text: own.length === 1 ? '1 goal, unclaimed' : `${open} of ${own.length} goals unclaimed`, title: 'Unclaimed: nothing realizes it yet', flag: true }
  const all = own.every((n) => n.state === 'claimed') ? (own.length === 1 ? ', claimed' : own.length === 2 ? ', both claimed' : ', all claimed') : ''
  return { icon: 'goal', text: plural(own.length, 'goal') + all, title: all ? 'Claimed: a goal or a trace step realizes it' : undefined }
}

/** issueKey is an issue without its tracker's name: DEV-123. */
const issueKey = (issue: string) => issue.replace(/^[a-z]+:/, '')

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
        const where = n.issue ? issueKey(n.issue) : (n.title ?? '')
        const name = (n.own ? '' : where + ', ') + n.kind + ' ' + n.id
        const below = (full.get(nodeKey(n))?.claimants ?? []).filter((c) => !c.own || !n.own)
        const again = drawn.has(nodeKey(n))
        drawn.add(nodeKey(n))
        return (
          <li key={nodeKey(n)}>
            {rel && !n.own ? (
              <a href={n.kind === 'goal' ? atHref(rel, 'goal-' + n.id) : atHref(rel, n.section ? 's-' + n.section : '')} title={n.title}>
                {name}
              </a>
            ) : (
              <span title={n.title}>{name}</span>
            )}
            : {n.text}
            {below.length > 0 && (again || level >= DRAWN_LEVELS) ? (
              <span> · {again ? 'shown above' : 'more below'}</span>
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
  const texts = useLinked(items.map((n) => n.text))
  // Whose goals parent#… names, as the plan calls it.
  const up = doc.plan?.path[doc.plan.path.length - 1]
  const upName = up && (up.issue ? issueKey(up.issue) : up.title)
  if (items.length === 0) return <CodeWithNote source={source} />
  const full = fullNodes(doc.plan?.goals ?? [])
  const drawn = new Set<string>()
  return (
    <div className="goals-block">
      {items.map((n, i) => {
        const anchor = n.section ? `${n.section}#${n.id}` : ''
        const notes = notesOn(doc.entries, anchor)
        const others = (n.claimants ?? []).filter((c) => !c.own && c.kind === 'goal')
        const steps = (n.claimants ?? []).filter((c) => c.own && c.kind === 'step')
        return (
          <div key={n.kind + n.id} className="item-row goal-card" id={'goal-' + n.id}>
            <Icon name="goal" />
            <div className="item-text">
              <span className="item-id">{n.id}</span> <span dangerouslySetInnerHTML={{ __html: texts[i] }} />
            </div>
            <div className="item-more">
              {(n.realizes ?? []).length > 0 && (
                <div>
                  <Kw k="realizes" />{' '}
                  {n.realizes!.map((r, j) => (
                    <span key={r}>
                      {j > 0 && ', '}
                      <ItemRefLink doc={doc} refName={r} label={upName && r.startsWith('parent#') ? `${upName}, goal ${r.slice(7)}` : undefined} />
                    </span>
                  ))}
                </div>
              )}
              {unrealized(doc, n) && (
                <div className="flag">
                  <Icon name="attention" /> Nothing realizes it yet
                </div>
              )}
              {steps.length > 0 && (
                <div>
                  realized by {steps.length === 1 ? 'step' : 'steps'} {steps.map((c) => c.id).join(', ')}
                </div>
              )}
              {others.length > 0 && <div>realized by</div>}
              {claimants(doc, others, full, drawn)}
              {notes > 0 && <div>{plural(notes, 'comment')}</div>}
            </div>
            {onComment && anchor && <CommentButton what={`goal ${n.id}`} onClick={() => onComment(anchor)} />}
          </div>
        )
      })}
    </div>
  )
}
