// An update that can be seen (spec 24.3): what has arrived, that the window
// closes and opens again, and afterwards which version runs.
import { useEffect, useRef, useState } from 'react'
import type { UpdateStatus } from './api'
import { inDesktopWindow } from './shell'

const MB = 1 << 20

/** Arrived is the bar of a download; without a size it only moves. */
export function Arrived({ u }: { u: UpdateStatus }) {
  const [done, size] = [u.done ?? 0, u.size ?? 0]
  const text = size > 0 ? `${Math.floor(done / MB)} of ${Math.ceil(size / MB)} MB` : ''
  return (
    <span className="arrived">
      <progress aria-label={`Downloading kalka ${u.latest}`} max={size || undefined} value={size > 0 ? done : undefined} />
      {text && <span className="small">{text}</span>}
    </span>
  )
}

const SEEN = 'kalka.updated-seen'
const seen = () => {
  try {
    return localStorage.getItem(SEEN) ?? ''
  } catch {
    return ''
  }
}

/** UpdateBanner: kalka restarts when the download is done, or has done so. */
export function UpdateBanner({ u }: { u: UpdateStatus }) {
  const [closed, setClosed] = useState(seen)
  if (u.state === 'downloading' && u.restarts)
    return (
      <div className="banner notice">
        Downloading kalka {u.latest}. kalka restarts by itself when it is done. <Arrived u={u} />
      </div>
    )
  if (!u.updated || closed === u.current) return null
  return (
    <div className="banner notice">
      kalka was updated to {u.current}.{' '}
      {u.updated_notes && (
        <a href={u.updated_notes} target="_blank" rel="noopener noreferrer">
          Release notes
        </a>
      )}{' '}
      ·{' '}
      <button
        type="button"
        className="link"
        onClick={() => {
          setClosed(u.current)
          try {
            localStorage.setItem(SEEN, u.current)
          } catch {
            /* a private window */
          }
        }}
      >
        Close
      </button>
    </div>
  )
}

/** How long kalka may be away before the page says what to do. */
const LATE = 120_000

/** Updating covers the page from the installation until kalka is back. */
export function Updating({ latest }: { latest?: string }) {
  const ref = useRef<HTMLDialogElement>(null)
  const [late, setLate] = useState(false)
  useEffect(() => {
    const d = ref.current
    if (d && !d.open) {
      try {
        d.showModal()
      } catch {
        d.setAttribute('open', '')
      }
    }
    const t = setTimeout(() => setLate(true), LATE)
    return () => {
      clearTimeout(t)
      if (d?.open) d.close?.()
    }
  }, [])
  return (
    <dialog ref={ref} className="updating" aria-labelledby="updating" onKeyDown={(e) => e.key === 'Escape' && e.preventDefault()} onCancel={(e) => e.preventDefault()} onClose={(e) => e.currentTarget.isConnected && e.currentTarget.showModal?.()}>
      <div role="status">
        <h1 id="updating" tabIndex={-1} autoFocus>
          Updating kalka{latest && ` to ${latest}`}
        </h1>
        {late ? (
          <p>This takes longer than it should. Open kalka again from its icon.</p>
        ) : (
          <>
            <progress aria-label="Installing" />
            <p>{inDesktopWindow() ? 'This window closes for a moment and opens again by itself.' : 'kalka stops for a moment and starts again by itself.'}</p>
          </>
        )}
      </div>
    </dialog>
  )
}
