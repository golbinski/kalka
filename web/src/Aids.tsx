// Review aids (spec 6.15, 6.16, 11.1): glossary terms and invariant ids
// linked in the page, the Invariants and Terms panels, the typed blocks
// drawn in the body, and what a domain release would mean for held
// blueprints.
import { createContext, useContext, useEffect, useMemo, useState } from 'react'
import { api, type Affected, type Doc, type Entry, type Guard, type InvariantRow, type Term } from './api'
import { ItemStanding, pendingText, termStanding, wouldBeText } from './Pending'
import { ruleText } from './diag'
import { isFrom, Matcher, phraseKey } from './glossary'
import { goalNodes } from './goalTree'
import { Icon, type IconName } from './icons'
import { Kw } from './Kw'
import { GUARDED_BY, GUARDED_WHEN_BUILT_BY, USED_BY } from './words'
import { itemDef, linkPlain, termCounts, type ItemRef, type Linker } from './markdown'
import { atHref, docHref, plural, traceHref } from './util'

/** The document's linker, for the parts of the page that render text. */
export const LinkContext = createContext<Linker | undefined>(undefined)

export function useLink(): Linker | undefined {
  return useContext(LinkContext)
}

/** ownGuards are the document's own steps guarding an invariant. */
const ownGuards = (r: Pick<InvariantRow, 'guarded_by'>) => r.guarded_by.filter((g) => !g.doc)

const guardName = (g: Guard) => g.node + (g.removed ? ' (removed)' : '')

/** guardPlans are the guarding steps of other plans, plan by plan. */
export function guardPlans(steps: Guard[]): { doc: string; title: string; pinned?: string; steps: Guard[] }[] {
  const out = new Map<string, { doc: string; title: string; pinned?: string; steps: Guard[] }>()
  for (const g of steps) {
    if (!g.doc) continue
    const p = out.get(g.doc) ?? { doc: g.doc, title: g.title ?? g.doc, pinned: g.pinned, steps: [] }
    p.steps.push(g)
    out.set(g.doc, p)
  }
  return [...out.values()]
}

/** guardHref opens the trace a guarding step of another plan is in. */
export const guardHref = (g: Guard) => traceHref(g.doc!, g.trace) + '?node=' + encodeURIComponent(g.node)

/** SHOWN is how many plans an invariant's card lists at first: a domain may
 * have a hundred. */
const SHOWN = 3

function PlanGuards({ plans }: { plans: ReturnType<typeof guardPlans> }) {
  return (
    <ul className="plain">
      {plans.map((p) => (
        <li key={p.doc}>
          <a href={docHref(p.doc)}>{p.title}</a>
          {p.pinned && ` (${p.pinned})`}
          <ul className="plain">
            {p.steps.map((g) => (
              <li key={g.trace + ' ' + g.node}>
                <a href={guardHref(g)} title={g.in}>
                  <span className="item-id">{g.node}</span> {g.text}
                </a>
                {g.removed && ' (removed)'}
              </li>
            ))}
          </ul>
        </li>
      ))}
    </ul>
  )
}

/** GuardedElsewhere lists the steps of other plans that guard an invariant:
 * each plan by its title, its steps below it. Those of implemented plans are
 * apart, on a closed line. */
function GuardedElsewhere({ r }: { r: InvariantRow }) {
  const plans = guardPlans(r.guarded_by)
  const built = guardPlans(r.guarded_when_built_by ?? [])
  return (
    <>
      <OpenGuards plans={plans} />
      {built.length > 0 && (
        <details className="guard-plans">
          <summary title="True when the plan was built. kalka does not know whether the code still does it">{stepsIn(GUARDED_WHEN_BUILT_BY, built)}</summary>
          <PlanGuards plans={built} />
        </details>
      )}
    </>
  )
}

/** stepsIn counts guarding steps: guarded by 2 steps in 1 plan. */
const stepsIn = (words: string, plans: ReturnType<typeof guardPlans>) =>
  `${words} ${plural(plans.reduce((n, p) => n + p.steps.length, 0), 'step')} in ${plural(plans.length, 'plan')}`

function OpenGuards({ plans }: { plans: ReturnType<typeof guardPlans> }) {
  if (plans.length === 0) return null
  const rest = plans.length - SHOWN
  return (
    <div className="guard-plans">
      <span className="kw">{GUARDED_BY}</span>
      <PlanGuards plans={plans.slice(0, SHOWN)} />
      {rest > 0 && (
        <details>
          <summary>and {plural(rest, 'more plan')}</summary>
          <PlanGuards plans={plans.slice(SHOWN)} />
        </details>
      )}
    </div>
  )
}

