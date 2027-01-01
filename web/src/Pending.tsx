// Pending implementation (spec 6.21): what a domain says and the code does not
// keep yet, which plans an item comes from, and the owner's links. The states
// are the daemon's; the page only words them.
import { createContext, useContext, useEffect, useState } from 'react'
import { act } from './actions'
import { api, type Doc, type DomainEdits, type Entry, type GoalText, type ItemLink, type Origin, type Pending, type PlanChoice, type PlanSeen, type ProposeLine, type Standing, type WouldBe } from './api'
import { SideFold } from './Aids'
import { Menu, type MenuItem } from './Menu'
import { Modal } from './Modal'
import { shortName } from './scope'
import { docHref, localTime } from './util'

/** ReloadContext reloads the document after a change made deep in its page. */
export const ReloadContext = createContext<() => void>(() => {})

function PlanName({ p, beside }: { p: PlanSeen; beside?: boolean }) {
  if (p.doc) return <a href={docHref(p.doc)} target={beside ? '_blank' : undefined} rel={beside ? 'noreferrer' : undefined}>{p.title || p.doc}</a>
  return <span title={`${p.team}/${p.kalka_id}`}>{p.title || `a plan of ${p.team} that is not here`}</span>
}

const planName = (p: PlanSeen) => (p.title ? `“${p.title}”` : `a plan of ${p.team} that is not here`)

/** pendingText says a pending state in plain text, for a hover. */
export function pendingText(p: Pending): string {
  const until = p.until ? `\nUntil then: ${p.until}` : p.until_not_here ? `\nUntil then the text of v${p.until_not_here} holds, which is not here` : ''
  return `${p.case === 'retire' ? 'Retirement pending' : 'Pending'} implementation, by ${planName(p.plan)}${until}`
}

/** termStanding is what is known of a domain's term beyond its text. */
export function termStanding(doc: Doc, term: string, domain?: string): Standing | undefined {
  const all = doc.term_standing ?? {}
  const dm = doc.domain
  return domain ? all[`${domain}#${term}`] : dm ? (all[`${dm.name}#${term}`] ?? all[`${dm.team}/${dm.name}#${term}`]) : undefined
}

function PendingNote({ p, linked }: { p: Pending; linked?: boolean }) {
  return (
    <div className="pending-note">
      <span className="tbadge outline">{p.case === 'retire' ? 'retirement pending implementation' : 'pending implementation'}</span> by <PlanName p={p.plan} />
      {linked && byHand(p.case)}
      {p.until && <div>Until then: {p.until}</div>}
      {!p.until && p.until_not_here && <div>Until then the text of v{p.until_not_here} holds, which is not here.</div>}
    </div>
  )
}

/** WouldBeNote lists the open plans that want something else of an item. In a
 * dialog a plan opens beside it, so that nothing chosen there is lost. */
export function WouldBeNote({ b, beside }: { b?: WouldBe; beside?: boolean }) {
  const list = (said: string, plans: WouldBe['would_be_changed_by'] = []) =>
    plans.map((p, i) => (
      <div key={said + i} className="pending-note">
        <span className="tbadge outline">{said}</span> <PlanName p={p} beside={beside} />
        {p.text && <div>{p.text}</div>}
      </div>
    ))
  return (
    <>
      {list('would be changed by', b?.would_be_changed_by)}
      {list('would be retired by', b?.would_be_retired_by)}
    </>
  )
}

/** wouldBeText says it in a few words, for a line with little room. */
export const wouldBeText = (b: WouldBe) => (b.would_be_retired_by?.length ? 'would be retired' : b.would_be_changed_by?.length ? 'would be changed' : '')

const did = { new: 'brought by', change: 'changed by', retire: 'retired by' }
/** byHand says that an item is in none of the plan's for blocks. */
const byHand = (c?: Origin['case']) => (c === 'new' ? ', added at the adoption' : ', by hand at the adoption')

function OriginLine({ o }: { o: Origin }) {
  return (
    <li>
      {o.case && did[o.case] + ' '}
      <PlanName p={o} />
      {o.linked && byHand(o.case)}
      {o.implemented ? `, implemented ${o.implemented.slice(0, 10)}` : ', not implemented'}
    </li>
  )
}

/** ItemStanding says under a rule or a term of a domain whether the code keeps
 * it yet and which plans it comes from; its owner links it to one here. */
