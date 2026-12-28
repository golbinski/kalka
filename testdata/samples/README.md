# Trying the app by hand

Documents for a demo, a first look, or a manual test of the app. They
describe kalka itself, as the plans a team working on it would review, or
exercise one detail of the app. They are not kalka's design as it is today:
that is in [design](../../design/README.md). The samples for users, which
steps 6 and 7 below use too, are in [samples](../../samples/README.md).

None holds a `kalka_id`, owner or review log: kalka adds those as you
publish them and comment on them, under your own identity. Every typed
block is in the kalka language ([docs/language.md](../../docs/language.md)).

`TestSamples` (`internal/cli/samples_test.go`) keeps each one passing
`kalka check` without a warning. Each folder is checked against its domain
document (`--domain`). It keeps `samples/library` and `samples/lending`
too, whose warnings, shown on purpose, are exactly these:
`invariant-unguarded` in `online-renewals.md`, two `alias-used` in
`hold-notices.md`, and `goal-unclaimed` in `holds-on-return.md`.

Two folders:

- this one, for the team `kalka-core`: plans about kalka itself, on the domain `sync`;
- `packaging/`, for the team `packaging`: plans about building and publishing kalka, on the domain `release`.

Every domain document says `kalka_version: 1`, as a released copy kept in
a repository does, so `kalka check --domain` can read it from the folder.
Publishing one to its team makes version 1; the plans next to it refer to
that (`kalka-core/sync@v1`, `packaging/release@v1`).

## kalka-core

