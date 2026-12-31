---
kalka_parent: 09372c02-7e40-4ee1-bf21-e3f062af904f
kalka_implemented: 2026-12-23T12:08:01Z
---

# Domain versions in a repository

## Problem

A team keeps every released version of a domain document as a snapshot, so a plan pinned to `kalka/kalka.projects@v1` reads version 1 after version 2 is released. A repository keeps one file per domain; its history is in git, which kalka did not read. A project folder could only pretend:

- A domain document says `kalka_version: 1` by hand, and every plan pins `@v1`.
- Raising it to `kalka_version: 2` makes every plan pinned to v1 report `domain-not-here` (DOC24): none of their glossary and invariant rules run until each pin is edited.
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

A project folder holds one version of each domain node: the file as it is at the commit checked out. A pin there names a domain without a version, `kalka_parent: kalka.projects`, and reads that file. The pull request that changes a domain shows the change to every plan that uses it through `kalka check` in CI: with `--base`, `domain-newer` (DOC26) compares the terms and invariants the plan uses with the domain at the pull request's base instead of with an older snapshot.

It added kalka.projects#history-is-git and changed kalka.documents#pinned-reads.

## Decisions

- Nothing marks a project folder. A domain document that names no team and has no version is one, and a pin with no version finds only such a document. In a team, a pin always names a version.
- The domains are compared with an earlier commit only when asked, `kalka check --base <commit>`; only that needs git. Every node on the path is compared, not only the one a plan names, as nothing else says that a node further up changed.
- `gh:` references keep their `base_sha`. Read from the working tree, a link would silently show other lines as soon as the code above them moves.
