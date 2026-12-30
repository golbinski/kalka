// What a step's card says (spec 11.1): its findings, each led by its class,
// and the contract lines of the block, quoted. The height a card needs is
// worked out here from the same parts, so that the layout has room for what
// is drawn: each part is given the number of lines it may take, and is cut
// after them.
import type { Doc, RouteStep, Trace, TraceNode } from './api'
import { phraseKey } from './glossary'
import { CARD_W, groupDivs, type Grouped } from './traceLayout'
import { isQuestion, plain, QUIET, type Keyword } from './words'

/** The classes that depend on this reader's plugins. */
export const NEUTRAL = new Set(['unresolved', 'stale'])

/** loud is a finding that needs attention: neither a question nor about a
 * link that this reader could not open. */
export const loud = (d: { class: string }) => !NEUTRAL.has(d.class) && !isQuestion(d.class) && d.class !== QUIET

/** Finding is a divergence in words: its class, what it is about, and a
 * sentence that uses the keywords, marked as `code`. */
export interface Finding {
  name: string
  about: string
  says: string
}

const and = (xs: string[]) => (xs.length < 2 ? xs.join('') : `${xs.slice(0, -1).join(', ')} and ${xs[xs.length - 1]}`)

/** changed is what the unguarded changes of one step are about: the
 * invariants, and the terms changed, without a domain qualifier. */
export function changed(d: Grouped): { invariants: string[]; terms: string[] } {
  const all = d.merged ?? [d]
  return {
    invariants: [...new Set(all.map((x) => x.names?.[0] ?? ''))].filter(Boolean),
    terms: [...new Set(all.flatMap((x) => (x.names ?? []).slice(1).map((n) => n.slice(n.indexOf('#') + 1))))],
  }
}

/** routeText is a route in one line. short leaves out its middle: the first
 * step and the last two stay. */
export function routeText(route: RouteStep[], short = false): string {
  const xs = route.map((s) => (s.by === 'back' ? '`back` ' : '') + s.step)
  return (short && xs.length > 4 ? [xs[0], '…', ...xs.slice(-2)] : xs).join(' → ')
}

/** RouteStory is what happens to a condition on the route of a finding: the
 * step that ends it, if it was true before, and the steps of the lane that
 * ensure it and are not on the route. */
export function routeStory(t: Trace, d: Grouped): { ended?: string; elsewhere: string[] } {
  const name = d.names?.[0] ?? ''
  const route = d.route ?? []
  const step = (id: string) => t.nodes?.find((n) => n.id === id)
  const lane = step(d.node)?.lane
  let holds = !!t.assumes?.find((a) => a.lane === lane)?.conditions.includes(name)
  let ended: string | undefined
  for (const s of route.slice(0, -1)) {
    const n = step(s.step)
    if (!n || n.change === 'removed') continue
    if (n.ensures?.includes(name)) holds = true
    else if (holds && n.ends?.includes(name)) {
      holds = false
      ended = n.id
    }
  }
  const elsewhere = (t.nodes ?? []).filter((n) => n.lane === lane && n.change !== 'removed' && n.ensures?.includes(name) && !route.some((s) => s.step === n.id)).map((n) => n.id)
  return { ended, elsewhere }
}

