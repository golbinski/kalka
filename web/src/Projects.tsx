// Project folders (spec 14.1): documents kept with the code, read here and
// reviewed in the repository. The switcher lists the folders opened before
// and opens another; a folder that is not there says so in its place.
import { useEffect, useState } from 'react'
import { act } from './actions'
import { api, type ApiError, type Project, type ProjectEntry } from './api'
import { FolderName } from './icons'
import { folderScope, scopeHref } from './util'

/** ProjectBar names the folder in the top bar of a page that shows only it. */
export function ProjectBar({ project }: { project: Project }) {
  return (
    <div className="project-bar">
      <span className="brand">kalka</span>
      <span className="switcher-scope" title={project.source ? undefined : project.dir}>
        <FolderName name={project.name} />
      </span>
    </div>
  )
}

/** OpenSamples opens the plans that come with kalka as a project folder
 * (kalka samples, spec 12.1). */
export function OpenSamples({ item, onOpened }: { item?: boolean; onOpened?: () => void }) {
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const open = async () => {
    setBusy(true)
    setErr('')
    try {
      location.hash = scopeHref(folderScope(await api.openSamples()))
      onOpened?.()
    } catch (e) {
      setErr((e as Error).message)
    }
    setBusy(false)
  }
  return (
    <>
      <button
        type="button"
        data-item={item || undefined}
        className={item ? 'link switcher-item' : undefined}
        onClick={open}
        disabled={busy}
        title="Plans of real projects, to see what kalka is for"
        {...act('samples.open')}
      >
        Open samples
      </button>
      {err && <span className="error-text small">{err}</span>}
    </>
  )
}

/** GoneFolder stands in the place of a project folder that cannot be read. */
export function GoneFolder({ err, folder, onForgotten }: { err: ApiError; folder?: ProjectEntry; onForgotten: () => void }) {
  const [failed, setFailed] = useState('')
  if (err.kind !== 'project-gone' || !folder)
    return (
      <p className="empty">
        {err.kind === 'project-unknown' ? 'kalka does not know this project folder: choose Open project folder… in the menu at the top.' : err.message}
      </p>
    )
  return (
    <>
      <h2>{folder.name} is not there</h2>
      <div className="empty">
        <p>
          The project folder <code>{folder.dir}</code> was moved, renamed or deleted. It is shown again when it is back.
        </p>
        {failed && <div className="error-box">{failed}</div>}
        <div className="row">
          <button type="button" onClick={() => api.forgetProject(folder.dir).then(onForgotten, (e: Error) => setFailed(e.message))}>
            Forget this folder
          </button>
        </div>
      </div>
    </>
  )
}

/** ProjectRows is the switcher's part for project folders: those opened
 * before, and Open project folder…, with a typed path where the system
 * has no folder picker. */
export function ProjectRows({ scope, list, onChange, onChosen }: { scope: string; list: ProjectEntry[]; onChange: () => void; onChosen: () => void }) {
  const [typing, setTyping] = useState(false)
  const [path, setPath] = useState('')
  const [err, setErr] = useState('')
  useEffect(onChange, [onChange])
  const run = async (dir: string) => {
    try {
      location.hash = scopeHref(folderScope(await api.openProject(dir)))
      onChosen()
    } catch (e) {
      setErr((e as Error).message)
    }
  }
  const pick = async () => {
    setErr('')
    let dir = ''
    try {
      dir = await api.pickFolder('')
    } catch {
      setTyping(true) // no picker here: type the path
      return
    }
    if (dir) await run(dir)
  }
  return (
    <>
      {list.length > 0 && <div className="switcher-head muted small">Project folders</div>}
      {list.map((p) => (
        <div key={p.id} className={'switcher-row' + (scope === folderScope(p.id) ? ' current' : '')}>
          <a href={scopeHref(folderScope(p.id))} data-item title={p.dir} aria-current={scope === folderScope(p.id) ? 'true' : undefined} onClick={onChosen}>
            <FolderName name={p.name} />
            {p.missing && <span className="muted small"> · not found</span>}
          </a>
          <button
            type="button"
            className="link small muted"
            aria-label={`Forget ${p.name}`}
            title="Forget this folder"
            onClick={() => api.forgetProject(p.dir).then(onChange, (e: Error) => setErr(e.message))}
          >
            ×
          </button>
        </div>
      ))}
      {typing ? (
        <form
          className="switcher-create"
          onSubmit={(e) => {
            e.preventDefault()
            if (path.trim()) run(path.trim())
          }}
        >
          <p className="muted small">The folder that holds the project's documents, often one inside a repository.</p>
          <div className="row">
            <input autoFocus value={path} onChange={(e) => setPath(e.target.value)} placeholder="/path/to/repo/docs" aria-label="Project folder" />
            <button type="submit" disabled={!path.trim()}>
              Open
            </button>
          </div>
        </form>
      ) : (
        <button type="button" data-item className="link switcher-item" onClick={pick} title="Read a folder of documents kept with the code; it is not shared">
          Open project folder…
        </button>
      )}
      <OpenSamples item onOpened={onChosen} />
      {err && <div className="error-text small">{err}</div>}
    </>
  )
}
