// The page of a computer whose key is gone (spec 8.1): take the key file,
// or go on with a new key, knowing which teams will not know you.
import { useState } from 'react'
import { act } from './actions'
import { api, type Status } from './api'
import { Modal } from './Modal'
import { waitForStart } from './Views'

export function KeyGone({ status }: { status: Status }) {
  const [asking, setAsking] = useState(false)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const teams = status.teams ?? []
  const save = async (f: () => Promise<unknown>) => {
    setBusy(true)
    setErr('')
    try {
      await f()
      setAsking(false)
      const problem = await waitForStart()
      if (problem === '') return
      setErr(problem)
    } catch (e) {
      setAsking(false)
      setErr((e as Error).message)
    }
    setBusy(false)
  }
  return (
    <div className="page narrow">
      <h1>This computer's key is gone</h1>
      <p>Your teams know you by it.</p>
      {err && <div className="error-box">{err}</div>}
      <h2>With a backup</h2>
      <label className="key-file">
        Choose the key file…
        <input
          type="file"
          {...act('setup.save')}
          disabled={busy}
          onChange={(e) => {
            const file = e.target.files?.[0]
            // The same file can be chosen again after a mistake.
            e.target.value = ''
            if (file) save(async () => api.takeKey(await file.text()))
          }}
        />
      </label>
      <h2>Without one</h2>
      {teams.length === 0 ? (
        <p>No team on this computer knows you by the key.</p>
      ) : (
        <>
          <p>These teams will not know you with a new key:</p>
          <ul>
            {teams.map((t) => (
              <li key={t.name}>
                <b>{t.name}</b>:{' '}
                {t.owners.length > 0 ? `an owner (${t.owners.join(', ')}) has to remove you and invite you again.` : 'nobody can invite you back.'}
              </li>
            ))}
          </ul>
        </>
      )}
      <button type="button" {...act('setup.save')} disabled={busy} onClick={() => setAsking(true)}>
        Go on with a new key
      </button>
      {busy && <p className="muted">Starting…</p>}
      {asking && (
        <Modal title="Go on with a new key?" busy={busy} onClose={() => setAsking(false)}>
          <p>kalka makes a new key for this computer.{teams.length > 0 && ' The teams named will not know you.'}</p>
          <div className="row end">
            <button type="button" onClick={() => setAsking(false)}>
              Cancel
            </button>
            <button type="button" className="danger" {...act('setup.save')} disabled={busy} onClick={() => save(() => api.newKey())}>
              Make a new key
            </button>
          </div>
        </Modal>
      )}
    </div>
  )
}