/** withPending adds to a term's hover that the code does not keep it yet. */
function withPending(doc: Doc, t: Term): Term {
  const p = t.domain ? termStanding(doc, t.term, t.domain)?.pending : undefined
  return p ? { ...t, note: pendingText(p) } : t
}

/** linkerOf links the glossary the daemon resolved, and every item a
 * reference may name: the invariants of the matrix, the goals of the
 * plan view (own, and those above as parent#), and the trace steps and
 * conditions. Each
 * hovers with its text, origin and state, and a click goes to it. */
export function linkerOf(doc: Doc): Linker {
  const items = new Map<string, ItemRef>()
  for (const r of doc.invariants) {
    const origin = r.domain ? `domain ${r.domain}${r.by ? `, as “${r.by}” changes it` : ''}` : r.ref.startsWith('parent#') ? 'a plan node above' : r.for ? `this document, for ${r.for}` : 'this document'
    const state = !r.resolved ? 'not found' : r.gaps.includes('unguarded') ? 'not guarded' : ownGuards(r).length > 0 ? `guarded by ${ownGuards(r).map(guardName).join(', ')}` : undefined
    const text = (r.statement ?? '') + (r.was ? `\nThe domain says: ${r.was}` : '') + (r.pending ? '\n' + pendingText(r.pending) : '')
    items.set(r.ref, { kind: 'invariant', text, origin, state })
    for (const name of r.also ?? []) items.set(name, { kind: 'invariant', text, origin, state, card: r.ref })
  }
  const rels = new Map((doc.plan?.path ?? []).map((c) => [c.kalka_id, c]))
  for (const n of goalNodes(doc.plan?.goals ?? [])) {
    if (n.kind === 'goal') {
      const key = n.own ? n.id : 'parent#' + n.id
      if (!items.has(key)) {
        const above = n.doc ? rels.get(n.doc) : undefined
        const origin = n.own ? 'this document' : above ? `${above.issue ? above.issue.replace(/^[a-z]+:/, '') + ' ' : ''}${above.title}` : 'a plan node above'
        items.set(key, { kind: 'goal', text: n.text, origin, state: n.state, href: !n.own && above?.rel ? atHref(above.rel, 'goal-' + n.id) : undefined })
      }
    }
  }
  for (const t of doc.traces) {
    for (const s of t.nodes ?? []) {
      if (items.has(s.id)) continue
      items.set(s.id, { kind: 'step', text: s.text, origin: `trace ${t.index + 1}${t.title ? ` (${t.title})` : ''}, lane ${s.lane}`, href: traceHref(doc.rel, t.index) + '?node=' + encodeURIComponent(s.id) })
    }
  }
  // After every step, so that a condition never takes a step's name.
  for (const t of doc.traces) {
    for (const c of t.conditions ?? []) {
      if (items.has(c.name)) continue
      items.set(c.name, { kind: 'condition', text: c.text ?? 'no text yet', origin: `trace ${t.index + 1}, condition`, href: traceHref(doc.rel, t.index) + '?node=' + encodeURIComponent(c.node) })
    }
  }
  const terms = doc.glossary.state === 'held' && doc.glossary.terms.length > 0 ? new Matcher(doc.glossary.terms.map((t) => withPending(doc, t))) : undefined
  return { terms, items }
}

/** termFor is the glossary term a step's changes value names; a value may
 * say its domain first, as library.reservations#hold or platform/library#hold. */
export function termFor(link: Linker | undefined, value: string): { term: Term; alias: boolean; word: string } | undefined {
  const cut = value.indexOf('#')
  const domain = value.slice(0, Math.max(cut, 0))
  const word = value.slice(cut + 1)
  const key = phraseKey(word)
  const all = link?.terms?.terms ?? []
  for (const pool of domain ? [all.filter((t) => isFrom(t, domain)), all] : [all]) {
    const term = pool.find((t) => [t.term, ...(t.forms ?? [])].some((p) => phraseKey(p) === key))
    if (term) return { term, alias: false, word }
    const other = pool.find((t) => (t.aliases ?? []).some((p) => phraseKey(p) === key))
    if (other) return { term: other, alias: true, word }
  }
  return undefined
}

