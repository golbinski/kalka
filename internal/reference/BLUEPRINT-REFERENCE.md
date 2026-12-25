---
name: kalka-blueprint
description: How to write a blueprint (a Markdown implementation plan reviewed with kalka) that agents can act on safely, with plan nodes, goals, invariants, traces and domain trees. Use when writing, extending or implementing a blueprint or a plan node, or when recording where an implementation departed from one.
---

# Writing blueprints agents can use

A *blueprint* is one Markdown file describing an implementation plan. People and agents write it with their own tools; kalka passes it between teammates for review and collects their comments in a `## Review log` at the end of the file.

This reference describes what a blueprint useful to agents usually contains. It is advice, not a template you must fill: a short plan for a small change may need two of these parts, and kalka accepts any Markdown. kalka takes meaning only from the frontmatter and from typed blocks (`goals`, `invariants`, `glossary`, `trace`), all written in one line-oriented language. Prose is for people: kalka renders it and links the words and references in it, and never reads it as a claim that something is covered or done. The examples come from an invented lending library.

## Rules for agents working on a blueprint

- **The body belongs to the owner.** The frontmatter `kalka_owner:` names them. If you are not acting for the owner, do not edit the body: add a comment instead (`kalka comment`).
- **Never edit the review log by hand.** Entries are signed and hashed; an edited entry becomes invalid. Add entries with `kalka comment <file> --anchor <slug> -m "<text>"`.
- **Leave unknown frontmatter alone.** Keys you do not understand belong to someone's pipeline.
- **Stay inside the scope.** Work that does not fit becomes a seed, not a larger change (see "When to split off a seed").
- **Do not "clean up" critical sections.** They look wrong on purpose. Read their reasoning first and ask a human.
- **Names are names.** Comments attach to the names of goals, invariants and steps. Keep a name when you change its text; give a new thing a new name. A name reused for something else reads as a change of the old one.
- **Start from the context.** `kalka context <file>` prints what the document's work needs: the parent goals it realizes and the goals above them, every invariant that binds it, the domain terms it uses, how current each document is, and what is missing ("not here", who else claims a goal, which goals nothing claims). It leaves out the document's own text: read the document itself. Terms and other goals it left out are named on one line.
- **Ask, do not guess.** For a term the context names but does not define, run `kalka context <file> --term <name>`; `--full` prints everything on the paths. A gap the context names ("not here", "not looked for") is a gap: do not fill it with an assumption.
- **When the code and the context disagree,** do not quietly follow either. Domain terms and invariants are binding at the pinned versions; an approved blueprint describes the intended change as of its approval, and the code may have moved since. Record a deviation (`kalka comment <file> --kind deviation --anchor <slug> -m "<what differs>"`) or ask a human.

## What the plan rests on

Name the domain nodes the plan is written against in the frontmatter, and the issue it answers:

```yaml
kalka_parent: team-lending/library.reservations@v1
kalka_issue: jira:DEV-123
```

A top-level blueprint names the domains it rests on in `kalka_parent`; a story names only its epic's `kalka_id` there and takes the epic's domains (naming its own is `P005`). One pin is enough: the domain node names its parent's version, so the plan rests on the whole path from the root domain (`library@v2`) to the node. Write the plan in the glossary's terms. Where the domain lists a word as an alias ("book" for "copy"), use the term: `kalka check` warns about each alias it finds, with the term to write instead (`G006`).

The part of `kalka_issue` before the colon picks the tracker's plugin (`jira:` for Jira); the rest is the issue's key. One issue per blueprint. kalka shows each reader the issue's title and status through their own plugin and credentials, and never writes them into the file. Once a version is released, the owner can export it to that issue (`kalka export`), which attaches the file and records an `exported` entry; do not write those yourself. `kalka check` warns about a malformed key (`F012`).

*Why agents benefit:* the domain documents define the team's words (what a "hold" is, when a copy counts as "returned"). An agent that reads the right versions uses the same names and respects the same invariants as the rest of the code. When a newer version changes or retires an item the plan uses, kalka lists each one with its text before and after (`R002`), so the plan's author can decide whether it matters.

## The sections

Use these headings (any level) so that people and agents find them. Each one says why it helps an agent. None is required, and kalka does not look for them.

### Scope

The bounded contexts, modules and interfaces the change is expected to touch, and anything it must not touch.

> Touches the `loans` module and a new `holds` module. Does not change the catalogue or the members' web page.

*Why agents benefit:* an explicit boundary lets an agent tell "part of this plan" from "a new idea". When the work turns out to need more, the agent stops and proposes a seed instead of quietly growing the change, which keeps the review the reviewers agreed to.

### Critical sections

Places where the design deliberately departs from the clean model, for example for performance, compatibility or an external constraint, with the reasoning.

