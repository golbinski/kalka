---
kalka_parent: [kalka.documents, kalka.projects]
repo: golbinski/kalka
base_sha: 10fbd1bbe6940720a6c888072ba545d7d2c86fe0
kalka_implemented: 2026-12-30T11:20:00Z
---

# Mark a plan as implemented

## Context

A domain says what holds in the system. A plan says how the system gets from one state to the next. When that is done, the plan is over, and tells why the system is as it is. kalka did not know the difference. A plan that was built stayed in the list with those still to be built, and an agent read it as the present state.

## Goals

```goals
goal G1: The list of blueprints shows what is still to be built, and what was built is one click away

goal G2: An implemented plan reads as it was approved, with the code of that time

goal G3: An agent that works on a plan is not told about finished ones beside it
```

## Trace: from approved to implemented

```trace
lane business

step B1: The owner says that an approved plan is built
  next B2
step B2: The plan leaves the list and stands under Implemented, for every member
  realizes G1
  realizes G3
  next B3: somebody changes its text later
step B3: The owner is told that this ends the mark, and releases or lets it be
  realizes G2

lane code

step C1: Refuse edits that are not released, and a text that is not approved
  change new
  realizes B1
  guards kalka.documents#implemented-is-approved
  ensures sound: the mark is about the approved text
  next C2
step C2: Write the time under kalka_implemented and release it as the next version
  change new
  realizes B1
  requires sound
  guards kalka#one-owner
  next C3
step C3: Move the file to the folder its keys name, here and with each teammate
  change modified
  realizes B2
  next C4
step C4: List it apart, latest first, and leave it out of context and of who guards what
  change modified
  realizes B2
  guards kalka.projects#reads-only
  next C5: a release changes the body
step C5: Take the key away with that release, and say so before
  change new
  realizes B3
  guards kalka.documents#implemented-is-approved
```

## Decisions

- There is no state between approved and implemented, and no progress. Nothing in kalka waits for the mark, and nothing is wrong without it.
- A plan without a `change` line describes a system. It is not offered the mark, and the command does not refuse it: no action is refused for what a document says.
- kalka does not look at the code. A person or an agent says that the plan is built.
- In a project folder the key is written in a commit, and the pull request is the review. No file moves there.
- An archived plan is another thing: it was abandoned or superseded. With both keys, *Archive* decides.

## What came out differently

- The list of the steps that guard an invariant leaves implemented plans out too, as it does archived ones. What a rule is kept by today is in the domain and the code.
- The context of a plan says how many implemented plans are beside it, and how many of them claim a goal, without naming them. Otherwise it would say that no other child claims a goal that is already reached.
