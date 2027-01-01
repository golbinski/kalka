// The document header (spec 11.1): the title, one line of facts, at most
// one primary action, and the rest under More. Releasing, changing the
// owner, deleting for the team and taking a blueprint over open a line
// below it, to say more or to confirm.
import { PARENT } from './words'
import { useCallback, useEffect, useState } from 'react'
import { ReleaseImpact } from './Aids'
import { ErrorConfirm } from './Diagnostics'
import { confirmable } from './diag'
import { act } from './actions'
import { api, type BlueprintInfo, type Doc, type DomainInfo, type ItemLink } from './api'
import { docState, type Fact } from './docstate'
import { goalsFact } from './Goals'
import { Icon } from './icons'
import { Menu, type MenuItem } from './Menu'
import { MemberSelect, useMembers } from './Members'
import { Modal } from './Modal'
import { attestedText } from './scope'
import { TransferDialog } from './Transfer'
import { archiveRole, ImplementedDialog, implementRole, MarkEndsNote } from './Issue'
import { HandEdits, SinceLine } from './Pending'
import { ApproveDialog, approveRole, approveVersion } from './approval'
import { AdoptFromDialog, AskDomainsDialog, Foundings, ProposeDialog, Proposals } from './Proposals'
import { KeyEditsNote, PropertiesDialog, TrackDialog, canEditProperties, untracked } from './Properties'
import { ago, docHref, localTime, plural, warningOf } from './util'
import { EarlierCopiesDialog } from './Copies'
import { readOnly } from './readonly'

type Panel = '' | 'release' | 'owner' | 'delete' | 'take-release' | 'take-delete'