> The queue length is kept on the title row. Counting reservations on every return was too slow at the busiest branch (p99 above the desk's 200 ms budget). Keep the two in sync in the same transaction; do not replace the counter with a count.

*Why agents benefit:* agents are trained to remove duplication and restore the "proper" design. Here that would reintroduce the problem the design avoids. Naming these places, and requiring human review there, prevents a well-meant cleanup from undoing a decision.

### Operations

How the change fails in production, what to watch, and how to roll it back.

> - Failure: returns stop creating holds. Watch `holds_created` per hour; alert below 50 % of the same hour last week.
> - Rollback: switch off the `holds-on-return` flag. The migration is additive, so no schema rollback is needed.

*Why agents benefit:* an agent implementing the plan adds the metrics, logs and flags operations will need, instead of leaving them for later. A reviewer can check that the rollback really works without the author present.

### Deviation log

Where the implementation departed from the plan as written. This is not a section in the body: it is the set of `deviation` entries in the review log, which kalka keeps in order and never loses.

Record a deviation as soon as it happens:

```sh
kalka comment plan.md --anchor scope --kind deviation \
  -m "Also changed the renewal endpoint: it ignored open reservations."
```

*Why agents benefit:* the plan stays the agreed reference, and the log says what changed and why. The next agent, or the reviewer, sees both, instead of a plan silently rewritten to match the code.

## Goals

Plans can form a tree. A *plan node* (an epic, say) holds goals and invariants; the blueprints below it hold goals of their own and are what gets implemented. kalka has no level names: one edge, `kalka_parent`, any depth, and one kind of goal at every level. All of it is optional, and a single blueprint may hold goals, invariants and a trace together.

A child names its parent by the parent's `kalka_id`:

```yaml
kalka_parent: 8d1c0f2a-4b7e-4c39-9a51-2e6f0b3d7c11
```

A plan node declares its goals in the domain's business language:

````markdown
```goals
goal G1: The queue head learns that a copy is waiting for them
goal G2: A held copy is not lent to anyone else
```
````

**Leaf goals are the acceptance criteria.** A goal nothing below realizes is where acceptance is said: one concrete case per goal, written as the outcome that is true when it is done. Leave the steps (given, when, then) to the test. A story's goals name the goal they serve with `realizes`:

````markdown
```goals
goal AC1: When a copy whose title has two open reservations is returned,
    the queue head gets one email and the second member gets nothing
  realizes parent#G1
goal AC2: A copy returned with no open reservation goes back on the shelf
  realizes parent#G2
```
````

- A goal realizes a goal of its own document (`realizes G1`) or of a plan node above (`realizes parent#G1`: the nearest plan node above with a goal of that name). It may name several. A goal that leads back to itself is an error (`P009`).
- A goal's state is computed, never written: *claimed* (a goal or a trace step realizes it) or *unclaimed*. kalka cannot tell whether anything is implemented or tested, and never says so; the tracker, git and CI do.
- An unclaimed goal is a warning (`P010`) only where something is meant to realize it: the document has documents below it, or a trace. In a document with neither, the goals are the acceptance level, and need nothing below them.
- A team document also has an approval state, computed from its review log: *draft*, *approved vN* or *changed since approved vN*. The owner approves with `kalka approve <file>`; never write it by hand.
- In a trace, a step of the first lane may name the goal it reaches with `realizes AC1`. One chain then runs from the epic's goal through the goals below it and the steps to code with a `ref`.

*Why agents benefit:* the goals above a blueprint say why it exists, and its leaf goals say when it is done. An agent that reads `kalka context` before starting works toward the epic's goals instead of only the words of one story, sees which sibling story already claims a goal, and a reviewer sees at once which goal nothing claims yet.

## Invariants

What must always hold, in an `invariants` block. Write them while planning, not while reviewing.

````markdown
```invariants
invariant N1: A copy on hold is never put back on the shelf
  why the queue head would lose it

invariant N2: A member who cancels a reservation while a hold is created gets no email
```
````

- `invariant <name>: <statement>`: one sentence saying what holds, not what the code does or how it is tested. `why` says why it must hold.
- The plan answers for its own invariants, for the ones its trace steps `guards` (a domain's as `<domain>#<name>`, a plan node's above as `parent#<name>`), and for its `for` items. Do not list other invariants it only touches.
- In a trace, the step that keeps an invariant true names it with `guards`, in the lowest lane that shows it. With a trace, an own invariant no step guards is a gap (`I004`). How an invariant is tested belongs in the tests.
- Inherited invariants (from the plan nodes above) may not be loosened or removed: do not give an invariant of your own the name of an inherited one (`P011`).

*Why agents benefit:* an agent cannot know which properties matter most to the team. Invariants written up front become the tests the agent writes first, and tell the reviewer where to spend their attention instead of rereading everything.

**What the plan does to a domain.** The plan's own invariants and terms hold for its work and end with it. To change a domain, write a block whose first line is `for <domain node>`, and name items as the node names its own: an item with a name the node has changes it, any other is new, and `retires` removes one, an invariant by its name, a term by its name.

````markdown
```invariants
for library.loans

invariant N1: Online and desk renewals give the same due date
invariant L3: A loan is renewed at most three times
retires L5
```
````

`kalka check` labels each item with what it does to the node at the pinned version (`A006`): new, changes it (with the text it has now), or retires it (with the text it removes). Read the labels: a name you meant as new that the node already has is a change. `retires` outside a `for` block is an error (`A002`). Approving the blueprint proposes the items to the node's owner, who adopts or declines each; `A007`–`A010` say what became of each item. An adopted item keeps the plan's name unless the owner gives another. Once it is released, reference it in the domain rather than copying it. A `for` block may name a new child of a node on the path, `for library.renewals`: approving asks the owners of the team it would live in to found it.

## The kalka language

Every typed block is written in one line-oriented language, readable as plain text:

- A header line starts in column 0: an item `<keyword> <name>: <text>` (`step B1: A member returns a copy`), or a section `<keyword> <text>` (`lane business`).
- An attribute line is indented by exactly two spaces: `<keyword> <value>`. There is no third level.
- A line indented by four spaces continues the text above it, joined with one space. A list is a repeated keyword (`alias patron`, then `alias reader`); there is no `and`.
- Keywords are lower case, singular and whole words (`goal`, `realizes`), and come only at the start of a line. Never put a colon after a keyword: `why because`, not `why: because`.
- Free text may hold commas, colons and quotes; nothing needs escaping or quoting.
- Names (`goal`, `invariant`, `step`) start with a letter and use letters, digits, `-` and `_`, at most 32 characters. A `term` may hold spaces and ends at the first `: `. Goals, invariants, steps and terms share one set of names in a document (`S018`).
- References: `<name>` within the document, `parent#<name>` for the nearest plan node above with that name, `<domain>#<name>` for a domain node (`library.reservations#R1`). Every reference, in a block or in prose, shows the item's text, where it comes from and its state on hover, and goes there on a click.
- No tabs and no comments: say it in the prose around the block. A keyword of your own starts with `x-` and is ignored.
- The fence names the block and nothing else: `goals`, not `goals v2`.
- Do not drift into familiar formats: no `Scenario:` or `Given` (Gherkin), no `- id:` or `lanes:` (YAML). `kalka check` reports them with the form to write (`S010`).

## Trace blocks

A trace block shows one process at one or more levels (lanes), most abstract first, and links the levels. kalka draws it and, with two lanes or more, lists where the levels differ. Write one when a plan describes a pipeline or algorithm in words and the reader needs to find it in the code.

*Why agents benefit:* the next agent finds the code for each step of the plan without searching, and the reviewer sees at once which code steps the plan never mentioned.

````markdown
```trace
lane business

step B1: A member returns a copy at the desk
  next B2
step B2: The queue head is told the copy waits for them
  realizes AC1

lane code

step C1: Record the return
  next C2
  realizes B1
  ref gh:src/loans/returns.py#L30-L77
step C2: Send the hold email
  realizes B2
  ref gh:src/holds/notify.py#L9-L40
```
````

**Format**

- Fence the block as `trace`.
- A `lane <name>` line opens each lane, most abstract first; the steps of a lane follow it, in the order things happen. One lane is enough when there is one level to show.
- `step <name>: <text>` is one step; its attributes are indented below it: `next`, `back`, `realizes`, `ref`, `guards`, `requires`, `ensures`, `ends`, `changes`, `why`, `change`. Do not invent other keywords; one of your own must start with `x-`.

**Content**

- Each lane describes the *same* process. The top lane is how a user or the business would tell it; the bottom lane is what the code does. Add a middle lane only if the reader needs it.
- The step's text is one short line saying what happens. Keep it under 100 characters.
- Describe the code as it is, including the steps nobody asked for: guards, retries, caches, batching, clean-up. Do not leave a code step out to make the lanes match, and do not add `realizes` to a step that implements nothing above it. The differences are what the reviewer needs.
- A step that realizes nothing gets a `why`.
- Every step in the bottom lane gets a `ref` to the lines it describes, unless it is `change new`. A reference no plugin could resolve is listed as *unresolved*.
- `next` names what follows in the same lane, one per line. For a branch, add a label after `: ` saying when each edge is taken:

  ```text
    next C3: queue not empty
    next C5: queue empty
  ```

- A loop or retry is a `back` on the step where the flow returns, with a label saying when: `back C1: while pages remain`. `next` must never lead back to an earlier step. What a step needs must hold every time round: where the loop ends a condition, a step in it makes it true again, or the loop returns to the step that does.
- `realizes` names steps in lanes above. In three lanes, link each step to the lane directly above where you can; do not also link it to the top lane.
- A step of the top lane that reaches a goal names it with `realizes`.
- A step that keeps an invariant true names it with `guards`: the document's own by name, a plan node's above as `parent#<name>`, a domain's as `<domain>#<name>`. Put it on the step where the property is enforced, in the lowest lane that shows it.
- When a step relies on what an earlier one did, name the fact: `ensures returned: the loan is closed` on the step that makes it true, `requires returned` on the one that needs it. Write the text once. Use the same name in a lower lane for the step that provides it. kalka then lists a fact not established on every route (*unestablished*), with one route on which it is not true, and a promise no lower step keeps (*dropped*). Leave out facts nobody relies on. Where a step makes a fact untrue, such as a hold that expires, write `ends held` on it: a later step that still needs the fact is then listed too. kalka does not notice an end you leave out. `kalka check`, `kalka context` and the app name a finding by its class (`unestablished`, `dropped`, `unguarded-change`, `partly-reached`) and use the keywords as you wrote them, so search the file for the word you see. A route in a finding, `H1 → H2 → back H1`, is one example of where the problem happens: follow it step by step. There may be other routes with the same problem, so check again after a fix.
- A step that modifies something the glossary names says so, `changes loan`. kalka lists the invariants that mention it and that the step does not guard (*unguarded-change*): add `guards` for each one the step must keep.
- When the trace describes a plan, mark what the plan does: `change new`, `change modified` or `change removed`. Leave unchanged steps unmarked. Keep removed steps in the flow where they are today.
- Aim for 20 steps or fewer in a block; 40 is the limit. For a larger process, put an overview block under one heading and one block per phase under its own heading, and repeat the last step of a phase as the first step of the next.

**Names**

Reviewers' comments are attached to step names. When you change an existing trace:

- read the existing block first and keep the name of every step that is still the same step, even if its text changes or it moves;
- give a new step a name not used in the document; do not renumber the others to make room;
- do not give a deleted step's name to a different step: a comment on the old one would read as a comment on the new;
- use a different prefix per lane and per block (`B1…`, `C1…`): steps and conditions share the document's one set of names.

**Check**

Run `kalka check <file> --json` after writing. Fix every error (the block is shown as plain code until you do) and read every warning. Then read the divergence list: each item should be something true about the code. If one is an artefact of how you wrote the trace, fix the trace; if it is real, leave it, and make sure the step's `why` explains it.

Renaming the heading above a block detaches the comments on its steps, as it does for comments on a section.

## Domain documents

A domain document (`kalka_kind: domain`) holds a team's shared language and what must always hold. Blueprints rest on one released version of it, named in their `kalka_parent: <team>/<domain>@v<N>`, and kalka links their text against that version. A domain document says what holds, in the domain's words; it points at no code (a step `ref` in it is `D011`). Code references belong to the blueprints, which pin the commit they were written against.

**The domain tree.** Domains form a tree: a root domain, its subdomains, theirs and so on. The tree may span teams: a product team's subdomain can pin a domain team's node, `kalka_parent: platform/library@v2`. Where nodes of two teams on your paths share a name, write references with the team, `platform/library#L1` (`D010`). A name is a path, `library.reservations`, and starts with its parent's name. A subdomain pins its parent's version:

```yaml
kalka_kind: domain
kalka_domain: library.reservations
kalka_parent: team-lending/library@v2
```

A subdomain's text is linked against its whole path, so it writes in its parent's words. A new parent version bumps nothing below it: the subdomain shows "newer parent" (`D005`) until its owner moves the pin. A subdomain only adds words and invariants; redefining an inherited term is an error (`D006`). To narrow an inherited term, write an invariant that says so in the inherited words; the term's hover lists the invariants that mention it:

````markdown
```invariants
invariant R2: A loan of a copy whose title has open reservations cannot be renewed
  why renewing would keep the queue waiting indefinitely
```
````

When two branches need different meanings of one word, use two terms, or move the term down into each branch. A top-level blueprint may name several domain nodes, as a list `kalka_parent: [team-lending/library.reservations@v1, team-lending/library.fines@v1]`; where two of them define a word differently, write it qualified, `library.reservations#hold` (`D009`).

**Glossary.** Define the terms in one or more `glossary` blocks:

````markdown
```glossary
term copy: One physical item of a title that can be lent
  form copies
  alias item
  alias book

term queue head: The member whose reservation is first in the queue
  see queue
  see member
```
````

- `term <word>: <definition>`: the word the team uses, and one sentence a reader sees on hover. `form` lines are other forms of the same word (plurals); `alias` lines are words people also use that the plan should not (each use is a warning). `see` names related terms of the same glossary or of a domain above it.
- A word names one entry: the same term, form or alias in two entries is an error.
- Matching ignores case and works on whole words; a term interrupted by markup does not match. Code, link targets and the frontmatter are never matched.
- To rename a term, write the new term in a `for` block, give the old word as an `alias` if people should stop using it, and `retires` the old term.

**A plan's own words.** A blueprint may define its own words in a `glossary` block. kalka links and checks the plan against them together with its domain path's; they only add, so redefining a word of the path is an error (`D006`). To change or add a domain word, write it in a `for <domain node>` block, as for invariants.

**Invariants.** List them in an `invariants` block, as in a plan but without `for` or `retires`. Blueprints reference them as `<domain>#<name>`. When the owner releases a version that changes or retires an invariant or adds an alias, kalka lists the held blueprints that rely on it.

## When to split off a seed

A *seed* is a small document (`kalka_kind: seed`) holding an idea split off from a team document that is growing. Split one off when:

- the work needs a module outside the plan's scope;
- a deviation turns out to be a feature of its own;
- a reviewer's comment raises something worth doing, but not now.

In kalka, "Create seed" on a deviation entry, or `kalka seed <file> --from <entry id> --title "<title>"`, writes the seed with its problem and why it was split off, and records a `budded` entry in the document it came from: that entry is the link between the two. The seed waits in the team's pre-backlog until its owner promotes it.

## Check before handing over

Run `kalka check --json <file>` before you hand a blueprint over, and again after every change:

```sh
kalka check --json plan.md
```

Each diagnostic has a rule id and its title, a severity, a line and a message saying what to write instead; some carry a `fix` with the replacement text. The severity says what to do:

- `blocking` and `error`: fix it.
- `warning`: fix it, or make sure the plan says why it stays.
- `unchecked`: a rule could not run; point `--domain` at what the message names.
- `note`: nothing; it tells you something about the document, such as what became of an item you proposed.

`kalka check --explain <id>` says what a rule means and why it exists. kalka never rewrites the file for you.

The exit code is 0 when there is nothing to fix, 1 for blocking diagnostics or errors, 2 for warnings only. kalka check reads the domain versions and plan nodes it needs from the files it is given and from the local kalka folder; when they are elsewhere, point `--domain` at a document or a folder. A domain version that is not there is reported once (`R001 Domain version not here`, `D001 Domain path not here`), and the rules that need it are not run.

### Rules

<!-- rules -->

#### Frontmatter (F)

| Rule | Severity | What it means |
|---|---|---|
| `F001` | blocking | **Frontmatter never closed.** The file opens frontmatter with `---` and never closes it, so all of it is read as body. |
| `F002` | error | **Format not read.** `kalka_format:` names a format this kalka does not read: anything but 1. The typed blocks are shown as code. |
| `F003` | blocking | **kalka_id is not a UUID.** `kalka_id:` is not a version 4 UUID. |
| `F004` | blocking | **Team document has no owner.** The document has a `kalka_id:` and a `kalka_team:` but no `kalka_owner:`. Either alone needs no owner: an id names a document of a project folder for `kalka_parent`, a team names the team of a domain copied into a repository. |
| `F005` | blocking | **Owner is not an email address.** `kalka_owner:` is not an email address. |
| `F006` | note | **Not published.** The document has no `kalka_id:`: it is in no team yet, and publishing gives it one. |
| `F007` | warning | **Domain name missing or malformed.** A domain document (`kalka_kind: domain`) has no valid `kalka_domain:` name: segments of lower-case letters, digits and dashes, a subdomain's joined by dots. |
| `F008` | warning | **Domain version is not a number.** `kalka_version:` of a domain document is not a positive number. |
| `F009` | error | **Domain named parent.** A domain document is named `parent`, the reserved name of the parent plan node in references. |
| `F010` | warning | **kalka_parent malformed.** An item of `kalka_parent:` is not what the document can name: a blueprint names a parent plan node by its `kalka_id`, or domains as pins `<team>/<domain>@v<N>`; a domain document names the version of its parent domain, `<team>/<domain>@v<N>`. A document that belongs to no team can also name a domain without a version, `<domain>`. The item is ignored. |
| `F011` | warning | **kalka_domain on a blueprint.** A blueprint has `kalka_domain:`, which is a domain document's own name; it is ignored. A blueprint names the domains it rests on in `kalka_parent:`. |
| `F012` | warning | **Issue link malformed.** `kalka_issue:` is not `<scheme>:<issue>`: a plugin scheme, a colon and the issue's key, with no spaces. |
| `F013` | note | **Issue scheme without a shipped plugin.** `kalka_issue:` names a scheme no plugin shipped with kalka handles; a plugin installed for it may. |
| `F014` | warning | **Archive time malformed.** `kalka_archived:` is not a UTC time; the blueprint is not treated as archived. |

#### The body and the review log (B)

| Rule | Severity | What it means |
|---|---|---|
| `B001` | blocking | **File cannot be read.** The file cannot be read, is not UTF-8 text kalka can parse, or is over the limits (2 MiB). |
| `B002` | blocking | **Body ends inside an open block.** The body ends inside an unclosed code fence or HTML block. |
| `B003` | warning | **Second review log heading.** A second `## Review log` heading is ordinary body text; only the first is the review log. |
| `B004` | warning | **Unparsed text in the review log.** Text in the review log is not an entry; it is kept as it is but takes no part in review. |
| `B005` | warning | **Edited entry.** An entry's id no longer matches its content: it was edited after it was written. |
| `B006` | warning | **Entry appears twice.** The same entry appears more than once in the log. |
| `B007` | blocking | **Entry too large.** An entry's body is larger than 64 KiB. |
| `B008` | blocking | **Entry opens a fence it never closes.** An entry body opens a code fence and never closes it. |
| `B009` | warning | **Heading inside an entry.** Headings inside an entry must be level 4 or deeper. |
| `B010` | warning | **Comment on a removed section.** An entry is anchored to a section, trace step or invariant that is no longer in the body. |
| `B011` | note | **Comment on an earlier version.** An entry was written against an earlier text of the body. |

#### The kalka language (S)

| Rule | Severity | What it means |
|---|---|---|
| `S001` | error | **Tab in a block.** A line of a typed block holds a tab. The fix replaces each tab with two spaces. |
| `S002` | error | **Keyword not in lower case.** A keyword is written with capitals. The fix writes it in lower case. |
| `S003` | error | **Colon after a keyword.** A keyword is followed by a colon, as in YAML. The fix removes the colon. |
| `S004` | error | **Wrong indentation.** A line is indented by something other than nothing (a header), two spaces (an attribute) or four spaces (the text above, continued). Four spaces with no text above to continue, after a reference for instance, is this error too. |
| `S005` | error | **Header line incomplete.** A header is not `<keyword> <name>: <text>` (an item) or `<keyword> <text>` (a section): the name, the colon or the text is missing. |
| `S006` | error | **Attribute with no item.** An indented attribute line comes before any item it could belong to. |
| `S007` | error | **Empty value.** A keyword has no value after it, or a label after `: ` is empty. |
| `S008` | error | **Keyword on the wrong level.** An attribute keyword starts a line in column 0, or a header keyword is indented. |
| `S009` | error | **Reference with spaces.** A keyword of type reference has a value with spaces, or several references on one line. |
| `S010` | error | **Familiar format instead of the kalka language.** The block drifts into a familiar format: Gherkin (`Scenario:`, `Given`, `When`, `Then`, `And`) or YAML (`- id:`, `lanes:`). The message, and where it can a fix, shows the form to write. A scenario is said as a goal, the outcome that is true when it is done, and its steps are left to the test. |
| `S011` | error | **Comment in a block.** A line of a typed block starts with `#` or `//`. |
| `S012` | warning | **Word after the block kind.** The fence names the block and something more, such as a version. The block is read all the same; the fix removes the word. |
| `S013` | warning | **Unknown keyword.** A line starts with a word that is not a keyword of the block and does not start with `x-`; the line, and for a header its attributes, is ignored. The message names the nearest keyword. |
| `S014` | error | **Keyword written twice.** A keyword that takes one value (`why`, `ref`, `change`) appears twice under one item; the second is ignored. |
| `S015` | error | **Value not one of the allowed words.** A trace step's `change` is not `new`, `modified` or `removed`. |
| `S016` | error | **Not an id.** The name of an invariant, goal or step is not an id: a letter, then letters, digits, `-` and `_`, at most 32 characters. Or an invariant or a term is named as a reference, `library#L3`: in a `for` block, too, an item has its plain name, since the block says whose it is. |
| `S017` | error | **Empty block.** A typed block has no items. |
| `S018` | error | **Name used twice.** Two items of the document have one name: goals, invariants, trace steps, conditions and terms share one set of names, so a reference names one thing. A term clashes with an id regardless of case. Two steps of one trace block are T009. |

#### Trace blocks (T)

| Rule | Severity | What it means |
|---|---|---|
| `T001` | error | **Wrong number of lanes.** More than 5 lanes. A trace has 1 to 5, most abstract first; with one lane it tells a process once and has nothing to compare. |
| `T002` | error | **Bad lane name.** A lane name is longer than 40 characters, or a lane is opened twice. |
| `T003` | warning | **Empty lane.** A lane has no steps. |
| `T004` | warning | **Lane in pieces.** The steps of a lane fall into groups that no `next` or `back` edge joins. A group of removed steps only does not count. |
| `T005` | error | **Step before any lane.** A step comes before the first `lane` line. |
| `T006` | error | **No steps.** The block has lanes and no steps. |
| `T007` | warning | **Many steps.** More than 20 steps. |
| `T008` | error | **Too many steps.** More than 40 steps. |
| `T009` | error | **Step id used twice.** Two steps have the same id. |
| `T010` | warning | **Ids differ only in case.** Two ids of the document, of goals, invariants, trace steps or conditions, differ only in letter case. They are two names; a reference is written in the letters of the one it means. |
| `T011` | warning | **Text too long.** A step's text longer than 100 characters, `why` longer than 300, or a label longer than 40. |
| `T012` | warning | **Step without why.** A live step outside the first lane realizes nothing and has no `why`. |
| `T013` | error | **Unknown step named.** `next`, `back` or `realizes` names an id that is not a step of the block, nor, for `realizes`, a goal. |
| `T014` | warning | **Id named twice.** An id is named twice by one keyword of a step. |
| `T015` | error | **Edge across lanes.** `next` or `back` names a step in another lane. |
| `T016` | error | **Step follows itself.** `next` names the step itself. |
| `T017` | error | **Cycle in next.** The `next` edges form a cycle. |
| `T018` | error | **back goes forward.** `back` names a step that is neither the step itself nor one before it. |
| `T019` | warning | **Some branches unlabelled.** A step has several `next` edges and only some have a label. |
| `T020` | error | **realizes names nothing above.** `realizes` names a step that is not in a lane above, or a step below the first lane names a goal, `G1` or `parent#G1`. |
| `T021` | warning | **Redundant realizes.** A step realizes a step directly and also through another step it realizes. Steps with `change removed` do not count. |
| `T022` | warning | **ref is not scheme:payload.** `ref` is not of the form `scheme:payload`. |
| `T023` | warning | **Trace without a heading.** The block has no heading above it, so its steps cannot be commented on. |
| `T024` | warning | **Unlabelled back.** A `back` edge has no label. |
| `T025` | warning | **Condition declared twice.** A condition of `requires`, `ensures` or `ends` is given a text a second time in the block; the second text is ignored. |
| `T026` | warning | **changes names no term.** A `changes` value matches no term, form or alias of the glossary on the document's knowledge path. Not run when a document on that path is not here. |
| `T027` | note | **Condition without text.** A condition is named in `requires`, `ensures` or `ends` and no line of the block says what it means. |
| `T028` | warning | **Condition required and ensured.** A step names one condition under both `requires` and `ensures`. |
| `T029` | warning | **Condition ended and ensured.** A step names one condition under both `ends` and `ensures`. The condition counts as true after the step. |

#### Glossary (G)

| Rule | Severity | What it means |
|---|---|---|
| `G001` | error | **A word names two glossary entries.** A term, form or alias is the same (ignoring case) as a term, form or alias of another entry of the document. |
| `G002` | error | **Term too long.** A term is longer than 60 characters. |
| `G003` | warning | **Too many terms.** The glossary has more than 500 terms; the rest are not read. |
| `G004` | warning | **Definition too long.** A definition is longer than 400 characters. |
| `G005` | warning | **see names an unknown term.** `see` names a word that is not a term of the same glossary, or of a domain above it. |
| `G006` | warning | **Alias used instead of the term.** The text uses an alias of a glossary term; the diagnostic offers the term as a replacement. |
| `G007` | note | **Release would make held blueprints use an alias.** Shown to a domain owner releasing a new version: a held blueprint uses, as a word, an alias the new version introduces. |

#### Invariants (I)

| Rule | Severity | What it means |
|---|---|---|
| `I001` | warning | **Too many invariants.** The document has more than 100 invariants; the rest are not read. |
| `I002` | warning | **Statement too long.** An invariant's statement is longer than 300 characters. |
| `I003` | error | **Invariant reference does not resolve.** A `guards` line names an invariant that does not exist: an unknown id, `parent#<id>` that no plan node above has, or a domain that is not on the path from the pinned domain node to the root. In a story whose epic is not here, references to domains are not judged. |
| `I004` | warning | **No trace step guards the invariant.** The document has a trace, and no step lists one of its own invariants under `guards`. A step with `change removed` does not count. Held back while a trace of the document has an error, since the guard may be in it. Another document's invariant is the plan's concern only where a step guards it. |
| `I005` | note | **Referenced invariant removed in a newer domain version.** A blueprint references a domain invariant that a newer version of the domain no longer has. Also shown to the domain owner releasing that version, listing the held blueprints concerned. |

#### Plan graph and goals (P)

| Rule | Severity | What it means |
|---|---|---|
| `P001` | error | **Parent plan node not found.** `kalka_parent:` names a document that is not here, or a plan node further up names one that is not. |
| `P002` | unchecked | **Plan graph not checked.** Only the files checked were read, with no folder to look plan nodes up in, and a parent, an ancestor or the children the rules need are not among them, so those rules were not run. Or a document below has a trace with an error, so whether its steps realize a goal is not known. |
| `P003` | error | **Parent cycle.** Following `kalka_parent:` from the document leads back to it. |
| `P004` | error | **Two parent plan nodes.** `kalka_parent:` names more than one plan node; only the first is followed. |
| `P005` | error | **Story names domains.** `kalka_parent:` names a parent plan node and domain pins too. A story takes its epic's domains and names none of its own; the pins are ignored. |
| `P006` | error | **parent# with no parent.** The document writes `parent#<id>` and has no `kalka_parent:`. |
| `P007` | error | **realizes names something other than a goal.** A goal's `realizes` names neither a goal of its own document (`G1`) nor one of a plan node above (`parent#G1`). |
| `P008` | error | **realizes names no such goal.** `realizes <id>`, on a goal or a step of the first lane of a trace, names no goal of its own document; or `realizes parent#<id>` names a goal no plan node above has. `parent#<id>` names the nearest plan node above with that goal; the parent must be here. |
| `P009` | error | **Goals realize each other in a circle.** Following the `realizes` of a document's own goals leads back to the goal it started from. |
| `P010` | warning | **Goal unclaimed.** Nothing realizes the goal, where something is meant to: the document has documents below it whose goals or steps could name it, or a trace whose first lane could. A document with neither is the acceptance level, and its goals get no warning. Held back while a trace of the document, or of one below it, has an error, since a step of it may realize the goal. Reported the same whether the document is a draft or approved. |
| `P011` | error | **Inherited item redefined.** The document defines an invariant with the id of one it inherits from a plan node above it. Or, in a `for` block, it adds, changes or retires an item of a domain node, an invariant or a term, of which a plan node above already says so. |

#### Domain tree (D)

| Rule | Severity | What it means |
|---|---|---|
| `D001` | unchecked | **Domain path not here.** A version on the path from a domain node to the root is not available, so the rules that need it were not run. |
| `D002` | error | **Subdomain name not under its parent.** A domain node's name does not start with its parent's name and a dot. |
| `D003` | error | **Domain parent cycle.** Following the domain nodes' `kalka_parent:` pins leads back to the node, at any of its versions: a node is no part of itself. |
| `D004` | warning | **Inconsistent ancestor versions.** Two domain nodes the document names pin different versions of a common ancestor; the message shows both paths. |
| `D005` | note | **Parent domain newer.** A domain node pins an older version of its parent than the newest held. |
| `D006` | error | **Subdomain redefines a term.** A subdomain, or a blueprint's own glossary outside a `for` block, defines a term, form or alias that a domain on its path already defines, with another definition or with a form, alias or `see` that one lacks. |
| `D007` | note | **Term repeated as is.** A subdomain, or a blueprint's own glossary, defines a term the same way the domain path or a plan node above already does, and adds no form, alias or `see`. |
| `D008` | note | **Siblings share a term.** Two subdomains with the same parent define the same term the same way. |
| `D009` | error | **Word needs qualifying.** The document names several domain nodes, two of them define the same word differently, and the text uses it without saying which: `library.reservations#hold`, or `platform/library#hold` where nodes of two teams share the name. |
| `D010` | error | **Domain name needs its team.** A reference, `for` or `retires` names a domain node by its name alone, and nodes of two teams on the domain paths have that name. |
| `D011` | warning | **Code reference in a domain document.** A trace step of a domain document has a `ref`. |

#### for blocks and adoption (A)

| Rule | Severity | What it means |
|---|---|---|
| `A001` | error | **for misplaced.** `for` is not the first line of its block, or a block has two; the line is ignored. |
| `A002` | error | **retires outside a for block.** A `retires` line is in a block without `for`; it is ignored. |
| `A003` | warning | **Blueprint-only keyword in a domain document.** A domain document's glossary or invariants block uses `for` or `retires`, which say what a blueprint does to a domain; they are ignored. |
| `A004` | error | **for names a node off the path.** A `for` block names a domain node that is neither on the blueprint's domain path nor a new child of a node on it; or it names a child that exists here already, off the path, which it would found a second time. A bare new child is in the blueprint's own team; one of that name in its parent's team is reported too. |
| `A005` | error | **retires names nothing.** `retires` names an item the node of its `for` block does not have at the pinned version: an invariant by its id, a term by its name. |
| `A006` | note | **What a for item does.** Each item of a `for` block, labelled by what it does to the node at the pinned version: new (a name the node does not have), changes (a name it has, with the text it has now), or retires (with the text it removes). |
| `A007` | note | **Proposal open.** An item of a for block was proposed to its domain, and the owner has not decided yet. |
| `A008` | note | **Adopted, not released yet.** The domain's owner adopted an item of a for block; no release of the domain carries it yet. |
| `A009` | note | **Adopted and released.** An item of a for block was adopted by the domain's owner, and a release of the domain carries it; the message names its id there. |
| `A010` | note | **Declined.** The domain's owner declined an item of a for block, with the reason when one was given. |

#### References to other documents (R)

| Rule | Severity | What it means |
|---|---|---|
| `R001` | unchecked | **Domain version not here.** A domain version the blueprint rests on (its `kalka_parent:` pins, or its epic's) is not available, so the glossary, invariant and domain-tree rules that need it were not run. |
| `R002` | note | **Newer domain version.** A newer version of the referenced domain node is available, and it changes a term or an invariant the document uses. A newer version that changes nothing the document uses is not reported. For a domain without a version, in a project folder, `kalka check --base <commit>` reports what changed since that commit. |
| `R003` | note | **Domain moved.** A pin names a domain whose document moved to another team; the old versions keep resolving where they are kept. The fix repins to the first version in the new team. |
| `R004` | warning | **Reference does not resolve.** With --with-plugins: a trace `ref` has no plugin or does not resolve. |
| `R005` | warning | **Referenced lines changed.** With --with-plugins: a plugin warns about a reference, for example that its lines changed since the plan was written. |

<!-- /rules -->

## A skeleton

````markdown
---
kalka_owner: dana@example.org
kalka_parent: 8d1c0f2a-4b7e-4c39-9a51-2e6f0b3d7c11
kalka_issue: jira:DEV-123
---

# Return creates a hold

## Context
## Scope
## Goals

```goals
goal AC1: …
  realizes parent#G1
```

## Plan

```invariants
invariant N1: …
```

## Critical sections
## Operations
````

A story under an epic names the epic in `kalka_parent`, as here; a top-level blueprint names its domain pins there instead. The review log is added by kalka when the first comment arrives.
