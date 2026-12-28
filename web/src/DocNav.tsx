// The document bar (spec 11.1): the breadcrumb, the issue the document
// addresses, and its views.
import { lastTrace, placeKey } from './place'
import type { Crumb, Doc } from './api'
import { KindIcon } from './icons'
import { ExportButton, IssueChip, IssueParents } from './Issue'
import { SECTION_KIND, sectionOf } from './section'
import type { DocView } from './treeModel'
import { docHref, graphHref, traceHref, walkthroughHref } from './util'

/** crumbText is a plan node in the breadcrumb: its issue key and title. */
const crumbText = (c: Crumb) => (c.issue ? c.issue.replace(/^[a-z]+:/, '') + ' ' : '') + c.title

/** DocumentsButton opens the tree over the page of a narrow window. On a
 * phone the views need the room, and it is drawn as ☰. */
export function DocumentsButton({ onClick }: { onClick: () => void }) {
  return (
    <button type="button" className="documents-button" aria-haspopup="dialog" aria-label="Documents" onClick={onClick}>
      <span className="documents-word">Documents</span>
      <span className="documents-sign">☰</span>
    </button>
  )
}

/** DocBar is the bar under the top bar while a document is open: the
 * breadcrumb, the issue it addresses (spec 10.5) and the view tabs. */
export function DocBar({ doc, view, traceIndex, reload, onDocuments }: { doc: Doc; view: DocView; traceIndex: number; reload?: () => void; onDocuments?: () => void }) {
  return (
    <nav className="docbar" aria-label="Document">
      {onDocuments && <DocumentsButton onClick={onDocuments} />}
      <ol className="crumbs">
        {(doc.plan?.path ?? []).map((c) => (
          <li key={c.kalka_id} title={c.title}>
            {c.rel ? <a href={docHref(c.rel)}>{crumbText(c)}</a> : crumbText(c)}
          </li>
        ))}
        {doc.plan?.missing && (
          <li className="muted" title={'kalka_parent names ' + doc.plan.missing + ', which is not on this computer'}>
            parent not here
          </li>
        )}
        <li aria-current="page" title={doc.title}>
          <KindIcon kind={SECTION_KIND[sectionOf(doc)]} />
          {doc.issue_key ? (
            <>
              <span className="mono crumb-key">{doc.issue_key}</span> {doc.title}
            </>
          ) : (
            doc.title
          )}
        </li>
      </ol>
      {doc.issue && (
        <div className="docbar-issue">
          <IssueParents issue={doc.issue} />
          <IssueChip issue={doc.issue} />
        </div>
      )}
      <span className="grow" />
      {reload && <ExportButton doc={doc} reload={reload} />}
      <div className="tabs" role="group" aria-label="Views">
        <a className={view === 'doc' ? 'active' : ''} href={docHref(doc.rel)}>
          Document
        </a>
        {doc.traces.length > 0 ? (
          <a className={view === 'trace' ? 'active' : ''} href={traceHref(doc.rel, view === 'trace' ? traceIndex : lastTrace(placeKey(doc), doc.traces.length))}>
            Trace
          </a>
        ) : (
          <span className="disabled" title="This blueprint has no trace blocks">
            Trace
          </span>
        )}
        <a className={view === 'graph' ? 'active' : ''} href={graphHref(doc)}>
          Graph
        </a>
        {!!doc.walkthroughs?.length && (
          <a className={view === 'walkthrough' ? 'active' : ''} href={view === 'walkthrough' ? location.hash : walkthroughHref(doc.rel, 0)}>
            Walkthrough
          </a>
        )}
      </div>
    </nav>
  )
}
