---
kalka_parent: kalka.language
repo: golbinski/kalka
base_sha: fd7b203d6abfcd81dea8dd7094189a4edaf74f6a
kalka_implemented: 2027-01-01T12:04:51Z
---

# The context has the prose of the domains

## Context

A domain says much outside its typed blocks: which reply belongs to which fault, in which order checks are made, what a file looks like byte by byte. `kalka context` prints the invariants and the terms, and says that nothing is missing. An agent that has only the context guesses what a table would have told it, and cannot ask for what it has never heard of.

## Goals

```goals
goal G1: An agent that reads the context of a plan has read what the plan's domains say, tables and examples included

goal G2: What is not printed is named, with its size, its headings and the way to read it

goal G3: The short parts of the context stay where an agent finds them first
```

## What it brings to the domain

```invariants
for kalka.language
invariant prose-is-not-cut: The prose of a domain is given to an agent whole, or named with its size and its headings, and never cut or chosen by what it means
  why half a table misleads more than none, and kalka cannot judge which paragraph matters
```

## Trace

```trace
lane business

step B1: An agent asks for the context of a plan
  next B2
step B2: It reads what binds the plan, and what the context does not have
  realizes G3
  realizes G2
  next B3: there is room for its prose
  next B4: a domain is too large
step B3: It reads the prose of the domains, the nearest to the plan first
  realizes G1
step B4: It asks for the prose of that one domain
  realizes G2
  next B3

lane code

step C1: Take a domain's text, without its title, typed blocks, review log and links to the web
  realizes B3
  ref gh:internal/blueprint/document.go#L400-L420
  change new
  guards kalka.language#prose-is-not-coverage
  next C2
step C2: Put the domains in order, the named ones first, then those above, each once
  realizes B1
  realizes B3
  ref gh:internal/check/tree.go#L255-L295
  change new
  guards kalka.language#same-answer
  next C3
step C3: Print whole domains while they fit into 4,000 words, and name the others with their headings
  realizes B3
  realizes B4
  change new
  guards prose-is-not-cut
  next C4
step C4: Find the terms the printed prose uses too
  realizes B3
  ref gh:internal/check/context.go#L853-L932
  change modified
  next C5
step C5: Say in the gaps how much prose there is, what is not printed, and where the parent plan's is
  realizes B2
  ref gh:internal/check/context.go#L1010-L1018
  change modified
  guards kalka.language#not-read-is-said
  why it stands first in the output, and is known last
  next C6
step C6: Print the prose of one domain, whatever its size
  realizes B4
  ref gh:internal/cli/context.go#L24-L62
  change new
  guards prose-is-not-cut
```

## Cases

- Two paths share a root: its prose stands once, after every domain below it.
- A domain that is larger than the limit by itself is named, and the next one is tried.
- A domain that is not held is under *Not here*, as before.
- Two paths hold a domain at two versions: the newer one is read, as for its rules.
- A typed block that kalka does not read, because the document has a newer format, is code like any other and stays.

## Out of scope

- The prose of the plan above. It belongs to another piece of work, and the context says where it is.
- Choosing paragraphs by relevance.

## What came out differently

- An ancestor that two named domains share at different distances stands after everything below it, so that the order always goes from the plan to the root.
- An image on the web is its description alone, as a link is its text. The line that gives such a link its address goes too.
