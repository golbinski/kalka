// Adoption (spec 6.21): the proposals filed on a domain, what became of
// each, and the owner's Decide… dialog. The daemon computes the states
// from the review log; the page lists them and never computes one.
import { useEffect, useState } from 'react'
import { act } from './actions'
import { api, type AdoptSource, type Doc, type GoalText, type ProposalItem, type ProposalView, type ProposeLine, type WouldBe } from './api'
import { SideFold } from './Aids'
import { Modal } from './Modal'
import { PlanGoals, WouldBeNote } from './Pending'
import { docHref, plural } from './util'

/** proposalState words where a proposal stands. */
export function proposalState(p: ProposalView): string {
  if (p.superseded) return 'superseded'
  if (p.open) return 'open'
  if (p.stamped) return `${p.outcome}, released in v${p.stamped}`
  if (p.outcome === 'declined') return 'declined'
  return `${p.outcome}, not released yet`
}

function itemLabel(it: ProposalItem): string {
  const what = it.case === 'new' ? 'new' : it.case === 'change' ? `change${it.base ? ' of v' + it.base : ''}` : 'retires'
  return `${it.kind} ${it.name} · ${what}`
}

function Source({ p }: { p: ProposalView }) {
  if (p.proposal.direct) return <>direct, by {p.author}</>
  const name = p.source_title ?? p.proposal.source_id?.slice(0, 12)
  return (
    <>
      from {p.source_rel ? <a href={docHref(p.source_rel)}>{name}</a> : name} v{p.proposal.source_version} ({p.proposal.source_team}), by {p.author}
    </>
  )
}

/** proposalsOf parts a domain's proposals: those that wait for somebody, open
 * ones first, and the settled ones, the latest first. A decided one waits for
 * the owner's release. */
function proposalsOf(doc: Doc): { waiting: ProposalView[]; settled: ProposalView[] } {
  const dm = doc.domain
  if (!dm || dm.viewing) return { waiting: [], settled: [] }
  const ps = (dm.proposals ?? []).filter((p) => !p.superseded)
  const decided = ps.filter((p) => !p.open).reverse()
  const toRelease = (p: ProposalView) => !!dm.can_adopt && !p.stamped && p.outcome !== 'declined'
  return { waiting: [...ps.filter((p) => p.open), ...decided.filter(toRelease)], settled: decided.filter((p) => !toRelease(p)) }
}

function ProposalFold({ p, onDecide }: { p: ProposalView; onDecide?: () => void }) {
  return (
    <details open={p.open}>
      <summary>
        <span className={'tbadge ' + (p.open ? 'warn' : p.outcome === 'declined' ? 'outline' : 'ok')}>{proposalState(p)}</span> {plural(p.proposal.items.length, 'item')}{' '}
        <Source p={p} /> <span className="muted small">{p.at.slice(0, 10)}</span>
        {onDecide && (
          <button type="button" className="primary small" {...act('domain.adopt')} onClick={onDecide}>
            Decide…
          </button>
        )}
      </summary>
      <ul className="proposal-items">
        {p.proposal.items.map((it) => {
          const d = p.decision?.items.find((x) => x.name === it.name)
          return (
            <li key={it.name}>
              <div className="small">
                {itemLabel(it)}
                {d && (d.adopted ? ` — adopted as ${d.as}` : ` — declined${d.reason ? ': ' + d.reason : ''}`)}
              </div>
              {it.case !== 'retire' && <pre className="small">{it.text}</pre>}
            </li>
          )
        })}
      </ul>
    </details>
  )
}

/** Proposals lists on top of a domain what waits: open proposals, with
 * Decide… for its owner, and the owner's decisions that are not released. */
export function Proposals({ doc, reload }: { doc: Doc; reload: () => void }) {
  const [deciding, setDeciding] = useState<ProposalView | null>(null)
  const { waiting } = proposalsOf(doc)
  const open = waiting.filter((p) => p.open).length
  if (waiting.length === 0) return null
  return (
    <section className="proposals" aria-label="Proposals">
      <h3>
        Proposals {open > 0 && <span className="muted small">{plural(open, 'open')}</span>}
      </h3>
      {waiting.map((p) => (
        <ProposalFold key={p.id} p={p} onDecide={p.open && doc.domain!.can_adopt ? () => setDeciding(p) : undefined} />
      ))}
      {deciding && (
        <DecideDialog
          doc={doc}
          p={deciding}
          onClose={() => setDeciding(null)}
          onDone={() => {
            setDeciding(null)
            reload()
          }}
        />
      )}
    </section>
  )
}

