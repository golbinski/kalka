// The document header's state (spec 11.1): the facts of the line under the
// title, a problem in words where there is one (two owners, no owner, a
// move under way), and at most one primary action.
import type { Doc } from './api'
import type { IconName } from './icons'
import { shortName } from './scope'

export type Primary = 'release' | 'publish' | 'choose' | 'domain-release' | ''

/** One fact of the line under the title. */
export interface Fact {
  icon?: IconName
  text: string
  /** What it means or what follows from it, on hover. */
  title?: string
  /** It asks something of a person. */
  flag?: boolean
}

export interface DocState {
  tone: '' | 'warn' | 'danger'
  /** A problem that needs a decision, or ''. */
  head: string
  /** What follows, or what else is under way. */
  sub: string
  facts: Fact[]
  primary: Primary
}

const cap = (s: string) => s[0].toUpperCase() + s.slice(1)
const who = (doc: Doc, email?: string) => (!email ? 'someone' : email.toLowerCase() === doc.self.toLowerCase() ? 'you' : shortName(email))

/** versionFact is the team's version with its approval state (spec 6.18). */
function versionFact(doc: Doc): Fact {
  const t = doc.team!
  const a = doc.approval
  const v = `Version ${t.version}`
  const title = `Version ${t.version} is what ${t.team} has.`
  if (!a) return { text: v, title }
  if (a.state === 'approved') return { icon: 'version', text: a.version === t.version ? `${v} approved` : `${v}, approved as version ${a.version}`, title: 'Its owner approved this plan. ' + title }
  if (a.state === 'changed') return { text: `${v}, changed since version ${a.version} was approved`, title: 'Its owner has not approved the change yet.', flag: true }
  return { text: `${v}, waiting for approval`, title: 'Not approved yet: the review is open. ' + title }
}

export function docState(doc: Doc): DocState {
  const t = doc.team
  const dm = doc.domain
  const none: DocState = { tone: '', head: '', sub: '', facts: [], primary: '' }
  if (doc.role === 'reader') {
    // A project folder (spec 14.1): read here, reviewed in the repository.
    const v = dm && Number(doc.keys?.kalka_version)
    return {
      ...none,
      facts: [doc.owner ? { icon: 'person', text: `${cap(shortName(doc.owner))} owns it` } : { text: 'No owner named in the file' }, ...(v ? [{ text: `Version ${v}` }] : [])],
    }
  }
  if (doc.transfer?.moving_to) {
    return { ...none, tone: 'warn', head: `Being moved to ${doc.transfer.moving_to}`, sub: 'Comments added now will not travel with it.' }
  }
  if (!t) {
    // A note never sent has no kalka_id and the local role: it is yours too.
    if (doc.role === 'owner' || doc.role === 'local') {
      return {
        ...none,
        facts: [{ icon: 'person', text: 'You own it' }, { text: doc.scope === 'personal' ? 'Only on this computer' : 'Not shared yet', title: 'Publish it to a team for your teammates to comment on it.' }],
        primary: doc.problems.some((p) => p.severity === 'blocking') ? '' : 'publish',
      }
    }
    return { ...none, facts: [{ text: 'Not shared yet', title: 'Only in your copy; nobody else sees it.' }] }
  }
  if (!t.held) {
    return { ...none, facts: [{ text: `Published to ${t.team}` }], sub: 'You are not a member of that team on this computer, so it does not sync from here.' }
  }
  if (dm?.viewing) {
    return { ...none, facts: [{ text: `Version ${dm.viewing} of the ${dm.name} domain` }], sub: 'As kept on this computer. Read only.' }
  }
  const owner = who(doc, t.releaser)
  if (t.disputed) {
    return {
      ...none,
      tone: 'warn',
      head: `Two owners: two people released version ${t.version}`,
      sub: t.team_owner ? 'Nobody can release it until you, as a team owner, choose its owner.' : 'Nobody can release it until a team owner chooses its owner.',
      primary: t.team_owner ? 'choose' : '',
    }
  }
  if (t.owner_not_member) {
    return {
      ...none,
      tone: 'danger',
      head: `No owner: ${owner} is no longer a member`,
      sub: `It stays at version ${t.version} until ${t.team_owner ? 'you, as a team owner, choose' : 'a team owner chooses'} a new owner.`,
      primary: t.team_owner ? 'choose' : '',
    }
  }
  if (t.text_missing) {
    const mine = t.can_act && !!t.reassigned_to
    return {
      ...none,
      tone: 'warn',
      head: `Version ${t.version} has not arrived here yet`,
      sub: mine
        ? 'You see another text. If nobody has it, release this text as the next version.'
        : 'You see another text. It is replaced when a member who has the version is online.' +
          (t.team_owner ? ' If nobody has it, change the owner: they can then release the text they have.' : ''),
      primary: mine ? (dm ? 'domain-release' : 'release') : '',
    }
  }
  const sub = t.reassigned_to ? `Changing owner to ${who(doc, t.reassigned_to)}: it completes when their kalka is online.` : ''
  const owns: Fact = t.can_act ? { icon: 'person', text: 'You own it' } : { icon: 'person', text: `${cap(owner)} owns it`, title: `Your comments reach everyone in ${t.team}.` }
  if (t.version === 0) {
    return { ...none, facts: [owns, { text: `A draft in ${t.team}`, title: 'Not released yet.' }], sub, primary: t.can_act && dm ? 'domain-release' : '' }
  }
  const facts = [owns, versionFact(doc)]
  if (t.unreleased)
    facts.push(
      t.can_act
        ? { icon: 'attention', text: 'Edits not released yet', title: `Your teammates cannot see them. Releasing sends them as version ${t.version + 1}.`, flag: true }
        : { icon: 'attention', text: 'Your copy has edits', title: `They are not released; only ${owner} releases versions.`, flag: true },
    )
  return { ...none, facts, sub, primary: t.can_act && t.unreleased ? (dm ? 'domain-release' : 'release') : '' }
}
