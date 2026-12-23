---
kalka_kind: domain
kalka_domain: kalka.documents
kalka_parent: kalka
---

# Documents

What kalka records about a document, as opposed to what the document says: the `kalka_` keys, the kinds, the one relation between documents, their life from draft to tombstone, and how a domain takes in what plans propose. The full description is [docs/documents.md](../../docs/documents.md).

## Glossary

```glossary
term kalka key: A frontmatter key starting with kalka_, written only by kalka
  form kalka keys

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

invariant decided-by-owner: Only the domain owner adopts or declines a proposed item, and only once
```