/** DecidedPanel lists beside a domain the proposals that wait for nobody. */
export function DecidedPanel({ doc }: { doc: Doc }) {
  const { settled } = proposalsOf(doc)
  if (settled.length === 0) return null
  return (
    <SideFold icon="version" tone="domain" name="Decided proposals" title="What was proposed to this domain, and what became of it, the latest first" count={settled.length} open={false}>
      <div className="proposals">
        {settled.map((p) => (
          <ProposalFold key={p.id} p={p} />
        ))}
      </div>
    </SideFold>
  )
}

/** useChoices is the owner's answer per item: adopt, with the name a new
 * invariant gets, or decline with a reason. */
function useChoices(items: ProposalItem[], others?: Record<string, WouldBe>) {
  const [declined, setDeclined] = useState<Record<string, boolean>>({})
  const [ids, setIds] = useState<Record<string, string>>({})
  const [reasons, setReasons] = useState<Record<string, string>>({})
  const answer = (): [Record<string, string>, Record<string, string>] => {
    const a: Record<string, string> = {}
    const d: Record<string, string> = {}
    for (const it of items) {
      if (declined[it.name]) d[it.name] = reasons[it.name]?.trim() ?? ''
      else a[it.name] = ids[it.name]?.trim() ?? ''
    }
    return [a, d]
  }
  const fields = items.map((it) => (
    <fieldset key={it.name} className="decide-item">
      <legend>{itemLabel(it)}</legend>
      {it.case !== 'retire' && <pre className="small">{it.text}</pre>}
      {others?.[it.name] && (
        <div className="small" role="note">
          Another open plan wants something else. Only one can hold.
          <WouldBeNote b={others[it.name]} beside />
        </div>
      )}
      <label>
        <input type="radio" checked={!declined[it.name]} onChange={() => setDeclined({ ...declined, [it.name]: false })} /> Adopt
      </label>
      {!declined[it.name] && it.kind === 'invariant' && it.case === 'new' && (
        <input placeholder={`Name (empty: ${it.name})`} aria-label={`Name for ${it.name}`} value={ids[it.name] ?? ''} onChange={(e) => setIds({ ...ids, [it.name]: e.target.value })} />
      )}
      <label>
        <input type="radio" checked={!!declined[it.name]} onChange={() => setDeclined({ ...declined, [it.name]: true })} /> Decline
      </label>
      {declined[it.name] && (
        <input placeholder="Why (optional)" aria-label={`Reason for ${it.name}`} value={reasons[it.name] ?? ''} onChange={(e) => setReasons({ ...reasons, [it.name]: e.target.value })} />
      )}
    </fieldset>
  ))
  return { fields, answer }
}

/** AdoptForm decides on items: a proposal's, or a blueprint's. */
function AdoptForm({ items, others, goals, send, onClose, onDone, setBusy: tell }: { items: ProposalItem[]; others?: Record<string, WouldBe>; goals?: GoalText[]; send: (adopt: Record<string, string>, decline: Record<string, string>) => Promise<unknown>; onClose: () => void; onDone: () => void; setBusy: (b: boolean) => void }) {
  const { fields, answer } = useChoices(items, others)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const set = (b: boolean) => {
    setBusy(b)
    tell(b)
  }
  const submit = async (ev: React.FormEvent) => {
    ev.preventDefault()
    set(true)
    setErr('')
    try {
      await send(...answer())
      onDone()
    } catch (e) {
      setErr((e as Error).message)
      set(false)
    }
  }
  return (
    <form onSubmit={submit}>
      <p className="small muted">
        Adopted items are written into this domain as unreleased edits; review them, then release. The decision is final: a changed item comes back as a new proposal.
      </p>
      {fields}
      <PlanGoals goals={goals} />
      {err && <p className="error-text">{err}</p>}
      <div className="row end">
        <button type="button" onClick={onClose} disabled={busy}>
          Cancel
        </button>
        <button type="submit" className="primary" {...act('domain.adopt')} disabled={busy}>
          Decide
        </button>
      </div>
    </form>
  )
}

/** DecideDialog is the owner's answer to one proposal. */
export function DecideDialog({ doc, p, onClose, onDone }: { doc: Doc; p: ProposalView; onClose: () => void; onDone: () => void }) {
  const [busy, setBusy] = useState(false)
  return (
    <Modal title="Decide on the proposal" busy={busy} wide onClose={onClose}>
      <AdoptForm items={p.proposal.items} others={p.others} goals={p.goals} send={(a, d) => api.adopt(doc.rel, p.id, a, d)} onClose={onClose} onDone={onDone} setBusy={setBusy} />
    </Modal>
  )
}

