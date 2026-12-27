// A live example of the documentation site (site/): the plan, beside it the
// drawing with its findings as the app shows them, and below it what kalka
// check prints. The site draws it while it is built (ExampleServer.tsx);
// Edit makes the text editable (ExampleClient.tsx).
import type { ReactNode } from 'react'
import type { Doc, Trace, Walkthrough } from './api'
import { Telling, walkTitle } from './Stop'
import { TraceInline } from './Trace'

/** What the checker says of a text (internal/site, Checked). */
export interface Checked {
  lines: string
  says: string
  traces: Trace[]
  walkthroughs: Walkthrough[]
}

export interface ExampleData {
  id: string
  name: string
  text: string
  /** The page's other documents, which this one may name. */
  beside: string[]
}

/** The drawing asks for a document; an example has only its traces. */
export function exampleDoc(name: string, traces: Trace[]): Doc {
  return {
    path: name, rel: name, title: name, role: 'reader', self: '', rev: '', scope: 'project', kind: 'blueprint', keys: {},
    sections: [], headings: [], entries: [], problems: [], invariants: [], glossary: { state: 'none', terms: [] }, traces, refs: {},
  }
}

/** Goes a stop back or on, in the walkthrough of that index. */
export type Go = (walk: number, by: number) => void

/** A walkthrough of an example. All its stops are written, so that a page
 * without JavaScript shows them; else only the one with the class now is in
 * sight (site/public/frame.css). In a drawn example, which has no go, the
 * site's own script moves that class (site/src/example/element.ts). */
function Story({ w, at, go }: { w: Walkthrough; at: number; go?: Go }) {
  const by = (n: number, name: string, end: boolean) => (
    // Not disabled at the end: a button that is loses the keyboard's place.
    <button type="button" data-by={n} aria-disabled={end} className={n > 0 ? 'primary' : undefined} onClick={go && (() => !end && go(w.index, n))}>
      {name}
    </button>
  )
  return (
    <section className="ex-walk" data-walk={w.index} aria-label={'Walkthrough: ' + walkTitle(w)}>
      <h3>{walkTitle(w)}</h3>
      <div className="ex-stops" aria-live="polite">
        {w.stops.map((s, i) => (
          <div key={s.id} className={'ex-stop walk-tell' + (i === at ? ' now' : '')}>
            <h4 className="walk-name">
              {s.text} <span className="mono walk-sid">{s.id}</span>
            </h4>
            <Telling s={s} />
            {w.stops.length > 1 && (
              <p className="ex-count muted small">
                Stop {i + 1} of {w.stops.length}
              </p>
            )}
          </div>
        ))}
      </div>
      {w.stops.length > 1 && (
        <div className="walk-nav ex-nav">
          {by(-1, 'Back', at === 0)}
          {by(1, 'Next', at === w.stops.length - 1)}
        </div>
      )}
    </section>
  )
}

export function Example({
  name,
  checked,
  bar,
  children,
  at = {},
  go,
}: {
  name: string
  checked: Checked
  bar: ReactNode
  children: ReactNode
  /** The open stop of each walkthrough; the first where it says none. */
  at?: Record<number, number>
  go?: Go
}) {
  const doc = exampleDoc(name, checked.traces)
  const walks = checked.walkthroughs.filter((w) => w.stops.length > 0)
  return (
    <div className="ex">
      <div className="ex-bar">
        <span className="mono">{name}</span>
        {bar}
      </div>
      <div className={'ex-both' + (checked.traces.length > 0 ? '' : ' ex-text-only')}>
        <div className="ex-plan">{children}</div>
        {checked.traces.length > 0 && (
          <div className="ex-drawing">
            {checked.traces.map((t) => (
              <TraceInline key={t.index} t={t} doc={doc} alone />
            ))}
            {walks.map((w) => (
              <Story key={'w' + w.index} w={w} at={Math.min(at[w.index] ?? 0, w.stops.length - 1)} go={go} />
            ))}
          </div>
        )}
      </div>
      <pre className="ex-lines" role="status" aria-label="What kalka check prints">
        {checked.lines}
        <b>{checked.says}</b>
      </pre>
    </div>
  )
}

/** The text as it is read. */
export function Plan({ text }: { text: string }) {
  return (
    <pre className="ex-text" tabIndex={0} aria-label="The plan">
      <code>{text}</code>
    </pre>
  )
}
