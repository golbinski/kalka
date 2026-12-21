# The core model

This document writes kalka's business language and document graph down as one formal model: sets of things, relations between them, and every rule as a condition over those. It is for people who change kalka's rules, and for tools that check them.

It is **informative**. [language.md](language.md), [trace.md](trace.md), [documents.md](documents.md) and [rules.md](rules.md) define kalka; where this model reads differently, section 8 says so.

You can read it without the formulas. Each one is followed by a sentence, marked *In words*, that says the same.

What is left out: the peer-to-peer protocol, signatures, the review log, releases, approval, transfers and plugins. The model also never looks inside a text. A step's text, a definition or a statement is a value with no parts; the one thing taken from texts is which glossary words occur in which text, as the matcher finds them.

## 1. Notation

First-order logic over relations, written as in Alloy.

| Written | Means |
|---|---|
| `sig A { r: set B }` | A set `A`, and a relation `r` from each `A` to any number of `B`. `one`, `lone` and `some` mean exactly one, at most one, at least one. |
| `a.r` | Everything `r` leads to from `a`. |
| `~r` | `r` backwards. |
| `^r`, `*r` | One or more steps along `r`; zero or more steps. |
| `+ & -` | Union, intersection, difference. |
| `S <: r` | `r`, only from members of `S`. |
| `in`, `no`, `some`, `#` | Is a subset of; there is none; there is at least one; how many. |
| `{ x: A \| … }` | The members of `A` for which the condition holds. |

**Errors are facts, the rest are sets.** A rule of severity error says what a valid structure never has, so it is written as a fact that holds of every valid one. Warnings, notes and divergences do not exclude anything: each is a set computed from a valid structure, and it is reported when the set is not empty.

**Written references.** An author writes a name; kalka finds what it names. Relations below hold what was found. A name that finds nothing is an error of its own (T013, I003, P006, P008), so in a valid structure every written name has its target.

**What is held.** A reader may not have every document. `held` is the set of documents this reader has. Everything in layers 1 to 3 is stated as if all documents named were held; the rules that report one missing are in the table as reader-dependent.

## 2. Layer 0: names

```text
sig Team, Text {}
sig Id {}                                   -- an id, compared exactly
sig Word { }                                -- a word or phrase, compared without case
sig DomainName { up: lone DomainName }      -- the name with its last segment dropped
sig Node { team: one Team, name: one DomainName }

fact { no n: DomainName | n in n.^up }
fun word[i: Id]: one Word                   -- the id read without case
```

*In words:* a domain name such as `library.loans` has a name above it, `library`, and following names upwards ends. A domain node is a team and a name, so two teams may each have a `library`. Ids are compared letter for letter, glossary words without regard to case.

## 3. Layer 1: the document graph

```text
abstract sig Holder {}                      -- whatever holds items
sig DomainVersion extends Holder {
  node: one Node,
  n:    one Int,                            -- kalka_version
  pin:  lone DomainVersion                  -- kalka_parent of a domain document
}
abstract sig Plan extends Holder { team: one Team }        -- a blueprint or a seed
sig TopPlan extends Plan { pins: set DomainVersion }       -- names domain versions, or none
sig Story   extends Plan { epic: one Plan }                -- names a plan node above
```

*In words:* a released domain document is one thing per version, because pins name versions. A plan either names the domain versions it rests on, or names one plan node above it, never both.

```text
fun domainPath[d: DomainVersion] = d.*pin
fun planAbove[p: Plan]           = p.^epic
fun rootPlan[p: Plan]            = p.*epic & TopPlan
fun domainPath[p: Plan]          = rootPlan[p].pins.*pin
fun knowledge[p: Plan]           = domainPath[p] + planAbove[p] + p
fun knowledge[d: DomainVersion]  = domainPath[d]
```

*In words:* a domain version's path is itself and everything it pins, up to the root. A plan's domain path is that of the plan node at the top of its tree. What a document may use, its knowledge path, is its domain path, the plan nodes above it, and itself.

**Facts.**

```text
D003   no d: DomainVersion | d.node in d.^pin.node
P003   no p: Plan | p in p.^epic
D002   all d: DomainVersion | some d.pin implies d.pin.node.name in d.node.name.^up
P004   Story.epic is `one`                  -- by the signature
P005   Story has no `pins`                  -- by the signature
```

*In words:* following pins never comes back to the same node, at any version (D003). Following plan parents never comes back (P003). A subdomain's name continues its parent's name (D002). A story has one parent (P004) and names no domains of its own (P005).

**Computed.**

```text
D004   { a, b: domainPath[p] | a.node = b.node and a.n != b.n }
D005   { d: DomainVersion | some e: held | e.node = d.pin.node and e.n > d.pin.n }
D010   { r written with a bare name | #{ m: domainPath[p].node | m.name = r.name } > 1 }
```

*In words:* two paths of a plan reach one node at different versions (D004). A node pins an older version of its parent than the newest held (D005). A reference gives a domain's name without its team, and two nodes on the paths have that name (D010).

