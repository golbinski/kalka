---
kalka_parent: [kalka.language, kalka.teams]
repo: golbinski/kalka
base_sha: 33f1c9de80344ff34ff60c3563c096c44e97fe7f
kalka_implemented: 2027-01-01T12:27:11Z
---

# Two plans and one rule

## Context

Two open plans can give one rule of a domain different texts. At most one can come true, and nothing says so. In the quieter case a plan only guards a rule, and another plan is about to change it: whoever builds the first builds on a text that will not stay. The Seastar sample has that case.

## Goals

```goals
goal G1: Whoever writes or reviews a plan learns that another open plan wants something else of the same item

goal G2: Whoever relies on a rule sees which plan would change it, and to what, where they read the rule

goal G3: Nobody who only shares a domain with others is bothered
```

## What it brings to the domain

```invariants
for kalka.language
invariant one-text-can-hold: Two open plans that want different things of one item of a domain are both told, each with what the other wants
  why each is fine alone, and only one of them can come true

invariant would-be-changed-is-said: A rule that an open plan would change is shown with the planned text where it is read, and is no warning
  why several people plan at once, and that is no mistake
```

## Trace

```trace
lane business

step B1: Somebody writes a plan that changes a rule of a domain
  next B2: another plan changes it too
  next B3: another plan relies on it
step B2: Both plans say that only one text can hold, and what the other one is
  realizes G1
  next B4: in a team, the owner decides
step B3: The reader of the rule sees the plan that would change it, and its text
  realizes G2
  realizes G3
step B4: The owner sees the other text before they choose
  realizes G1

lane code

step C1: Read what each open plan wants of the domains' items, once for an answer
  realizes B1
  ref gh:internal/check/standing.go#L239-L275
  change new
  next C2
step C2: Leave out what is settled: declined, released, or what the domain says already
  realizes B1
  ref gh:internal/check/fors.go#L320-L400
  change new
  next C3
  next C4
  next C5
step C3: Compare a plan with the others that are not above or below it, and warn
  realizes B2
  ref gh:internal/check/plan.go#L545-L582
  change new
  guards one-text-can-hold
  guards kalka.language#same-answer
step C4: Add the plans to the rows of a domain, and to the rules a plan guards
  realizes B3
  ref gh:internal/check/impact.go#L53-L75
  change modified
  guards would-be-changed-is-said
step C5: Add the other text to each item of an open proposal
  realizes B4
  ref gh:internal/core/domains.go#L211-L225
  change modified
  guards one-text-can-hold
```

## Cases

- The same text in both, or both retire it: nothing is said.
- Two plans bring a new item under one name, with different texts: both are warned.
- A plan and the plans above it are not compared: `inherited-item-redefined` does that.
- An implemented or archived plan wants nothing any more.
- The owner declined the item, or adopted it and released the domain: it no longer counts.
- Adopted and not released: the other plan is still warned, but the domain's page does not list what its text already says.
- Where the other plans were not read, nothing is compared.

## Out of scope

- Whether two different texts mean the same.
- Requests to found a domain: their items are decided by the team, all at once.

## What came out differently

- An item that the domain says already counts no more, also without a log: in a repository that is a plan that is built and not marked yet.
- *Adopt from a blueprint…* shows the other text too, as *Decide…* does.
