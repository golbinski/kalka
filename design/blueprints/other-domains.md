---
kalka_parent: kalka.language
repo: golbinski/kalka
base_sha: 8669d6e35f1a8cdeb592fd06e1d247abd4c82918
kalka_implemented: 2027-01-01T12:17:05Z
---

# A plan learns which other domains there are

## Context

A plan sees only the domains it names. When it forgets one, nothing says that the domain exists: the context even says that nothing is missing. A check that looks for words of other domains in the plan was measured on the Seastar sample: 7 of 15 plans would get a remark, nearly all of them false, and the case that started this would be missed. So kalka says what there is, and whoever writes the plan decides.

## Goals

```goals
goal G1: Whoever writes a plan, or is given one, sees which domains it does not name, and can read their rules

goal G2: The list stays so short that it costs an agent nothing to read
```

## What it brings to the domain

```invariants
for kalka.language
invariant other-domains-are-named: The context of a plan names the domains here that the plan does not rest on, and never says that the plan needs one
  why a forgotten domain is found by nobody who does not know of it, and kalka cannot know whether the plan could break its rules
```

## Trace

```trace
lane business

step B1: An agent reads the context of a plan, or a person opens the plan
  next B2
step B2: They see the names and titles of the domains that the plan does not name
  realizes G1
  realizes G2
  next B3: the plan could break the rules of one
step B3: They read its rules, and name it in the plan, or in the plan above

lane code

step C1: List the domains that are held, each with its title
  realizes B1
  ref gh:internal/docfolder/docfolder.go#L393-L428
  change new
  guards kalka.language#same-answer
  next C2
step C2: Leave out those on the domain paths, and put those of the same tree first
  realizes B2
  ref gh:internal/check/tree.go#L255-L295
  change new
  next C3
step C3: Print at most 20 at the end of the gaps, and say where to name one
  realizes B2
  ref gh:internal/check/context.go#L995-L1110
  change modified
  guards other-domains-are-named
  next C4
step C4: Show the same as a closed line beside the plan, and where its parents are written
  realizes B2
  ref gh:web/src/Review.tsx#L716-L730
  change new
  guards other-domains-are-named
```

## Cases

- A plan that names no domain gets the list too.
- In a plan below another, the domains are named in the plan at the top of its tree, and the list says so.
- A plan node above is not held: which domains are named is not known, so there is no list.
- A domain document gets no list.
- A domain of a team that was never released cannot be named, and is not listed.

## Out of scope

- A diagnostic. Nothing new appears in `kalka check`.
- Anything of those domains but the name and the title.

## What came out differently

- The app lists all of them, as its line is closed until somebody opens it.
