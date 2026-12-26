// The banner on every page while the blueprint folder is not there (spec
// 14.2): look again, write everything back, or work with another folder.
import { useState } from 'react'
import { act } from './actions'
import { api, type Status } from './api'
import { Modal } from './Modal'
import { inDesktopWindow } from './shell'
import { plural } from './util'

export function FolderBanner({ status, reload }: { status: Status; reload: () => void }) {
  const [panel, setPanel] = useState<'' | 'restore' | 'choose'>('')
  const [folder, setFolder] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const run = async (f: () => Promise<unknown>) => {
    setBusy(true)
    setErr('')
    try {
      await f()
      setPanel('')
      reload()
    } catch (e) {
      setPanel((p) => (p === 'restore' ? '' : p))
      setErr((e as Error).message)
    }
    setBusy(false)
  }
  // The system's picker, as in setup; the field takes what it answers, and
  // is the way where there is no picker.
  const pick = async () => {
    setErr('')
    try {
      const dir = await api.pickFolder(folder || status.folder)
      if (dir) setFolder(dir)
    } catch (e) {
      setErr((e as Error).message)
    }
  }
  const docs = plural(status.copies ?? 0, 'document')
  return (
    <div className="banner danger folder-away">
      The folder {status.folder} is not there. Nothing is written until it is back.
      <div className="row">
        <button type="button" disabled={busy} onClick={() => run(() => api.lookFolder())}>
          Try again
        </button>
        {(status.copies ?? 0) > 0 && (
          <button type="button" {...act('trash.restore')} disabled={busy} onClick={() => setPanel('restore')}>
            Restore everything
          </button>
        )}
        <button type="button" disabled={busy} onClick={() => setPanel('choose')}>
          Choose another folder…
        </button>
      </div>
      {panel === 'choose' && (
        <form
          className="row"
          onSubmit={(e) => {
            e.preventDefault()
            run(() => api.useFolder(folder.trim()))
          }}
        >
          <input type="text" className="grow" required autoFocus value={folder} onChange={(e) => setFolder(e.target.value)} aria-label="Folder, as an absolute path" placeholder="Absolute path of a folder" />
          {inDesktopWindow() && (
            <button type="button" onClick={pick}>
              Choose…
            </button>
          )}
          <button type="submit" {...act('setup.save')} disabled={busy || !folder.trim()}>
            Use this folder
          </button>
          <button type="button" className="link" onClick={() => setPanel('')}>
            Cancel
          </button>
        </form>
      )}
      {err && <div>{err}</div>}
      {panel === 'restore' && (
        <Modal title="Restore everything?" busy={busy} onClose={() => setPanel('')}>
          <p>
            kalka makes the folder {status.folder} again and writes {docs} back from its copies.
          </p>
          <div className="row end">
            <button type="button" onClick={() => setPanel('')}>
              Cancel
            </button>
            <button type="button" className="primary" {...act('trash.restore')} disabled={busy} onClick={() => run(() => api.trashRestore('folder'))}>
              Restore {docs}
            </button>
          </div>
        </Modal>
      )}
    </div>
  )
}