/** finding is a divergence in words; short cuts the middle of its route. */
export function finding(d: Grouped, t?: Trace, short = false): Finding {
  const route = routeText(d.route ?? [], short)
  const nodes = d.nodes ?? []
  const names = d.names ?? []
  const f = (says: string, about = ''): Finding => ({ name: d.class, about, says })
  switch (d.class) {
    case 'implementation-only':
      return f('`realizes` no step above')
    case 'unrealized':
      return f('no step below `realizes` it')
    case 'merged':
      return f(`\`realizes\` ${and(nodes)}`)
    case 'expanded':
      return f(`realized by ${and(nodes)}`)
    case 'scattered': {
      const own = nodes.slice(0, -1)
      return f(`${nodes[nodes.length - 1]} runs ${own.length > 2 ? 'among' : 'between'} ${and(own)}`)
    }
    case 'reordered':
      return f(`before ${nodes[0]} here, after it in ${d.lane}`)
    case 'skipped':
      return f(`no step in ${d.lane} between`)
    case 'unestablished':
      return f(`not true ${d.route?.length === 1 ? 'at' : 'on'} ${route}`, names.join(', '))
    case 'dropped':
      return f(`no step in ${d.lane} \`ensures\` ${names.length > 1 ? 'them' : 'it'}`, names.join(', '))
    case 'unguarded-change': {
      const c = changed(d)
      return f(c.invariants.length === 1 ? `add \`guards ${c.invariants[0]}\`?` : `add \`guards\` for ${c.invariants.length} invariants?`, c.terms.join(', '))
    }
    case 'partly-reached':
      return f(`${route} ends without a goal`)
    case 'assumed':
      return f(`no step of lane ${d.lane} makes it true`, names.join(', '))
    case 'stale':
      return f('`ref` changed')
    case 'unresolved':
      if (d.detail === 'resolving…') return f('opening `ref`…')
      return f(t?.nodes?.some((n) => n.id === d.node && !n.ref) ? 'no `ref`' : '`ref` not opened')
    default:
      return f(d.detail ?? '')
  }
}

/** findingText is a finding in one line. */
export function findingText(d: Grouped, t?: Trace): string {
  const f = finding(d, t)
  return `${f.name}${f.about ? ' ' + f.about : ''}: ${plain(f.says)}`
}

export type ContractKeyword = Extract<Keyword, 'requires' | 'ensures' | 'ends' | 'changes' | 'guards'>
const CONTRACT: ContractKeyword[] = ['requires', 'ensures', 'ends', 'changes', 'guards']

/** Line is a contract line of a step as the block has it. text is there on
 * the line that gives the condition its text; help is it on the others. */
export interface Line {
  keyword: ContractKeyword
  value: string
  text?: string
  help?: string
}

/** hasContracts: some step has a line that "Show contracts" shows. */
export const hasContracts = (t: Trace) => (t.nodes ?? []).some((n) => CONTRACT.some((k) => (n[k]?.length ?? 0) > 0))

/** contractLines are the lines of a step: all of them, or those a finding is
 * about. termOf gives the glossary term a changes value names. */
export function contractLines(t: Trace, n: TraceNode, all: boolean, termOf: (value: string) => string | undefined = () => undefined): Line[] {
  const about = (k: ContractKeyword, v: string) =>
    t.divergences.some((d) => {
      switch (d.class) {
        case 'unestablished':
          return d.names?.[0] === v && ((k === 'requires' && d.node === n.id) || (k === 'ends' && n.change !== 'removed' && !!d.nodes?.includes(n.id)))
        case 'assumed':
          return k === 'requires' && d.node === n.id && d.names?.[0] === v
        case 'dropped':
          return k === 'ensures' && d.node === n.id && !!d.names?.includes(v)
        case 'unguarded-change': {
          if (k !== 'changes' || d.node !== n.id) return false
          const word = (x: string) => phraseKey(x.slice(x.indexOf('#') + 1))
          return n.changes?.length === 1 || (d.names ?? []).slice(1).some((x) => word(x) === word(termOf(v) ?? v))
        }
      }
      return false
    })
  return CONTRACT.flatMap((keyword) =>
    (n[keyword] ?? [])
      .filter((v) => all || about(keyword, v))
      .map((value): Line => {
        const c = keyword === 'changes' || keyword === 'guards' ? undefined : t.conditions?.find((x) => x.name === value)
        const here = c?.text && c.text_node === n.id && c.text_by === keyword
        return { keyword, value, text: here ? c.text : undefined, help: c?.text ? `${value}: ${c.text}` : undefined }
      }),
  )
}