export function DocHeader({ doc, activity, reload, onSeed, onPublish }: { doc: Doc; activity?: BlueprintInfo; reload: () => void; onSeed?: () => void; onPublish?: () => void }) {
  const [panel, setPanel] = useState<Panel>('')
  const [transfer, setTransfer] = useState<'' | 'copy' | 'move'>('')
  const [releasing, setReleasing] = useState(false)
  const [proposing, setProposing] = useState(false)
  const [adopting, setAdopting] = useState(false)
  const [asking, setAsking] = useState(false)
  const [copies, setCopies] = useState(false)
  const [props, setProps] = useState<'' | 'properties' | 'track'>('')
  const [approving, setApproving] = useState<'' | 'owner' | 'take-over'>('')
  const [note, setNote] = useState('')
  const [to, setTo] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [warn, setWarn] = useState('')
  const t = doc.team
  const dm = doc.domain
  const members = useMembers(panel === 'owner' ? t?.team : undefined)
  const st = docState(doc)
  const run = async (f: () => Promise<unknown>) => {
    setBusy(true)
    setErr('')
    setWarn('')
    try {
      setWarn(warningOf(await f()))
      setNote('')
      setTo('')
      setPanel('')
      reload()
    } catch (e) {
      setErr((e as Error).message)
    }
    setBusy(false)
  }

  const live = !!t?.held && t.version > 0 && !dm?.viewing
  const takeOver = live && !!t?.team_owner && !t?.can_act
  const handoff = !!t?.can_act
  const errors = doc.problems.some((p) => p.severity === 'blocking')
  const [agent, setAgent] = useState(false)
  const [whatIf, setWhatIf] = useState(false)
  const [marking, setMarking] = useState(false)
  const more: MenuItem[] = []
  // Approve vN: the owner's release of the approved version (spec 6.18).
  const approver = approveRole(doc)
  if (!dm?.viewing) more.push({ label: 'Context for an agent', sub: 'what its work needs from the plan and domain above it', onSelect: () => setAgent(true) })
  if (!dm?.viewing && doc.traces?.length) more.push({ label: 'What if', sub: 'questions to ask of each step of the trace', onSelect: () => setWhatIf(true) })
  if (live && (t!.can_act || t!.team_owner) && st.primary !== 'choose') {
    more.push({
      label: 'Change owner…',
      sub: handoff ? 'hand it to a teammate' : 'as team owner; the current owner is not asked',
      onSelect: () => setPanel('owner'),
    })
  }
  if (untracked(doc)) more.push({ label: 'Track…', sub: 'check it as a blueprint or domain draft', action: 'doc.track', onSelect: () => setProps('track') })
  else if (canEditProperties(doc)) more.push({ label: 'Properties…', sub: 'parents, issue, reference', action: 'doc.meta', onSelect: () => setProps('properties') })
  if (dm?.can_propose) more.push({ label: 'Propose change…', sub: 'new or changed items for its owner to adopt', action: 'domain.propose', onSelect: () => setProposing(true) })
  if (dm?.can_adopt) more.push({ label: 'Adopt from a blueprint…', sub: 'an approved one that was not proposed', action: 'domain.adopt', onSelect: () => setAdopting(true) })
  if (doc.unproposed?.length) more.push({ label: 'Ask the domains again…', sub: doc.unproposed.every((l) => l.mark) ? 'a domain does not know yet whether the plan is implemented' : 'something the plan changes was not proposed yet', action: 'domain.propose', onSelect: () => setAsking(true) })
  if (st.primary === 'publish' && onPublish) more.push({ label: 'Publish to team…', sub: 'for your teammates to comment on', action: 'doc.publish', onSelect: onPublish })
  if (onSeed && !dm?.viewing && !errors) more.push({ label: 'Split off a seed…', sub: 'park an idea without changing the plan', onSelect: onSeed })
  if (live && (t!.can_act || t!.team_owner) && !t!.disputed && !doc.transfer?.moving_to) {
    more.push({ label: 'Copy to another team…', sep: true, onSelect: () => setTransfer('copy') })
    more.push({ label: 'Move to another team…', onSelect: () => setTransfer('move') })
  }
  if (!readOnly(doc)) more.push({ label: 'Earlier copies…', sub: 'the text as it was on other days', onSelect: () => setCopies(true) })
  const archiver = dm?.viewing ? '' : archiveRole(doc)
  const implementer = dm?.viewing ? '' : implementRole(doc)
  if (implementer) {
    const over = implementer === 'take-over'
    more.push({
      label: (doc.implemented ? 'Take the implemented mark away' : over ? 'Take over and mark as implemented…' : 'Mark as implemented…') + (doc.implemented && over ? ' (take over)' : ''),
      sub: doc.implemented ? 'list it with the plans still to be built' : 'it is built: list it under Implemented',
      sep: true,
      action: 'doc.implemented',
      onSelect: () => (doc.implemented ? run(() => api.implement(doc.rel, false, over)) : setMarking(true)),
    })
  }
  if (doc.ticket && doc.issue && !dm?.viewing) {
    const on = doc.ticket.on
    more.push({
      label: `Mark as implemented when ${doc.issue.payload} is done`,
      sub: on ? (doc.ticket.all ? 'on, as for all your plans; choose it to be asked for this one' : 'on; choose it to be asked instead') : 'off: kalka asks you then',
      checked: on,
      sep: !implementer,
      action: 'doc.order',
      onSelect: () => run(() => api.orderMark(doc.rel, !on)),
    })
  }
  if (archiver) {
    const undo = !!doc.archived
    more.push({
      label: (undo ? 'Unarchive' : 'Archive') + (archiver === 'take-over' ? ' (take over)' : ''),
      sub: undo
        ? 'list it again'
        : archiver === 'take-over'
          ? 'you become its owner, then archive it'
          : 'abandoned or superseded: hide it from the lists; it still replicates',
      sep: !implementer && !doc.ticket,
      action: 'doc.archive',
      onSelect: () => run(() => api.archive(doc.rel, !undo, archiver === 'take-over')),
    })
  }
  if (takeOver) more.push({ label: 'Take over and release…', sub: 'you become its owner, then release it', sep: true, onSelect: () => setPanel('take-release') })
  if (approver === 'take-over') more.push({ label: 'Take over and approve…', sub: 'you become its owner, then approve it', action: 'doc.approve', onSelect: () => setApproving('take-over') })
  if (live && t!.can_act) more.push({ label: 'Delete for the team…', danger: true, sep: true, onSelect: () => setPanel('delete') })
  if (takeOver) more.push({ label: 'Take over and delete…', danger: true, onSelect: () => setPanel('take-delete') })

  const versions = dm ? [...dm.versions].sort((a, b) => b - a) : []
  return (
    <header className="doc-head" aria-label="About this document">
      <h1>{doc.title || doc.rel}</h1>
      <div className="doc-meta">
        {facts(doc, st.facts).map((f) => (
          <span key={f.text} className={'doc-fact' + (f.flag ? ' flag' : '')} title={f.title}>
            {f.icon && <Icon name={f.icon} />}
            {f.text}
          </span>
        ))}
        {activity && (
          <span className="doc-fact" title={localTime(activity.activity ?? activity.modified) + ' · ' + doc.rel}>
            Last activity {ago(activity.activity ?? activity.modified)}
          </span>
        )}
        {doc.archived && <span className="badge">archived</span>}
        {doc.implemented && (
          <span className="badge" title={localTime(doc.implemented)}>
            implemented
          </span>
        )}
        {dm?.viewing ? <a href={docHref(doc.rel)}>Back to the current version</a> : null}
        <span className="grow" />
        {st.primary === 'release' && panel !== 'release' && (
          <button type="button" className="primary" onClick={() => setPanel('release')}>
            Release v{t!.version + 1}…
          </button>
        )}
        {approver === 'owner' && (
          <button type="button" className={st.primary ? '' : 'primary'} {...act('doc.approve')} onClick={() => setApproving('owner')}>
            Approve v{approveVersion(doc, approver)}…
          </button>
        )}
        {st.primary === 'domain-release' && (
          <button type="button" className="primary" onClick={() => setReleasing(true)}>
            Release v{(dm?.version ?? 0) + 1}…
          </button>
        )}
        {st.primary === 'publish' && onPublish && (
          <button type="button" className="primary" onClick={onPublish}>
            Publish to team…
          </button>
        )}
        {st.primary === 'choose' && panel !== 'owner' && (
          <button type="button" className="primary" onClick={() => setPanel('owner')}>
            Choose owner…
          </button>
        )}
        {versions.length > 0 && (
          <select
            className="version-switch"
            aria-label="Version"
            value={dm?.viewing ?? 0}
            onChange={(e) => {
              location.hash = docHref(doc.rel, Number(e.target.value) || undefined)
            }}
          >
            <option value={0}>current</option>
            {versions.map((v) => (
              <option key={v} value={v}>
                v{v}
              </option>
            ))}
          </select>
        )}
        <Menu label="More ▾" items={more} className="more" />
      </div>
      {(st.head || st.sub) && (
        <div className={'doc-state ' + st.tone}>
          {st.head && <b>{st.head}. </b>}
          {st.sub}
        </div>
      )}
      {panel === 'release' && t && (
        <form
          className="doc-head-panel"
          onSubmit={(e) => {
            e.preventDefault()
            run(() => api.release(doc.rel, note, []))
          }}
        >
          <ErrorConfirm doc={doc} verb="Release" />
          <MarkEndsNote doc={doc} />
          <div className="row">
            <input autoFocus className="release-note" placeholder="What changed (optional)" aria-label="Release note" value={note} disabled={busy} onChange={(e) => setNote(e.target.value)} />
            <button type="submit" className="primary" {...act('doc.release')} disabled={busy}>
              Release v{t.version + 1}
              {confirmable(doc).length > 0 ? ' anyway' : ''}
            </button>
            <button type="button" onClick={() => setPanel('')}>
              Cancel
            </button>
          </div>
        </form>
      )}
      <KeyEditsNote doc={doc} reload={reload} />
      {marking && (
        <ImplementedDialog
          doc={doc}
          takeOver={implementer === 'take-over'}
          onClose={() => setMarking(false)}
          onDone={() => {
            setMarking(false)
            reload()
          }}
        />
      )}
      {props === 'properties' && (
        <PropertiesDialog
          doc={doc}
          onClose={() => setProps('')}
          onDone={() => {
            setProps('')
            reload()
          }}
        />
      )}
      {props === 'track' && (
        <TrackDialog
          doc={doc}
          onClose={() => setProps('')}
          onDone={() => {
            setProps('')
            reload()
          }}
        />
      )}

      {panel === 'owner' && t && (
        <form
          className="doc-head-panel row"
          onSubmit={(e) => {
            e.preventDefault()
            run(() => (handoff ? api.handoff(doc.rel, to) : api.reassign(doc.rel, to)))
          }}
        >
          <span className="small">
            {handoff
              ? 'They become the owner at once and release the next version. You can still comment.'
              : 'As a team owner you choose the next owner; the current owner is not asked.'}
          </span>
          <MemberSelect members={members} value={to} onChange={setTo} exclude={t.releaser && !t.disputed && !t.text_missing ? [t.releaser] : []} label="New owner" />
          {handoff && <MarkEndsNote doc={doc} />}
          {handoff ? (
            <button type="submit" className="primary" {...act('doc.handoff')} disabled={busy || !to}>
              Make owner
            </button>
          ) : (
            <button type="submit" className="primary" {...act('doc.reassign')} disabled={busy || !to}>
              Make owner
            </button>
          )}
          <button type="button" className="link" onClick={() => setPanel('')}>
            Cancel
          </button>
        </form>
      )}
      {panel === 'delete' && (
        <div className="doc-head-panel row">
          <span className="small">Delete for every member of {t?.team}? The last copy goes to the team folder's trash.</span>
          <button type="button" className="danger" {...act('doc.delete')} disabled={busy} onClick={() => run(() => api.deleteForTeam(doc.rel))}>
            Delete for the team
          </button>
          <button type="button" onClick={() => setPanel('')}>
            Keep it
          </button>
        </div>
      )}
      {(panel === 'take-release' || panel === 'take-delete') && (
        <div className="doc-head-panel row">
          <span className="small">
            You become its owner first, then {panel === 'take-release' ? 'release the plan as you have it.' : 'delete it for every member.'} This is
            recorded in the team's history.
          </span>
          {panel === 'take-release' && <MarkEndsNote doc={doc} />}
          {panel === 'take-release' ? (
            <button type="button" className="primary" {...act('doc.release')} disabled={busy} onClick={() => run(() => api.release(doc.rel, '', [], true))}>
              Take over and release
            </button>
          ) : (
            <button type="button" className="danger" {...act('doc.delete')} disabled={busy} onClick={() => run(() => api.deleteForTeam(doc.rel, true))}>
              Take over and delete
            </button>
          )}
          <button type="button" onClick={() => setPanel('')}>
            Cancel
          </button>
        </div>
      )}

      {t?.domain_clash && !dm?.viewing && (
        <div className="doc-head-line warn-text">
          Another blueprint, {t.domain_clash}, claims the same domain. References to it are ambiguous until a team owner deletes one.
        </div>
      )}
      {dm?.parent && !dm.viewing && <ParentLine dm={dm} />}
      <SinceLine doc={doc} />
      <Proposals doc={doc} reload={reload} />
      <Foundings doc={doc} reload={reload} />
      {(doc.gaps ?? []).map((g) => (
        <div key={g} className="doc-head-line muted">
          {g}
        </div>
      ))}
      {proposing && (
        <ProposeDialog
          doc={doc}
          onClose={() => setProposing(false)}
          onDone={() => {
            setProposing(false)
            reload()
          }}
        />
      )}
      {asking && (
        <AskDomainsDialog
          doc={doc}
          onClose={() => setAsking(false)}
          onDone={() => {
            setAsking(false)
            reload()
          }}
        />
      )}
      {adopting && (
        <AdoptFromDialog
          doc={doc}
          onClose={() => setAdopting(false)}
          onDone={() => {
            setAdopting(false)
            reload()
          }}
        />
      )}
      {doc.transfer?.from && <div className="doc-head-line">{attestedText(doc.transfer)}</div>}
      {(t?.local_only ?? 0) > 0 && (
        <div className="doc-head-line">
          {plural(t!.local_only!, 'comment is', 'comments are')} only in your copy: not signed, or by someone outside the team.
        </div>
      )}
      {err && <div className="error-text">{err}</div>}
      {warn && <div className="warn-box">{warn}</div>}

      {copies && <EarlierCopiesDialog doc={doc} onClose={() => setCopies(false)} onRestored={reload} />}
      {agent && <AgentContextDialog doc={doc} onClose={() => setAgent(false)} />}
      {whatIf && <WhatIfDialog doc={doc} onClose={() => setWhatIf(false)} />}
      {approving && (
        <ApproveDialog
          doc={doc}
          takeOver={approving === 'take-over'}
          onClose={() => setApproving('')}
          onDone={() => {
            setApproving('')
            reload()
          }}
        />
      )}
      {transfer && <TransferDialog doc={doc} mode={transfer} onClose={() => setTransfer('')} onDone={reload} />}
      {releasing && (
        <ReleaseDialog
          doc={doc}
          onClose={() => setReleasing(false)}
          onDone={() => {
            setReleasing(false)
            reload()
          }}
        />
      )}
    </header>
  )
}

