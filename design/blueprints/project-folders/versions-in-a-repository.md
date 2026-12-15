---
kalka_parent: 09372c02-7e40-4ee1-bf21-e3f062af904f
---

# Domain versions in a repository

## Problem

A team keeps every released version of a domain document as a snapshot, so a plan pinned to `kalka/kalka.projects@v1` reads version 1 after version 2 is released. A repository keeps one file per domain; its history is in git, which kalka does not read. Today a project folder can only pretend:

- A domain document says `kalka_version: 1` by hand, and every plan pins `@v1`.
- Raising it to `kalka_version: 2` makes every plan pinned to v1 report R001 *Domain version not here*: none of their glossary and invariant rules run until each pin is edited.
- Leaving the number alone keeps the rules running, but a plan written against the old words reads the new ones without a word of warning.
- The team in a pin, `kalka/` here, names no team at all: a project folder has none.

Found by writing this folder.

## Goals

```goals
goal AC1: Changing a domain document in a pull request keeps every plan in the folder checked,
    with no pin to edit
  realizes parent#G4

goal AC2: A plan whose words a domain change altered says so in kalka check,
    in the same pull request
  realizes parent#G4

goal AC3: A pin in a project folder needs no team
  realizes parent#G4
```

## Proposal

A project folder holds one version of each domain node: the file as it is at the commit checked out. A pin there names a domain without a version, `kalka_parent: kalka.projects`, and reads that file. The pull request that changes a domain shows the change to every plan that uses it through `kalka check` in CI: R002 compares the plan's terms and invariants with the domain at the pull request's base instead of with an older snapshot.

What this plan would do to the domains, if adopted:

```invariants
for kalka.projects

invariant history-is-git: A project folder's documents have no versions of their own;
    the repository's history is theirs
  why two version histories of one file drift apart the first time someone forgets to bump one
```

```invariants
for kalka.documents

invariant pinned-reads: A team document reads a domain node at the version it pins, never at a newer one;
    a project folder's document reads the node as the folder holds it
  why a plan was reviewed against those words; a later change is shown, not applied
```

## Open questions

- How `kalka check` learns it runs over a project folder, so a pin with no version is accepted there and only there: a flag, `--project`, or a marker file at the folder's root.
- Where R002 reads the base: `git show <base>:<path>` needs git, and `kalka check` has so far needed nothing but the files.
- Whether `gh:` references in a project folder should read the working tree, as the code they point at is in the same commit, instead of a `base_sha` that goes stale with every merge.