/** Card is what a card says beside its title. */
export interface Card {
  findings: Grouped[]
  lines: Line[]
  comments: number
}

// Widths of the letters on a card, a little wide so that a guess is seldom
// short; where it is, the text is cut and the hover has all of it.
const INNER = CARD_W - 35
const wrap = (px: number) => (px > INNER ? 2 : 1)

/** How many lines a part may take: one, or two when it is long. */
export const titleRows = (n: TraceNode) => wrap((n.id.length + n.text.length + 1) * 8.4)
const findingWidth = (f: Finding) => (f.name.length + plain(f.says).length + 2) * 6.6 + (f.about ? (f.about.length + 1) * 7.4 : 0) + 20
export const findingRows = (f: Finding) => wrap(findingWidth(f))

/** cardFinding is a finding as a card says it: a route that does not fit in
 * two lines is cut in the middle. */
export function cardFinding(d: Grouped, t: Trace): Finding {
  const f = finding(d, t)
  return d.route && findingWidth(f) > 1.9 * INNER ? finding(d, t, true) : f
}
export const lineRows = (l: Line) => wrap((l.keyword.length + l.value.length + 1) * 7.4 + (l.text ? (l.text.length + 2) * 6.4 : 0) + 10)

/** cardNeed is the height a card needs. */
export function cardNeed(t: Trace, n: TraceNode, c: Card): number {
  const small = (rows: number) => rows * 17 + 3
  return (
    20 +
    titleRows(n) * 20 +
    (n.ref ? 18 : 0) +
    (n.change || c.comments > 0 ? 22 : 0) +
    c.findings.reduce((a, d) => a + small(findingRows(cardFinding(d, t))), 0) +
    c.lines.reduce((a, l) => a + small(lineRows(l)), 0)
  )
}

/** cardsOf is what every card of a trace says. */
export function cardsOf(t: Trace, all: boolean, comments: (id: string) => number, termOf?: (value: string) => string | undefined): Map<string, Card> {
  return new Map(
    (t.nodes ?? []).map((n) => [
      n.id,
      { findings: groupDivs(t.divergences.filter((d) => d.node === n.id && d.class !== QUIET)), lines: contractLines(t, n, all, termOf), comments: comments(n.id) },
    ]),
  )
}

/** toldBy says which steps name a condition, by keyword. */
export function toldBy(t: Trace, name: string): { keyword: 'ensures' | 'requires' | 'ends'; steps: string[] }[] {
  return (['ensures', 'requires', 'ends'] as const)
    .map((keyword) => ({ keyword, steps: (t.nodes ?? []).filter((n) => n[keyword]?.includes(name)).map((n) => n.id) }))
    .filter((x) => x.steps.length > 0)
}

/** stepComments counts the comments on a step and on the conditions it is
 * the first to name. */
export function stepComments(doc: Doc, t: Trace): (id: string) => number {
  const at = commentSteps(t)
  return (id) => (t.section ? doc.entries.filter((e) => e.section === t.section && e.node && at.get(e.node) === id && !e.reply_to).length : 0)
}

export function commentSteps(t: Trace): Map<string, string> {
  const at = new Map<string, string>((t.conditions ?? []).map((c) => [c.name, c.node]))
  for (const n of t.nodes ?? []) at.set(n.id, n.id)
  return at
}

/** The most characters of a reference that fit on a card. */
const REF_CHARS = 45

/** shortRef is a reference cut to one line of a card: at the start, at a /,
 * since the file and its lines say most. */
export function shortRef(s: string, max = REF_CHARS): string {
  if (s.length <= max) return s
  let last = -1
  for (let i = s.indexOf('/'); i >= 0; i = s.indexOf('/', i + 1)) {
    last = i
    if (s.length - i + 1 <= max) break
  }
  return last <= 0 ? s : '…' + s.slice(last)
}
