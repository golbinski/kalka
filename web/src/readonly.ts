// What the page may change in a document (spec 14.1, 6.12).
import type { Doc } from './api'

/** inProject: the document lies in a project folder, which kalka only
 * reads; it is reviewed in the repository's pull requests, so it has no
 * comments here either. */
export const inProject = (doc: Pick<Doc, 'role'>): boolean => doc.role === 'reader'

/** readOnly: nothing can be written to the document from here: a project
 * folder's, or a kept domain version, whose comments go to the current
 * document. */
export const readOnly = (doc: Pick<Doc, 'role' | 'domain'>): boolean => inProject(doc) || !!doc.domain?.viewing
