---
kalka_parent: [kalka.language]
repo: golbinski/kalka
base_sha: e8f99e32fbaf9d47341c455f35a770a045dfd320
kalka_implemented: 2026-12-30T11:20:00Z
---

# List the tests a plan asks for

## Context

An agent that builds a plan writes its tests from the code it has just written. They prove that the code does what it does. What the plan says is already there to test: the ways through the business lane, the goals, and the invariants.

## Goals

```goals
goal G1: Whoever builds a plan knows, before the first line of code, the least that has to be tested

goal G2: The list is short enough to be done, and leaves out no arrow of the business lane

goal G3: Where the plan does not keep its own promise, the list says so
```

## Trace: from the plan to the list

```trace
lane business

step B1: Somebody is about to build a plan, and asks for its tests
  next B2
step B2: They get one test for each way through the process, those the plan changes marked
  realizes G1
  realizes G2
  next B3
step B3: They read which conditions the plan does not keep, and repair the plan first
  realizes G3

lane code

step C1: Read the document and the versions it rests on, and say which are not here
  ref gh:internal/check/tests.go#L53-L59
  change new
  realizes B1
  guards kalka.language#not-read-is-said
  next C2
step C2: Give each edge of the first lane that is on no route yet the shortest one over it
  ref gh:internal/blueprint/ways.go#L95-L122
  change new
  realizes B2
  ensures covered: every edge is on a route
  next C3
step C3: Drop each route whose edges are all on others
  ref gh:internal/blueprint/ways.go#L123-L131
  change new
  realizes B2
  requires covered
  guards kalka.language#same-answer
  next C4
step C4: Tell each route: start, labels, end, goals, and the invariants guarded on it or below it
  ref gh:internal/check/tests.go#L79-L130
  change new
  realizes B2
  next C5
step C5: Add the unestablished conditions of all lanes
  ref gh:internal/check/tests.go#L68-L72
  change new
  realizes B3
```

## Decisions

- The list is no check: it finds nothing, has no rules, and the exit code is 0 whenever the file could be read.
- It has no view in the app. It is for agents, and a person has the trace.
- kalka does not know which of the tests exist. It does not follow the implementation.
