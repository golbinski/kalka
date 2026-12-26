// A live example of the documentation site (site/): the plan, beside it the
// drawing with its findings as the app shows them, and below it what kalka
// check prints. The site draws it while it is built (ExampleServer.tsx);
// Edit makes the text editable (ExampleClient.tsx).
import type { ReactNode } from 'react'
import type { Doc, Trace } from './api'
import { TraceInline } from './Trace'

/** What the checker says of a text (internal/site, Checked). */
export interface Checked {
  lines: string
  says: string
  traces: Trace[]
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

export function Example({ name, checked, bar, children }: { name: string; checked: Checked; bar: ReactNode; children: ReactNode }) {
  const doc = exampleDoc(name, checked.traces)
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