## 4. Layer 2: items

```text
sig Term      { holder: one Holder, words: some Word, aliases: set Word,
                def: one Text, for: lone Node, see: set Word }
sig Invariant { holder: one Holder, id: one Id, stmt: one Text, for: lone Node,
                mentions: set Term }        -- by a word that is no alias; given by the matcher
sig Goal      { holder: one Plan, id: one Id, realizes: set Goal }
sig Retire    { holder: one Plan, target: one Node, item: one (Term + Invariant) }
fact { all t: Term | t.aliases in t.words }
```

*In words:* a term is reached by one or more words, some of which are aliases the text should not use. `for` is the domain node whose block the item is written in; without it the item is the plan's own.

```text
fun visibleTerms[h: Holder]      = { t: Term      | t.holder in knowledge[h] }
fun visibleInvariants[h: Holder] = { i: Invariant | i.holder in knowledge[h] }
fun effective[p: Plan]           = visibleInvariants[p]
      - { i: Invariant | some r: Retire | r.holder in planAbove[p] + p and r.item = i }
      - { i: Invariant | some j: visibleInvariants[p] |
              j.holder in Plan and j.for = i.holder.node and j.id = i.id and j != i }
```

*In words:* a document sees the terms and invariants of everything on its knowledge path. For a plan, the *effective* ones leave out what the plan or a plan node above retires, and what one of them replaces in a `for` block.

**Facts.**

```text
G001   all disj s, t: Term | s.holder = t.holder implies no s.words & t.words
S018   within a holder, no two of Goal, Invariant, Step, Cond have one id,
       and no id i of them has word[i] in some Term.words
       (two steps of one block: T009)
D006   all t: Term | no t.for implies
         no s: visibleTerms[t.holder] - t | s.holder != t.holder and some s.words & t.words
P007   Goal.realizes in Goal                -- by the signature
P008   all g: Goal | g.realizes.holder in g.holder + planAbove[g.holder]
P009   no g: Goal | g in g.^(realizes & same holder)
P011   all p: Plan | no { i, j: Invariant |
         i.holder = p and j.holder in planAbove[p] and i.id = j.id }
I003   every written guards names a member of visibleInvariants[its document]
A004   all n: Node | n is the for of some item or the target of some Retire of p implies
         n in domainPath[p].node or
         (n not in held.node and some m: domainPath[p].node | m.name = n.name.up)
A005   all r: Retire | r.item.holder in domainPath[r.holder] and r.item.holder.node = r.target
```

*In words:* one word names one entry in a document (G001), and one id names one item (S018). No document defines a word again that its path already defines (D006). A goal serves goals of its own document or of plan nodes above it (P007, P008), and never itself, directly or round a circle (P009). A plan never gives an inherited invariant's id to another one (P011). A guard names an invariant the document can see (I003). A `for` block is for a node on the domain path, or for a child, not yet there, of one that is (A004), and what it retires exists there (A005).

**Computed.** `traced[p]` means that `p` has a trace block, `below[p]` is `epic.p`, the documents that name `p` as their parent, and `use[p]` gives each term use the matcher found in `p`, with its word and whether it is qualified.

```text
P010   { g: Goal | no (claims.g) and (traced[g.holder] or some below[g.holder]) }
         where claims = Goal<:realizes + live<:reachesGoal
I004   { i: Invariant | traced[i.holder] and i not in i.holder.steps.guards }
G005   { t: Term | t.see not in visibleTerms[t.holder].words }
G006   { u: use[p] | u.word in u.term.aliases }
D007   { t: Term | no t.for and t.holder in Plan and some s: visibleTerms[t.holder] - t |
           some s.words & t.words and s.def = t.def }      -- then D006 is not reported
D008   { t: Term | some s: Term | s.holder.pin.node = t.holder.pin.node
           and s.holder.node != t.holder.node and some s.words & t.words and s.def = t.def }
D009   { u: use[p] | not qualified[u] and some disj s, t: visibleTerms[p] |
           u.word in s.words & t.words and s.def != t.def }
D011   { s: Step | s.block.holder in DomainVersion and some s.ref }
A006   { x: items with a for + Retire }  labelled
           retires  if x in Retire
           changes  if the node, at the version on the path, has an item of x's name
           new      otherwise
```

*In words:* a goal nothing serves, where the document has a trace or documents below it that could (P010). An own invariant that no step guards (I004). A `see` that names no visible term (G005). Text that uses an alias (G006). A plan that repeats a term exactly as its path has it (D007). Two subdomains of one parent with the same term (D008). A word with two meanings on the paths, used without saying which (D009). A domain document that points at code (D011). What each item of a `for` block does to its node (A006).

## 5. Layer 3: traces

