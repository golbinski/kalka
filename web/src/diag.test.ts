import { describe, expect, it } from 'vitest'
import { blocking, bySeverity, confirmable, isProblem, listed, where } from './diag'
import type { Problem } from './api'

const p = (rule: string, severity: Problem['severity'], extra: Partial<Problem> = {}): Problem => ({ rule, severity, message: rule, ...extra })

describe('diagnostics', () => {
  const doc = {
    problems: [
      p('F006', 'note'),
      p('R002', 'note'),
      p('R001', 'unchecked'),
      p('T012', 'warning', { line: 9 }),
      p('F003', 'blocking'),
      p('T013', 'error', { line: 4 }),
    ],
  }
  it('splits what blocks from what asks first', () => {
    expect(blocking(doc).map((x) => x.rule)).toEqual(['F003'])
    expect(confirmable(doc).map((x) => x.rule)).toEqual(['T013'])
  })
  it('leaves out the local note', () => {
    expect(listed(doc).map((x) => x.rule)).toEqual(['R002', 'R001', 'T012', 'F003', 'T013'])
  })
  it('orders by severity, then file order', () => {
    expect(bySeverity(listed(doc)).map((x) => x.rule)).toEqual(['F003', 'T013', 'T012', 'R001', 'R002'])
  })
  it('tells problems from what is not one', () => {
    expect(doc.problems.filter(isProblem).map((x) => x.rule)).toEqual(['T012', 'F003', 'T013'])
  })
  it('says where', () => {
    expect(where(p('G006', 'warning', { line: 3, column: 7 }))).toBe('line 3, column 7')
    expect(where(p('F006', 'note'))).toBe('')
  })
})
