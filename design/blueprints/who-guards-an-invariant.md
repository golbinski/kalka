---
kalka_parent: kalka.language
repo: golbinski/kalka
base_sha: 17a843618cce9d6d6e741f6d093c511b10a90641
---

# Who guards an invariant

## Context

A rule of a domain is often kept by several plans together: one does the sender's half, another the receiver's. Whoever changes one of them has to know the other. A step names the invariant it guards, so the link is written down, but it could only be followed from the step. Looked at from the domain or a plan node, the invariant said that nothing guards it, which was false: only the document's own steps were asked.

## Goals

```goals
goal AC1: Whoever looks at an invariant sees each step that guards it,
    in every plan held, with the plan it is in

goal AC2: A person who asks without giving a place to look is told that other plans were not read

goal AC3: From such a step they get to the trace it is in
```

## Trace

```trace
lane business

step B1: Someone looks at an invariant of a domain, or of a plan node
  next B2: other plans are held
  next B4: no other plan was read
step B2: They see the steps that guard it, plan by plan
  realizes AC1
  next B3
step B3: They open one of the steps
  realizes AC3
step B4: They are told that nobody looked, and how to have the plans read
  realizes AC2

lane code

step C1: List the plans held beside the document
  realizes B1
  change new
  next C2: plans are held
  next C6: none was read
  why a domain document has no trace, and a duplicate or archived plan is not one to look after
step C2: Resolve each guards of a plan as the checker does, and keep those that land on the document
  realizes B2
  change new
  guards kalka.language#one-name
  guards parent-is-nearest
  why the plan's own domain path and the plan nodes above it say what a name means there
  next C3
step C3: Put them in the document's guarded_by list, each with its plan
  realizes B2
  ref gh:internal/check/impact.go#L47-L111
  change modified
  guards gap-is-own
  why the command, the page and the graph read this one list
  next C4
  next C5
step C4: Print them by plan, with the pinned version when it is another
  realizes B2
  ref gh:internal/cli/invariants.go#L73-L104
  change modified
step C5: Show them on the invariant's card, in the side panel and in the graph
  realizes B2
  realizes B3
  ref gh:web/src/Aids.tsx
  change modified
step C6: Say that no other plan was read, instead of none
  realizes B4
  change new
  guards not-read-is-said
```

## Invariants

```invariants
invariant gap-is-own: A step of another plan never clears the gap of a plan's own invariant
  why a plan answers for what it promises itself; the other plan may never be built

invariant parent-is-nearest: A guard on parent#<id> counts for the nearest plan node above that has the id, and for no other
```

The domain gains a rule kalka follows in most places already:

```invariants
for kalka.language

invariant not-read-is-said: What kalka did not read, it says it did not read; it never says there is none
  why a reader who is told "none" stops looking
```

## Cases

- A plan that pins an older version of the domain guards the invariant all the same; its version is said beside it.
- A trace with errors has no steps that can be trusted, so it says nothing here. `kalka check` reports it in its own plan.
- A step with `change removed` is listed and marked: it guards the invariant until the plan is built.

## Out of scope

- `kalka context` does not list these steps: the list grows with every plan ever written, and an agent pays for each line. An agent that needs it asks `kalka invariants`.
- Nothing is reported when a guarding step disappears.
