// The document's diagnostics (spec 6.17), with each rule's title and
// meaning from the registry, and the confirmation Publish and Release ask
// for when the document has errors.
import { useEffect, useState } from 'react'
import { api, type Doc, type Problem, type Rule } from './api'
import { bySeverity, confirmable, isProblem, listed, where } from './diag'
import { SideFold } from './Aids'
import { plural } from './util'

let rulesCache: Promise<Map<string, Rule>> | null = null

/** useRules loads the registry once per page. */
export function useRules(): Map<string, Rule> {
  const [rules, setRules] = useState<Map<string, Rule>>(new Map())
  useEffect(() => {
    if (!rulesCache) {
      rulesCache = api.rules().then(
        (l) => new Map(l.map((r) => [r.id, r])),
        () => {
          rulesCache = null
          return new Map()
        },
      )
    }
    let live = true
    rulesCache.then((m) => live && setRules(m))
    return () => {
      live = false
    }
  }, [])
  return rules
}

function Item({ p, rules }: { p: Problem; rules: Map<string, Rule> }) {
  const [open, setOpen] = useState(false)
  const r = rules.get(p.rule)
  const at = where(p)
  const title = p.title ?? r?.title
  return (
    <li className={'diag diag-' + p.severity}>
      <span className="diag-sev">{p.severity === 'unchecked' ? 'not checked' : p.severity}</span>{' '}
      <span>
        {at && <span className="muted small">{at} · </span>}
        {p.message}{' '}
        <button type="button" className="link small" aria-expanded={open} onClick={() => setOpen(!open)} title="What this rule means and why it exists">
          <span className="mono">{p.rule}</span>
          {title && ` ${title}`}
        </button>
        {p.fix && (
          <span className="muted small">
            {' '}
            · write “{p.fix.text}”
          </span>
        )}
        {open && r && (
          <span className="diag-why">
            {r.meaning} <i>Why:</i> {r.why}
          </span>
        )}
      </span>
    </li>
  )
}

/** DiagnosticsPanel lists what kalka check reports for the document: the
 * problems first, then what could not be checked and the notes, which are
 * facts about the document rather than something to fix. */
export function DiagnosticsPanel({ doc, open }: { doc: Doc; open: boolean }) {
  const rules = useRules()
  const ps = bySeverity(listed(doc))
  if (ps.length === 0) return null
  const problems = ps.filter(isProblem)
  const rest = ps.filter((p) => !isProblem(p))
  const count = (s: string) => ps.filter((p) => p.severity === s).length
  const blocked = count('blocking')
  const errors = count('error')
  const parts = [
    blocked && `${blocked} blocking`,
    errors && plural(errors, 'error'),
    count('warning') && plural(count('warning'), 'warning'),
    count('unchecked') && `${count('unchecked')} not checked`,
    count('note') && plural(count('note'), 'note'),
  ].filter(Boolean)
  return (
    <SideFold icon="attention" tone={problems.length > 0 ? 'warn' : ''} name="Checks" count={parts.join(', ')} title="What kalka check reports" open={blocked + errors > 0 || (open && problems.length > 0)}>
      {problems.length > 0 && (
        <ul className="plain diag-list">
          {problems.map((p, i) => (
            <Item key={i} p={p} rules={rules} />
          ))}
        </ul>
      )}
      {rest.length > 0 && (
        <ul className="plain diag-list diag-notes" aria-label="Not checked and notes">
          {rest.map((p, i) => (
            <Item key={i} p={p} rules={rules} />
          ))}
        </ul>
      )}
    </SideFold>
  )
}

/** ErrorConfirm shows the errors before Publish or Release: they never
 * block, so the button says "anyway". */
export function ErrorConfirm({ doc, verb }: { doc: Pick<Doc, 'problems'>; verb: string }) {
  const rules = useRules()
  const errs = confirmable(doc)
  if (errs.length === 0) return null
  return (
    <div className="confirm-box warn" role="alert">
      <p>
        kalka check reports {plural(errs.length, 'error')} in this document. {verb} it anyway, or fix {errs.length === 1 ? 'it' : 'them'} first.
      </p>
      <ul className="plain diag-list">
        {errs.map((p, i) => (
          <Item key={i} p={p} rules={rules} />
        ))}
      </ul>
    </div>
  )
}
