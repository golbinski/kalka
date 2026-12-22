// Review aids (spec 6.15, 6.16, 11.1): glossary terms and invariant ids
// linked in the page, the Invariants and Terms panels, the typed blocks
// drawn in the body, and what a domain release would mean for held
// blueprints.
import { createContext, useContext, useEffect, useMemo, useState } from 'react'
import { api, type Affected, type Doc, type Entry, type GoalNode, type InvariantRow, type Term } from './api'
import { isFrom, Matcher, phraseKey } from './glossary'
import { itemDef, linkPlain, termCounts, type ItemRef, type Linker } from './markdown'
import { atHref, plural, traceHref } from './util'

/** The document's linker, for the parts of the page that render text. */
export const LinkContext = createContext<Linker | undefined>(undefined)

export function useLink(): Linker | undefined {
  return useContext(LinkContext)
}

/** guardNames are the steps guarding an invariant, those the plan removes
 * marked. */
const guardNames = (r: Pick<InvariantRow, 'guarded_by'>) => r.guarded_by.map((g) => g.node + (g.removed ? ' (removed)' : '')).join(', ')

/** linkerOf links the glossary the daemon resolved, and every item a
 * reference may name: the invariants of the matrix, the goals of the
 * plan view (own, and those above as parent#), and the trace steps and
 * conditions. Each
 * hovers with its text, origin and state, and a click goes to it. */
export function linkerOf(doc: Doc): Linker {
  const items = new Map<string, ItemRef>()
  for (const r of doc.invariants) {
    const origin = r.domain ? `domain ${r.domain}${r.by ? `, as “${r.by}” changes it` : ''}` : r.ref.startsWith('parent#') ? 'a plan node above' : r.for ? `this document, for ${r.for}` : 'this document'
    const state = !r.resolved ? 'not found' : r.gaps.includes('unguarded') ? 'not guarded' : r.guarded_by.length > 0 ? `guarded by ${guardNames(r)}` : undefined
    const text = (r.statement ?? '') + (r.was ? `\nThe domain says: ${r.was}` : '')
    items.set(r.ref, { kind: 'invariant', text, origin, state })
    for (const name of r.also ?? []) items.set(name, { kind: 'invariant', text, origin, state, card: r.ref })
  }
  const rels = new Map((doc.plan?.path ?? []).map((c) => [c.kalka_id, c]))
  const walk = (ns: GoalNode[]) => {
    for (const n of ns) {
      if (n.kind === 'goal') {
        const key = n.own ? n.id : 'parent#' + n.id
        if (!items.has(key)) {
          const above = n.doc ? rels.get(n.doc) : undefined
          const origin = n.own ? 'this document' : above ? `${above.issue ? above.issue.replace(/^[a-z]+:/, '') + ' ' : ''}${above.title}` : 'a plan node above'
          items.set(key, { kind: 'goal', text: n.text, origin, state: n.state, href: !n.own && above?.rel ? atHref(above.rel, 'goal-' + n.id) : undefined })
        }
      }
      walk(n.claimants ?? [])
    }
  }
  walk(doc.plan?.goals ?? [])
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
  const terms = doc.glossary.state === 'held' && doc.glossary.terms.length > 0 ? new Matcher(doc.glossary.terms) : undefined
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

const notesOn = (entries: Entry[], anchor: string) =>
  anchor ? entries.filter((e) => e.anchor === anchor && e.kind !== 'release' && e.kind !== 'budded').length : 0

function Gaps({ r }: { r: InvariantRow }) {
  return (
    <>
      {r.gaps.includes('unguarded') && (
        <span className="tbadge div" title="No trace step lists it under guards (I004)">
          not guarded
        </span>
      )}
      {!r.resolved && (
        <span className="tbadge div" title="The referenced domain version does not have it, or is not here">
          not found
        </span>
      )}
    </>
  )
}

/** What a blueprint's invariant does to a domain node, or nothing for its own. */
function forBadge(r: InvariantRow) {
  if (!r.for || (r.kind !== 'new' && r.kind !== 'changed')) return null
  return <span className="tbadge outline">{(r.kind === 'new' ? 'new in ' : 'changes ') + r.for}</span>
}

/** InvariantsPanel is the invariants matrix (spec 11.1). */
export function InvariantsPanel({ doc }: { doc: Doc }) {
  const rows = doc.invariants
  if (rows.length === 0) return null
  const gaps = rows.filter((r) => r.gaps.length > 0 || !r.resolved).length
  return (
    <details className="fold invariants" open={gaps > 0}>
      <summary>
        <b>Invariants</b>{' '}
        <span className="muted small">
          · {plural(rows.length, 'invariant')}
          {gaps > 0 ? ` · ${gaps} with gaps` : ''}
        </span>
      </summary>
      <table className="inv-table">
        <thead>
          <tr>
            <th>Invariant</th>
            <th>Guarded by</th>
            <th>{doc.domain ? 'Referenced by' : 'Comments'}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.ref} id={'row-' + invElementId(r.ref)} >
              <td>
                <button type="button" className="link mono" onClick={() => showInvariant(r.ref)}>
                  {r.ref}
                </button>{' '}
                {forBadge(r)} <Gaps r={r} />
                <div>{r.statement ? <Linked text={r.statement} /> : <span className="muted">not found in {doc.glossary.ref ?? 'the domain'}</span>}</div>
              </td>
              <td className="mono small">{r.guarded_by.length ? guardNames(r) : <span className="muted">none</span>}</td>
              <td className="small">
                {doc.domain
                  ? (r.referenced_by ?? []).join(', ') || <span className="muted">none here</span>
                  : notesOn(doc.entries, invAnchor(r)) || <span className="muted">none</span>}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </details>
  )
}

