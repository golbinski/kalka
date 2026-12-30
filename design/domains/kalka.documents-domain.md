---
kalka_kind: domain
kalka_domain: kalka.documents
kalka_parent: kalka
---

# Documents

What kalka records about a document, as opposed to what the document says: the `kalka_` keys, the kinds, the one relation between documents, their life from draft to tombstone, and how a domain takes in what plans propose and says what of it is not built yet. The full description is [docs/documents.md](../../docs/documents.md).

## Glossary

```glossary
term kalka key: A frontmatter key starting with kalka_, written only by kalka
  form kalka keys

term implemented plan: An approved plan that its owner marked as built, once, at the end; it stays as it was approved and tells why the system is as it is
  form implemented plans
  see blueprint

term seed: A small document for an idea split off a growing one, kept until someone turns it into a blueprint
  form seeds
  alias backlog item

term domain document: A document holding a domain's shared words and invariants, one node of a domain tree
  form domain documents
  alias domain doc

term subdomain: A domain node below another, whose name starts with its parent's
  form subdomains

term pin: A reference in kalka_parent to a domain node, at one version in a team, team/domain@vN, or by name alone in a project folder
  form pins
  form pinned

term snapshot: The plan of one released version, kept so later readers can read what was pinned
  form snapshots

term tombstone: The final release of a document deleted or moved away
  form tombstones

term handoff: A release by the owner naming another member as owner
  form handoffs

term proposal: An entry in a domain document's log holding a plan's items for the domain owner to decide
  form proposals

term decision: The domain owner's one answer to a proposal, per item adopted or declined
  form decisions

term adoption: Taking a proposed item into a domain: a decision, then the domain's next release
  form adopted

term pending implementation: Said of an item of a domain from its adoption until the plan that brought or changed it is marked as implemented

term outcome: What a tracker says of a closed ticket, done or dropped; nothing when it does not say
  form outcomes

term standing order: The owner's word that kalka marks a plan as implemented once its ticket is done, for one plan or for all of the owner's
  form standing orders

term linked item: An item of a domain that its owner says belongs to a plan, though no proposal of the plan brought it
  form linked items

term copy: The text of a document as kalka on this computer last saw it, kept outside the blueprint folder to bring the text back
  form copies

term earlier copy: The text a document had before its first change on a day, or before a change that looks like an accident
  form earlier copies

term trash: The list of the texts that were deleted or replaced and can still be brought back

term founding: Creating a subdomain a plan proposed, answered by an owner of the team it goes to
```

## Invariants

```invariants
invariant pinned-reads: A team document reads a domain node at the version it pins, never at a newer one; a project folder's document reads the node as the folder holds it
  why a plan was reviewed against those words; a later change is shown, not applied

invariant one-parent-key: kalka_parent is the one link between documents
  why one relation keeps the graph a tree anyone can follow by hand

invariant hand-edit-refused: A release over a hand-edited kalka key is refused
  why the keys are what kalka signs; a silent edit would release someone else's intent

invariant open-proposals-hold: A domain with open proposals does not move to another team
  why the proposer's plan would point at a domain whose owner can no longer decide

invariant implemented-is-approved: A plan marked as implemented has the text that was approved; a release that changes its body takes the mark away
  why the plan tells what was agreed and built, and what comes next is a new plan

invariant decided-by-owner: Only the domain owner adopts or declines a proposed item, and only once

invariant pending-from-the-log: Whether an item of a domain is pending implementation is read from the domain's log alone, and is the same for every member
  why a member who does not hold the plan must not see another state than one who does

invariant links-by-owner: Only the domain's owner says that an item belongs to a plan, and only of an approved one

invariant order-is-the-owners: Only a standing order of the document's owner lets the state of a ticket change a document, and only the mark as implemented
  why a tracker is not under review, and a plan is

invariant order-is-local: A standing order is kept on its owner's computer and ends when the document gets another owner

invariant text-is-kept: A text that kalka has seen in the blueprint folder is not gone before the time the person set is over
  why a draft has no version control behind it, and people and agents delete by mistake

invariant copies-decide-nothing: No state of a document is computed from a copy; a copy only brings text and signed entries back
  why the file is the state, and a teammate who has no copy must see the same

invariant version-once: A version number is released once, also when the file lost its review log
  why two releases of one version make a dispute that only a team owner can end
```
