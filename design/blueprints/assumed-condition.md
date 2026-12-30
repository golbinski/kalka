---
kalka_parent: [kalka.language]
repo: golbinski/kalka
base_sha: 46e519ca638e9a360817810ec37e2c1c5b8e8824
kalka_implemented: 2026-12-30T11:20:00Z
---

# Ask about a condition that nothing makes true

## Context

A step may require a condition that no step of its lane ensures. kalka took it from outside and said so in the app, in `kalka what-if` and in `kalka context`, but `kalka check` was silent. A step that is missing looks the same as something that was true before.

## Goals

```goals
goal G1: Whoever checks a plan is asked about a condition that the plan takes for granted

goal G2: Whoever writes the plan can answer the question in the plan, where a reader looks for it, and is not asked again

goal G3: Where the plan answered already, or never named a condition, nothing new is said
```

## Trace: from the condition to the question

```trace
lane business

step B1: Somebody checks a plan
  next B2: a step takes a condition for granted
  next B3: none does
step B2: They are asked once, at the first step that needs it, and answer
  realizes G1
  realizes G2
step B3: They read what they read before
  realizes G3

lane code

step C1: Read what each lane assumes: required by a live step, ensured by none
  ref gh:internal/blueprint/contracts.go#L152-L176
  realizes B1
  ensures known: what the lane assumes is known
  next C2
step C2: Go back from each step that requires it, to the starts that do not say it
  ref gh:internal/blueprint/contracts.go#L305-L319
  change new
  realizes B2
  requires known
  ensures unsaid: the starts are known that lead there and do not say it
  next C3
step C3: Ask at the first step that has such a start, once for each lane and condition
  ref gh:internal/blueprint/contracts.go#L320-L325
  change new
  realizes B2
  requires unsaid
  guards kalka.language#assumption-is-said
  guards kalka.language#same-answer
  next C4
step C4: List it as a question, which is no fault: exit code 0, and counted apart
  ref gh:internal/blueprint/finding.go#L53-L59
  change modified
  realizes B2
  realizes B3
  guards kalka.language#fix-named
```

## Cases

- A start requires it: the plan said so, and nobody is asked, also when a `back` leads to that start from another one.
- Several starts lead to the step, and one does not say it: the question is asked.
- A step on the way ends the condition: the step after it is *unestablished* already, and is not asked about too. The question goes to the next step that requires it, if there is one.
- Only a removed step ensures it: *unestablished*, as before. Without that step there is a gap.
- A stop of a walkthrough takes steps away: a question that comes with it is told, as *partly-reached* is.

## Tests

- `internal/blueprint/contracts_test.go` for each case, and `internal/blueprint/modelref` against the second description of the rule, on random traces.
- `formal/alloy`: never both classes for one step and condition, and no question where every start says it.
- `internal/cli/samples_test.go`: no sample is asked.
