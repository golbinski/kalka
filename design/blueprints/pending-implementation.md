---
kalka_parent: kalka.documents
repo: golbinski/kalka
base_sha: 65cc4c9e7330439510a0eb2ca5f2619bf0da8615
kalka_implemented: 2026-12-30T14:18:12Z
---

# Say which rules of a domain are not built yet

## Context

An approved plan proposes its rules to a domain, and the domain's owner adopts them. From then on the domain says that they hold, although the code may not exist yet. An agent that read the domain could rely on a rule that nothing keeps. And nobody could tell which plan a rule came from.

## Goals

```goals
goal G1: A reader of a domain sees which of its rules and words are not built yet, and what holds until then

goal G2: A reader of a rule finds the plans that brought and changed it

goal G3: What the owner adds by hand while adopting a plan counts as that plan's

goal G4: The owner sees the goals of a plan while adopting it, and can add a rule that is missing
```

## What it brings to the domain

```glossary
for kalka.documents
term pending implementation: Said of an item of a domain from its adoption until the plan that brought or changed it is marked as implemented

term linked item: An item of a domain that its owner says belongs to a plan, though no proposal of the plan brought it
  form linked items
```

```invariants
for kalka.documents
invariant pending-from-the-log: Whether an item of a domain is pending implementation is read from the domain's log alone, and is the same for every member
  why a member who does not hold the plan must not see another state than one who does

invariant links-by-owner: Only the domain's owner says that an item belongs to a plan, and only of an approved one
```

## Trace: from adoption to a rule that is built

```trace
lane business

step B1: The domain's owner adopts a plan's items, and reads its goals beside them
  realizes G4
  next B2
step B2: The owner says of edits made by hand which belong to the plan
  realizes G3
  next B3
step B3: Readers see the items as pending, with what holds until then
  realizes G1
  next B4
step B4: The plan is marked as implemented, and its items are no longer pending
  realizes G1
  next B5
step B5: A reader opens the plans a rule came from
  realizes G2

lane code

step C1: List the goals of a proposal's plan, and the items changed by hand since the last release
  change new
  realizes B1
  realizes B2
  next C2
step C2: Write a signed linked entry into the domain's log
  change new
  realizes B2
  guards links-by-owner
  guards kalka#append-only
  next C3
step C3: Read each item's plans and state from the entries that count, in any order
  change new
  realizes B3
  guards pending-from-the-log
  guards kalka.documents#decided-by-owner
  next C4
step C4: Write a signed implemented entry into each domain that has something of the plan
  change new
  realizes B4
  guards kalka#append-only
  next C5
step C5: Show the state and the plans on the page, on hover and in the terminal
  change new
  realizes B5
```

## Decisions

- In a project folder nothing is ever pending: a rule goes into the domain in the commit that builds it. There, where a rule comes from is read from the `for` blocks of the plans.
- The log cannot show who owns a plan. So a link names the plan's owner, and so does a proposal that the domain's owner writes for an old plan. Who may mark the plan is then the same for every reader.
- When a plan changed hands after its proposal, its new owner is not known to the log. The domain's owner marks it then.
- kalka makes no rule of a goal.

## What came out differently

- A plan that was handed over, and whose new owner also owns the domain, is marked in one step: kalka writes the entry as the domain's owner.
- A list of a domain's implemented plans holds those that stand below it, not only those with a `for` block for it. A plan may change how a rule is kept without changing the rule.