```text
sig Lane  {}
sig Block { holder: one Holder, lanes: seq Lane }
sig Step  {
  block: one Block, lane: one Lane, id: one Id,
  next, back, realizes: set Step,
  reachesGoal: set Goal,
  guards: set Invariant,
  change: lone (new + modified + removed),
  ref: lone Text, why: lone Text,
  labelled: set Step                        -- the next and back edges that carry a label
}
fun live   = { s: Step | s.change != removed }
fun prec   = ^next                          -- a.prec: what a comes before
fun first, last                             -- the first and the last lane of the block
```

*In words:* a step is live unless the plan removes it. `prec` is the order of the flow: `b in a.prec` when a path of `next` edges leads from `a` to `b`. Order passes through removed steps too.

"Above" and "below" compare lanes by their place in the block, the first being the most abstract. Everything in this section is within one block.

**Facts.**

```text
T001   1 <= #lanes <= 5            T002   no lane twice
T005   every step has a lane       T006   some Step        T008   #Step <= 40
T009   no two steps with one id
T013   every written next, back and realizes finds its target
T015   all s: Step | (s.next + s.back).lane in s.lane
T016   no s: Step | s in s.next
T017   no s: Step | s in s.^next
T018   all s: Step | s.back in s + { b: Step | s in b.prec }
T020   all s: Step, m: s.realizes | m.lane above s.lane
       and some s.reachesGoal implies s.lane = first
```

*In words:* a block has one to five lanes, one to forty steps, and no two steps of one id. `next` and `back` stay in their lane. A step never follows itself, directly or round a circle. `back` goes to the step itself or to one before it. A step realizes steps in lanes above, and only a step of the first lane reaches a goal.

**Warnings and notes.**

```text
T003   { l: Lane | no lane.l }
T004   { l: Lane | the steps of l are not one piece under *(next + ~next + back + ~back) }
T007   #Step > 20
T012   { s: live | s.lane != first and no s.realizes & live and no s.why }
T014   a target written twice under one keyword, or s.next & s.back
T019   { s: Step | #s.next > 1 and some s.next & s.labelled and s.next not in s.labelled }
T021   { s: Step, m: s.realizes | some k: s.realizes - m | m in k.^realizes }
T024   { s: Step, b: s.back | b not in s.labelled }
```

*In words:* a lane with no steps (T003), or whose steps no edges join into one piece (T004). More than twenty steps (T007). A live step below the first lane that realizes nothing and does not say why (T012). A target named twice (T014). A branch where only some arms say when they are taken (T019). A step that realizes another both directly and through a third (T021). A return with no condition (T024).

**Divergences of [trace.md](trace.md), 5.2.**

```text
fun up[n: Step, u: Lane]   = { m: n.realizes & live | m.lane = u }
fun real[m: Step, l: Lane] = { n: live | n.lane = l and m in n.realizes }
fun R                      = live <: realizes :> live       -- links between live steps
```

*In words:* `up[n, u]` is what `n` realizes in lane `u`; `real[m, l]` is what realizes `m` in lane `l`; only live steps count.

```text
implementation-only = { n: live | n.lane != first and no n.R }

unrealized          = { m: live | m.lane != last and no R.m }

merged              = { n: live, u above n.lane | #up[n, u] >= 2 }

expanded            = { m: live, l below m.lane | #real[m, l] >= 2 }

scattered           = { m: live, l below m.lane | let r = real[m, l] | #r >= 2 and
                        some x: live - r | x.lane = l and some x.R and
                          some r1, r2: r | x in r1.prec and r2 in x.prec }

inverted[l]         = { a, b: live | a.lane = b.lane and a.lane above l and b in a.prec and
                        some rb: real[b, l], ra: real[a, l] - rb | ra in rb.prec and
                        no   ra: real[a, l], rb: real[b, l] - ra | rb in ra.prec }

reordered           = { a, b: live, l: Lane | a->b in inverted[l] and
                        no c: live & a.lane.~lane | c in a.prec and b in c.prec and
                          (a->c in inverted[l] or c->b in inverted[l]) }

skipped             = { m: live, k: Lane | k strictly between m.lane and last and
                        some n: live | n.lane below k and m in n.realizes and
                          no s: live | s.lane = k and s in n.^R and m in s.^R }
```

*In words, in the same order:*

- **implementation-only:** a live step below the first lane that realizes no live step.
- **unrealized:** a live step above the last lane that no live step realizes.
- **merged:** one step realizes two or more steps of one lane.
- **expanded:** two or more steps of one lane realize one step.
- **scattered:** between two steps that realize `m` comes another step of their lane that realizes something else.
- **inverted:** `a` comes before `b`, but in lane `l` some step for `b` comes before a step for `a`, and never the other way round.
- **reordered:** the inverted pairs with no step between them that already explains the inversion.
- **skipped:** a step below lane `k` realizes `m` directly, and lane `k` has no step that stands between the two.

The model gives the *sets*. The witnesses a record carries (`nodes`) and the order of the list are a function of the block's order of steps, given in trace.md; they add nothing to when a record exists. Read against the definitions (5.2), the reference algorithm (5.4) and the program, these seven sets show no difference.