// facts adds the document's place in the plan graph (spec 6.18) to what
// docState says: its goals, the plans under it, and those that moved to a
// team not held here.
function facts(doc: Doc, of: Fact[]): Fact[] {
  const out = [...of]
  const goals = goalsFact(doc)
  if (goals) out.push(goals)
  const under = doc.plan?.children.length ?? 0
  if (under > 0) out.push({ icon: 'blueprint', text: plural(under, 'plan') + ' under it' })
  for (const m of doc.plan?.moved ?? []) out.push({ text: `${plural(m.count, 'plan')} moved to ${m.team}, not held here` })
  return out
}

// ParentLine says which version of its parent a domain node names, and that a
// newer one is out ("newer parent", parent-domain-newer): its owner moves the
// pin when they choose (spec 6.12).
function ParentLine({ dm }: { dm: DomainInfo }) {
  const pinned = Number(/@v(\d+)$/.exec(dm.parent ?? '')?.[1] ?? 0)
  const newer = pinned > 0 && (dm.parent_latest ?? 0) > pinned
  const parent = dm.parent_rel ? <a href={docHref(dm.parent_rel, newer ? pinned : undefined)}>{dm.parent}</a> : dm.parent
  return (
    <div className="doc-head-line">
      <span title={PARENT}>parent</span> {parent}.
      {newer && (
        <>
          {' '}
          <span className="tbadge outline" title="A newer version of the parent domain is out: parent-domain-newer (DOC25)">
            newer parent
          </span>{' '}
          v{dm.parent_latest} is available; this node moves to it when its owner changes kalka_parent.
        </>
      )}
    </div>
  )
}

