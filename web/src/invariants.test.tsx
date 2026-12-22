// An invariant the plan changes is one item, under its id and the names the
// domain has for it (docs/language.md, 7.3).
import { expect, it } from 'vitest'
import { invariantOf, linkerOf } from './Aids'
import type { Doc } from './api'
import { itemDef } from './markdown'

it('shows the new text under every name, with what the domain says', () => {
  const doc = {
    rel: 'plan.md',
    traces: [],
    glossary: { state: 'none', terms: [] },
    invariants: [
      { ref: 'L1', id: 'L1', statement: 'Three days', was: 'Seven days', also: ['lib/library#L1', 'library#L1'], kind: 'changed', for: 'library', resolved: true, gaps: [], guarded_by: [{ trace: 0, node: 'B1' }], line: 3 },
    ],
  } as unknown as Doc
  const { items } = linkerOf(doc)
  for (const name of ['L1', 'library#L1', 'lib/library#L1']) {
    expect(itemDef(items!.get(name))).toContain('Three days\nThe domain says: Seven days')
    expect(items!.get(name)!.card ?? name).toBe('L1')
    expect(invariantOf(doc, name)?.id).toBe('L1')
  }
  expect(invariantOf(doc, 'library#L2')).toBeUndefined()
})