/** TermsPanel lists the glossary terms the document uses, with counts. */
export function TermsPanel({ doc }: { doc: Doc }) {
  const link = useLink()
  const g = doc.glossary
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
      <p className="muted small terms-note" role="note">
        Glossary {g.ref} not kept here: terms are not linked or checked.
      </p>
    )
  if (g.state !== 'held' || counts.size === 0) return null
  const used = [...counts.entries()].sort((a, b) => b[1] - a[1] || g.terms[a[0]].term.localeCompare(g.terms[b[0]].term))
  const aliases = doc.problems.filter((p) => p.rule === 'G006').length
  return (
    <details className="fold terms">
      <summary>
        <b>Terms</b>{' '}
        <span className="muted small">
          · {plural(used.length, 'term')} from {g.ref ?? 'this blueprint'}
          {aliases > 0 ? ` · ${plural(aliases, 'alias', 'aliases')} used` : ''}
        </span>
      </summary>
      <ul className="plain term-list">
        {used.map(([i, n]) => {
          const t = g.terms[i]
          return (
            <li key={i}>
              <b>{t.term}</b> <span className="muted small">×{n}</span> — {t.definition}
              {t.for && <span className="muted small"> (for {t.for})</span>}
            </li>
          )
        })}
      </ul>
    </details>
  )
}

/** InvariantBlock draws an invariants block of the body as cards, each a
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
  if (rows.length === 0) return <CodeWithNote source={source} />
  return (
    <div className="inv-block">
      {rows.map((r) => {
        const anchor = invAnchor(r)
        const n = notesOn(doc.entries, anchor)
        return (
          <div key={r.id} className="inv-card" id={invElementId(r.ref)}>
            <div className="row center">
              <span className="mono b">{r.id}</span>
              {forBadge(r)}
              <Gaps r={r} />
              <span className="grow" />
              {n > 0 && <span className="muted small">{plural(n, 'comment')}</span>}
              {onComment && anchor && (
                <button type="button" className="link small" onClick={() => onComment(anchor)} aria-label={`Comment on invariant ${r.id}`}>
                  + Comment
                </button>
              )}
            </div>
            <div className="inv-statement">
              <Linked text={r.statement ?? ''} />
            </div>
            {r.was && (
              <div className="small">
                <b>The domain says:</b> {r.was}
              </div>
            )}
            {r.why && (
              <div className="small">
                <b>Why:</b> {r.why}
              </div>
            )}
            <div className="small">
              <b>Guarded by:</b> {r.guarded_by.length ? guardNames(r) : <span className="muted">no trace step</span>}
            </div>
          </div>
        )
      })}
    </div>
  )
}

/** GlossaryBlock draws a glossary block of the document's own as a list of definitions. */
export function GlossaryBlock({ doc, line, end, source }: { doc: Doc; line: number; end: number; source: string }) {
  // A domain node's glossary is its whole path; only its own terms are in its blocks.
  const own = (t: Term) => !t.domain || t.domain === doc.domain?.name
  const terms = doc.glossary.own ? doc.glossary.terms.filter((t) => own(t) && t.line > line && t.line < end) : []
  if (terms.length === 0) return <CodeWithNote source={source} />
  return (
    <dl className="gloss-block">
      {terms.map((t) => (
        <div key={t.term} className="gloss-entry">
          <dt>
            <b>{t.term}</b>
            {(t.forms ?? []).length > 0 && <span className="muted small"> · {t.forms!.join(', ')}</span>}
            {t.for && <span className="tbadge outline">for {t.for}</span>}
          </dt>
          <dd>
            {t.definition}
            {(t.aliases ?? []).length > 0 && <div className="small muted">Not: {t.aliases!.join(', ')}</div>}
            {(t.see ?? []).length > 0 && <div className="small muted">See: {t.see!.join(', ')}</div>}
            {(t.rules ?? []).length > 0 && (
              <div className="small muted">
                Rules that mention it:{' '}
                {t.rules!.map((r, i) => (
                  <span key={r.domain + r.id}>
                    {i > 0 && ', '}
                    <span className="mono" title={r.statement}>
                      {r.domain === doc.domain?.name ? r.id : `${r.domain}#${r.id}`}
                    </span>
                  </span>
                ))}
              </div>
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
export function ItemRefLink({ doc, refName }: { doc: Doc; refName: string }) {
  const ctx = useLink()
  const link = useMemo(() => ctx ?? linkerOf(doc), [ctx, doc])
  const go = () => showItem(refName, link)
  return (
    <span
      className="item-ref"
      tabIndex={0}
      role="link"
      data-item={refName}
      data-def={itemDef(link.items?.get(refName))}
      onClick={go}
      onKeyDown={(e) => e.key === 'Enter' && go()}
    >
      {refName}
    </span>
  )
}

/** GuardsList is the invariants a trace step guards, with their statements. */
export function GuardsList({ doc, guards }: { doc: Doc; guards?: string[] }) {
  if (!guards?.length) return null
  return (
    <div className="mt2">
      <b>Guards:</b>{' '}
      {guards.map((g, i) => {
        const r = invariantOf(doc, g)
        return (
          <span key={g}>
            {i > 0 && ', '}
            <ItemRefLink doc={doc} refName={g} />
            {r?.statement && <span className="muted"> ({r.statement})</span>}
          </span>
        )
      })}
    </div>
  )
}

/** ReleaseImpact shows the owner of a domain document what releasing it
 * would mean for the held blueprints referencing it (I005, G007). */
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
                  {p.message} <span className="muted mono">{p.rule}</span>
                </li>
              ))}
            </ul>
          </li>
        ))}
      </ul>
    </div>
  )
}
