# kalka trace blocks

This is the definition of the trace block, whose purpose the [specification](../specification.md) gives in section 6.10. [core-model.md](core-model.md) says the same in formulas; where the two differ, this document is right. It is written in the kalka language, whose lexis is shared by every typed block and defined in [`language.md`](language.md); this document defines what is particular to traces. Every block fenced as `trace` in this document is a valid instance, and the divergences listed under each example are the ones kalka computes; a test (`TestTraceSpecExamples`) keeps both true.

## 1. Purpose and scope

A trace block describes one process at one or more levels of abstraction (for example business steps and the code that carries them out) and links the levels. kalka computes from it where the levels stop lining up, so that a reviewer can check each claim quickly. A trace of one lane tells the process once: it has nothing to compare, so none of the classes that compare lanes (5.2), and its steps may still realize goals, guard invariants and name conditions.

- Traces are written by agents and read by people. kalka renders them and never edits them.
- A trace block is part of a blueprint's Markdown body. It is owned by the document owner and replicated with the file.
- The more abstract lane is not a list of requirements. It describes the same pipeline as the lanes below it, with less detail.
- A trace shows that a mapping was claimed and that referenced code exists. It does not prove the mapping is right.

This document defines the syntax, the meaning of each construct, validation, the divergence classes, versioning and limits. It does not define the picture kalka draws, the plugin protocol that resolves `ref`, or review-log entries, except where they depend on the language.

Words used throughout:

| Word | Meaning |
|---|---|
| lane | One level of abstraction. Lanes are ordered, most abstract first. |
| step, node | One step in one lane. "Node" is used where the graph is meant. |
| flow | The `next` and `back` edges between nodes of one lane. |
| condition | A named fact that a step needs (`requires`), makes true (`ensures`) or makes untrue (`ends`). |
| start, end, route | A node with no incoming `next` edge; one with no outgoing `next` edge; a path of `next` and `back` edges. A route may go round a loop, and a `back` edge may return to a start. |
| realization link | A `realizes` entry: a node implements a node in a more abstract lane. |
| live node | A node whose `change` is not `removed`. |
| above, below | Lane A is above lane B when A is opened earlier in the block (A is more abstract). |

## 2. Syntax

### 2.1 The fence

A trace block is a Markdown fenced code block whose info string is `trace`, and nothing else: the fence follows the rules every typed block shares (language.md, section 2), and a word after `trace` is warning `word-after-kind` (SYNTAX05), whose fix removes it.

### 2.2 The content

```ebnf
block      = lane-group , { lane-group } ;
lane-group = { blank } , "lane " , lane-name , nl , { blank | step } ;
step       = "step " , id , ": " , text , nl , { attribute } ;
attribute  = "  " , keyword , " " , value , nl ;
lane-name  = text ;                                       (* at most 40 characters *)
id         = letter , { letter | digit | "-" | "_" } ;    (* at most 32 characters *)
edge       = id , [ ": " , label ] ;                       (* next and back *)
inv-ref    = id | "parent#" , id | domain , "#" , id ;   (* guards *)
cond       = id , [ ": " , text ] ;                        (* requires, ensures, ends *)
change     = "new" | "modified" | "removed" ;
```

A `lane` line in column 0 opens a lane; the steps under it, until the next `lane` line, belong to it. A `step` line in column 0 is one step; its attributes are indented by exactly two spaces below it. One line holds one value: a list is the keyword repeated.

| Keyword | Level | How many | Value | Meaning in brief |
|---|---|---|---|---|
| `lane` | section | 1 to 5, distinct | a name | Opens a level; lanes come most abstract first. |
| `step` | item | 1 to 40 | `<id>: <text>` | One step of the current lane. |
| `next` | attribute | any | `edge` | A step of the same lane that follows this one. |
| `back` | attribute | any | `edge` | A step of the same lane the flow returns to (a loop or retry). |
| `realizes` | attribute | any | `id` | A step in a lane above that this step implements; on a step of the first lane, a goal it reaches (specification 6.18). |
| `ref` | attribute | one | `scheme:payload` | Link to the code or other source, resolved by a plugin. |
| `why` | attribute | one | text | Why the step exists or differs from the lanes above. |
| `change` | attribute | one | `change` | What the plan does to this step. Absent means unchanged. |
| `guards` | attribute | any | `inv-ref` | An invariant the step keeps true. |
| `requires` | attribute | any | `cond` | A condition that must hold before the step runs. |
| `ensures` | attribute | any | `cond` | A condition that holds once the step is done. |
| `ends` | attribute | any | `cond` | A condition that no longer holds once the step is done. |
| `changes` | attribute | any | a glossary term | Something the step modifies. |

A branch is several `next` lines, each with a label after `: ` saying when the edge is taken:

```text
step C2: Check the file size
  next C3: file is small
  next C4: file is large
```

The order of lanes, steps and repeated attributes is significant and must be kept by a parser: it decides ties in layout and the order of reports.

## 3. Semantics

**Lanes.** The `lane` lines list the levels from most to least abstract. kalka attaches no meaning to the names. The last lane is the one whose nodes are expected to carry a `ref`.

**Steps.** A step is one node in one lane. Its text says what happens, not how well or why. Steps are listed under their lane, in flow order where there is one.

**`next`.** `next` on node A naming node B says B follows A in the same lane. The `next` edges of a lane must not form a cycle, and a node may not name itself. A node with several `next` edges is a point where the flow divides; the labels say when each edge is taken. The language does not distinguish "one of these" from "all of these, in parallel": the label must say it (section 6.2 reserves keywords for a later distinction). The edges show order, not time: whether anything waits for a step, or it runs in the background or at night, is said in the step's text or in the prose. A node with no incoming `next` edge is a start of its lane's flow and a node with no outgoing `next` is an end; a lane may have several of each.

