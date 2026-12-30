---
kalka_kind: domain
kalka_domain: kalka
---

# kalka

The root of kalka's own domain tree: the words every part of kalka shares, and what holds everywhere. The subdomains below it add their own words and rules and never redefine these.

| Subdomain | What it covers |
|---|---|
| `kalka.language` | What a document says: typed blocks, references, the checker |
| `kalka.documents` | What kalka records about a document: keys, releases, approvals, adoption |
| `kalka.teams` | Who shares documents and how they travel between machines |
| `kalka.projects` | Documents kept in a repository and read with kalka, never shared by it |
| `kalka.agents` | What kalka sets up for the agents that write and implement plans |

The specification ([specification.md](../../specification.md)) and the layer documents in [docs](../../docs) are the full description. This tree keeps the words and rules that plans about kalka are written against.

## Glossary

```glossary
term document: A Markdown file kalka reads: frontmatter, a body, and an optional review log
  form documents

term blueprint: A document describing an implementation plan, reviewed by a team before the work starts
  form blueprints
  alias design doc
  alias design docs
  alias spec
  see document

term plan: A document's frontmatter and body: what only its owner changes
  form plans
  see owner

term body: Everything after the frontmatter, except the review log

term review log: The section at the end of a document holding its entries, written only by kalka
  see entry

term entry: One signed record in a review log: a comment, a deviation, a release, an approval or another kind
  form entries

term comment: An entry anyone in the team adds to remark on a document
  form comments

term deviation: An entry recording a departure from the plan as written, instead of an edit of its body
  form deviations

term owner: The one member who may change a document's plan and release it
  form owners
  alias author

term member: A person a team's log currently lists
  form members
  alias user

term team: A group of members who share documents, defined by a signed log of operations
  form teams

term Personal: The local part of the folder, for drafts that are never shared

term release: The owner's signed entry that makes the plan as it stands version N
  form releases
  form released
  see version

term version: One released state of a document's plan, numbered from 1
  form versions

term approval: The owner's signed entry that ends the review of one version
  form approvals
  form approved
  see release

term scope: What the app's window shows documents of: Personal, a team or a project folder
  form scopes

term document tree: The documents of a scope in the order of their plans and domains, at the left of the app's window
  form the tree
  see start pane

term start pane: What the app shows while no document is open: what needs the reader over all teams, or how to begin
  see document tree

term reading place: The paragraph of a document that was at the top of the window when it was left, or the chosen step of its trace
  form reading places

term agent: A program that writes or implements plans for a person, through the CLI
  form agents
```

## Invariants

```invariants
invariant one-owner: Only the owner's release changes the plan other members see
  why a plan anyone could change would be two plans with one name

invariant append-only: Entries are only ever appended; kalka never edits one, and removes them only with the document, whose tombstone keeps its releases
  why the entries are the review; a lost one is a lost comment

invariant content-never-blocks: No action is refused for what a document says; only a file with a blocking diagnostic, which cannot be signed or merged safely, is refused
  why kalka reports a problem and lets people decide; it is not a gate

invariant no-prose: kalka never writes the prose of a document
  why plans are written with each person's own tools and agents; kalka writes keys, entries and, in a domain, the items its owner adopts

invariant plugins-stay-local: What a plugin tells is shown to the reader only, never written into a document or sent to a peer
  why the reader's credentials decide what they may see

invariant app-and-cli: Every workflow has a control in the app and a command in the CLI
  why people use the app and agents use the CLI, and neither may be stuck

invariant restart-is-asked: kalka restarts for an update only when a person asked for it
  why a window that closes on its own takes away what somebody is writing

invariant no-upkeep: Nothing kalka shows becomes untrue because nobody kept a status current after approval
  why a status nobody updates is a lie that looks like a fact; a plan that nobody marked as implemented is still approved, and that is what kalka says
```
