import { useEffect, useState } from 'react'
import { act } from './actions'
import { api, type JoinPreview, type Status } from './api'
import { AUTOJOIN_KEY } from './Join'
import { inDesktopWindow } from './shell'
import { plural, setupFromInvite, useRoute } from './util'

/** waitForStart waits for the daemon to start, on the same port, after
 * settings or a key were saved, and reloads the page. It answers '' then,
 * else what to say. */
export async function waitForStart(): Promise<string> {
  for (let i = 0; i < 60; i++) {
    await new Promise((r) => setTimeout(r, 500))
    try {
      const s = await api.status()
      if (!s.setup) {
        location.reload()
        return ''
      }
    } catch {
      /* restarting */
    }
  }
  return inDesktopWindow()
    ? 'kalka did not start with these settings. Open it again from its icon; what went wrong is in kalka.log in its configuration folder.'
    : 'kalka did not come back after saving. Check the terminal it runs in, or kalka.log in its configuration folder.'
}

// Setup asks for the three required settings (spec 5). Opened from an
// invite, the email and the server come from it and only the folder is
// asked; "Save and join" then joins without a second click (spec 11.1).
export function Setup({ status }: { status: Status }) {
  const [email, setEmail] = useState('')
  const [mode, setMode] = useState<'cloud' | 'server'>('cloud')
  const [server, setServer] = useState('')
  const [folder, setFolder] = useState(status.defaults?.folder ?? '')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [invite, setInvite] = useState<JoinPreview | null>(null)
  const [changing, setChanging] = useState(false)
  const route = useRoute()
  const token = route.view === 'join' ? route.token : ''

  useEffect(() => {
    if (!token) return
    let live = true
    api.joinPreview(token).then(
      (p) => {
        if (!live) return
        const f = setupFromInvite(p)
        setInvite(p)
        setEmail(f.email)
        setMode(f.mode)
        setServer(f.server)
      },
      () => {},
    )
    return () => {
      live = false
    }
  }, [token])

  const choose = async () => {
    setErr('')
    try {
      const dir = await api.pickFolder(folder)
      if (dir) setFolder(dir)
    } catch (e) {
      setErr((e as Error).message)
    }
  }

  const save = async (e: React.FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setErr('')
    try {
      await api.setup({ email: email.trim(), rendezvous: mode === 'cloud' ? 'peerjs-cloud' : server.trim(), folder: folder.trim() })
      if (invite) {
        try {
          sessionStorage.setItem(AUTOJOIN_KEY, invite.token)
        } catch {
          /* then the join screen asks once more */
        }
      }
      const problem = await waitForStart()
      if (problem === '') return
      setErr(problem)
    } catch (e) {
      setErr((e as Error).message)
    }
    setBusy(false)
  }

  const serverName = mode === 'cloud' ? 'the public demo server' : server
  const fixed = invite && !changing
  return (
    <div className="page narrow">
      <h1>{invite ? `Join ${invite.name}` : 'Set up kalka'}</h1>
      {invite ? (
        <p>
          {invite.inviter} invited you to the team <b>{invite.name}</b>. Choose where kalka keeps your blueprints, and you are in as soon as{' '}
          {invite.inviter.split('@')[0]}'s kalka is running.
        </p>
      ) : (
        <p className="muted">
          Three settings. You can change them later with <code>kalka setup</code>.
        </p>
      )}
      <form className="form" onSubmit={save}>
        {fixed ? (
          <div className="facts">
            You join as <b>{email}</b>, through {serverName}.{' '}
            <button type="button" className="link" onClick={() => setChanging(true)}>
              Change
            </button>
          </div>
        ) : (
          <>
            <label>
              Your email
              <input type="email" required value={email} onChange={(e) => setEmail(e.target.value)} placeholder="you@library.example" autoFocus={!invite} />
              <span className="muted small">
                {invite
                  ? `The invite is for ${invite.email}; another address cannot use it.`
                  : 'Teammates reach you by this address. It is how they find you, not an account.'}
              </span>
            </label>
            <fieldset>
              <legend>Your team's kalka server (rendezvous)</legend>
              <label className="inline">
                <input type="radio" checked={mode === 'server'} onChange={() => setMode('server')} /> Your team's server
              </label>
              {mode === 'server' && (
                <input type="url" required value={server} onChange={(e) => setServer(e.target.value)} placeholder="wss://kalka.example.org/" />
              )}
              <label className="inline">
                <input type="radio" checked={mode === 'cloud'} onChange={() => setMode('cloud')} /> Public demo server
              </label>
              {mode === 'cloud' && <span className="muted small">For trying kalka: community-run, no availability guarantee, not for confidential plans.</span>}
            </fieldset>
          </>
        )}
        <label>
          Blueprint folder
          <span className="row">
            <input type="text" className="grow" required value={folder} onChange={(e) => setFolder(e.target.value)} autoFocus={!!invite} />
            {inDesktopWindow() && (
              <button type="button" onClick={choose}>
                Choose…
              </button>
            )}
          </span>
          <span className="muted small">Created if it does not exist. The suggested folder is fine; your blueprints and your teams' are kept here.</span>
        </label>
        {err && <div className="error-box">{err}</div>}
        <button type="submit" className="primary" {...act('setup.save')} disabled={busy}>
          {busy ? 'Starting…' : invite ? `Save and join ${invite.name}` : 'Save and start'}
        </button>
      </form>
    </div>
  )
}

/** OpenFolder opens a folder under the blueprint folder in the file
 * manager (spec 11.1). */
export function OpenFolder({ rel = '', label = 'Open folder' }: { rel?: string; label?: string }) {
  const [err, setErr] = useState('')
  return (
    <span className="row">
      <button
        type="button"
        onClick={() =>
          api.openFolder(rel).then(
            () => setErr(''),
            (e: Error) => setErr(e.message),
          )
        }
      >
        {label}
      </button>
      {err && <span className="error-text small">{err}</span>}
    </span>
  )
}

/** AddSamples copies the sample blueprints into Personal/samples (kalka
 * samples, spec 12.1); files already there are kept. */
export function AddSamples({ onAdded }: { onAdded?: () => void }) {
  const [busy, setBusy] = useState(false)
  const [note, setNote] = useState('')
  const add = async () => {
    setBusy(true)
    try {
      const r = await api.samples()
      setNote(r.written.length ? `Added ${plural(r.written.length, 'sample')} to Personal/samples.` : 'The samples are already in Personal/samples.')
      onAdded?.()
    } catch (e) {
      setNote((e as Error).message)
    }
    setBusy(false)
  }
  return (
    <>
      <button type="button" onClick={add} disabled={busy} {...act('samples.add')}>
        {busy ? 'Adding…' : 'Add sample blueprints'}
      </button>
      {note && <span className="muted small">{note}</span>}
    </>
  )
}