// AgentContextDialog shows what kalka context prints for the document: the
// plan path and the domain path, ready to copy for an agent (spec 6.18).
export function AgentContextDialog({ doc, onClose }: { doc: Doc; onClose: () => void }) {
  const [full, setFull] = useState(false)
  const load = useCallback(() => api.agentContext(doc.rel, full), [doc.rel, full])
  return (
    <PrintedDialog title="Context for an agent" load={load} onClose={onClose}>
      <p className="muted small">
        {full
          ? 'Every goal, invariant and term on the plan path and the domain path, and all prose of the domains, at the pinned versions.'
          : 'Only what this document’s work needs: the goals it realizes, the invariants that bind it, the terms it uses, what is missing, and the prose of its domains.'}{' '}
        The same as <code>kalka context {doc.rel}{full ? ' --full' : ''}</code>.
      </p>
      <label className="check">
        <input type="checkbox" checked={full} onChange={(e) => setFull(e.target.checked)} /> Full
      </label>
    </PrintedDialog>
  )
}

// WhatIfDialog shows what kalka what-if prints for the document (spec 6.22).
export function WhatIfDialog({ doc, onClose }: { doc: Doc; onClose: () => void }) {
  const load = useCallback(() => api.whatIf(doc.rel), [doc.rel])
  return (
    <PrintedDialog title="What if" load={load} onClose={onClose}>
      <p className="muted small">
        The same as <code>kalka what-if {doc.rel}</code>.
      </p>
    </PrintedDialog>
  )
}

