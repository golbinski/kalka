// The Trash (spec 14.2): what was deleted or replaced, in Personal and in
// each team, and the team whose folder is gone. Also the two controls on a
// row, Restore and Delete for good, which the Team page and Needs you use.
import { useCallback, useEffect, useState, type ReactNode } from 'react'
import { act } from './actions'
import { api, type Restored, type Team, type TrashItem } from './api'
import { Modal } from './Modal'
import { PERSONAL, shortName } from './scope'
import { docHref, localTime, plural, scopeHref } from './util'

const day = new Intl.DateTimeFormat(undefined, { day: 'numeric', month: 'short', year: 'numeric' })

/** keptText says until when something in the Trash is kept. */
export function keptText(until?: string): string {
  if (!until) return 'kept until you delete it'
  const d = new Date(until)
  return 'kept until ' + (isNaN(d.getTime()) ? until : day.format(d))
}

/** happened says what happened to a row of the Trash. */
export function happened(it: TrashItem, self: string): string {
  switch (it.what) {
    case 'deleted':
      return 'deleted from the folder'
    case 'team':
      return 'deleted for the team' + (it.by ? ` by ${it.by.toLowerCase() === self.toLowerCase() ? 'you' : shortName(it.by)}` : '')
    case 'replaced':
      return 'replaced by a release'
    case 'team-folder':
      return 'the folder of the team is gone'
    case 'folder':
      return 'the blueprint folder is gone'
  }
}

/** useTrash is the Trash of a scope, asked again when tick changes. */
export function useTrash(scope: string, tick: number, wanted = true) {
  const [got, setGot] = useState<{ scope: string; items: TrashItem[] } | null>(null)
  const [err, setErr] = useState('')
  const [again, setAgain] = useState(0)
  useEffect(() => {
    if (!wanted) return
    let live = true
    api.trash(scope).then(
      (items) => {
        if (!live) return
        setGot({ scope, items: items ?? [] })
        setErr('')
      },
      (e: Error) => live && setErr(e.message),
    )
    return () => {
      live = false
    }
  }, [scope, tick, again, wanted])
  const reload = useCallback(() => setAgain((n) => n + 1), [])
  return { items: got?.scope === scope ? got.items : null, err, reload }
}

/** TrashLink stands below the documents, only when there is something. */
export function TrashLink({ scope, tick }: { scope: string; tick: number }) {
  const { items } = useTrash(scope, tick)
  if (!items || items.length === 0) return null
  return (
    <div className="page trash-link">
      <a href={scopeHref(scope, 'trash')}>Trash · {items.length}</a>
    </div>
  )
}

/** restoredNote says where what was restored is now. */
export function restoredNote(r: Restored, scope: string): ReactNode {
  return (
    <div className="banner notice" role="status">
      {r.rel ? (
        <>
          “{r.title}” is back: <a href={docHref(r.rel)}>{r.rel}</a>
        </>
      ) : (
        <>
          {plural(r.docs ?? 0, 'document')} restored. <a href={scopeHref(scope)}>Show the documents</a>
        </>
      )}
      {r.left && r.left.length > 0 && <div>Could not be written: {r.left.join(', ')}</div>}
    </div>
  )
}

/** RestoreButton brings a row back. A document that comes back as a new
 * one is asked about first. */
export function RestoreButton({ item, onDone, onError }: { item: TrashItem; onDone: (r: Restored) => void; onError: (m: string) => void }) {
  const [asking, setAsking] = useState(false)
  const [busy, setBusy] = useState(false)
  const restore = async () => {
    setBusy(true)
    onError('')
    try {
      const r = await api.trashRestore(item.id)
      setAsking(false)
      setBusy(false)
      onDone(r)
    } catch (e) {
      setAsking(false)
      setBusy(false)
      onError((e as Error).message)
    }
  }
  return (
    <>
      <button type="button" {...act('trash.restore')} disabled={busy} onClick={() => (item.new_id ? setAsking(true) : restore())}>
        Restore
      </button>
      {asking && (
        <Modal title={`Restore “${item.title}”?`} busy={busy} onClose={() => setAsking(false)}>
          <p>It comes back as a new document, and its review log starts again.</p>
          {item.children && item.children.length > 0 && (
            <>
              <p>These still name the deleted one as their parent:</p>
              <ul>
                {item.children.map((c) => (
                  <li key={c}>{c}</li>
                ))}
              </ul>
            </>
          )}
          <div className="row end">
            <button type="button" onClick={() => setAsking(false)}>
              Cancel
            </button>
            <button type="button" className="primary" {...act('trash.restore')} disabled={busy} onClick={restore}>
              Restore
            </button>
          </div>
        </Modal>
      )}
    </>
  )
}

/** LEAVES_NOBODY is what deleting a gone team for good does not do. */
export const LEAVES_NOBODY = 'This takes the team off this computer; it does not make you leave it: only an owner can remove you.'