/** showItem goes to a referenced item: its page, or its card here. */
export function showItem(ref: string, link?: Linker) {
  const r = link?.items?.get(ref)
  if (r?.href) {
    location.hash = r.href
    return
  }
  if (r?.kind === 'goal') {
    const el = document.getElementById('goal-' + ref)
    if (el) {
      el.scrollIntoView({ block: 'center', behavior: 'smooth' })
      el.classList.add('flash')
      setTimeout(() => el.classList.remove('flash'), 2000)
    }
    return
  }
  showInvariant(r?.card ?? ref)
}

/** invariantOf is the row a reference names, by any of its names. */
export const invariantOf = (doc: Doc | undefined, ref: string) => doc?.invariants.find((r) => r.ref === ref || r.also?.includes(ref))

/** Linked renders plain text with terms and invariant ids linked. */
export function Linked({ text, className }: { text: string; className?: string }) {
  const link = useLink()
  // linkPlain escapes the text and what it inserts.
  return <span className={className} dangerouslySetInnerHTML={{ __html: linkPlain(text, link) }} />
}

/** useLinked links texts read one after the other, as safe HTML: a term is
 * underlined in the first of them only. */
export function useLinked(texts: string[]): string[] {
  const link = useLink()
  const seen = new Set<number>()
  return texts.map((t) => linkPlain(t, link, seen))
}

/** CommentButton adds a comment to a section or an item: an icon in the
 * margin beside it. */
export function CommentButton({ what, onClick }: { what: string; onClick: () => void }) {
  return (
    <button type="button" className="add-note" onClick={onClick} aria-label={`Comment on ${what}`} title="Comment on this">
      <Icon name="comment" />
    </button>
  )
}

/** SideFold is one fold of the notes beside a document. */
export function SideFold({ icon, tone, name, count, title, open, children }: { icon: IconName; tone?: string; name: string; count: string | number; title?: string; open: boolean; children: React.ReactNode }) {
  return (
    <details className="side-fold" open={open}>
      <summary title={title}>
        <span className={'side-icon ' + (tone ?? '')}>
          <Icon name={icon} />
        </span>
        {name}
        <span className="side-count">{count}</span>
      </summary>
      <div>{children}</div>
    </details>
  )
}

/** invAnchor is the comment anchor of one of the document's own invariants. */
export const invAnchor = (r: Pick<InvariantRow, 'section' | 'id'>) => (r.section ? `${r.section}#${r.id}` : '')

/** invElementId is the id of an invariant's card in the body. */
export const invElementId = (ref: string) => 'inv-' + ref.replace(/[^A-Za-z0-9_-]/g, '-')

/** showInvariant scrolls to an invariant's card, or its row in the panel. */
export function showInvariant(ref: string) {
  const el = document.getElementById(invElementId(ref)) ?? document.getElementById('row-' + invElementId(ref))
  if (!el) return
  const fold = el.closest('details')
  if (fold && !fold.open) fold.open = true
  el.scrollIntoView({ block: 'center', behavior: 'smooth' })
  el.classList.add('flash')
  setTimeout(() => el.classList.remove('flash'), 2000)
}

export const notesOn = (entries: Entry[], anchor: string) =>
  anchor ? entries.filter((e) => e.anchor === anchor && e.kind !== 'release' && e.kind !== 'budded').length : 0

function Gaps({ r }: { r: InvariantRow }) {
  return (
    <>
      {r.gaps.includes('unguarded') && (
        <span className="flag" title="No trace step lists it under guards: invariant-unguarded (MODEL37)">
          <Icon name="attention" /> No step of this plan guards it
        </span>
      )}
      {!r.resolved && (
        <span className="flag" title="The referenced domain version does not have it, or is not here">
          <Icon name="attention" /> Not found
        </span>
      )}
    </>
  )
}

/** What a blueprint's invariant does to a domain node, or '' for its own. */
const forText = (r: InvariantRow) => (!r.for || (r.kind !== 'new' && r.kind !== 'changed') ? '' : `for ${r.for} · ${r.kind === 'new' ? 'new' : 'change'}`)

/** guardText says which steps guard an invariant: "S2 and S4 guard it". */
export function guardText(r: Pick<InvariantRow, 'guarded_by'>): string {
  const names = ownGuards(r).map(guardName)
  if (names.length === 0) return ''
  return names.length === 1 ? `${names[0]} guards it` : `${names.slice(0, -1).join(', ')} and ${names[names.length - 1]} guard it`
}