// PrintedDialog is a window with the text a command prints, to read and copy.
function PrintedDialog({ title, load, onClose, children }: { title: string; load: () => Promise<{ markdown: string }>; onClose: () => void; children: React.ReactNode }) {
  const [text, setText] = useState<string | null>(null)
  const [err, setErr] = useState('')
  const [copied, setCopied] = useState(false)
  useEffect(() => {
    let live = true
    setText(null)
    setErr('')
    setCopied(false)
    load().then(
      (r) => live && setText(r.markdown),
      (e: Error) => live && setErr(e.message),
    )
    return () => {
      live = false
    }
  }, [load])
  return (
    <Modal title={title} wide onClose={onClose}>
      {children}
      {err && <p className="error-text">{err}</p>}
      {text === null && !err && <p className="muted">Loading…</p>}
      {text !== null && (
        <>
          <pre className="md-pre agent-context">
            <code>{text}</code>
          </pre>
          <div className="row">
            <button
              type="button"
              className="primary"
              onClick={() => {
                navigator.clipboard?.writeText(text).then(() => setCopied(true))
              }}
            >
              {copied ? 'Copied' : 'Copy'}
            </button>
            <button type="button" onClick={onClose}>
              Close
            </button>
          </div>
        </>
      )}
    </Modal>
  )
}

