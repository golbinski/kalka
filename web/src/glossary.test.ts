import { describe, expect, it } from 'vitest'
import corpus from '../../testdata/glossary/corpus.json'
import type { Term } from './api'
import { Matcher } from './glossary'
import { render, renderParts, termCounts, type ItemRef, type Linker } from './markdown'

const terms = corpus.terms.map((t) => ({ ...t, line: 0 })) as Term[]

// The Go tests run the same corpus through the daemon's matcher.
describe('glossary corpus', () => {
  const m = new Matcher(terms)
  for (const c of corpus.cases) {
    it(JSON.stringify(c.text), () => {
      const got = m.match(c.text).map((x) => [c.text.slice(x.start, x.end), x.term, x.alias])
      expect(got).toEqual(c.matches)
    })
  }
})

describe('linking', () => {
  const link: Linker = {
    terms: new Matcher(terms),
    items: new Map<string, ItemRef>([
      ['I1', { kind: 'invariant', text: 'A parcel has one courier at a time', origin: 'this document', state: 'guarded by C2' }],
      ['delivery#I3', { kind: 'invariant', text: 'At most three attempts', origin: 'domain delivery' }],
      ['G1', { kind: 'goal', text: 'The recipient knows when to expect the parcel', origin: 'this document', state: 'claimed' }],
      ['parent#G2', { kind: 'goal', text: 'No parcel is lost', origin: 'DEV-100 Parcels', state: 'claimed', href: '#/doc/epic.md?at=goal-G2' }],
      ['C2', { kind: 'step', text: 'Assign the courier', origin: 'trace 1, lane code', href: '#/trace/plan.md/1?node=C2' }],
    ]),
  }
  const dom = (src: string) => {
    const d = document.createElement('div')
    d.innerHTML = render(src, link)
    return d
  }

  it('links prose, headings and link text, not code or link targets', () => {
    const d = dom('## Parcel rules\n\nA package and `parcel` and [the depot](https://example.org/parcel) and\n\n```\nparcel\n```\n')
    expect([...d.querySelectorAll('.term')].map((e) => e.textContent)).toEqual(['Parcel', 'package', 'depot'])
    expect(d.querySelector('.term.alias')?.getAttribute('data-def')).toContain('An alias of “parcel”')
    expect(d.querySelector('a')?.getAttribute('href')).toBe('https://example.org/parcel')
    expect(d.querySelector('code')?.textContent).toBe('parcel')
  })

  it('matches a term across a line break, and not across markup', () => {
    const d = dom('one delivery\nattempt, and par*cel*')
    expect([...d.querySelectorAll('.term')].map((e) => e.textContent)).toEqual(['delivery\nattempt'])
  })

  it('links item references as whole words, not inside links', () => {
    const d = dom('I1 holds, see delivery#I3; not I10 or xI1, [I1](https://example.org)')
    expect([...d.querySelectorAll('.item-ref')].map((e) => e.getAttribute('data-item'))).toEqual(['I1', 'delivery#I3'])
    expect(d.querySelector('.item-ref')?.getAttribute('data-def')).toBe('A parcel has one courier at a time\ninvariant · this document · guarded by C2')
  })

  it('links every kind of reference the same way: text, origin, state', () => {
    const d = dom('G1 is reached by C2, toward parent#G2; G2 alone is nothing here.')
    const refs = [...d.querySelectorAll('.item-ref')]
    expect(refs.map((e) => e.getAttribute('data-item'))).toEqual(['G1', 'C2', 'parent#G2'])
    expect(refs.map((e) => e.getAttribute('data-def'))).toEqual([
      'The recipient knows when to expect the parcel\ngoal · this document · claimed',
      'Assign the courier\nstep · trace 1, lane code',
      'No parcel is lost\ngoal · DEV-100 Parcels · claimed',
    ])
    expect(refs.every((e) => e.getAttribute('role') === 'link' && e.getAttribute('tabindex') === '0')).toBe(true)
  })

  it('escapes what it inserts', () => {
    const bad = new Matcher([{ term: 'parcel', definition: '"><img src=x onerror=alert(1)>', line: 0 }])
    const d = document.createElement('div')
    d.innerHTML = render('a parcel', { terms: bad })
    expect(d.querySelector('img')).toBeNull()
    expect(d.querySelector('.term')?.getAttribute('data-def')).toContain('<img')
  })

  it('counts terms and cuts out typed blocks', () => {
    const c = termCounts(['Parcels go to the depot.', '# Parcel'], link.terms!)
    expect([...c.entries()].sort()).toEqual([
      [0, 2],
      [3, 1],
    ])
    const parts = renderParts('## Rules\n\n```invariants v1\ninvariants: []\n```\n', 10, link)
    expect(parts.map((p) => p.kind)).toEqual(['html', 'invariants'])
    expect(parts[1]).toMatchObject({ line: 12, end: 14 })
  })
})
