---
kalka_parent: kalka.language
kalka_implemented: 2026-12-26T21:13:33Z
repo: golbinski/kalka
base_sha: 825d132a61291376c3f8afe67cf666424c123677
---

# Who guards an invariant

## Context

A rule of a domain is often kept by several plans together: one does the sender's half, another the receiver's. Whoever changes one of them has to know the other. A step names the invariant it guards, so the link is written down, and it can be followed both ways: from the step to the invariant, and from the invariant to every step that names it.

## Goals

```goals
goal AC1: Whoever looks at an invariant sees each step that guards it,
    in every plan held, with the plan it is in

goal AC2: A person who asks without giving a place to look is told which plans were not read

goal AC3: From such a step they get to the trace it is in
```

## Trace

```trace
lane business

step B1: Someone looks at an invariant of a domain, or of a plan node
  next B2: a step was found
  next B4: none was found in what was read
step B2: They see the steps that guard it, plan by plan
  realizes AC1
  next B3
step B3: They open one of the steps
  realizes AC3
step B4: They are told where kalka looked, and how to have the other plans read
  realizes AC2

lane code

step C1: List the plans held beside the document
  realizes B1
  ref gh:internal/core/plan.go#L148-L160
  next C2: plans were read
  next C6: none was read
  why a domain document has no trace, and a duplicate or archived plan is not one to look after. A command that names one file reads its folder
step C2: Resolve each guards of a plan as the checker does, and note the invariants it lands on
  realizes B2
  ref gh:internal/check/guards.go#L85-L194
  guards kalka.language#one-name
  guards parent-is-nearest
  why the plan's own domain path and the plan nodes above it say what a name means there
  next C3
step C3: Put them in the document's guarded_by list, each with its plan
  realizes B2
  ref gh:internal/check/guards.go#L196-L228
  guards gap-is-own
  why the command and the page read this one list, and the graph adds what it does not draw
  next C4
  next C5
step C4: Print them by plan, with the pinned version when it is another
  realizes B2
  ref gh:internal/cli/invariants.go#L113-L160
step C5: Show them on the invariant's card, in the side panel and in the graph
  realizes B2
  realizes B3
  ref gh:web/src/Aids.tsx#L28-L88
step C6: Say what was not read, instead of none
  realizes B4
  ref gh:internal/cli/invariants.go#L113-L141
  guards kalka.language#not-read-is-said
```

## Invariants

```invariants
invariant gap-is-own: A step of another plan never clears the gap of a plan's own invariant
  why a plan answers for what it promises itself; the other plan may never be built

invariant parent-is-nearest: A guard on parent#<id> counts for the nearest plan node above that has the id, and for no other
```

## Cases

- `kalka invariants <file>` without `--domain` reads the plans beside the file and below it. It says so when no step is found there, as plans elsewhere were not read.
- A plan that pins an older version of the domain guards the invariant all the same; its version is said beside it, also when that version is not kept here.
- A trace with errors has no steps that can be trusted, so it says nothing here. `kalka check` reports it in its own plan.
- A step with `change removed` is listed and marked: it guards the invariant until the plan is built.

## Out of scope

- `kalka context` does not list these steps: the list grows with every plan ever written, and an agent pays for each line. An agent that needs it asks `kalka invariants`.
- Nothing is reported when a guarding step disappears.