**Order.** In one lane, A *precedes* B (written A ≺ B) when a path of one or more `next` edges leads from A to B. Because `next` has no cycles, ≺ is a strict partial order. Two nodes of a lane that neither precede nor follow each other are *unordered* (for example the two arms of a branch).

**`back`.** `back` on node A naming node B says that after A the flow may return to B and repeat from there. B must be A itself (A repeats) or a node that precedes A. `back` edges are drawn and may carry a label ("up to 3 times", "while pages remain"), and they take no part in ≺. Every edge that would close a cycle is therefore written under `back`, and every other edge can be written under `next`.

**`realizes`.** `realizes` on node N naming node M says N implements M, or part of M. M must be in a lane above N's, at any distance. A node may realize several nodes, and several nodes may realize one. N *realizes M through others* when a chain of realization links leads from N to M over live nodes; R⁺(N) is the set of all nodes N reaches that way, direct links included.

**`ref`.** A reference target of the form `scheme:payload` with no white space, where `scheme` matches `[a-z][a-z0-9+.-]*`. It is the bare target, not a Markdown link. Plugins resolve it as described for references in the main specification; each reader resolves with their own plugins and credentials, and nothing resolved is stored in the file. A `ref` is allowed in any lane. For `gh:` the frontmatter names the repository, `repo`, and the commit the plan was written against, `base_sha` ([documents.md](documents.md#references-into-code)).

**`why`.** The reason the step exists, or differs from the lanes above. It is shown with the node and in the divergence list. It is expected on every node that realizes nothing (`step-without-why`, MODEL38).

**`change`.** Says what the plan does to the step, relative to the code the blueprint was written against:

| Value | Meaning | `ref` points at |
|---|---|---|
| absent | The step exists and the plan leaves it alone. | the existing code |
| `new` | The step does not exist yet; the plan adds it. | nothing, or the place it will go |
| `modified` | The step exists and the plan changes it. `why` or the prose says how. | the existing code |
| `removed` | The step exists and the plan deletes it. | the existing code |

`change` may be used in any lane (a new business step is a new requirement). A trace with no `change` describes one state, usually the code as built. A trace with `change` lines describes the state **after** the plan, with removed steps kept visible:

- A removed node stays in the flow where it was. Order passes through it: if A → R → B and R is removed, A still precedes B.
- Removed nodes take no part in divergences (section 5). They are neither reported nor counted as realizing or being realized.
- A new node is not expected to have a `ref` (section 5.3).

Edges cannot be marked. An edge is taken to exist after the plan when both its ends are live.

**`guards`.** Names an invariant (main specification 6.15) the step keeps true: an id of an invariant of the same document, `parent#<id>` for one the document inherits from its parent plan node, or `<domain>#<id>` for an invariant of a domain node on the document's domain path. A reference that does not resolve is reported by the invariant rules (`unknown-invariant`, MODEL06), not by the trace: it never makes the block invalid. `guards` takes no part in divergences; it decides which invariants count as guarded (`invariant-unguarded`, MODEL37).

**`realizes` a goal.** A step of the first lane may name a goal with `realizes`: a goal of the same document by its id, or one of a plan node above as `parent#<id>`. It says the goal is reached at that step, and it claims the goal (main specification 6.18). A name that is no such goal is `unknown-goal` (MODEL05); from a step of a lower lane, a goal is `realizes-not-above` (MODEL32), since a lower lane realizes the lane above it. A goal named this way takes no part in divergences; it closes the chain from a goal through the steps to the code.

**Conditions.** `requires`, `ensures` and `ends` name *conditions*: short facts, local to the block, that connect one step to the next. A condition's text says what holds. It is written once, after `: `, on any line that names the condition; every other line gives the name alone. If two lines give a text, the first in block order counts and the second is ignored (`condition-text-repeated`, MODEL28). A condition with no text anywhere is allowed (note `condition-without-text`, MODEL29). A condition may be named in any lane, and the same name in two lanes is the same fact, said at each lane's level: that is how a lane is checked against the one above it (section 5.5). kalka never reads the text; two conditions are the same only when they have the same name.

Invariants are the properties that *always* hold: every step keeps them, and a step that changes what they talk about guards them. Goals are the properties that hold *eventually*: some step reaches them. Conditions are the local facts between steps that connect the two.

**Flow of conditions.** Conditions flow along the routes of one lane, so along `back` edges too, unlike ≺: what holds the first time round a loop may be gone the second time. For every node S of a lane:

```text
preds(S) = every P with P --next--> S or P --back--> S

IN[S]  = assumed(lane of S) ∩ OUT[P] for every P in preds(S)     S is a start
       = intersection of OUT[P] for every P in preds(S)          otherwise
OUT[S] = (IN[S] - ends(S)) + ensures(S)                          S is live
       = IN[S]                                                   S is removed
```

With loops, several sets can satisfy these lines, and the greatest are meant. Begin with IN[S] = assumed(lane) for a start and all conditions of the block for every other node, and compute again until nothing changes. The sets only shrink, so this ends. Beginning with empty sets is wrong: a condition that holds all the way round a loop would be missing.

So a condition is in IN[S] exactly when on every route from a start to S it is made true, by a live step that ensures it or because the lane assumes it, and no live step after that ends it, however often the route goes round a loop. A step's own `ensures` never meets its own `requires` (`condition-required-and-ensured`, MODEL30). A step may require a condition and end it, as one that uses up what an earlier step prepared; one that ends and ensures the same condition leaves it true (`condition-ended-and-ensured`, MODEL31). Only what a step says counts: kalka does not guess that a condition ends.

**Assumptions.** assumed(L) is the set of conditions that some live step of lane L requires and no live step of L ensures: what the lane takes from outside. It holds where the lane starts, until a step ends it. An assumption is not a divergence. It is shown with the trace, per lane, under "Assumes", and in `kalka context`.

**`changes`.** Names a term of the glossary on the document's knowledge path, by the term, a form or an alias (language.md, 7.4), qualified as `<domain>#<term>` where two domains define the word. A value that names no term is warning `changes-unknown-term` (MODEL08). `changes` says which things a step modifies; `change` says what the plan does to the step.

**Identity.** A node id or a condition's name names the item for comments: a review-log entry is anchored to `§<slug>#<id>`, where `<slug>` is the slug of the nearest heading above the block. Step ids and conditions share the document's one set of names with goals, invariants, terms and the steps and conditions of other blocks (`name-used-twice`, MODEL01, language.md section 6). An id is a name: a comment stays with it, and section 9 says how to keep names stable.

## 4. Validation

A validator returns **errors** and **warnings**, each with an identifier, a line in the file, and the node id where one applies.

- A block with one or more errors is not a trace: kalka shows its source as code with the errors beside it, and computes no divergences. The rule for making something an error is that the graph cannot be built without guessing, or that the divergences could not be computed as defined.
- A block with only warnings is a trace: it is drawn, its divergences are computed, and the warnings are shown with it. **Notes** are listed apart: facts worth a look, not mistakes.
- None of them ever blocks a sync, a release, or any other operation. `kalka check` reports both as diagnostics (main specification 6.17): an error makes it exit 1, a warning 2, a note 0.

Validation runs in the stages below. A stage runs only if the stages before it found no error; within a stage, all errors are collected.

### 4.1 Errors

The lexical errors every typed block shares (tabs, capitals, a colon after a keyword, indentation, an incomplete header line, an empty value, a keyword on the wrong level, a reference with spaces, drift into Gherkin or YAML, comments, a keyword written twice, a word that is not allowed, a bad id, an empty block) are defined in language.md, section 8. A block with one of them is not a trace. The errors particular to traces:

| Rule | Id | Stage | Condition |
|---|---|---|---|
| `too-many-lanes` | SYNTAX28 | 2 | More than 5 lanes. |
| `lane-name-invalid` | SYNTAX24 | 2 | A lane name is longer than 40 characters, or a lane is opened twice. |
| `no-steps` | SYNTAX22 | 2 | The block has no steps. |
| `too-many-steps` | SYNTAX30 | 2 | More than 40 steps. |
| `step-before-lane` | SYNTAX21 | 2 | A step comes before any `lane` line. |
| `name-used-twice` | MODEL01 | 3 | Two steps have the same id. |
| `unknown-step` | MODEL04 | 4 | `next`, `back` or `realizes` names an id that is not a step of the block, nor, for `realizes`, a goal. |
| `edge-across-lanes` | MODEL21 | 4 | `next` or `back` names a step in another lane. |
| `next-to-itself` | MODEL22 | 4 | `next` names the step itself. |
| `realizes-not-above` | MODEL32 | 4 | `realizes` names a step that is not in a lane above, or a step below the first lane names a goal. |
| `next-cycle` | MODEL23 | 5 | The `next` edges form a cycle. The message names the steps on it. |
| `back-goes-forward` | MODEL24 | 5 | `back` names a step that is neither the step itself nor one that precedes it. |

Stage 1 is the lexis of language.md.

### 4.2 Warnings

The shared lexical warnings, `word-after-kind` (SYNTAX05) and `unknown-keyword` (SYNTAX07), are in language.md. The warnings particular to traces:

| Rule | Id | Condition |
|---|---|---|
| `lane-empty` | SYNTAX23 | A lane has no steps. |
| `lane-disconnected` | MODEL25 | The steps of a lane fall into two or more groups that no `next` or `back` edge joins. Usually a forgotten `next`. A removed step joins the steps around it; a group of removed steps only does not count. |
| `many-steps` | SYNTAX29 | More than 20 steps. |
| `names-differ-in-case` | MODEL02 | Two ids of the document differ only in letter case: of steps and conditions, in this block or another, goals or invariants. |
| `text-too-long` | SYNTAX32 | A step's or a condition's text longer than 100 characters, `why` longer than 300, or a label longer than 40. |
| `step-without-why` | MODEL38 | A live step outside the first lane realizes no live step and has no `why`. |
| `reference-repeated` | MODEL12 | An id, condition or term is named twice by one keyword of a step. Duplicates count once. |
| `next-unlabelled` | MODEL26 | A step has several `next` edges and only some have a label. |
| `realizes-redundant` | MODEL34 | A step realizes M directly and also through another step it realizes. The direct link is redundant. Steps with `change removed` do not count. |
| `ref-invalid` | SYNTAX18 | `ref` is not of the form `scheme:payload`. |
| `back-unlabelled` | MODEL27 | A `back` edge has no label: nothing says when the flow stops returning. |
| `condition-text-repeated` | MODEL28 | A condition is given a text twice. The second is ignored. |
| `condition-required-and-ensured` | MODEL30 | A step both requires and ensures one condition. Usually a typo; if the step keeps it true, `why` says so. |
| `condition-ended-and-ensured` | MODEL31 | A step both ends and ensures one condition. It counts as true after the step. |

Warnings that need the rest of the document, raised by the document validator, not the block validator:

| Rule | Id | Condition |
|---|---|---|
| `trace-without-heading` | SYNTAX20 | The block has no heading above it, so its steps cannot be commented on. |
| `changes-unknown-term` | MODEL08 | A `changes` value names no term of the glossary on the knowledge path. Not run when a document on that path is not here. |

Notes:

| Rule | Id | Condition |
|---|---|---|
| `condition-without-text` | MODEL29 | A condition has no text anywhere in the block. |

### 4.3 Messages

A message names the node and the offending value and says what to write instead, because the usual reader of a message is the agent that wrote the block. Examples:

```text
plan.md:31: error: next-cycle (MODEL23): trace 1 (Plan), step C4: next edges form a cycle through C1, C2, C3, C4; write the edge that returns as back
plan.md:12: error: back-goes-forward (MODEL24): trace 1 (Plan), step C2: back names C5, which does not come before C2; a forward edge is a next
plan.md:9: error: colon-after-keyword (SYNTAX09): trace 1 (Plan), step B1: no colon after the keyword next: write "  next B2"
```

## 5. Divergences

Divergences are computed from a valid block. An author cannot declare or suppress one. A reader lists every one as a finding but *expanded*: a lower lane has more detail, which is what it is for. `kalka check` prints an *expanded* record only with `--verbose`, the app says it only on the selected step, and the graph does not count it; `--json` has it like any other. Each divergence is a record:

| Field | Meaning |
|---|---|
| `class` | One of the names below. |
| `node` | The node the divergence is reported on. |
| `nodes` | The other nodes involved, in the order the class defines. |
| `lane` | For classes that compare two lanes, the other lane. |
| `names` | For *unestablished*, *dropped* and *unguarded-change* (5.5), what the record is about: conditions, or an invariant and the terms changed. |
| `statement` | For *unguarded-change*, what the invariant says. |
| `route` | For *unestablished* and *partly-reached*, one route on which it happens (5.5): a list of `step`, each but the first with `by`, the keyword of the edge that leads to it, `next` or `back`. |
| `detail` | The same in words, or a reader-dependent class's reason. |

### 5.1 Definitions used

- Only live nodes are considered. A removed node appears in no divergence (but for the end of a route, 5.5), in no set below, and satisfies no "there is a node" condition. It still carries order (section 3).
- up(N, U): the live nodes of lane U that N names in `realizes`, in the order written, duplicates dropped.
- real(M, L): the live nodes of lane L that name M in `realizes`, in block order.
- R⁺(N): the live nodes reachable from N over realization links through live nodes.
- ≺: the order of section 3, built from all `next` edges including those through removed nodes.

### 5.2 Graph classes

These depend only on the block, so every reader computes the same list.

**implementation-only.** A live node N outside the first lane with no live node in `realizes`. Record: `node` = N.

**unrealized.** A live node M outside the last lane with real(M, L) empty for every lane L below. Record: `node` = M.

**merged.** For a live node N and a lane U above it: up(N, U) has two or more nodes. One record per (N, U): `node` = N, `nodes` = up(N, U), `lane` = U. Realizing one node in each of two lanes is not merged.

**expanded.** For a live node M and a lane L below it: real(M, L) has two or more nodes. One record per (M, L): `node` = M, `nodes` = real(M, L), `lane` = L.

**scattered.** For a live node M and a lane L below it with R = real(M, L) of two or more nodes: there is a live node X in lane L that is not in R, realizes at least one live node, and lies between two nodes of R, that is R1 ≺ X and X ≺ R2 for some R1, R2 in R. One record per (M, L): `node` = M, `nodes` = R followed by the first such X in block order, `lane` = L.

It follows that realizers on two arms of a branch are not scattered (no path joins them), and that a node that realizes nothing does not scatter the nodes around it (it is already reported as implementation-only).

**reordered.** Take a lane L and two live nodes A, B of one lane above L with A ≺ B. The pair is *inverted in L* when

1. some RB in real(B, L) and RA in real(A, L), RA ≠ RB, have RB ≺ RA, and
2. no RA in real(A, L) and RB in real(B, L), RA ≠ RB, have RA ≺ RB.

An inverted pair (A, B) is reported unless a live node C of the same lane with A ≺ C ≺ B makes (A, C) or (C, B) inverted in L too. One record per reported pair and lane: `node` = A, `nodes` = [B, RB, RA] with the first witnessing pair in block order of RB, then RA, `lane` = L.

Condition 2 means realizers that interleave (A1 ≺ B1 ≺ A2) are not reordered; they are scattered. The exception for C keeps the list short: a chain of four steps realized in reverse gives three records, not six, and one step moved to the front gives one.

**skipped.** For a live node M in lane U and a lane K strictly between U and the last lane: let J be the live nodes N below K that name M in `realizes` and for which no live node S of lane K has S in R⁺(N) and M in R⁺(S). If J is not empty, one record per (M, K): `node` = M, `nodes` = J in block order, `lane` = K. In words: something below realizes M directly, and lane K has no step that stands between them.

**Order of the list.** Together with the classes of 5.5, as given there.

### 5.3 Reader-dependent classes

These depend on the reader's plugins and may differ between two people looking at the same file. They are listed last, after the classes of 5.2 and 5.5.

**unresolved.** A live node whose `change` is not `new`, and either (a) it is in the last lane of a trace with two or more lanes and has no `ref`, or (b) it has a `ref`, in any lane, that no plugin resolves or that fails to resolve. Record: `node`, with the reason as detail.

**stale.** A live node whose `ref` resolved with a warning from the plugin (for example: the lines changed since the commit the blueprint names). Record: `node`, with the warning as detail.

### 5.4 Reference algorithm

```text
live  = nodes with change != removed
P[a]  = { b : a path of >= 1 next edges leads from a to b }      (all nodes)
RT[n] = live nodes reachable from live n over realizes, through live nodes only

for n in live, lane(n) > first, no live node in n.realizes:      implementation-only(n)
for m in live, lane(m) < last, real(m, L) empty for all L:       unrealized(m)
for n in live, U above lane(n), |up(n, U)| >= 2:                 merged(n, up(n, U), U)
for m in live, L below lane(m), |real(m, L)| >= 2:               expanded(m, real(m, L), L)
for m in live, L below lane(m), R = real(m, L), |R| >= 2:
    x = first live x in L, x not in R, x realizes a live node,
        with x in P[r1] and r2 in P[x] for some r1, r2 in R
    if x exists:                                                 scattered(m, R + [x], L)
for L in lanes after the first:
    inv = {}
    for a, b in live, same lane above L, b in P[a]:
        w    = first (rb, ra), rb in real(b, L), ra in real(a, L), ra != rb, ra in P[rb]
        fwd  = any  (ra, rb), ra in real(a, L), rb in real(b, L), ra != rb, rb in P[ra]
        if w exists and not fwd: inv[a, b] = w
    for (a, b), (rb, ra) in inv:
        if no live c in lane(a) with c in P[a], b in P[c], and ((a, c) in inv or (c, b) in inv):
                                                                 reordered(a, [b, rb, ra], L)
for m in live, K strictly between lane(m) and the last lane:
    J = [ n in live below K : m in n.realizes
          and no live s in K with s in RT[n] and m in RT[s] ]
    if J not empty:                                              skipped(m, J, K)
```

With at most 40 nodes every step is small; no optimisation is needed. The records are found by class and listed by step: section 5.5 gives the order.

The contract classes, after these:

```text
assumed[L] = requires of live nodes of L - ensures of live nodes of L
IN[s] = assumed[lane(s)] if s is a start, else all conditions of the block
repeat until no IN changes:
    for s in every lane:
        OUT[s] = (IN[s] - ends(s)) + ensures(s) if s in live, else IN[s]
        IN[s]  = IN[s] ∩ OUT[p] for every p with p --next--> s or p --back--> s

for s in live, c in requires(s), c not in IN[s]:
    N = the starts, if c is not in assumed[lane(s)], and the live nodes before s that end c,
        with a route to s that passes no live node ensuring c before s;
        s is before itself only where a loop leads from s to s
                                                                 unestablished(s, N, c, first route to (s, false))
for m in live, L below lane(m), R = real(m, L) not empty:
    miss = ensures(m) - union of ensures(r) for r in R
    if miss not empty:                                           dropped(m, R, L, miss)
for s in live, i in the invariants s could name in guards, i not in guards(s):
    T = terms in changes(s) that the statement of i mentions
    if T not empty:                                              unguarded-change(s, i, T)
if a live node of the first lane names a goal in realizes:
    for e in the ends of the first lane with a route from a start to e
             that passes no live node naming a goal:             partly-reached(e, first such route to e)

sort all records, keeping the order of equals, by:
    position of node, class, position of lane

first route, over pairs (step, does c hold on arrival):
    begin at (s, c in assumed[lane(s)]) for every start s of the lane
    from (s, holds) go to (t, c in OUT of s) for every t in next(s) and back(s)
    take the least by: back edges, steps, block positions of the steps from the first on
for partly-reached, over steps, never entering a live node that names a goal
```

### 5.5 Contract classes

These say whether what a step promises is carried through the flow and down to the code. The first three arise only from `requires`, `ensures`, `ends` and `changes`; **partly-reached** reads the flow and the goals, so any trace can have it. Three of them depend only on the block. **unguarded-change** also reads the glossary and the invariants of the knowledge path, at the versions pinned: every reader who holds those documents computes the same list, and one who does not has no such record and a diagnostic saying what is missing (`domain-not-here`, DOC24; `parent-not-found`, DOC17; or `plans-not-here`, DOC23).

**unestablished.** A live step S requires a condition C that is not in IN[S]: on some route to S nothing establishes C, or a step ends it. One record per (S, C): `node` = S, `names` = [C], `nodes` = the steps from which some route reaches S without passing, before S, a live step that ensures C: the starts, unless the lane assumes C, and the live steps before S that end C, together in block order. S itself is one of them when it ends C and a loop leads from it back to it: the next time round, C is gone.

**dropped.** A live node M and a lane L below it with real(M, L) not empty, where some condition M ensures is ensured by no node of real(M, L). One record per (M, L): `node` = M, `nodes` = real(M, L), `lane` = L, `names` = the missing conditions in the order M names them. Every link is there, and part of what M promises is not provided. Several realizers may each provide part. Only direct realizers count: with three lanes, code is checked against service and service against business, which chains. A link that skips a lane is a direct link too, so it is checked by the same rule, beside the record **skipped** gives.

**unguarded-change.** A live step S that `changes` a term which the statement of an invariant I mentions, by its name or a form, and that does not name I in `guards`. I is any invariant `guards` could name: the document's own, `parent#<id>`, and `<domain>#<id>` on its domain path. An item of a `for` block counts with the text the plan gives it, in place of the text the node has, and an invariant the plan or a plan node above `retires` does not count. One record per (S, I): `node` = S, `names` = [I, then the terms]. For one S, the document's own invariants come first, then those of the plan nodes above, nearest first, then those of the domain nodes, root first.

**partly-reached.** A route of the first lane, from a start to an end, that passes no live step that names a goal in `realizes`. Where no live step of the first lane names a goal, there is no record. Routes through removed nodes count; a removed node reaches nothing. A route may go round a loop, and so come to an end by a way that no `next` edges alone make. One record per end such a route comes to: `node` = that end, with no `nodes` and no `names`; an end is any step with no `next`, a removed one included, so this record alone may be on a removed node. It is a question for the reviewer, not a fault: a branch such as "nobody is waiting" may rightly end without a goal. Which goal a route reaches makes no difference, so goals that are the arms of a branch make no record; `kalka what-if` asks about each.

**The route.** Each record of *unestablished* and *partly-reached* carries one route of the lane, an example of the problem and not a list of all routes. It begins at a start and follows `next` and `back` edges.

- For *unestablished*, C does not hold when the route reaches S. At a start, C holds if the lane assumes it. After a live step, C holds if the step ensures it, or if it held before and the step does not end it. A removed step changes nothing. The route stops where it reaches S without C; it may pass S earlier, with C, and where S is a start it may be S alone.
- For *partly-reached*, the route passes no live step that names a goal and stops at `node`, a step with no `next`.

Of the routes that do, the record has the one with the fewest `back` edges; of these, the one with the fewest steps; of these, at the first step where two differ, the one whose step comes first in the block. Every reader gets the same one.

In words a route is written `H1 → H2 → H3 → back H2`, with the keyword before a step that a `back` edge leads to: `unestablished held: not true on H1 → H2 → H3 → back H2`, `partly-reached: B1 → B3 ends without a goal`. Where the route is S alone: `unestablished held: not true at C1`.

**Order of the list.** The classes of 5.2 and of this section are one list, in the order a reader follows the process: by the block position of `node`; then by class, those of 5.2 first, in the order the sections define them; then by the position of `lane` in `lanes`; then in the order the step names the conditions, and for *unguarded-change* in the order of the invariants above. The classes of 5.3 come last, since they depend on the reader's plugins.

## 6. Extension and versioning

### 6.1 Unknown keywords

- A keyword starting with `x-` belongs to the author or their tools. A reader ignores it without a warning. The language will never define a keyword starting with `x-`.
- Any other unknown keyword is ignored with warning `unknown-keyword` (SYNTAX07). It never makes a block invalid.
- kalka never rewrites a block, so unknown keywords stay in the file.

### 6.2 Reserved names

These keywords are reserved for later versions and must not be given another meaning by tools. Today they are unknown keywords (`unknown-keyword`, SYNTAX07).

| Name | Level | Kept for |
|---|---|---|
| `title`, `link` | section | A block title; links between blocks. |
| `kind` | attribute | Kinds of step, such as decision, event, end. |
| `split`, `join` | attribute | Telling parallel flow from a choice. |
| `detail` | attribute | A link to a block that expands this step. |
| `data` | attribute | What a step passes to the next. |
| `partial` | attribute | Saying a realization link covers part of its target. Conditions already say which part, in a way kalka can check (5.5): write what the target promises under its `ensures`, and what each realizer provides under its own. |
| `group` | attribute | Grouping steps inside a lane. |

### 6.3 Versions

- A trace has no version of its own. The document's format (`kalka_format`, language.md) covers every typed block; a reader that does not know the format shows the blocks as code (`format-unknown`, DOC04) and does not guess.
- The language grows by adding: a later kalka may add optional keywords, only where a reader that ignores the keyword still reads a correct, less detailed trace and computes the same graph divergences for it. Such a keyword shows as `unknown-keyword` (SYNTAX07) on an older reader.
- A later kalka may add warnings. It may not add errors that reject blocks valid under this document, nor change the definitions of section 5.2, without raising the format.
- Tools that read divergence lists must accept class names they do not know.
- Validity and divergences are computed on each reader's machine and stored nowhere, so two peers on different kalka versions may see different warnings for the same block. This is the same situation as unresolved and stale.

### 6.4 Left out of conditions

- **Requiring that a condition does not hold.** `requires` names what must be true. Where the opposite matters, name it as a fact of its own: `ends held` and `ensures hold-expired` on the same step.
- **Checking a lower lane's `ends`.** What a step `ensures` is a promise its realizers must keep (*dropped*). What it `ends` is not: each lane says for itself where a condition stops, and is checked along its own flow.
- **`ends` guessed from the flow.** kalka never concludes that a condition stopped holding. A plan that forgets the `ends` line is read as if the condition still held.
- **Conditions shared between blocks,** or named by goals and invariants. A block is self-contained (section 7). This is a candidate for the language's next format.

## 7. Limits

| Limit | Value | Past the limit |
|---|---|---|
| Lanes per block | 1 to 5 | `too-many-lanes` |
| Steps per block | 1 to 40 | `no-steps`, `too-many-steps` |
| Steps per block, advised | 20 | `many-steps` |
| Id length | 32 characters | `name-invalid` |
| Lane name length | 40 characters | `lane-name-invalid` |
| Step text length, advised | 100 characters | `text-too-long` |
| `why` length, advised | 300 characters | `text-too-long` |
| Label length, advised | 40 characters | `text-too-long` |
| Condition name length | 32 characters | `name-invalid` |
| Condition text length, advised | 100 characters | `text-too-long` |

A block is self-contained: no construct names a step or a condition of another block. A process too large for one block is split under several headings, one block each (section 9).

## 8. Examples

Each example lists the graph divergences a validator must report, in the notation `class:node[nodes]@lane`. Unresolved and stale are left out because they depend on the reader; on a machine with no plugin, every live step with a `ref`, and every live last-lane step without one, is also unresolved unless it is `new`.

### 8.1 Minimal: two lanes

```trace
lane business

step B1: A member returns a book
  next B2
step B2: The next member waiting for it is told

lane code

step C1: Close the loan and free the copy
  next C2
  realizes B1
  ref gh:src/loans/return.py#L18-L52
step C2: Email the first open reservation
  realizes B2
  ref gh:src/reservations/notify.py#L9-L40
```

Divergences: none.

### 8.2 Three lanes

`C5` realizes the business step `P3` directly; the service lane says nothing about returns.

```trace
lane business

step P1: The courier attempts delivery
  next P2
step P2: If nobody is home, try again the next working day
  next P3
step P3: After the third failed attempt, return the parcel to the depot

lane service

step S1: Delivery attempt recorded
  next S2
  realizes P1
step S2: Redelivery scheduled
  realizes P2

lane code

step C1: Scan handler stores the attempt
  next C2
  realizes S1
  ref gh:src/scan/handler.py#L30-L77
step C2: Drop duplicate scans
  next C3
  ref gh:src/scan/dedupe.py#L8-L29
  why the depot's scanner sends each scan twice
step C3: Count attempts on the parcel row
  next C4: first or second failure
  next C5: third failure
  realizes S2
  ref gh:src/redelivery/counter.py#L14-L52
  why joining the attempts table on every scan was too slow
step C4: Schedule the next attempt
  realizes S2
  ref gh:src/redelivery/schedule.py#L20-L64
step C5: Create the return order
  realizes P3
  ref gh:src/returns/create.py#L11-L40
```

Divergences:

- `skipped:P3[C5]@service`
- `expanded:S2[C3,C4]@code`
- `implementation-only:C2`

### 8.3 A branch with an error path

```trace
lane business

step D1: Receive uploaded files
  next D2
step D2: Extract text
  next D3
step D3: Classify the document
  next D4
step D4: Notify the user

lane code

step I1: Upload endpoint handlers
  next I2
  realizes D1
  ref gh:src/upload/handlers.py#L40-L120
step I2: Is the file larger than 20 MB?
  next I3: yes
  next I4: no
  ref gh:src/import/size_guard.py#L12-L48
  why the parser runs out of memory on larger files
step I3: Reject: tell the user the file is too large
  ref gh:src/import/size_guard.py#L50-L61
  why otherwise the user waits for an import that never finishes
step I4: Extract and classify in one pass
  next I5
  realizes D2
  realizes D3
  ref gh:src/import/parse.py#L200-L310
  why avoids parsing each file twice
step I5: Batch notifications, at most one per user per minute
  realizes D4
  ref gh:src/notify/batch.py#L15-L90
```

Divergences:

- `implementation-only:I2`
- `implementation-only:I3`
- `merged:I4[D2,D3]@business`

### 8.4 A loop

The archive returns documents a page at a time. `F3` returns to `F1` under `back`; the forward flow stays `F1 → F2 → F3 → F4`.

```trace
lane business

step A1: Fetch the list of documents from the archive
  next A2
step A2: Import each document
  next A3
step A3: Report how many were imported

lane code

step F1: Request one page of 100 document ids
  next F2
  realizes A1
  ref gh:src/archive/client.py#L22-L60
step F2: Import the documents on the page
  next F3
  realizes A2
  ref gh:src/archive/import_page.py#L10-L88
step F3: Read the cursor for the next page
  next F4
  back F1: while a cursor is returned
  realizes A1
  ref gh:src/archive/client.py#L62-L79
  why the archive refuses requests for more than 100 ids
step F4: Write the totals row
  realizes A3
  ref gh:src/archive/report.py#L5-L31
```

Divergences:

- `expanded:A1[F1,F3]@code`
- `scattered:A1[F1,F3,F2]@code` (fetching the list is interleaved with importing: the business view says "fetch, then import", the code pages)

### 8.5 Reordered

```trace
lane business

step B1: Check the address
  next B2
step B2: Store the parcel

lane code

step C1: Insert the parcel row
  next C2
  realizes B2
  ref gh:src/intake/store.py#L12-L40
step C2: Validate the address in a background job
  realizes B1
  ref gh:src/intake/address_job.py#L8-L55
  why the address service takes up to 3 s
```

Divergences:

- `reordered:B1[B2,C1,C2]@code`

### 8.6 A planned change

The plan adds a reservation check on the server, changes the eligibility check, and deletes two things: the desk app's own warning and the nightly reminder job.

```trace
lane business

step B1: A member asks to borrow a book
  next B2
step B2: Check the member may borrow
  next B3
step B3: Refuse if another member reserved the copy
  next B4
  change new
step B4: Hand over the book and set the due date
  next B5
step B5: Remind the member before the due date

lane code

step C1: POST /loans handler
  next C2
  realizes B1
  ref gh:src/loans/api.py#L20-L58
step C2: Check overdue items and the loan limit
  next C3
  realizes B2
  ref gh:src/loans/rules.py#L10-L47
  why returns a reason code instead of true or false, so the desk can show it
  change modified
step C3: Look up open reservations for the copy
  next C4
  realizes B3
  change new
step C4: Desk app warns about a reservation
  next C5
  ref gh:desk/src/loan_dialog.ts#L88-L120
  why the warning could be dismissed; the server decides now
  change removed
step C5: Create the loan row with the due date
  next C6
  realizes B4
  ref gh:src/loans/store.py#L80-L112
step C6: Nightly job sends reminders 2 days before the due date
  realizes B5
  ref gh:src/jobs/reminders.py#L5-L40
  change removed
```

Divergences:

- `unrealized:B5` (the plan deletes the only step that realizes B5 and adds nothing in its place; the reviewer should ask where reminders go)

`C4` and `C6` are removed, so they are not reported, and `C3` precedes `C5` through `C4`. `C3` is new, so it is not unresolved although it has no `ref`.

### 8.7 Conditions

When a copy comes back, the business promises two things: the loan is closed, and the member at the head of the queue knows a copy waits for them. The code tells the queue head only on one arm of its branch.

```trace
lane business

step B1: A member returns a copy
  ensures returned: the loan is closed
  ensures shelved: the desk knows where the copy goes
  next B2: someone waits for the title
  next B3: nobody waits
step B2: The queue head is told the copy waits for them
  requires returned
  requires queued: the title has an open reservation
  ensures notified: the queue head knows the copy waits
  realizes G1
step B3: The copy goes back on the shelf
  requires returned

lane code

step C1: Record the return
  realizes B1
  ensures returned
  next C2: queue not empty
  next C3: queue empty
step C2: Send the hold email
  realizes B2
  requires returned
  ensures notified
  next C4
step C3: Mark the copy available
  realizes B3
  next C4
step C4: Show the desk who was told
  requires notified
  why the desk answers when the member calls
```

Divergences:

- `dropped:B1[C1]@code` (no code step says where the copy goes: *shelved*)
- `partly-reached:B3` (when nobody waits, the route ends without a goal; here, rightly)
- `implementation-only:C4`
- `unestablished:C4[C1]` (*notified* holds only on the arm through `C2`)

The business lane assumes *queued*: no step of it establishes that the title has a reservation. With `changes loan` on `C1`, and an invariant "A copy is on at most one loan at a time" on the document's knowledge path, `C1` would also be an unguarded-change until it `guards` that invariant.

### 8.8 A condition that ends

A copy waits on the hold shelf for three days. The plan hands it out after that time too.

```trace
lane business

step H1: The copy is put on the hold shelf
  ensures held: the copy waits for the member
  next H2: the member comes in time
  next H3: three days pass
step H2: The copy is lent to the member
  requires held
  ends held
step H3: The hold expires
  ends held
  next H4
step H4: The late member is given the copy
  requires held
```

Divergences:

- `unestablished:H4[H3]` (*held* was true, and `H3` ends it)

`H2` requires *held* and ends it: the copy leaves the shelf. That is no divergence, since nothing after `H2` needs it.

### 8.9 A condition used up in a loop

The desk hands out a copy, and goes on to the next member who waits. The shelf held one copy.

```trace
lane business

step H1: A copy is put on the hold shelf
  ensures held: a copy waits on the shelf
  next H2
step H2: The desk hands the copy to a member
  requires held
  next H3
step H3: The copy leaves the shelf
  ends held
  back H2: another member is waiting
```

Divergences:

- `unestablished:H2[H3]` (*held* is true the first time; `H3` ends it, and the loop returns to `H2` without it)

Either the loop returns to `H1`, where another copy is put on the shelf, or a step in the loop ensures *held* again.

## 9. How to write a good trace (for agents)

The same guidance is in [writing-blueprints.md](writing-blueprints.md), and in short in the agent guide.

### Trace blocks

A trace block shows one process at one or more levels (lanes), most abstract first, and links the levels. kalka draws it and lists where the levels differ. Write one when a plan describes a pipeline or algorithm in words and the reader needs to find it in the code.

*Why agents benefit:* the next agent finds the code for each step of the plan without searching, and the reviewer sees at once which code steps the plan never mentioned.

````markdown
```trace
lane business

step B1: A member returns a book
  next B2
step B2: The next member waiting for it is told

lane code

step C1: Close the loan and free the copy
  next C2
  realizes B1
  ref gh:src/loans/return.py#L18-L52
step C2: Email the first open reservation
  realizes B2
  ref gh:src/reservations/notify.py#L9-L40
```
````

**Format**

- Fence the block as `trace`.
- A `lane <name>` line opens each lane, most abstract first; the steps of a lane follow it, in the order things happen.
- `step <id>: <text>` is one step; its attributes are indented below it: `next`, `back`, `realizes`, `ref`, `guards`, `requires`, `ensures`, `ends`, `changes`, `why`, `change`. Do not invent other keywords; one of your own must start with `x-`.

**Content**

- Each lane describes the *same* process. The top lane is how a user or the business would tell it; the bottom lane is what the code does. Add a middle lane only if the reader needs it.
- The step's text is one short line saying what happens. Keep it under 100 characters.
- Describe the code as it is, including the steps nobody asked for: guards, retries, caches, batching, clean-up. Do not leave a code step out to make the lanes match, and do not add `realizes` to a step that implements nothing above it. The differences are what the reviewer needs.
- A step that realizes nothing gets a `why`.
- Every step in the bottom lane gets a `ref` to the lines it describes, unless it is `change new`.
- `next` names what follows in the same lane, one per line. For a branch, add a label after `: ` saying when each edge is taken:

  ```text
    next C3: queue not empty
    next C5: queue empty
  ```

- A loop or retry is a `back` on the step where the flow returns, with a label saying when: `back C1: while pages remain`. `next` must never lead back to an earlier step. What a step needs must hold every time round: where the loop ends a condition, a step in it makes it true again, or the loop returns to the step that does.
- `realizes` names steps in lanes above. In three lanes, link each step to the lane directly above where you can; do not also link it to the top lane.
- A step of the top lane that reaches a goal of the document names it with `realizes`: `realizes AC1`, or `realizes parent#G1` for a goal of the plan above.
- A step that keeps an invariant true names it with `guards`: the document's own by id, the parent plan node's as `parent#<id>`, a domain's as `<domain>#<id>`. Put it on the step where the property is enforced, in the lowest lane that shows it.
- When one step relies on what another did, name the fact: `ensures returned: the loan is closed` on the step that makes it true, `requires returned` on each step that needs it. Write the text once. Give a step of a lower lane the same names for what it provides of the step it realizes, so a promise nobody keeps shows as *dropped*. Leave out facts nobody relies on. When a step makes a fact untrue, a hold that expires or a copy that leaves, write `ends held` on it: a later step that still needs the fact is then shown as *unestablished*. kalka does not notice an end you leave out.
- A step that modifies something the glossary names says so: `changes loan`. kalka then lists the invariants that mention it and that the step does not guard. Guard each one the step must keep; the rest are for the reviewer.
- When the trace describes a plan, mark what the plan does: `change new`, `change modified` or `change removed`. Leave unchanged steps unmarked. Keep removed steps in the flow where they are today.
- Aim for 20 steps or fewer in a block; 40 is the limit. For a larger process, put an overview block under one heading and one block per phase under its own heading, and repeat the last step of a phase as the first step of the next.

**Keep names stable**

Reviewers' comments are attached to step ids, and a comment stays with its name. When you change an existing trace:

- read the existing block first and keep the id of every step that is still the same step, even if its text changes or it moves;
- give a new step a new id; do not renumber the others to make room;
- do not give a deleted step's id to a different step, or the comments on the old step will read as if written about the new one;
- use a different prefix per lane and per block (`B1…`, `C1…`): every name in the document is unique (`name-used-twice`, MODEL01).

**Check**

Run `kalka check <file> --json` after writing. Fix every error (the block is shown as plain code until you do) and read every warning. Then read the divergence list: each item should be something true about the code. If one is an artefact of how you wrote the trace, fix the trace; if it is real, leave it, and make sure the step's `why` explains it.