/** guardCount says how many steps of other plans guard an invariant: it is
 * what one going through the rules one by one looks for. */
function guardCount(doc: Doc, r: InvariantRow): string {
  const plans = guardPlans(r.guarded_by)
  const built = guardPlans(r.guarded_when_built_by ?? [])
  const said = [plans.length > 0 && stepsIn(GUARDED_BY, plans), built.length > 0 && stepsIn(GUARDED_WHEN_BUILT_BY, built)].filter(Boolean)
  if (said.length > 0) return said.join(' · ')
  return doc.domain ? 'guarded by no step held here' : ''
}

/** InvariantsPanel lists the invariants beside the document (spec 11.1):
 * its own and those its steps guard. */
export function InvariantsPanel({ doc, open }: { doc: Doc; open: boolean }) {
  const rows = doc.invariants
  if (rows.length === 0) return null
  const gaps = rows.filter((r) => r.gaps.length > 0 || !r.resolved).length
  return (
    <SideFold icon="invariant" tone="domain" name="Invariants" count={gaps > 0 ? `${rows.length}, ${gaps} with gaps` : rows.length} open={gaps > 0 || (open && !doc.domain)}>
      {rows.map((r) => {
        const n = notesOn(doc.entries, invAnchor(r))
        const more = [guardText(r), r.domain ? '' : guardCount(doc, r), n > 0 ? plural(n, 'comment') : '', r.pending ? 'pending implementation' : '', wouldBeText(r)].filter(Boolean)
        return (
          <div key={r.ref} className="side-row" id={'row-' + invElementId(r.ref)}>
            <button type="button" className="link item-id" onClick={() => showInvariant(r.ref)}>
              {r.ref}
            </button>{' '}
            {r.statement ?? <span className="muted">not found in {doc.glossary.ref ?? 'the domain'}</span>}
            {more.length > 0 && <small>{more.join(' · ')}</small>}
            <Gaps r={r} />
          </div>
        )
      })}
    </SideFold>
  )
}

/** TermsPanel lists the glossary terms the document uses, most used first;
 * choosing one shows its meaning. */
export function TermsPanel({ doc, open }: { doc: Doc; open: boolean }) {
  const link = useLink()
  const g = doc.glossary
  const [shown, setShown] = useState('')
  const counts = useMemo(() => {
    if (!link?.terms) return new Map<number, number>()
    const texts = doc.sections.map((s) => s.markdown)
    for (const t of doc.traces) {
      for (const n of t.nodes ?? []) texts.push(n.text, ...(n.changes ?? []).map((v) => v.slice(v.indexOf('#') + 1)))
      for (const c of t.conditions ?? []) if (c.text) texts.push(c.text)
    }
    for (const r of doc.invariants) if (!r.domain && r.statement) texts.push(r.statement)
    return termCounts(texts, link.terms)
  }, [doc, link])
  if (g.state === 'not-kept')
    return (
      <p className="muted small" role="note">
        Glossary {g.ref} not kept here: terms are not linked or checked.
      </p>
    )
  if (g.state !== 'held') return null
  // A domain's own terms are its glossary, in the text already.
  const own = new Set(doc.domain ? (doc.block_terms ?? []).map((t) => t.term) : [])
  const used = [...counts.entries()].filter(([i]) => !own.has(g.terms[i].term)).sort((a, b) => b[1] - a[1] || g.terms[a[0]].term.localeCompare(g.terms[b[0]].term))
  if (used.length === 0) return null
  const aliases = doc.problems.filter((p) => p.rule === 'alias-used').length
  const t = g.terms.find((x) => x.term === shown)
  return (
    <SideFold icon="term" tone="domain" name="Terms" count={used.length} title={`From ${g.ref ?? 'this blueprint'}`} open={open}>
      <div className="chips">
        {used.map(([i, n]) => {
          const term = g.terms[i].term
          return (
            <button key={i} type="button" className="chip" aria-pressed={term === shown} title={n === 1 ? 'used once' : `used ${n} times`} onClick={() => setShown(term === shown ? '' : term)}>
              {term}
            </button>
          )
        })}
      </div>
      <div className="term-def" aria-live="polite">
        {t ? (
          <>
            {t.definition}
            {t.for && ` (for ${t.for})`}
            {(t.aliases ?? []).length > 0 && <small><Kw k="alias" /> {t.aliases!.join(', ')}</small>}
            <small>
              From {t.domain ?? g.ref ?? 'this blueprint'}
              {(t.rules ?? []).length > 0 && `. Invariants that mention it: ${t.rules!.map((x) => x.ref).join(', ')}`}
            </small>
          </>
        ) : (
          <small>Choose a term for its meaning.</small>
        )}
      </div>
      {aliases > 0 && <div className="flag">{plural(aliases, 'alias', 'aliases')} used in place of a term</div>}
    </SideFold>
  )
}