/** DeleteForGood asks, then deletes one thing from the Trash. */
export function DeleteForGood({ id, title, note, onDone, onError }: { id: string; title: string; note?: string; onDone: () => void; onError: (m: string) => void }) {
  const [asking, setAsking] = useState(false)
  const [busy, setBusy] = useState(false)
  const remove = async () => {
    setBusy(true)
    onError('')
    try {
      await api.trashDelete(id)
      setAsking(false)
      setBusy(false)
      onDone()
    } catch (e) {
      setAsking(false)
      setBusy(false)
      onError((e as Error).message)
    }
  }
  return (
    <>
      <button type="button" className="link danger" {...act('trash.delete')} onClick={() => setAsking(true)}>
        Delete for good…
      </button>
      {asking && (
        <Modal title={`Delete “${title}” for good?`} busy={busy} onClose={() => setAsking(false)}>
          <p>{note ?? 'It cannot be brought back then.'}</p>
          <div className="row end">
            <button type="button" onClick={() => setAsking(false)}>
              Cancel
            </button>
            <button type="button" className="danger" {...act('trash.delete')} disabled={busy} onClick={remove}>
              Delete for good
            </button>
          </div>
        </Modal>
      )}
    </>
  )
}

/** GoneButtons are Restore and Delete for good of a team whose folder is
 * gone, by its id in the Trash. */
export function GoneButtons({ id, team, onDone, onError }: { id: string; team: string; onDone: () => void; onError: (m: string) => void }) {
  return (
    <>
      <RestoreButton item={{ id, what: 'team-folder', title: team, at: '', can_restore: true }} onDone={onDone} onError={onError} />
      <DeleteForGood id={id} title={team} note={LEAVES_NOBODY} onDone={onDone} onError={onError} />
    </>
  )
}

/** GoneTeam is all a team's pages show while its folder is gone. */
export function GoneTeam({ t }: { t: Team }) {
  const trash = useTrash(t.team, 0)
  const [err, setErr] = useState('')
  const row = trash.items?.find((x) => x.what === 'team-folder')
  return (
    <>
      <h1>{t.name}: its folder is gone</h1>
      <div className="empty">
        <p>The folder of this team is not in your blueprint folder any more. Restore it, or delete it for good.</p>
        <p className="muted small">Delete for good takes the team off this computer; it does not make you leave it: only an owner can remove you.</p>
        {(err || trash.err) && <div className="error-box">{err || trash.err}</div>}
        {row && (
          <div className="row">
            <GoneButtons id={row.id} team={t.name} onDone={trash.reload} onError={setErr} />
          </div>
        )}
      </div>
    </>
  )
}

/** TrashPage lists the Trash of one scope. */
export function TrashPage({ scope, where, self, tick }: { scope: string; where: string; self: string; tick: number }) {
  const trash = useTrash(scope, tick)
  const [err, setErr] = useState('')
  const [back, setBack] = useState<ReactNode>(null)
  return (
    <div className="page">
      <h1>Trash · {where}</h1>
      <p className="muted">
        What was deleted or replaced. <a href={scopeHref(scope || PERSONAL)}>Back to the documents</a>
      </p>
      {(err || trash.err) && <div className="error-box">{err || trash.err}</div>}
      {back}
      {trash.items && trash.items.length === 0 && <div className="empty">The Trash is empty.</div>}
      <ul className="plain trash-list">
        {trash.items?.map((it) => (
          <TrashRow
            key={it.id}
            it={it}
            self={self}
            onError={setErr}
            onRestored={(r) => {
              setBack(restoredNote(r, scope))
              trash.reload()
            }}
            onDeleted={() => {
              setBack(null)
              trash.reload()
            }}
          />
        ))}
      </ul>
    </div>
  )
}

function TrashRow({
  it,
  self,
  onRestored,
  onDeleted,
  onError,
}: {
  it: TrashItem
  self: string
  onRestored: (r: Restored) => void
  onDeleted: () => void
  onError: (m: string) => void
}) {
  const [open, setOpen] = useState(false)
  const [text, setText] = useState<string | null>(null)
  // A whole folder has no text of its own.
  const readable = it.what !== 'folder' && it.what !== 'team-folder'
  const toggle = () => {
    setOpen(!open)
    if (!open && text === null) {
      api.trashText(it.id).then(
        (t) => setText(t.text),
        (e: Error) => onError(e.message),
      )
    }
  }
  return (
    <li className="trash-row">
      <div className="trash-head">
        <div className="trash-what">
          {readable ? (
            <button type="button" className="link trash-title" aria-expanded={open} onClick={toggle}>
              {it.title}
            </button>
          ) : (
            <b>{it.title}</b>
          )}
          <div className="muted small">
            {happened(it, self)} · {localTime(it.at)} · {keptText(it.until)}
            {it.docs ? ` · ${plural(it.docs, 'document')}` : ''}
          </div>
        </div>
        <div className="row">
          {it.can_restore && <RestoreButton item={it} onDone={onRestored} onError={onError} />}
          {it.what !== 'folder' && (
            <DeleteForGood id={it.id} title={it.title} note={it.what === 'team-folder' ? LEAVES_NOBODY : undefined} onDone={onDeleted} onError={onError} />
          )}
        </div>
      </div>
      {open && text !== null && <pre className="trash-text">{text}</pre>}
    </li>
  )
}
