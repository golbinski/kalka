import { describe, expect, it } from 'vitest'
import { blocking, bySeverity, confirmable, isProblem, listed, ruleText, where } from './diag'
import type { Problem } from './api'

const p = (rule: string, severity: Problem['severity'], extra: Partial<Problem> = {}): Problem => ({ rule, id: 'MODEL01', severity, message: rule, ...extra })

describe('diagnostics', () => {
  const doc = {
    problems: [
      p('not-published', 'note'),
      p('domain-newer', 'note'),
      p('domain-not-here', 'unchecked'),
      p('step-without-why', 'warning', { line: 9 }),
      p('kalka-id-invalid', 'blocking'),
      p('unknown-step', 'error', { line: 4 }),
    ],
  }
  it('splits what blocks from what asks first', () => {
    expect(blocking(doc).map((x) => x.rule)).toEqual(['kalka-id-invalid'])
    expect(confirmable(doc).map((x) => x.rule)).toEqual(['unknown-step'])
  })
  it('leaves out the local note', () => {
    expect(listed(doc).map((x) => x.rule)).toEqual(['domain-newer', 'domain-not-here', 'step-without-why', 'kalka-id-invalid', 'unknown-step'])
  })
  it('orders by severity, then file order', () => {
    expect(bySeverity(listed(doc)).map((x) => x.rule)).toEqual(['kalka-id-invalid', 'unknown-step', 'step-without-why', 'domain-not-here', 'domain-newer'])
  })
  it('tells problems from what is not one', () => {
    expect(doc.problems.filter(isProblem).map((x) => x.rule)).toEqual(['step-without-why', 'kalka-id-invalid', 'unknown-step'])
  })
  it('says where', () => {
    expect(where(p('alias-used', 'warning', { line: 3, column: 7 }))).toBe('line 3, column 7')
    expect(where(p('not-published', 'note'))).toBe('')
    expect(ruleText({ rule: 'unknown-step', id: 'MODEL04' })).toBe('unknown-step (MODEL04)')
    expect(ruleText({ rule: 'unknown-step' })).toBe('unknown-step')
  })
})