*Unresolved* and *stale* (5.3) depend on the reader's plugins and are outside the model.

## 6. Layer 3b: contracts

```text
sig Cond { block: one Block, id: one Id, text: lone Text }
sig Step { …, requires, ensures: set Cond, changes: set Term }
```

*In words:* a condition belongs to one block, and has a text or not.

```text
fun provides[c: Cond] = { s: live | c in s.ensures }
fun start             = { s: Step | no next.s }
fun end               = { s: Step | no s.next }
fun open[c: Cond]     = (Step - provides[c]) <: next

established           = { s: Step, c: Cond | no start & s.*~(open[c]) }
```

*In words:* `c` is established at `s` when every route from a start to `s` passes, before `s`, a live step that ensures `c`. The formula says it by its opposite: going back from `s` along edges that leave steps not providing `c`, no start is ever reached. This is the definition by routes. trace.md, section 3, computes the same with one pass over `IN` and `OUT`; that the two agree is property K11.

```text
assumed[l: Lane]  = (live & lane.l).requires - (live & lane.l).ensures

unestablished     = { s: live, c: s.requires - s.established | c not in assumed[s.lane] }

dropped           = { m: live, l below m.lane | some real[m, l] and
                      some m.ensures - real[m, l].ensures }

unguarded-change  = { s: live, i: effective[s.block.holder] - s.guards |
                      some i.mentions & s.changes }

partly-reached    = { g: Goal | let p = { s: live | g in s.reachesGoal } |
                      some p and some s: start - p | s.lane = first and
                        some e: end - p | e in s.*((Step - p) <: next :> (Step - p)) }
```

*In words, in the same order:*

- **assumed:** what a lane requires and never ensures.
- **unestablished:** a step requires a condition that its lane does provide, but not on every route to the step.
- **dropped:** a step has realizers in a lane, and none of them ensures something the step ensures.
- **unguarded-change:** a step changes a term that an invariant it can name mentions, and does not guard it.
- **partly-reached:** some route of the first lane, from a start to an end, passes no live step that reaches the goal.

These sets are computed only for a block where some step uses `requires`, `ensures` or `changes`.

```text
T025   a condition written with a text twice           T027   { c: Cond | no c.text }
T026   a changes that finds no term                    T028   { s: Step | some s.requires & s.ensures }
```

*In words:* a condition defined twice (T025) or never (T027); a changed word that is no term (T026); a step that both needs and makes true one condition (T028).

### What differs from a plain reading of the documents

The model names a few things the documents leave implicit:

- `Node` is separate from `DomainName`, because trees span teams; without it D010 cannot be said.
- `TopPlan.pins` may be empty: a sketch with no domain yet is a valid blueprint.
- A story may have `for` blocks too. They are read against its epic's domain path.
- `D002` uses `^up`, not `up`: `library.a.b` may pin `library` directly. A004 does use one `up`: a new child is exactly one segment below a node on the path.
- `S018` is a condition over items rather than lexical, since renaming (K9) relies on it.

## 7. Every rule and its place

**model** rules are defined above, in the section named. **lexical** rules are decided while reading lines, before there is a structure, or are limits on the length of a text or a list. **administrative** rules are about frontmatter, the body, the review log and adoption. **reader-dependent** rules depend on what this reader holds or has installed.

