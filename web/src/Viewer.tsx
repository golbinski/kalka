// What a project folder's page says about a folder read from GitHub, and
// what the page in the browser (web/page) has of its own: Copy link and
// About.
import { useEffect, useState } from 'react'
import type { ProjectSource } from './api'
import { Modal } from './Modal'
import { plural } from './util'

/** Viewer is given by the page in the browser. */
export interface Viewer {
  version: string
}

/** viewAddress is the address of the page in the browser for what is shown:
 * at the full commit, so that it shows the same later. */
export function viewAddress(page: string, s: ProjectSource, hash: string): string {
  const part = (v: string) => encodeURIComponent(v).replaceAll('%2F', '/')
  return page + '?repo=' + part(s.repo) + (s.path ? '&path=' + part(s.path) : '') + '&ref=' + s.commit + hash
}

function CopyLink({ source }: { source: ProjectSource }) {
  const [said, setSaid] = useState<{ copied: boolean; address: string } | null>(null)
  useEffect(() => {
    if (!said?.copied) return
    const t = setTimeout(() => setSaid(null), 3000)
    return () => clearTimeout(t)
  }, [said])
  const copy = () => {
    const address = viewAddress(location.origin + location.pathname, source, location.hash)
    ;(navigator.clipboard?.writeText(address) ?? Promise.reject()).then(
      () => setSaid({ copied: true, address }),
      () => setSaid({ copied: false, address }),
    )
  }
  return (
    <>
      <button type="button" className="link" onClick={copy} title="The address of what is on the screen, at this commit">
        <span aria-live="polite">{said?.copied ? 'Copied' : 'Copy link'}</span>
      </button>
      {said && !said.copied && (
        <span>
          {' '}
          The browser did not allow it. Copy it from here: <input readOnly value={said.address} aria-label="Link to this page" onFocus={(e) => e.target.select()} />
        </span>
      )}
    </>
  )
}

/** ProjectNote says that a project folder is read only, and where it was read
 * from. On a phone it is one row, and the rest is a tap away. */
export function ProjectNote({ source, samples, viewer }: { source?: ProjectSource; samples?: boolean; viewer?: Viewer }) {
  const [open, setOpen] = useState(false)
  return (
    <div className={'banner notice project-note' + (open ? ' open' : '')}>
      <div className={source ? 'project-says' : undefined}>
        {samples ? 'The samples that come with kalka, read only' : 'A project folder, read only'}
        <span className="project-more">
          {samples ? ': plans of real projects to learn from. To change one, copy its file into Personal.' : ': kalka shows what its documents say and checks them. Change them in the repository and review them in pull requests.'}
        </span>
      </div>
      {source && <Source source={source} viewer={viewer} />}
      <button type="button" className="link project-tap" aria-expanded={open} onClick={() => setOpen(!open)}>
        {open ? 'Less' : 'More'}
      </button>
    </div>
  )
}

/** Source says where a project folder was read from, and what of it is not
 * here. */
export function Source({ source: s, viewer }: { source: ProjectSource; viewer?: Viewer }) {
  return (
    <div className="source">
      Read from{' '}
      <a href={s.url} target="_blank" rel="noopener noreferrer">
        {s.repo}
        {s.path && <span className="project-more">, {s.path}</span>}
      </a>{' '}
      <span className="project-more">
        at <span className="mono">{s.commit.slice(0, 7)}</span>
      </span>
      {viewer && (
        <>
          {' · '}
          <CopyLink source={s} />
        </>
      )}
      {s.truncated && <div>GitHub did not list all files of this folder, because it holds too many: some plans may be missing here.</div>}
      {!!s.left?.length && (
        <details>
          <summary>{plural(s.left.length, 'file was', 'files were')} left out</summary>
          <ul>
            {s.left.map((l) => (
              <li key={l}>{l}</li>
            ))}
          </ul>
        </details>
      )}
    </div>
  )
}

/** About says which kalka the page is, and what it does with what it reads. */
export function About({ version }: Viewer) {
  const [open, setOpen] = useState(false)
  return (
    <>
      <button type="button" className="link settings-link" onClick={() => setOpen(true)}>
        About
      </button>
      {open && (
        <Modal title="About kalka view" onClose={() => setOpen(false)}>
          <p>
            Version <span className="mono">{version || 'dev'}</span>. This page is kalka itself, running in your browser: there is no server behind it.
          </p>
          <p>It reads public repositories from GitHub and asks nobody else. What it reads stays in this tab and is gone when you close it.</p>
          <p>
            <a href="https://golbinski.github.io/kalka/" target="_blank" rel="noopener noreferrer">
              What kalka is
            </a>
            {' · '}
            <a href="https://github.com/golbinski/kalka" target="_blank" rel="noopener noreferrer">
              Its source
            </a>
          </p>
          <div className="row">
            <span className="grow" />
            <button type="button" onClick={() => setOpen(false)}>
              Close
            </button>
          </div>
        </Modal>
      )}
    </>
  )
}
