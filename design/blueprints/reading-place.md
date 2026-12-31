---
kalka_parent: kalka
kalka_implemented: 2026-12-28T18:54:32Z
repo: golbinski/kalka
base_sha: 8c8f5776b62dadc1bb12d211ffab1a90cb0d68a1
---

# A document opens where it was left

## Context

kalka has no tabs. Whoever compares two plans goes back and forth in the tree, and each time the document began at its top and the trace with no step chosen.

## Goals

```goals
goal G1: A person who comes back to a document goes on reading where they stopped, also after a restart

goal G2: A link that names a section, a comment or a step leads there, whatever was read before
```

## Trace: leaving a document and coming back

```trace
lane business

step B1: A person reads in a document, or chooses a step of its trace, and opens another one
  realizes G1
  next B2: they come back by the tree
  next B4: they come by a link
step B2: They open the first one again, and it stands where they left it
  realizes G1
  next B3
step B3: They go on reading, and nothing moves the text any more
  realizes G1
step B4: They follow a link that names a place in it, and are led there
  realizes G2

lane code

step C1: While they scroll, note the paragraph at the top of the window, or the chosen step
  ref gh:web/src/place.ts#L64-L75
  realizes B1
  why a number of pixels is wrong once the window or the text has changed
  next C2
step C2: Leave the place alone when the address names a target
  ref gh:web/src/place.ts#L86-L87
  realizes B4
  next C3: it names none
step C3: Put the noted paragraph back where it was before the page is painted
  ref gh:web/src/place.ts#L77-L84
  realizes B2
  next C4
step C4: Hold it there while diagrams above it load, until the person does something
  ref gh:web/src/place.ts#L116-L132
  realizes B3
```

## Cases

- The section is gone or has another name: the page opens about as far down as it was.
- The text before it has grown: the paragraph is found in its section, not by a distance from the top.
- The document was left at its top: nothing is kept, and it opens at its top.
- An old version of a domain document has a place of its own, and so has a file of the same path in another project folder.
- The chosen step is no longer in the trace: the trace opens with none.
- The latest 200 documents are kept, in the page's storage on this computer.
- How a trace or a graph was moved and zoomed is not kept: a step that is chosen is brought into sight.

## Tests

- `web/src/place.test.tsx`: the place is noted, found again after the text changed, and given up for a target in the address; a trace opens with its step.