| Code | Severity | Title | Place | Definition, or why it is outside |
|---|---|---|---|---|
| `F001` | blocking | Frontmatter never closed | administrative | Frontmatter. |
| `F002` | error | Format not read | administrative | Frontmatter. |
| `F003` | blocking | kalka_id is not a UUID | administrative | Frontmatter. |
| `F004` | blocking | Team document has no owner | administrative | Frontmatter. |
| `F005` | blocking | Owner is not an email address | administrative | Frontmatter. |
| `F006` | note | Not published | administrative | Frontmatter. |
| `F007` | warning | Domain name missing or malformed | administrative | Frontmatter. |
| `F008` | warning | Domain version is not a number | administrative | Frontmatter. |
| `F009` | error | Domain named parent | administrative | Frontmatter. |
| `F010` | warning | kalka_parent malformed | administrative | Frontmatter. |
| `F011` | warning | kalka_domain on a blueprint | administrative | Frontmatter. |
| `F012` | warning | Issue link malformed | administrative | Frontmatter. |
| `F013` | note | Issue scheme without a shipped plugin | administrative | Frontmatter. |
| `F014` | warning | Archive time malformed | administrative | Frontmatter. |
| `B001` | blocking | File cannot be read | administrative | The body or its review log. |
| `B002` | blocking | Body ends inside an open block | administrative | The body or its review log. |
| `B003` | warning | Second review log heading | administrative | The body or its review log. |
| `B004` | warning | Unparsed text in the review log | administrative | The body or its review log. |
| `B005` | warning | Edited entry | administrative | The body or its review log. |
| `B006` | warning | Entry appears twice | administrative | The body or its review log. |
| `B007` | blocking | Entry too large | administrative | The body or its review log. |
| `B008` | blocking | Entry opens a fence it never closes | administrative | The body or its review log. |
| `B009` | warning | Heading inside an entry | administrative | The body or its review log. |
| `B010` | warning | Comment on a removed section | administrative | The body or its review log. |
| `B011` | note | Comment on an earlier version | administrative | The body or its review log. |
| `S001` | error | Tab in a block | lexical | Reading lines. |
| `S002` | error | Keyword not in lower case | lexical | Reading lines. |
| `S003` | error | Colon after a keyword | lexical | Reading lines. |
| `S004` | error | Wrong indentation | lexical | Reading lines. |
| `S005` | error | Header line incomplete | lexical | Reading lines. |
| `S006` | error | Attribute with no item | lexical | Reading lines. |
| `S007` | error | Empty value | lexical | Reading lines. |
| `S008` | error | Keyword on the wrong level | lexical | Reading lines. |
| `S009` | error | Reference with spaces | lexical | Reading lines. |
| `S010` | error | Familiar format instead of the kalka language | lexical | Reading lines. |
| `S011` | error | Comment in a block | lexical | Reading lines. |
| `S012` | warning | Word after the block kind | lexical | Reading lines. |
| `S013` | warning | Unknown keyword | lexical | Reading lines. |
| `S014` | error | Keyword written twice | lexical | Reading lines. |
| `S015` | error | Value not one of the allowed words | lexical | Reading lines. |
| `S016` | error | Not an id | lexical | Reading lines. |
| `S017` | error | Empty block | lexical | Reading lines. |
| `S018` | error | Name used twice | model | Section 4: one id, one item. |
| `T001` | error | Wrong number of lanes | model | Section 5, facts. |
| `T002` | error | Bad lane name | model | Section 5, facts; the length of a name is lexical. |
| `T003` | warning | Empty lane | model | Section 5, warnings. |
| `T004` | warning | Lane in pieces | model | Section 5, warnings. |
| `T005` | error | Step before any lane | model | Section 5, facts: every step has a lane. |
| `T006` | error | No steps | model | Section 5, facts. |
| `T007` | warning | Many steps | model | Section 5, warnings. |
| `T008` | error | Too many steps | model | Section 5, facts. |
| `T009` | error | Step id used twice | model | Section 5, facts. |
| `T010` | warning | Ids differ only in case | lexical | Compares the letters of ids. |
| `T011` | warning | Text too long | lexical | Length of a text. |
| `T012` | warning | Step without why | model | Section 5, warnings. |
| `T013` | error | Unknown step named | model | Section 5, facts. |
| `T014` | warning | Id named twice | model | Section 5, warnings. |
| `T015` | error | Edge across lanes | model | Section 5, facts. |
| `T016` | error | Step follows itself | model | Section 5, facts. |
| `T017` | error | Cycle in next | model | Section 5, facts. |
| `T018` | error | back goes forward | model | Section 5, facts. |
| `T019` | warning | Some branches unlabelled | model | Section 5, warnings. |
| `T020` | error | realizes names a lower lane | model | Section 5, facts. |
| `T021` | warning | Redundant realizes | model | Section 5, warnings. |
| `T022` | warning | ref is not scheme:payload | lexical | The form of a text. |
| `T023` | warning | Trace without a heading | administrative | Where the block stands under headings, for comment anchors. |
| `T024` | note | Unlabelled back | model | Section 5, notes. |
| `T025` | warning | Condition declared twice | model | Section 6. |
| `T026` | warning | changes names no term | model | Section 6. |
| `T027` | note | Condition without text | model | Section 6. |
| `T028` | warning | Condition required and ensured | model | Section 6. |
| `G001` | error | A word names two glossary entries | model | Section 4, facts. |
| `G002` | error | Term too long | lexical | Length of a text. |
| `G003` | warning | Too many terms | lexical | Length of a list. |
| `G004` | warning | Definition too long | lexical | Length of a text. |
| `G005` | warning | see names an unknown term | model | Section 4, computed. |
| `G006` | warning | Alias used instead of the term | model | Section 4, computed. |
| `G007` | note | Release would make held blueprints use an alias | administrative | About a release and the documents it reaches. |
| `I001` | warning | Too many invariants | lexical | Length of a list. |
| `I002` | warning | Statement too long | lexical | Length of a text. |
| `I003` | error | Invariant reference does not resolve | model | Section 4, facts. |
| `I004` | warning | No trace step guards the invariant | model | Section 4, computed. |
| `I005` | note | Referenced invariant removed in a newer domain version | reader-dependent | Compares with a newer version, if one is held. |
| `P001` | error | Parent plan node not found | reader-dependent | A document is not here. |
| `P002` | unchecked | Plan graph not checked | reader-dependent | A document is not here. |
| `P003` | error | Parent cycle | model | Section 3, facts. |
| `P004` | error | Two parent plan nodes | model | Section 3, facts. |
| `P005` | error | Story names domains | model | Section 3, facts. |
| `P006` | error | parent# with no parent | model | Section 1: a written `parent#` finds its target. |
| `P007` | error | realizes names something other than a goal | model | Section 4, facts. |
| `P008` | error | realizes names no such goal | model | Section 4, facts. |
| `P009` | error | Goals realize each other in a circle | model | Section 4, facts. |
| `P010` | warning | Goal unclaimed | model | Section 4, computed. |
| `P011` | error | Inherited invariant redefined | model | Section 4, facts. |
| `D001` | unchecked | Domain path not here | reader-dependent | A document is not here. |
| `D002` | error | Subdomain name not under its parent | model | Section 3, facts. |
| `D003` | error | Domain parent cycle | model | Section 3, facts. |
| `D004` | warning | Inconsistent ancestor versions | model | Section 3, computed. |
| `D005` | note | Parent domain newer | model | Section 3, computed over what is held. |
| `D006` | error | Subdomain redefines a term | model | Section 4, facts. |
| `D007` | note | Term repeated as is | model | Section 4, computed. |
| `D008` | note | Siblings share a term | model | Section 4, computed. |
| `D009` | error | Word needs qualifying | model | Section 4, computed. |
| `D010` | error | Domain name needs its team | model | Section 3, computed. |
| `D011` | warning | Code reference in a domain document | model | Section 4, computed. |
| `A001` | error | for misplaced | lexical | Where a declaration stands in its block. |
| `A002` | error | retires outside a for block | lexical | Where a declaration stands in its block. |
| `A003` | warning | Blueprint-only keyword in a domain document | lexical | Which keywords a kind of document has. |
| `A004` | error | for names a node off the path | model | Section 4, facts. |
| `A005` | error | retires names nothing | model | Section 4, facts. |
| `A006` | note | What a for item does | model | Section 4, computed. |
| `A007` | note | Proposal open | administrative | What the domain owner decided, from the review log. |
| `A008` | note | Adopted, not released yet | administrative | What the domain owner decided, from the review log. |
| `A009` | note | Adopted and released | administrative | What the domain owner decided, from the review log. |
| `A010` | note | Declined | administrative | What the domain owner decided, from the review log. |
| `R001` | unchecked | Domain version not here | reader-dependent | A document is not here. |
| `R002` | note | Newer domain version | reader-dependent | Compares with a newer version, if one is held. |
| `R003` | note | Domain moved | reader-dependent | A tombstone of the moved domain is held. |
| `R004` | warning | Reference does not resolve | reader-dependent | What a plugin says. |
| `R005` | warning | Referenced lines changed | reader-dependent | What a plugin says. |