/** UsedByPanel lists what rests on a domain: the blueprints held here that
 * pin it, and the subdomains that extend it (spec 6.21). */
export function UsedByPanel({ doc, open }: { doc: Doc; open: boolean }) {
  const plans = doc.domain?.used_by ?? []
  const subs = doc.domain?.children ?? []
  if (plans.length + subs.length === 0) return null
  return (
    <SideFold icon="blueprint" tone="blueprint" name="Used by" title={USED_BY} count={plans.length + subs.length} open={open}>
      {plans.map((c) => (
        <div key={c.rel} className="side-row">
          <a href={docHref(c.rel!)}>{c.title}</a>
        </div>
      ))}
      {subs.map((c) => (
        <div key={c} className="side-row">
          {c} <small>a subdomain</small>
        </div>
      ))}
    </SideFold>
  )
}

/** OtherDomains lists the domains that a plan does not rest on: whoever writes
 * it may have forgotten one, and nothing else would say that it exists. */
export function OtherDomains({ doc }: { doc: Doc }) {
  const others = doc.other_domains ?? []
  if (others.length === 0) return null
  return (
    <SideFold icon="domain" tone="domain" name="Other domains" title="Domains here that this plan does not name. Name one in kalka_parent if the plan could break its rules" count={others.length} open={false}>
      {others.map((o) => (
        <div key={o.name} className="side-row">
          <a href={docHref(o.rel)}>{o.title}</a> <small className="mono">{o.name}</small>
        </div>
      ))}
    </SideFold>
  )
}

/** ImplementedPanel lists the implemented plans below a domain, or with a for
 * block for it, the latest first: how its rules came to be so. */
export function ImplementedPanel({ doc }: { doc: Doc }) {
  const plans = doc.domain?.implemented ?? []
  if (plans.length === 0) return null
  return (
    <SideFold icon="blueprint" tone="blueprint" name="Implemented plans" title="Plans built that stand below this domain, or have a for block for it" count={plans.length} open={false}>
      {plans.map((p) => (
        <div key={p.doc} className="side-row">
          <a href={docHref(p.doc!)}>{p.title}</a> <small>{p.implemented!.slice(0, 10)}</small>
        </div>
      ))}
    </SideFold>
  )
}

/** InvariantBlock draws an invariants block of the body as rows, each a
 * comment anchor; a block with errors stays code. */
export function InvariantBlock({
  doc,
  line,
  end,
  source,
  onComment,
}: {
  doc: Doc
  line: number
  end: number
  source: string
  onComment?: (anchor: string) => void
}) {
  const rows = doc.invariants.filter((r) => !r.domain && r.line > line && r.line < end)
  const texts = useLinked(rows.map((r) => r.statement ?? ''))
  if (rows.length === 0) return <CodeWithNote source={source} />
  return (
    <div className="inv-block">
      {rows.map((r, i) => {
        const anchor = invAnchor(r)
        const n = notesOn(doc.entries, anchor)
        return (
          <div key={r.id} className="item-row inv-card" id={invElementId(r.ref)}>
            <Icon name="invariant" />
            <div className="item-text">
              <span className="item-id">{r.id}</span> <span dangerouslySetInnerHTML={{ __html: texts[i] }} />
            </div>
            <div className="item-more">
              {r.why && <div><Kw k="why" /> {r.why}</div>}
              {forText(r) && <div>{forText(r)}</div>}
              {r.was && <div>The domain says: {r.was}</div>}
              {ownGuards(r).length > 0 && <div>{guardText(r)}</div>}
              {doc.domain && <ItemStanding doc={doc} name={r.id} s={r} />}
              <GuardedElsewhere r={r} />
              <Gaps r={r} />
              {n > 0 && <div>{plural(n, 'comment')}</div>}
            </div>
            {onComment && anchor && <CommentButton what={`invariant ${r.id}`} onClick={() => onComment(anchor)} />}
          </div>
        )
      })}
    </div>
  )
}

