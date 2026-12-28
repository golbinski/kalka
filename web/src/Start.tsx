// The start pane (spec 11.1): what the page shows while no document is
// open: what needs you, over all teams, or how to begin.
import type { ReactNode } from 'react'
import type { Status, Team } from './api'
import { isFolder, PERSONAL } from './scope'
import { scopeHref } from './util'
import { OpenSamples } from './Projects'
import { OpenFolder } from './Views'

/** Start names the page. */
export function Start({ children }: { children: ReactNode }) {
  return (
    <div className="page start">
      <h1 className="start-name">kalka</h1>
      {children}
    </div>
  )
}

/** Quiet is the start pane with nothing to list: kalka's mark, and what is
 * said, in the middle of the room there is. */
export function Quiet({ children }: { children: ReactNode }) {
  return (
    <div className="begin">
      {/* The app's icon (internal/desktop/icons.go, AppIcon) in lines. */}
      <svg className="begin-mark" viewBox="0 0 44 44" aria-hidden="true">
        <rect x="1" y="1" width="42" height="42" rx="10" />
        <circle cx="22" cy="22" r="14.7" />
        <circle cx="22" cy="22" r="7.5" />
      </svg>
      {children}
    </div>
  )
}

/** Begin is said when nothing needs you: choose a document, or how the
 * first one gets here. */
export function Begin({ scope, empty, status, team }: { scope: string; empty: boolean; status: Status; team?: Team }) {
  if (!empty) return <p className="muted">Choose a document in the tree.</p>
  if (isFolder(scope))
    return (
      <div className="empty">
        <p>
          <b>No kalka documents in this folder.</b> A document is one of kalka&apos;s when it has a <code>kalka_</code> key or a typed block; <code>kalka agents guide</code> tells an agent how to write one.
        </p>
      </div>
    )
  if (scope === PERSONAL)
    return (
      <div className="empty">
        <p>
          <b>Nothing in Personal yet.</b> Personal is only on this computer: what you write here stays yours until you publish it to a team.
        </p>
        <p className="muted">
          Put a Markdown file into <code>{status.folder}/personal</code>, or ask an agent to write one (<code>kalka agents guide</code> tells it how).
        </p>
        <div className="row center">
          <OpenFolder rel="personal" />
          <OpenSamples />
        </div>
      </div>
    )
  return (
    <div className="empty">
      <p>
        <b>No documents in {team?.name ?? scope} yet.</b> They arrive as members publish them.
      </p>
      <div className="row center">
        <a className="button" href={scopeHref(PERSONAL)}>
          Publish one from Personal
        </a>
        <a href={scopeHref(scope, 'team')}>Invite a teammate</a>
      </div>
    </div>
  )
}