## 8. Properties

What kalka claims about itself, over the model. **Checked by** says how each is meant to be verified. *Argued* means the reason is given here and nothing more; *planned* means that no such check exists yet.

### Decidability and cost

**K1. Every check ends.** A document denotes a finite structure, and each rule and divergence is a formula of first-order logic with transitive closure over it. Such formulas are decided in polynomial time, so the language is not Turing complete.
*In words:* no document can make a check run forever.
Checked by: argued. The costliest class is *reordered*. It compares pairs of steps in a lane, and for each lane below looks at pairs of their realizers: with `n` steps and `l` lanes at most `l · n⁴`, about 10 million comparisons at the limits of 40 steps and 5 lanes, and far fewer in practice, since one step's realizers are few. This is a statement about the formulas. X1 below is a place where the program does more work than its formula needs.

**K2. Every check's cost is bounded by the documented limits.**
*In words:* a document within the limits is checked quickly.
Checked by: Go benchmark, planned. It does **not** hold today, see X1.

### Determinism

**K3. The result depends on the content alone.** Validation and graph divergences, with their order, are a function of the block; for *unguarded-change* and T026, of the block and the documents of its knowledge path.
*In words:* two people with the same files see the same list, in the same order.
Checked by: Go, planned as a property test.

### Faithfulness

**K4. The program reports exactly the model's sets.**
*In words:* nothing extra, nothing missing.
Checked by: Go differential test against a second implementation written from this document, planned.

### Consistency of the rules

**K5. Every rule can fire, and can stay silent.** For each rule there is a structure that triggers it and one that does not.
*In words:* no rule is dead, and none is always on.
Checked by: Alloy, planned. One half-rule is already known to be dead: X8.

**K6. A trace with no warnings exists for each number of lanes from 1 to 5.**
*In words:* the rules never force a warning on an author.
Checked by: Alloy, planned.

**K7. Doing what a warning says creates no other finding.**

- (a) Dropping the direct link that T021 calls redundant adds no *skipped*, *unrealized* or *implementation-only* record.
- (b) Adding the `why` that T012 asks for changes no divergence.
- (c) Labelling the `next` edges for T019, or the `back` edges for T024, changes no divergence.