/** GlossaryBlock draws a glossary block of the document's own as a list of definitions. */
export function GlossaryBlock({ doc, line, end, source }: { doc: Doc; line: number; end: number; source: string }) {
  const terms = (doc.block_terms ?? []).filter((t) => t.line > line && t.line < end)
  if (terms.length === 0) return <CodeWithNote source={source} />
  return (
    <dl className="gloss-block">
      {terms.map((t) => (
        <div key={t.term} className="gloss-entry">
          <dt>
            {t.term}
            {(t.forms ?? []).length > 0 && <small> <Kw k="form" /> {t.forms!.join(', ')}</small>}
          </dt>
          <dd>
            {t.definition}
            {t.for && <small><Kw k="for" /> {t.for}</small>}
            {(t.aliases ?? []).length > 0 && <small><Kw k="alias" /> {t.aliases!.join(', ')}</small>}
            {(t.see ?? []).length > 0 && <small><Kw k="see" /> {t.see!.join(', ')}</small>}
            {doc.domain && <ItemStanding doc={doc} name={t.term} s={termStanding(doc, t.term)} />}
            {(t.rules ?? []).length > 0 && (
              <small>
                Invariants that mention it:{' '}
                {t.rules!.map((r, i) => (
                  <span key={r.ref}>
                    {i > 0 && ', '}
                    <span className="mono" title={r.statement}>
                      {r.ref}
                    </span>
                    {r.changed && ' (changed by the plan)'}
                  </span>
                ))}
              </small>
            )}
          </dd>
        </div>
      ))}
    </dl>
  )
}

export function CodeWithNote({ source }: { source: string }) {
  return (
    <>
      <pre className="md-pre">
        <code>{source}</code>
      </pre>
      <p className="muted small">Shown as code: kalka cannot read this block. Checks says why.</p>
    </>
  )
}

/** ItemRefLink is one reference to an item, as prose links it: its text,
 * origin and state on hover and focus, and a click or Enter goes to it. */
export function ItemRefLink({ doc, refName, label }: { doc: Doc; refName: string; label?: string }) {
  const ctx = useLink()
  const link = useMemo(() => ctx ?? linkerOf(doc), [ctx, doc])
  const go = () => showItem(refName, link)
  return (
    <span
      className={'item-ref' + (label ? ' in-words' : '')}
      tabIndex={0}
      role="link"
      data-item={refName}
      data-def={itemDef(link.items?.get(refName))}
      onClick={go}
      onKeyDown={(e) => e.key === 'Enter' && go()}
    >
      {label ?? refName}
    </span>
  )
}

/** GuardsList is the invariants a trace step guards, with their statements. */
export function GuardsList({ doc, guards }: { doc: Doc; guards: string[] }) {
  return (
    <ul className="plain">
      {guards.map((g) => {
        const r = invariantOf(doc, g)
        return (
          <li key={g}>
            <ItemRefLink doc={doc} refName={g} />
            {r?.statement && `: ${r.statement}`}
          </li>
        )
      })}
    </ul>
  )
}

/** ReleaseImpact shows the owner of a domain document what releasing it
 * would mean for the held blueprints referencing it (invariant-gone-in-newer, alias-in-new-version). */
export function ReleaseImpact({ doc }: { doc: Doc }) {
  const [list, setList] = useState<Affected[] | null>(null)
  useEffect(() => {
    let live = true
    api.domainImpact(doc.rel).then(
      (l) => live && setList(l),
      () => live && setList([]),
    )
    return () => {
      live = false
    }
  }, [doc.rel, doc.rev])
  if (!list || list.length === 0) return null
  return (
    <div className="confirm-box" role="note">
      <p>
        {plural(list.length, 'blueprint')} held here would notice this release when they move to it:
      </p>
      <ul className="plain diag-list">
        {list.map((a) => (
          <li key={a.path}>
            <b>{a.title || a.path}</b>
            <ul className="plain">
              {a.problems.map((p, i) => (
                <li key={i} className="small">
                  {p.message} <span className="muted mono">{ruleText(p)}</span>
                </li>
              ))}
            </ul>
          </li>
        ))}
      </ul>
    </div>
  )
}