export function ItemStanding({ doc, name, s }: { doc: Doc; name: string; s?: Standing }) {
  const reload = useContext(ReloadContext)
  const [linking, setLinking] = useState(false)
  const [err, setErr] = useState('')
  const own = !!doc.domain?.can_adopt && !doc.domain.viewing
  const from = s?.from ?? []
  const last = from[from.length - 1]
  const pending = s?.pending
  // The plan it waits for is named by the note already.
  const before = pending ? from.slice(0, -1) : from
  if (!own && !pending && from.length === 0 && !(s && wouldBeText(s))) return null
  const run = (f: Promise<unknown>) => {
    setErr('')
    f.then(reload, (e: Error) => setErr(e.message))
  }
  const items: MenuItem[] = []
  if (last?.linked) items.push({ label: 'Unlink', sub: `it does not belong to ${planName(last)}`, action: 'domain.link', onSelect: () => run(api.link(doc.rel, name, '')) })
  else items.push({ label: 'Link to a plan…', sub: 'you changed it by hand for that plan', action: 'domain.link', onSelect: () => setLinking(true) })
  if (pending?.plan.kalka_id) {
    const id = pending.plan.kalka_id
    items.push({ label: 'Mark as implemented', sub: `says for ${planName(pending.plan)} that it is built, for all its items here`, action: 'doc.implemented', onSelect: () => run(api.implementedFor(doc.rel, id, true)) })
  }
  return (
    <div className="item-from">
      {pending && <PendingNote p={pending} linked={last?.linked} />}
      <WouldBeNote b={s} />
      {before.length > 0 && (
        <ul className="plain">
          {before.map((o, i) => (
            <OriginLine key={i} o={o} />
          ))}
        </ul>
      )}
      {own && <Menu label="⋯" title={`The plan of ${name}`} items={items} className="item-acts" />}
      {err && <div className="error-text">{err}</div>}
      {linking && (
        <LinkDialog
          doc={doc}
          item={name}
          onClose={() => setLinking(false)}
          onDone={() => {
            setLinking(false)
            reload()
          }}
        />
      )}
    </div>
  )
}

function LinkDialog({ doc, item, onClose, onDone }: { doc: Doc; item: string; onClose: () => void; onDone: () => void }) {
  const [plans, setPlans] = useState<PlanChoice[] | null>(null)
  const [plan, setPlan] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  useEffect(() => {
    let live = true
    api.linkPlans(doc.rel).then(
      (l) => live && setPlans(l),
      (e: Error) => live && setErr(e.message),
    )
    return () => {
      live = false
    }
  }, [doc.rel])
  const submit = async (ev: React.FormEvent) => {
    ev.preventDefault()
    setBusy(true)
    setErr('')
    try {
      await api.link(doc.rel, item, plan)
      onDone()
    } catch (e) {
      setErr((e as Error).message)
      setBusy(false)
    }
  }
  return (
    <Modal title={`Link ${item} to a plan`} busy={busy} onClose={onClose}>
      <form onSubmit={submit} className="seed-form">
        <p className="small muted">You changed it by hand for a plan. It is pending implementation until that plan is marked as implemented.</p>
        {plans?.length === 0 && <p>No approved plan held here stands on this domain.</p>}
        {!!plans?.length && (
          <label>
            Plan
            <select value={plan} disabled={busy} onChange={(e) => setPlan(e.target.value)}>
              <option value="">Choose a plan</option>
              {plans.map((p) => (
                <option key={p.kalka_id} value={p.kalka_id}>
                  {p.title}
                </option>
              ))}
            </select>
          </label>
        )}
        {err && <p className="error-text">{err}</p>}
        <div className="row end">
          <button type="button" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button type="submit" className="primary" {...act('domain.link')} disabled={busy || !plan}>
            Link
          </button>
        </div>
      </form>
    </Modal>
  )
}

/** HandEdits lists in the release dialog what was changed by hand, each with
 * the plan it belongs to. It asks for nothing: left alone, nothing is linked.
 * It writes nothing either: onLinks hears what differs from what the domain
 * says already, for the release to write. */