/** AdoptFromDialog lets the domain's owner start from an approved blueprint
 * that was not proposed: the proposal and the decision are written together. */
export function AdoptFromDialog({ doc, onClose, onDone }: { doc: Doc; onClose: () => void; onDone: () => void }) {
  const [sources, setSources] = useState<AdoptSource[] | null>(null)
  const [id, setID] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  useEffect(() => {
    let live = true
    api
      .adoptSources(doc.rel)
      .then((s) => {
        if (!live) return
        setSources(s)
        setID(s[0]?.kalka_id ?? '')
      })
      .catch((e: Error) => live && setErr(e.message))
    return () => {
      live = false
    }
  }, [doc.rel])
  const src = sources?.find((s) => s.kalka_id === id)
  return (
    <Modal title={`Adopt from a blueprint into ${doc.domain!.name}`} busy={busy} wide onClose={onClose}>
      {err && <p className="error-text">{err}</p>}
      {!sources && !err && <p className="muted">Looking for blueprints…</p>}
      {sources?.length === 0 && <p>No approved blueprint held here has items for this domain that were not proposed to it already.</p>}
      {src && (
        <>
          <label>
            Blueprint{' '}
            <select value={id} disabled={busy} onChange={(e) => setID(e.target.value)}>
              {sources!.map((s) => (
                <option key={s.kalka_id} value={s.kalka_id}>
                  {s.title} v{s.version}
                </option>
              ))}
            </select>
          </label>
          <AdoptForm key={id} items={src.items} others={src.others} goals={src.goals} send={(a, d) => api.adoptFrom(doc.rel, id, a, d)} onClose={onClose} onDone={onDone} setBusy={setBusy} />
        </>
      )}
      {!src && (
        <div className="row end">
          <button type="button" onClick={onClose}>
            Close
          </button>
        </div>
      )}
    </Modal>
  )
}

/** AskDomainsDialog proposes what an approved blueprint has not proposed
 * yet: its domain had not arrived, or its owner was not in the team. */
export function AskDomainsDialog({ doc, onClose, onDone }: { doc: Doc; onClose: () => void; onDone: () => void }) {
  const [lines, setLines] = useState<ProposeLine[]>(doc.unproposed ?? [])
  const [busy, setBusy] = useState(false)
  const [asked, setAsked] = useState(false)
  const [err, setErr] = useState('')
  const submit = async (ev: React.FormEvent) => {
    ev.preventDefault()
    setBusy(true)
    setErr('')
    try {
      setLines((await api.proposeBlueprint(doc.rel)).filter((l) => !l.up_to_date))
      setAsked(true)
    } catch (e) {
      setErr((e as Error).message)
    }
    setBusy(false)
  }
  const left = lines.some((l) => !l.proposal)
  const close = asked ? onDone : onClose
  return (
    <Modal title="Ask the domains again" busy={busy} onClose={close}>
      <form onSubmit={submit}>
        <p className="small muted">What the approved plan changes in a domain goes to the domain's owner, who adopts or declines it.</p>
        <ul>
          {lines.map((l) => (
            <li key={l.node + (l.mark ? ' mark' : '')}>
              <b>{l.domain ?? l.node}</b>: {l.skipped ?? (l.mark ? (l.proposal ? 'told whether the plan is implemented' : 'does not know yet whether the plan is implemented') : '')}{!l.skipped && !l.mark && `${plural(l.items ?? 0, 'item')} ${l.proposal ? 'proposed' : 'not proposed yet'}`}
            </li>
          ))}
        </ul>
        {err && <p className="error-text">{err}</p>}
        <div className="row end">
          <button type="button" className={left ? '' : 'primary'} onClick={close} disabled={busy}>
            {asked ? 'Done' : 'Cancel'}
          </button>
          {left && (
            <button type="submit" className="primary" {...act('domain.propose')} disabled={busy}>
              Ask again
            </button>
          )}
        </div>
      </form>
    </Modal>
  )
}

/** DeclineFoundingDialog declines a request to found a subdomain, with an
 * optional reason its author reads. */