*In words:* following advice never makes things worse.
Checked by: (b) and (c) argued, since no divergence reads `why` or a label; Alloy, planned. (a) is **false** today, see X2. It is true when "through another step" counts live steps only.

### Monotonicity

**K8. What adding one `realizes` link does to each class.**

| Class | Records can be | Why |
|---|---|---|
| implementation-only, unrealized | only removed | Both say "no link", and a link was added. |
| merged, expanded | only added | Both count links; a count only grows. A record may list more steps. |
| scattered | both | The new realizer may be the step in between, which then stops scattering; or it may put a step in between. |
| reordered | both | It may add the first inversion, or a pair in the right order, which ends one. |
| skipped | both | A direct link past a lane adds one; a link to a step of that lane may close one. |
| dropped | both | The first realizer in a lane makes the question arise; one that ensures the condition answers it. |
| unestablished, unguarded-change, partly-reached | unchanged | They do not read links between steps. |

*In words:* it is safe to tell a reviewer that adding a missing link removes "no code yet"; it is not safe to say it can add nothing else.
Checked by: argued; Alloy, planned.

### Invariance

**K9. Names carry no meaning.** Renaming ids one to one, so that no two become equal regardless of case, renames the output and changes nothing else. The order of `next`, `back` and `guards` lines under a step does not change which records exist.
*In words:* call a step what you like.
Checked by: Go, planned. The condition on case is needed for T010 and S018. The order of `realizes`, `requires` and `ensures` does show: a record lists those in the order written.

**K10. Conservative extension.** Removing every `x-` line, every unknown keyword and every `requires`, `ensures` and `changes` leaves the divergences of 5.2 unchanged.
*In words:* optional keywords never change what was reported before them.
Checked by: argued, since no formula of 5.2 reads them. A golden file holds the results of the traces that existed before the contract keywords (`testdata/trace`). Go and Alloy, planned.

### Correctness of the contracts analysis

**K11. One pass equals all routes.** On every valid lane, `IN` as trace.md computes it is `established` as section 6 defines it.
*In words:* the quick calculation gives the right answer.
Checked by: Go, on 400 random lanes of up to 8 steps against a definition by routes (`TestEstablishedIsAllPaths`). Alloy, planned. It is the classic result that, on a graph without cycles, a distributive analysis computes the meet over all paths.

### The hierarchy

**K12. Every knowledge path is finite and has no cycle,** given D003 and P003, **and a story's domain path is its epic's.**
*In words:* looking upwards always ends, and a whole plan tree speaks one language.
Checked by: argued: `rootPlan` of a story and of its epic are the same plan. Alloy, planned.

**K13. A subdomain only extends its parent.** Without D006, `visibleTerms[d.pin] in visibleTerms[d]`, and no word of the parent has another definition in the child.
*In words:* a word learned above never means something else below.
Checked by: argued: `d.pin.*pin in d.*pin`, and D006 excludes a second definition. Alloy, planned.

**K14. Adoption stays inside the plan's domains.** The node of a `for` block is on the domain path or one name segment below a node on it.
*In words:* a plan cannot propose changes to a domain it does not rest on.
Checked by: argued: this is A004. Alloy, planned.

### Expressiveness

**K15. What the language can say.** A trace is, per lane, a labelled graph without cycles plus edges that return; between lanes, a relation from lower to higher. Conditions are names that hold or do not. A glossary is a map from words to entries along a tree. Invariants and goals are names with a text.

What it cannot say, on purpose:

| Not expressible | The decision that keeps it out |
|---|---|
| Data: values, types, the state of a thing | The language says what happens, not how it is stored. A text says it to people. |
| Quantities and arithmetic | A limit such as "at most two renewals" is an invariant's text. kalka checks that it is guarded, not that it is true. |
| Time and duration | `next` is order, not time. |
| That a condition is not true, or stops being true | The analysis of a flow only ever adds, so a reader can follow it by eye (trace.md, 6.4). |
| Links between trace blocks | A block is read on its own (trace.md, 7). |
| How two arms of a branch are chosen, or that both run | Labels are for people; a branch is any set of `next` edges. |
| That a goal is met or a test passes | kalka reports what is written; computed states never claim more. |

*In words:* kalka compares structure and names. Meaning stays with the people who write and review.

## 9. Discrepancies

Places where the model, the documents and the program disagree, each with a small example. Nothing here has been changed: which side is right is a decision for the owner of the rules. All were seen by running kalka unless marked *by reading*.

### The program does something the documents do not say

**X1. Checking goals can take exponential time.** The goal tree and the search for circles (P009) follow every path through `realizes`, and visit a shared goal again on each. With two goals per level, each serving both goals of the level above:

| Goals | Time to read and build the goal tree |
|---|---|
| 22 | 0.1 s |
| 26 | 0.6 s |
| 30 | 2.6 s |
| 34 | 11 s |

It about doubles with each level of two goals. No limit on the number of goals is documented or enforced. A received document can stall a reader's kalka this way.

