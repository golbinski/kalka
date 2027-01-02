// The page on the website (spec 14.1): a folder of a repository on GitHub,
// shown by the web UI of kalka with kalka's own program in the page.
import { StrictMode, useEffect, useState, type ReactNode } from 'react'
import { createRoot } from 'react-dom/client'
import { setBackend } from '../src/api'
import { App } from '../src/App'
import { Boundary } from '../src/Boundary'
import '../src/styles.css'
import { docHref } from '../src/util'
import { About } from '../src/Viewer'
import './page.css'
import { BrokeOff, NoWebAssembly, follow, inPage, kalka, type Loaded } from './kalka'

const version = import.meta.env.VITE_KALKA_VERSION ?? ''

/** The real projects among kalka's samples, in the order and the words of
 * samples/README.md. */
const samples = [
  ['healthchecks', 'Healthchecks: alerts that must not be sent twice'],
  ['certmagic', 'CertMagic: saving a certificate and its key'],
  ['seastar', 'Seastar: threads that sleep without missing a message'],
  ['agnesse', 'Agnesse: test runs that wait for something that never comes'],
  ['hermes-agent', 'Hermes Agent: scheduled jobs that must run once, not twice and not never'],
  ['beads', 'Beads: agents that take work, hand it over, and sometimes die'],
  ['codex-rewind', 'Codex: going back to an earlier prompt, with the files (a plan for a new feature)'],
  ['conan', 'Conan: a download that is killed, and the cache after it'],
  ['quickfixj', 'QuickFIX/J: trading programs that must not lose an order, or get one twice'],
  ['grpc', 'gRPC: one call that ends once, whatever happens on the way'],
  ['tanstack-query', 'TanStack Query: when an app asks the server again, and when not'],
]

/** onGitHub is the folder an address of this page names, to look at when
 * kalka's program is not there to say; "" when it is no such address. */
export function onGitHub(q: URLSearchParams): string {
  const repo = q.get('repo') ?? ''
  if (!/^[\w.-]+\/[\w.-]+$/.test(repo) || /(^|\/)\.\.?($|\/)/.test(repo)) return ''
  const parts = (s: string | null) => (s ?? '').split('/').filter((p) => p && p !== '.' && p !== '..').map(encodeURIComponent)
  const path = parts(q.get('path'))
  const ref = parts(q.get('ref'))
  return ['https://github.com', repo, ...(ref.length || path.length ? ['tree', ...(ref.length ? ref : ['HEAD']), ...path] : [])].join('/')
}

function Frame({ children }: { children: ReactNode }) {
  return (
    <main className="page narrow viewer">
      <div className="viewer-head">
        <a className="brand-big" href="./">
          kalka
        </a>
        <About version={version} />
      </div>
      {children}
    </main>
  )
}

/** Loading says what happens until kalka runs, with a bar. The page itself
 * holds the same lines before this script (index.html). */
function Loading({ then }: { then?: string }) {
  const [at, setAt] = useState<Loaded>({ got: 0, of: 0 })
  useEffect(() => follow(setAt), [])
  const mb = (n: number) => (n / 1e6).toFixed(1)
  const says = then ?? (at === 'starts' ? 'Starting kalka…' : 'Loading kalka')
  const part = !then && at !== 'starts' ? at : { got: 0, of: 0 }
  return (
    <div className="viewer-load">
      <p role="status">{says}</p>
      <progress aria-label={says} value={part.of ? part.got : undefined} max={part.of || undefined} />
      {/* Not read out: it changes with every piece. */}
      <p className="small muted" aria-hidden="true">
        {part.got === 0 ? '\u00a0' : part.of ? `${mb(part.got)} of ${mb(part.of)} MB` : `${mb(part.got)} MB`}
      </p>
    </div>
  )
}