// ReleaseDialog releases the next domain version (spec 6.12): a summary
// and the open comments it incorporates, which then fold.
function ReleaseDialog({ doc, onClose, onDone }: { doc: Doc; onClose: () => void; onDone: () => void }) {
  const open = doc.entries.filter((e) => e.valid && e.kind !== 'release' && !e.proposal && !e.decision && !e.pending && !e.reply_to && !e.incorporated_in)
  const [picked, setPicked] = useState<Set<string>>(new Set())
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [links, setLinks] = useState<ItemLink[]>([])
  const next = (doc.domain?.version ?? 0) + 1
  const heading = (slug: string) => doc.headings.find((h) => h.slug === slug)?.text ?? slug
  const submit = async (ev: React.FormEvent) => {
    ev.preventDefault()
    setBusy(true)
    setErr('')
    try {
      await api.release(doc.rel, note, [...picked], false, links)
      onDone()
    } catch (e) {
      setErr((e as Error).message)
      setBusy(false)
    }
  }
  return (
    <Modal title={`Release version ${next}`} busy={busy} onClose={onClose}>
      <form onSubmit={submit} className="seed-form">
        <p className="muted">
          The current text becomes version {next} for every member of {doc.domain?.team}. Blueprints written against an older version
          keep pointing to it.
        </p>
        <label>
          Summary <span className="muted">(optional)</span>
          <textarea rows={2} value={note} onChange={(e) => setNote(e.target.value)} />
        </label>
        {open.length > 0 ? (
          <fieldset className="incorporate">
            <legend>Comments this version incorporates</legend>
            {open.map((e) => (
              <label key={e.id} className="check">
                <input
                  type="checkbox"
                  checked={picked.has(e.id)}
                  onChange={(ev) => {
                    const n = new Set(picked)
                    if (ev.target.checked) n.add(e.id)
                    else n.delete(e.id)
                    setPicked(n)
                  }}
                />
                <span>
                  <b>{e.author}</b> on “{e.anchor ? heading(e.anchor) : 'the whole plan'}”: {e.body.length > 120 ? e.body.slice(0, 120) + '…' : e.body}
                </span>
              </label>
            ))}
          </fieldset>
        ) : (
          <p className="muted small">No open comments.</p>
        )}
        <HandEdits doc={doc} busy={busy} onLinks={setLinks} />
        <ReleaseImpact doc={doc} />
        <ErrorConfirm doc={doc} verb="Release" />
        {err && <p className="error-text">{err}</p>}
        <div className="row">
          <button type="submit" className="primary" {...act('doc.release')} disabled={busy}>
            Release v{next}
            {confirmable(doc).length > 0 ? ' anyway' : ''}
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  )
}