**X2. T021 (Redundant realizes) counts links through removed steps.** `N` realizes `M` and `K`; `K` realizes `M` and is `change removed`. T021 says to drop the link to `M`. Doing so gives *implementation-only* on `N` and *unrealized* on `M`, because divergences pass only through live steps. Apart from removed steps, dropping a redundant link can also turn a *scattered* record into a *reordered* one: the direct link was also evidence of order.

**X3. Terms are read at the first path's version, not the newer.** When two pinned domains reach one node at two versions, D004 says "it is read at v2", and language.md section 9 says the newer. Invariants are. The glossary keeps the definition of the path named first, here v1.

**X4. Two teams' terms of one name collapse into one.** A plan pins `tl/library@v1` and `pf/library@v1`, which define `hold` differently. The glossary compares only the domain's name, so it keeps the first `hold`. No D009 (Word needs qualifying) is reported and the text is linked to one of the two meanings.

**X5. A shared term loses rules.** A plan pins `library.a` and `library.b`, both below `library`, and each has an invariant mentioning `loan`. The rules shown for `loan` include `library`'s and `library.a`'s, not `library.b`'s: only the first path's are kept.

**X6. A missing epic gives a wrong error.** A story guards `library#L1` and its epic is not here. Besides P001 (Parent plan node not found), kalka reports I003: "the document rests on no domain version; add kalka_parent: …". The story does rest on one, through its epic, and must not name its own (P005).

**X7. A broken trace makes every goal unclaimed.** A document's only trace has an error, so it has no steps. P010 (Goal unclaimed) then reports each goal with "no step of the trace realizes it". I004 (No trace step guards the invariant) counts valid traces only and stays silent.

**X8. Half of T014 (Id named twice) cannot occur alone.** An id under both `next` and `back` always breaks T017 or T018 as well: a step cannot be both before and after another.

**X9. A removed step's guard counts.** The only step guarding `I1` is `change removed`. I004 is not reported. A removed step's `realizes` does not claim a goal, so the two rules treat removal differently. The model above follows the program.

**X10. A changed domain invariant must be guarded by its own id.** In a block `for library`, the plan rewrites `L1`, and a step guards `library#L1`. I004 says that no step guards `L1`. The *unguarded-change* class accepts either name.

**X11. An epic and its story cannot both change one domain invariant.** Both have `L1` in a block `for library`. The story gets P011 (Inherited invariant redefined), whose advice, "give a new invariant a new id", would make it a different change.

**X12. Two depths.** Following plan parents stops at 32 levels with P003 (Parent cycle), though there is none. Finding the domain path goes on to 64. The limit is not documented.

**X13. D003 (Domain parent cycle) is about nodes, not versions.** A node pinning an older version of itself is reported as a cycle, though following the pins ends. The rule's text says "leads back to the node", which fits; the model states it over nodes.

**X14. A new child founded in the plan's own team is looked up in the parent's.** language.md 7.3 puts a bare `for library.renewals` in the blueprint's own team. A plan of team `prod`, resting on `pf/library`, writes it, and `prod/library.renewals` exists. A004 (for names a node off the path) should say that this founds it again, and does not: only `pf` is looked in.

**X15. A plan's own terms list no rules.** A blueprint with no domain has a term `copy` and an invariant mentioning it. The term's hover lists no invariant. language.md section 9 says it lists those on the path, which includes the plan.

**X16. Ids that differ only in case.** `B1` and `b1` in one trace are a warning (T010). Goals `G1` and `g1`, or a goal and a step, are not reported. S018 disregards case only against terms.

### The documents disagree with each other or with the program

**X17. What happens to a block with an error.** specification.md, appendix point 15, says that a glossary or invariants block with an error is ignored as a whole. language.md section 10 says that the line is skipped. The program drops a whole glossary block, and skips only the line in goals and invariants blocks.

**X18. A goal named from a lower lane.** trace.md 4.1 gives T020 for "a step that is not in a lane above" and T013 for an unknown name. The program gives T013 for `realizes G1` and T020 for `realizes parent#G1`: two rules for one mistake.

**X19. S016 (Not an id) promises a form that is refused.** Its text says that an invariant in a `for` block may be named `library.loans#L3`. Written so, it is reported as S016. A003 (Blueprint-only keyword in a domain document) mentions the same form.

**X20. Out-of-date passages** (*by reading*). trace.md 4.1 sends the reader to language.md section 5 for the lexical errors, which are in section 8, and counts "the version" (S012) among errors, though it is a warning. language.md section 8 leaves out S018 and allows an indentation of "0 or 2", while four spaces continue a text. specification.md's rationale for trace blocks says "the version is in the fence"; it is in the frontmatter.

### The rules and the wish that a domain owns its words

**X21. D006 and D007 differ for domains and plans.** A subdomain repeating a term with the same definition gets the error D006 (Subdomain redefines a term); a plan doing so gets the note D007 (Term repeated as is). The rules' texts say so; it may still be worth one answer.
