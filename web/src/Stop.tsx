// What a stop of a walkthrough tells (spec 6.23): its text, what it is about,
// and what goes wrong without a step. The Walkthrough page of the app and the
// examples of the documentation site show it.
import { useContext, useMemo } from 'react'
import { invariantOf, invElementId, LinkContext, linkerOf } from './Aids'
import type { Doc, InvariantRow, Shown, Stop, Walkthrough } from './api'
import { Words } from './Kw'
import { linkPlain } from './markdown'
import { atHref, traceHref } from './util'

export const walkTitle = (w: Walkthrough) => w.title || `Walkthrough ${w.index + 1}`

/** Story is a text of the story: terms linked, and what stands between
 * backticks as code. */
export function Story({ texts, className }: { texts: string[]; className: string }) {
  const link = useContext(LinkContext)
  const html = useMemo(() => {
    const seen = new Set<number>()
    return texts.map((t) =>
      t
        .split(/(`[^`]+`)/)
        .map((p) => (/^`[^`]+`$/.test(p) ? `<code>${linkPlain(p.slice(1, -1))}</code>` : linkPlain(p, link, seen)))
        .join(''),
    )
  }, [texts, link])
  // linkPlain escapes the text and what it inserts.
  return (
    <>
      {html.map((h, i) => (
        <p key={i} className={className} dangerouslySetInnerHTML={{ __html: h }} />
      ))}
    </>
  )
}

/** shownHref is where a card leads: the trace with the step selected, or the
 * item in its document. */
function shownHref(doc: Doc, x: Shown, linked: ReturnType<typeof linkerOf>): string | undefined {
  if (x.kind === 'step') return traceHref(doc.rel, x.trace ?? 0) + '?node=' + encodeURIComponent(x.id)
  if (x.kind === 'goal') return linked.items?.get(x.ref)?.href ?? (x.section ? atHref(doc.rel, 'goal-' + x.id) : undefined)
  const row = x.kind === 'invariant' ? invariantOf(doc, x.ref) : undefined
  return row && rowHref(doc, row)
}

export const rowHref = (doc: Doc, r: InvariantRow) => atHref(doc.rel, (r.domain || r.ref.startsWith('parent#') ? 'row-' : '') + invElementId(r.ref))

function Card({ doc, x, gone }: { doc?: Doc; x: Shown; gone?: boolean }) {
  const linked = useContext(LinkContext) ?? {}
  const href = doc && shownHref(doc, x, linked)
  const inside = (
    <>
      <span className="mono walk-id">{x.id}</span>
      <span>
        {gone && <span className="sr-only">Taken away: </span>}
        {x.text ?? <span className="muted">not found</span>}
        {x.from && <small>{x.from}</small>}
      </span>
    </>
  )
  const cls = 'walk-item ' + (x.kind ?? '') + (gone ? ' gone' : '')
  return href ? (
    <a className={cls} href={href}>
      {inside}
    </a>
  ) : (
    <div className={cls}>{inside}</div>
  )
}

/** Telling is a stop below its heading. Without a document its cards lead
 * nowhere. */
export function Telling({ doc, s }: { doc?: Doc; s: Stop }) {
  const says = useMemo(() => (s.says ? [s.says] : []), [s.says])
  return (
    <>
      <Story texts={says} className="walk-says" />
      {(s.without ?? []).map((x) => (
        <Card key={'-' + x.ref} doc={doc} x={x} gone />
      ))}
      {s.shows.map((x) => (
        <Card key={x.ref} doc={doc} x={x} />
      ))}
      {s.finds && s.finds.length > 0 && (
        <div className="walk-find">
          {s.finds.map((f, i) => (
            <p key={i}>
              <Words text={f.says} />
              {f.about ? (
                <>
                  : <b>{f.about}</b>
                </>
              ) : (
                '.'
              )}
            </p>
          ))}
          <div className="walk-check mono">
            {s.finds.map((f, i) => (
              <div key={i}>
                {f.item}: {f.text}
              </div>
            ))}
          </div>
        </div>
      )}
    </>
  )
}