| File | What it exercises |
|---|---|
| `kalka-core-sync-domain.md` | A domain document (`kalka_kind: domain`, `kalka_domain: sync`): a glossary block (terms, forms, aliases, `see`) and an invariants block (`why`), plus the team log's operations. It pins no repository: a domain document points at no code. |
| `push-during-round.md` | A full blueprint on `kalka-core/sync@v1`, with every section [docs/writing-blueprints.md](../../docs/writing-blueprints.md) suggests; a Mermaid flowchart; `gh:` links in the text; a two-lane trace with `ref`, `why` and `guards` (a domain invariant, `sync#I5`, and the plan's own); an invariants block of its own; one divergence to review (C4, implementation-only); a critical section. |
| `retry-first-release.md` | A short plan with `gh:` links and a trace of a planned change: `change removed`, `new` and `modified`, a labelled branch and a `back` loop (retry). |
| `join-flow-trace.md` | Trace blocks over kalka's join flow, every code node linked to its lines: two and three lanes, a labelled branch, a node that loops back to itself, an author's `x-` keyword, and the divergence classes implementation-only, merged and expanded. A Mermaid sequence diagram. No domain, so a glossary of its own under `## Words`. |
| `seed-push-latency.md` | A seed: `kalka_kind: seed` and `kalka_created` (its parent's `budded` entry is its only link back), and the body kalka writes (a title, `## Problem`, `## Why it was split off`). The origin ids are placeholders: publishing the seed shows it in *Seeds* split off from a document that is not held. For a real one, use *Split off a seed…* on `push-during-round.md`. |
| `rendering-checks.md` | A manual test of the review view: raw HTML and a `javascript:` link that must not run, a plugin reference with no plugin, glossary linking edge cases (a term across a line break, in code, in a link, interrupted by markup), a table, a task list, Mermaid, repeated and non-ASCII headings for the anchors. On `kalka-core/sync@v1`. |
| `relay-indicator.md` | No frontmatter at all: listed in Personal as a local blueprint until published. |

`push-during-round.md`, `retry-first-release.md` and `join-flow-trace.md`
name the repository `golbinski/kalka` and a `base_sha` in
their frontmatter; every `gh:` path exists there at that commit. With the
GitHub CLI installed and signed in (`gh auth login`), the bundled
`kalka-plugin-gh` shows the referenced lines beside the text, as they were
at `base_sha`, and warns when a file has changed on `main` since. Without
`gh`, the references show as unresolved and everything else works.

## packaging

A second team, to copy or move documents between teams (*Copy to another
team…*, *Move to another team…*).

| File | What it exercises |
|---|---|
| `packaging/packaging-release-domain.md` | A second team's domain document: glossary with aliases ("release candidate", "build output", "setup program") and four invariants with the reasons they hold. |
| `packaging/windows-installer.md` | An opted-in plan on `packaging/release@v1`, with the pass-through keys `ticket` and `labels`; a trace with `change new` whose steps `guards` two domain invariants; `gh:` links; a hint for no critical sections. |
| `packaging/windows-app-icon.md` | A plan spanning two repositories: kalka by default, and Wails under `repos:` as `wails`, in the text and in a trace (`gh:wails:<path>`, pinned by its own `base_sha`; both repositories are public); the divergences implementation-only and merged; an invariant of its own; a critical section. |

## Using them

Copy this folder into Personal, and the two samples of the lending library
beside it. Never point kalka at this folder itself: it writes to the
files it holds.

```sh
cp -R testdata/samples "<your kalka folder>/personal/by-hand"
cp -R samples/library samples/lending "<your kalka folder>/personal/"
kalka samples
```

```powershell
Copy-Item testdata\samples "<your kalka folder>\personal\by-hand" -Recurse
Copy-Item samples\library, samples\lending "<your kalka folder>\personal" -Recurse
kalka samples
```

Everything appears in *Blueprints · Personal* within a second. Then:

1. Create the team `kalka-core`. Publish the domain document to it first
   (*Publish to team…*, or `kalka publish <file> --team kalka-core`):
   that is version 1. Then publish `push-during-round.md`,
   `retry-first-release.md` and `rendering-checks.md`; their domain
   reference resolves to v1, and their terms and invariants link.
2. Open `push-during-round.md` and `join-flow-trace.md`: with `gh` signed
   in, the referenced code shows beside the text and in the trace. Open
   `rendering-checks.md` and go through it section by section.
3. Have a teammate comment on sections, trace steps and invariants; record
   a deviation on `push-during-round.md` and split a seed from it, then
   look at *Seeds* in the tree, where `seed-push-latency.md` also appears.
4. Edit the domain document and release v2 (*Release v2…*, or `kalka
   release <file>`): the blueprints show "newer domain version
   available (v2)". Remove an invariant first to see the note about the
   plans that rely on it.
5. Create `packaging`, publish `packaging-release-domain.md` first, then
   `windows-installer.md` and `windows-app-icon.md`, and copy or move
   documents between the two teams.
6. `kalka samples` has opened all samples as one project folder. Look at
   *lending* and *library* there, read only. The copies in Personal are the
   ones to publish: from those with a `kalka_team`, remove `kalka_team`,
   `kalka_owner` and the section *Review log* first.
   Create `lending`, publish `loans-domain.md` and then its four plans;
   open `online-renewals.md` and `hold-notices.md` to see the warnings and
   the invariants panel.
7. Create `team-lending`, publish the two domain documents of the copy of
   `library` (the root first), then `holds-on-return.md`, `return-creates-hold.md`
   and `hold-blocks-lending.md`.
   Open the story: the breadcrumb leads to the epic, the goals block
   shows each goal with the trace steps and the goals of the stories
   that realize it, and *More*, *Context for an agent* shows what an agent would
   read (with *Full*, everything on the paths). The *Graph* tab draws the epic, the story and the domain tree as
   one graph, with what needs attention. Approve the story (*Approve v1*
   in its header, or `kalka approve <file>`): the header, the Blueprints
   list and its card in the graph say "approved v1", and the epic's
   unclaimed `G3` is still a warning. Edit the story's body and release
   it: it is "changed since approved v1" until it is approved again.

To start over, delete what you copied; nothing else holds these documents.
