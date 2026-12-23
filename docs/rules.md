# kalka rules

<!-- Generated from internal/rules; run `go test ./internal/rules -update`. -->

Every diagnostic of `kalka check` and of the app has one of these ids (specification 6.17). `kalka check --explain <id>` prints what a rule means, why it exists, and a wrong and a right example. How diagnostics, command errors and exit codes fit together is in [errors.md](errors.md).

The letter is the part of the document a rule is about; the severity says what to do:

| Severity | What it means | kalka check exits |
|---|---|---|
| `blocking` | The file cannot be signed or merged safely: publishing, releasing, transfers, a change of owner and splitting off a seed refuse it. | 1 |
| `error` | The document says something wrong. Publish and Release show it and ask "anyway?". | 1 |
| `warning` | Most likely a mistake. Nothing asks. | 2 (1 with `--strict`) |
| `unchecked` | A rule could not run because what it needs is not here; the message says what is missing. | 0 |
| `note` | A fact about the document, not a problem: shown with `--verbose` and in the app. | 0 |

## Frontmatter (F)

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

## The body and the review log (B)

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

## The kalka language (S)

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

## Trace blocks (T)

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

## Glossary (G)

| Rule | Severity | What it means |
|---|---|---|
| `G001` | error | **A word names two glossary entries.** A term, form or alias is the same (ignoring case) as a term, form or alias of another entry of the document. |
| `G002` | error | **Term too long.** A term is longer than 60 characters. |
| `G003` | warning | **Too many terms.** The glossary has more than 500 terms; the rest are not read. |
| `G004` | warning | **Definition too long.** A definition is longer than 400 characters. |
| `G005` | warning | **see names an unknown term.** `see` names a word that is not a term of the same glossary, or of a domain above it. |
| `G006` | warning | **Alias used instead of the term.** The text uses an alias of a glossary term; the diagnostic offers the term as a replacement. |
| `G007` | note | **Release would make held blueprints use an alias.** Shown to a domain owner releasing a new version: a held blueprint uses, as a word, an alias the new version introduces. |

## Invariants (I)

| Rule | Severity | What it means |
|---|---|---|
| `I001` | warning | **Too many invariants.** The document has more than 100 invariants; the rest are not read. |
| `I002` | warning | **Statement too long.** An invariant's statement is longer than 300 characters. |
| `I003` | error | **Invariant reference does not resolve.** A `guards` line names an invariant that does not exist: an unknown id, `parent#<id>` that no plan node above has, or a domain that is not on the path from the pinned domain node to the root. In a story whose epic is not here, references to domains are not judged. |
| `I004` | warning | **No trace step guards the invariant.** The document has a trace, and no step lists one of its own invariants under `guards`. A step with `change removed` does not count. Held back while a trace of the document has an error, since the guard may be in it. Another document's invariant is the plan's concern only where a step guards it. |
| `I005` | note | **Referenced invariant removed in a newer domain version.** A blueprint references a domain invariant that a newer version of the domain no longer has. Also shown to the domain owner releasing that version, listing the held blueprints concerned. |

## Plan graph and goals (P)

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

## Domain tree (D)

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

## for blocks and adoption (A)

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

## References to other documents (R)

| Rule | Severity | What it means |
|---|---|---|
| `R001` | unchecked | **Domain version not here.** A domain version the blueprint rests on (its `kalka_parent:` pins, or its epic's) is not available, so the glossary, invariant and domain-tree rules that need it were not run. |
| `R002` | note | **Newer domain version.** A newer version of the referenced domain node is available, and it changes a term or an invariant the document uses. A newer version that changes nothing the document uses is not reported. For a domain without a version, in a project folder, `kalka check --base <commit>` reports what changed since that commit. |
| `R003` | note | **Domain moved.** A pin names a domain whose document moved to another team; the old versions keep resolving where they are kept. The fix repins to the first version in the new team. |
| `R004` | warning | **Reference does not resolve.** With --with-plugins: a trace `ref` has no plugin or does not resolve. |
| `R005` | warning | **Referenced lines changed.** With --with-plugins: a plugin warns about a reference, for example that its lines changed since the plan was written. |

