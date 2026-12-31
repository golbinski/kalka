---
kalka_parent: kalka.language
repo: golbinski/kalka
base_sha: fdb27fcd8ce813e18aee16f10ebe8fc3bcf3a3b8
kalka_implemented: 2026-12-31T16:55:06Z
---

# A built rule still says who guards it

## Context

A plan that is marked as implemented leaves the list of who guards a rule. So a rule loses its guards at the moment they are built, and nothing leads from it to the plan that built it. A rule that a plan brings to a team's domain has no guards at all: the plan's steps name it by the name it has in the plan, and the version of the domain that the plan reads does not have it.

## Goals

```goals
goal G1: Whoever looks at a rule finds the steps that guarded it when their plan was built,
    and never takes them for a promise of today

goal G2: A rule that a plan brought names the steps of that plan, also when the domain's owner gave it another name

goal G3: Only a rule that no step names is said to be guarded by none
```

## What it brings to the domain

```invariants
for kalka.language
invariant built-is-said-apart: A step of an implemented plan is listed as one that guarded a rule when the plan was built, never among those that guard it
  why kalka does not know whether the code still does it

invariant guards-follow-the-item: A step that guards an item its plan brings to a domain guards it there, by whatever name the domain gave it
```

## Trace

```trace
lane business

step B1: Someone looks at a rule of a domain, or of a plan node
  next B2: a plan that is not built guards it
  next B3: only built plans did
  next B4: no step names it
step B2: They see the steps that guard it, and apart from them those of built plans
  realizes G1
  realizes G2
  next B5
step B3: They see the steps that guarded it when built, and that it is not called unguarded
  realizes G1
  next B5
step B4: They are told that no step guards it
  realizes G3
step B5: They open a step, in its plan and with the code of that time

lane code

step C1: Read the plans held, the implemented ones too, archived ones left out
  realizes B1
  ref gh:internal/check/standing.go#L219-L229
  change modified
  next C2
step C2: Find the rules each guards of a plan lands on, by the name the domain has for them
  realizes B2
  ref gh:internal/check/guards.go#L149-L203
  change modified
  guards guards-follow-the-item
  why for an item the plan brings, the domain's log says which name it got. A project folder has no log: there the rule with the same name counts
  next C3
step C3: Put the steps of implemented plans into a list of their own, without those the plan removed
  realizes B2
  realizes B3
  ref gh:internal/check/guards.go#L205-L238
  change modified
  guards built-is-said-apart
  next C4
  next C5
step C4: Print the two lists, and none only when both are empty
  realizes B3
  realizes B4
  ref gh:internal/cli/invariants.go#L163-L212
  change modified
  guards kalka.language#not-read-is-said
step C5: Show the second list as a closed line on the rule's card, in the side panel and in the graph
  realizes B3
  realizes B5
  ref gh:web/src/Aids.tsx#L70-L89
  change modified
```

## Cases

- A plan whose mark is taken away has its steps in the first list again.
- A plan that is implemented and removes a step: the step is gone, and is in neither list.
- A plan's own page lists its own steps as before, also once it is implemented.
- A member who does not hold the plan sees no steps of it.

## Out of scope

- `kalka context` and what `kalka check --base` says: they read implemented plans as before. No finding becomes louder or quieter.
- Whether the code still does what the step says.

## What came out differently

- One object now reads the plans and the logs for both questions, who guards a rule and where it comes from. So the list of plans without the implemented ones is gone from the checker.
- A rule that a story guards as `parent#<id>`, and that its plan node brings to a domain, follows the item too.
