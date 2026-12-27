// Earlier copies of a document (spec 14.2): the days, newest first; one
// shows its text with what differs from now, and can be put back.
import { useEffect, useState } from 'react'
import { act } from './actions'
import { api, type Doc, type EarlierCopies, type EarlierCopy, type EarlierText } from './api'
import { lineDiff } from './linediff'
import { Modal } from './Modal'
import { PERSONAL } from './scope'

const day = new Intl.DateTimeFormat(undefined, { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric' })
const time = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit' })
const seconds = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit', second: '2-digit' })

/** copyLabel names a copy by its day, with the time only when another copy
 * would have the same name, and with the seconds only when it still would. */
export function copyLabel(c: EarlierCopy, all: EarlierCopy[]): string {
  if (isNaN(new Date(c.at).getTime())) return c.date
  const names = [(at: Date) => day.format(at), (at: Date) => day.format(at) + ', ' + time.format(at), (at: Date) => day.format(at) + ', ' + seconds.format(at)]
  const alone = names.find((name) => all.filter((o) => !isNaN(new Date(o.at).getTime()) && name(new Date(o.at)) === name(new Date(c.at))).length < 2)
  return (alone ?? names[2])(new Date(c.at))
}

const MARK = { same: ' ', earlier: '+', now: '−' }

export function EarlierCopiesDialog({ doc, onClose, onRestored }: { doc: Doc; onClose: () => void; onRestored: () => void }) {
  const [list, setList] = useState<EarlierCopies | null>(null)
  const [date, setDate] = useState('')
  const [shown, setShown] = useState<(EarlierText & { date: string }) | null>(null)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  useEffect(() => {
    api.earlierCopies(doc.rel).then(setList, (e: Error) => setErr(e.message))
  }, [doc.rel])
  useEffect(() => {
    if (!date) return
    let live = true
    setErr('')
    api.earlierText(doc.rel, date).then(
      (t) => live && setShown({ ...t, date }),
      (e: Error) => live && setErr(e.message),
    )
    return () => {
      live = false
    }
  }, [doc.rel, date])
  const lines = shown && shown.date === date ? lineDiff(shown.text, shown.now) : null
  const differs = !!lines?.some((l) => l.op !== 'same')
  const restore = async () => {
    setBusy(true)
    setErr('')
    try {
      await api.earlierRestore(doc.rel, date)
      onRestored()
      onClose()
    } catch (e) {
      setErr((e as Error).message)
      setBusy(false)
    }
  }
  return (
    <Modal title="Earlier copies" wide busy={busy} onClose={onClose}>
      {err && <div className="error-box">{err}</div>}
      {list && list.copies.length === 0 && <p>No earlier copies yet.</p>}
      {list && list.copies.length > 0 && (
        <div className="row">
          {list.copies.map((c) => (
            <button key={c.date} type="button" className={'earlier-day' + (c.date === date ? ' primary' : '')} aria-pressed={c.date === date} onClick={() => setDate(c.date)}>
              {copyLabel(c, list.copies)}
            </button>
          ))}
        </div>
      )}
      {lines && (
        <>
          <p className="muted small">{differs ? 'Lines with + are in this copy and not in the text now. Lines with − are only in the text now.' : 'This copy is the same as the text now.'}</p>
          <pre className="linediff">
            {lines.map((l, i) => (
              <div key={i} className={'diff-' + l.op}>
                <span className="diff-mark">{MARK[l.op]} </span>
                {l.text}
              </div>
            ))}
          </pre>
          {list?.can_restore && differs && (
            <>
              <p className="muted small">
                The text there is now is kept as an earlier copy first.
                {doc.scope !== PERSONAL && ' In a team document the result is an unreleased edit, and the review stays.'}
              </p>
            </>
          )}
        </>
      )}
      <div className="row end">
        <button type="button" onClick={onClose}>
          Close
        </button>
        {lines && differs && list?.can_restore && (
          <button type="button" className="primary" {...act('copies.restore')} disabled={busy} onClick={restore}>
            Restore
          </button>
        )}
      </div>
    </Modal>
  )
}
