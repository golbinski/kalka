// Diagnostics of a document (spec 6.17), as the daemon's checker reports
// them: the page never computes one itself.
import type { Doc, Problem, Severity } from './api'

/** Blocking diagnostics: the file cannot be published until they are fixed. */
export const blocking = (doc: Pick<Doc, 'problems'>): Problem[] => doc.problems.filter((p) => p.severity === 'blocking')

/** Errors: Publish and Release ask first. */
export const confirmable = (doc: Pick<Doc, 'problems'>): Problem[] => doc.problems.filter((p) => p.severity === 'error')

/** isProblem is true for what asks for a fix: blocking, errors, warnings. */
export const isProblem = (p: Problem): boolean => p.severity === 'blocking' || p.severity === 'error' || p.severity === 'warning'

/** What the checks list shows: everything but the note that a document is
 * local, which the header already says. */
export const listed = (doc: Pick<Doc, 'problems'>): Problem[] => doc.problems.filter((p) => p.rule !== 'not-published')

const order: Record<Severity, number> = { blocking: 0, error: 1, warning: 2, unchecked: 3, note: 4 }

/** bySeverity sorts blocking first, then errors, warnings, what could not
 * be checked and notes, keeping file order within each. */
export function bySeverity(ps: Problem[]): Problem[] {
  return ps
    .map((p, i) => ({ p, i }))
    .sort((a, b) => order[a.p.severity] - order[b.p.severity] || a.i - b.i)
    .map((x) => x.p)
}

/** ruleText is the rule as kalka check writes it: its name, then its id.
 * Without the id the name stands alone; an id never does. */
export const ruleText = (p: { rule: string; id?: string }): string => (p.id ? `${p.rule} (${p.id})` : p.rule)

/** where is "line 12" or "line 12, column 4", or "". */
export function where(p: Problem): string {
  if (!p.line) return ''
  return p.column ? `line ${p.line}, column ${p.column}` : `line ${p.line}`
}