function Start() {
  const [address, setAddress] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const open = async () => {
    setBusy(true)
    setErr('')
    try {
      location.assign((await (await kalka()).locate(address)).query)
    } catch (e) {
      setErr(said(e))
      setBusy(false)
    }
  }
  return (
    <Frame>
      <h1>Read plans on GitHub</h1>
      <p>Open a folder of a public repository that holds plans written for kalka: with their checks, their graph and their traces. Nothing is installed, and only GitHub is asked.</p>
      <form
        className="viewer-form"
        onSubmit={(e) => {
          e.preventDefault()
          if (address.trim() && !busy) void open()
        }}
      >
        <label htmlFor="address">Address on GitHub</label>
        <div className="row">
          <input id="address" type="text" inputMode="url" autoCapitalize="none" autoCorrect="off" spellCheck={false} value={address} placeholder="https://github.com/owner/name/tree/main/docs" onChange={(e) => setAddress(e.target.value)} aria-describedby={err ? 'address-error' : undefined} />
          <button type="submit" className="primary" disabled={busy || !address.trim()}>
            Open
          </button>
        </div>
        {err && (
          <div id="address-error" className="error-text small" role="alert">
            {err}
          </div>
        )}
        {busy && <Loading />}
      </form>
      <h2>Samples of real projects</h2>
      <ul>
        {samples.map(([name, title]) => (
          <li key={name}>
            <a href={`?repo=golbinski/kalka&path=samples/${name}`}>{title}</a>
          </li>
        ))}
      </ul>
      <p>
        To write plans and review them with a team, <a href="https://golbinski.github.io/kalka/start/install/">install kalka</a>.
      </p>
    </Frame>
  )
}

/** said is an error as a sentence for the reader. */
function said(e: unknown): string {
  if (e instanceof NoWebAssembly) return 'This browser cannot run WebAssembly, which kalka needs here. Use a newer browser, or one that does not switch it off.'
  if (e instanceof BrokeOff) return 'kalka did not load in full. Check your connection and try again.'
  if (e instanceof TypeError || !(e instanceof Error)) return 'The page did not load in full. Check your connection and load it again.'
  return e.message
}

type Shown = { loading: true } | { reading: true } | { error: string; link: string; again?: boolean } | { opened: true }

function View({ query }: { query: URLSearchParams }) {
  const [shown, setShown] = useState<Shown>({ loading: true })
  const [tries, setTries] = useState(0)
  useEffect(() => {
    let gone = false
    const look = onGitHub(query)
    const show = (s: Shown) => gone || setShown(s)
    void (async () => {
      try {
        const program = await kalka()
        show({ reading: true })
        const at = await program.open(location.search)
        if (at.error) return show({ error: at.error, link: at.link ?? look })
        setBackend(inPage(program))
        if (at.file && location.hash.length < 2) history.replaceState(null, '', docHref(at.file))
        show({ opened: true })
      } catch (e) {
        show({ error: said(e), link: look, again: e instanceof BrokeOff })
      }
    })()
    return () => {
      gone = true
    }
  }, [query, tries])
  if ('opened' in shown) return <App viewer={{ version }} />
  if ('loading' in shown || 'reading' in shown) {
    return (
      <Frame>
        <Loading then={'reading' in shown ? `Reading ${query.get('repo')}…` : undefined} />
      </Frame>
    )
  }
  return (
    <Frame>
      <p role="alert">{shown.error}</p>
      {shown.again && (
        <p>
          <button
            type="button"
            className="primary"
            onClick={() => {
              setShown({ loading: true })
              setTries((n) => n + 1)
            }}
          >
            Try again
          </button>
        </p>
      )}
      <p>
        {shown.link && (
          <>
            <a href={shown.link} target="_blank" rel="noopener noreferrer">
              Look at it on GitHub
            </a>
            {' · '}
          </>
        )}
        <a href="./">Open another address</a>
      </p>
    </Frame>
  )
}

const query = new URLSearchParams(location.search)
createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <Boundary>{query.get('repo') ? <View query={query} /> : <Start />}</Boundary>
  </StrictMode>,
)
