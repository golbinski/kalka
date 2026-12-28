// Which part of the tree a document belongs to (spec 11.1): Blueprints,
// Seeds or Domains. One rule decides the row and the icon of an open
// document, so both say the same.
import type { BlueprintInfo, Doc } from './api'
import { PERSONAL } from './scope'

export type Section = 'list' | 'seeds' | 'domains'

export const SECTION_LABEL: Record<Section, string> = { list: 'Blueprints', seeds: 'Seeds', domains: 'Domains' }

/** The kind of document each part holds, for its icon. */
export const SECTION_KIND: Record<Section, 'blueprint' | 'seed' | 'domain'> = { list: 'blueprint', seeds: 'seed', domains: 'domain' }

/** What the rule reads, the same on a list row and on an open document. */
interface Kind {
  /** A valid domain name: kalka_kind is domain and kalka_domain names it. */
  domain?: string
  seed?: boolean
  duplicate?: boolean
  personal: boolean
}

// sectionFor mirrors the daemon's lists: Domains holds the domain
// documents with a valid name that are not duplicates, in a team only
// (Personal has no Domains); Seeds holds every kalka_kind: seed;
// Blueprints the rest.
function sectionFor(k: Kind): Section {
  if (k.domain && !k.duplicate && !k.personal) return 'domains'
  if (k.seed) return 'seeds'
  return 'list'
}

/** sectionOf is the part of an open document. */
export function sectionOf(doc: Doc): Section {
  return sectionFor({ domain: doc.domain?.name, seed: !!doc.seed, duplicate: doc.duplicate, personal: doc.scope === PERSONAL })
}

/** sectionOfRow is the part of a row of the list of scope. */
export function sectionOfRow(b: BlueprintInfo, scope: string): Section {
  return sectionFor({ domain: b.domain, seed: b.seed, duplicate: b.duplicate, personal: scope === PERSONAL })
}