function DeclineFoundingDialog({ p, busy, err, onClose, onDecline }: { p: ProposalView; busy: boolean; err: string; onClose: () => void; onDecline: (reason: string) => void }) {
  const [reason, setReason] = useState('')
  return (
    <Modal title={`Decline to found ${p.proposal.target}`} busy={busy} onClose={onClose}>
      <form
        className="seed-form"
        onSubmit={(ev) => {
          ev.preventDefault()
          onDecline(reason.trim())
        }}
      >
        <p className="small muted">All its items are declined. The first answer by an owner of the team settles the request.</p>
        <label>
          Why (optional) <input aria-label="Reason" value={reason} onChange={(e) => setReason(e.target.value)} />
        </label>
        {err && <p className="error-text">{err}</p>}
        <div className="row end">
          <button type="button" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button type="submit" className="primary" {...act('domain.found')} disabled={busy}>
            Decline
          </button>
        </div>
      </form>
    </Modal>
  )
}

/** ProposeDialog files a direct proposal: invariants and glossary blocks,
 * for this domain unless a block says otherwise. */
export function ProposeDialog({ doc, onClose, onDone }: { doc: Doc; onClose: () => void; onDone: () => void }) {
  const name = doc.domain!.name
  const [text, setText] = useState('```invariants\ninvariant N1: \n```\n')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const submit = async (ev: React.FormEvent) => {
    ev.preventDefault()
    setBusy(true)
    setErr('')
    try {
      await api.propose(doc.rel, text)
      onDone()
    } catch (e) {
      setErr((e as Error).message)
      setBusy(false)
    }
  }
  return (
    <Modal title={`Propose a change to ${name}`} busy={busy} wide onClose={onClose}>
      <form onSubmit={submit}>
        <p className="small muted">
          Items named as the domain names them: a name it has changes that item, any other is new; retires L5 removes one. Its owner adopts or declines each item. A remark without items is a comment.
        </p>
        <textarea rows={10} className="mono" aria-label="Items" value={text} onChange={(e) => setText(e.target.value)} />
        {err && <p className="error-text">{err}</p>}
        <div className="row end">
          <button type="button" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button type="submit" className="primary" {...act('domain.propose')} disabled={busy}>
            Propose
          </button>
        </div>
      </form>
    </Modal>
  )
}

/** Foundings lists the requests to found a subdomain carried by this
 * document's log, with Found it… and Decline for an owner of the target
 * team. Accepting writes the new domain document into Personal. */
export function Foundings({ doc, reload }: { doc: Doc; reload: () => void }) {
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [made, setMade] = useState('')
  const [declining, setDeclining] = useState<ProposalView | null>(null)
  const fs = (doc.foundings ?? []).filter((f) => !f.superseded)
  if (fs.length === 0) return null
  const answer = async (id: string, decline: boolean, reason = '') => {
    setBusy(true)
    setErr('')
    try {
      const r = await api.found(doc.rel, id, decline, reason)
      setDeclining(null)
      if (r.path) setMade(`${r.team}/${r.domain} is in Personal, unpublished: add its prose, then publish it to ${r.team}.`)
      reload()
    } catch (e) {
      setErr((e as Error).message)
    }
    setBusy(false)
  }
  return (
    <section className="proposals" aria-label="Requests to found a subdomain">
      <h3>Requests to found a subdomain</h3>
      {fs.map((p) => (
        <details key={p.id} open={p.open}>
          <summary>
            <span className={'tbadge ' + (p.open ? 'warn' : p.outcome === 'declined' ? 'outline' : 'ok')}>{p.open ? 'open' : p.outcome}</span> {p.proposal.target}, parent {p.proposal.found}, {plural(p.proposal.items.length, 'item')} <Source p={p} />
            {p.can_answer && (
              <>
                <button type="button" className="primary small" {...act('domain.found')} disabled={busy} onClick={() => answer(p.id, false)}>
                  Found it
                </button>
                <button type="button" className="small" disabled={busy} onClick={() => setDeclining(p)}>
                  Decline…
                </button>
              </>
            )}
          </summary>
          <ul className="proposal-items">
            {p.proposal.items.map((it) => (
              <li key={it.name}>
                <div className="small">{itemLabel(it)}</div>
                <pre className="small">{it.text}</pre>
              </li>
            ))}
          </ul>
        </details>
      ))}
      {made && <p className="small">{made}</p>}
      {declining && (
        <DeclineFoundingDialog
          p={declining}
          busy={busy}
          err={err}
          onClose={() => {
            setDeclining(null)
            setErr('')
          }}
          onDecline={(reason) => answer(declining.id, true, reason)}
        />
      )}
      {err && !declining && <p className="error-text">{err}</p>}
    </section>
  )
}