export function HandEdits({ doc, busy, onLinks }: { doc: Doc; busy?: boolean; onLinks: (l: ItemLink[]) => void }) {
  const [e, setEdits] = useState<DomainEdits | null>(null)
  const [plans, setPlans] = useState<Record<string, string>>({})
  useEffect(() => {
    let live = true
    api.domainEdits(doc.rel).then(
      (x) => live && setEdits(x),
      () => {}, // the release says what is wrong
    )
    return () => {
      live = false
    }
  }, [doc.rel])
  if (!e || e.edits.length === 0 || e.plans.length === 0) return null
  const planOf = (x: DomainEdits['edits'][number], of = plans) => of[x.name] ?? x.plan ?? ''
  const choose = (names: string[], plan: string) => {
    const now = { ...plans, ...Object.fromEntries(names.map((n) => [n, plan])) }
    setPlans(now)
    onLinks(e.edits.filter((x) => planOf(x, now) !== (x.plan ?? '')).map((x) => ({ item: x.name, plan: planOf(x, now) })))
  }
  // What was edited along with an adoption most likely belongs to its plan;
  // with none or several nobody can say.
  const adopted = e.plans.filter((p) => p.adopted)
  const left = adopted.length === 1 ? e.edits.filter((x) => planOf(x) !== adopted[0].kalka_id).map((x) => x.name) : []
  return (
    <fieldset className="incorporate hand-edits">
      <legend>Changed by hand since version {doc.domain?.version}</legend>
      <p className="small muted">What belongs to a plan is pending implementation until that plan is built. You can also say so later.</p>
      {e.edits.map((x) => (
        <div key={x.name} className="hand-edit">
          <label>
            <span>
              <span className="item-id">{x.name}</span> <small className="muted">{x.case === 'new' ? 'new' : x.case === 'change' ? 'changed' : 'retired'}</small>
            </span>
            <select aria-label={`${x.name} belongs to a plan`} value={planOf(x)} disabled={busy} {...act('domain.link')} onChange={(ev) => choose([x.name], ev.target.value)}>
              <option value="">Belongs to no plan</option>
              {e.plans.map((p) => (
                <option key={p.kalka_id} value={p.kalka_id}>
                  {p.title}
                </option>
              ))}
            </select>
          </label>
          <pre className="linediff">
            {x.was && (
              <div className="diff-out">
                <span className="diff-mark">− </span>
                {x.was}
              </div>
            )}
            {x.now && (
              <div className="diff-in">
                <span className="diff-mark">+ </span>
                {x.now}
              </div>
            )}
          </pre>
        </div>
      ))}
      {left.length > 1 && (
        <button type="button" className="link small" disabled={busy} onClick={() => choose(left, adopted[0].kalka_id)}>
          All to “{adopted[0].title}”
        </button>
      )}
    </fieldset>
  )
}

/** RetiredPanel lists beside a domain what it no longer says and the code
 * still keeps. */
export function RetiredPanel({ doc, open }: { doc: Doc; open: boolean }) {
  const rs = doc.domain?.retired ?? []
  if (rs.length === 0) return null
  return (
    <SideFold icon="invariant" tone="domain" name="Retired, not implemented yet" title="Rules and terms this domain no longer has; the code still keeps them until the plan is built" count={rs.length} open={open}>
      {rs.map((r) => (
        <div key={r.name} className="retired-item">
          <span className="item-id">{r.name}</span>
          <ItemStanding doc={doc} name={r.name} s={{ pending: r.pending }} />
        </div>
      ))}
    </SideFold>
  )
}

/** SinceLine tells the domain's owner which plans were built after its latest
 * release: its prose may no longer be true. */
export function SinceLine({ doc }: { doc: Doc }) {
  const since = doc.domain?.implemented_since ?? []
  if (since.length === 0 || doc.domain?.viewing) return null
  return (
    <div className="doc-head-line">
      {since.length === 1 ? '1 plan was' : `${since.length} plans were`} implemented since version {doc.domain!.version}:{' '}
      {since.map((c, i) => (
        <span key={c.rel}>
          {i > 0 && ', '}
          <a href={docHref(c.rel!)}>{c.title}</a>
        </span>
      ))}
      . Is the text of the domain still true?
    </div>
  )
}

/** PlanGoals shows a plan's goals where its items are decided: to read only. */
export function PlanGoals({ goals }: { goals?: GoalText[] }) {
  if (!goals?.length) return null
  return (
    <section className="plan-goals" aria-label="The plan's goals">
      <h4>The plan's goals</h4>
      <ul className="plain">
        {goals.map((g) => (
          <li key={g.id}>
            <span className="item-id">{g.id}</span> {g.text}
          </li>
        ))}
      </ul>
      <p className="small muted">Is a rule missing for one? Add it by hand before the release and link it to the plan, or its owner puts it in a for block.</p>
    </section>
  )
}

/** ToldLines says which domains know now whether the plan is implemented. */
export function ToldLines({ lines }: { lines: ProposeLine[] }) {
  return (
    <ul>
      {lines.map((l) => (
        <li key={l.domain ?? l.node}>
          <b>{l.domain ?? l.node}</b>: {l.skipped ? `not told: ${l.skipped}` : 'told'}
        </li>
      ))}
    </ul>
  )
}

/** PendingLine is a linked or an implemented entry in the review log. */
export function PendingLine({ e }: { e: Entry }) {
  const x = e.pending!
  const title = x.plan_title || x.plan?.slice(0, 8)
  const name = x.plan_rel ? <a href={docHref(x.plan_rel)}>{title}</a> : title
  return (
    <div className={'version-line' + (x.ignored ? ' ignored' : '')} id={'e-' + e.id}>
      {e.kind === 'linked' ? (
        <>
          <b>{x.undone ? 'Unlinked' : 'Linked'}</b> {x.item} {!x.undone && <>to {name}</>}
        </>
      ) : (
        <>
          <b>{x.undone ? 'No longer implemented:' : 'Implemented:'}</b> {name}
        </>
      )}{' '}
      · {localTime(e.timestamp)} · {shortName(e.author)}
      {x.ignored && <span className="warn-text"> · ignored: {x.ignored}</span>}
    </div>
  )
}
