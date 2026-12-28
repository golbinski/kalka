# Errors, diagnostics and exit codes

kalka reports three different things, and each has its own name:

| What | Example | Says | Stops anything? |
|---|---|---|---|
| **Diagnostic** | `warning: goal-unclaimed (MODEL36): goal G3: nothing realizes it yet` | What a *document* says that is wrong, doubtful, or worth knowing. | Only a `blocking` one: publishing, releasing, transferring or reassigning that file, and splitting a seed off it. |
| **Error kind** | `{"error": "only the owner may release this", "kind": "not-owner"}` | Why a *command* was refused. | The command, always. |
| **Exit code** | `3` | How a command ended, for scripts. | — |

They never mix: a document full of errors still syncs, and a refused command says nothing about its document's diagnostics.

## Diagnostics

Every diagnostic has the name of its rule with its id, a severity, a message saying what to write instead, and where it is. kalka check prints it as:

```
plan.md:18: warning: goal-unclaimed (MODEL36): goal G3: nothing realizes it yet; …
```

The app shows the same, under *Checks* on the document.

**The name** says what is wrong. **The id** is a category and a number, short and exact to look up. The category says where to look for the fix:

| Category | The question | Described in |
|---|---|---|
| `SYNTAX` | Is the block **written** the way the language wants? | [language.md](language.md) |
| `MODEL` | Does what the plan **says** hold together: its names and words, the flow, the links? | [language.md](language.md), [trace.md](trace.md), [core-model.md](core-model.md) |
| `DOC` | Is the **document** in order: its frontmatter, parents, versions, proposals and review log? | [documents.md](documents.md) |

A rule is placed by the first of these that fits:

1. It is about what kalka administers, which is the file itself, a `kalka_` key, a version, a proposal or the review log: `DOC`.
2. It can be decided by reading the lines of one block, without asking what they mean: `SYNTAX`.
3. Everything else: `MODEL`.

So every `blocking` rule is in `DOC`: only the document's own state can make it unsafe to sign.

`kalka check --explain` takes a name or an id and prints what the rule means, why it exists, and a wrong and a right example; it also takes a class of divergence, such as `dropped`. [rules.md](rules.md) lists them all.

**The severity** says what to do, whatever the rule:

| Severity | What to do | Counts as a problem |
|---|---|---|
| `blocking` | Fix it: the file cannot be signed or merged safely, so publishing, releasing, transfers, a change of owner, splitting off a seed and merging refuse it. | yes |
| `error` | Fix it: the document says something wrong. Publish and Release show it and ask "anyway?". | yes |
| `warning` | Look at it: most likely a mistake. Nothing asks. | yes |
| `unchecked` | Point kalka at what is missing (`--domain`, the folder): a rule could not run. | no |
| `note` | Nothing: a fact about the document, such as what became of an adopted item or that a newer domain version exists. | no |

Problems count in "N places need attention" and in kalka check's exit code. Unchecked rules and notes are listed after them; kalka check prints notes only with `--verbose`. The divergences of a trace ([trace.md](trace.md), 5) are not diagnostics and never change kalka check's exit code. It always prints them, but for *expanded*, which it prints only with `--verbose`.

## Error kinds

A command that is refused fails with an error kind. With `--json` it prints `{"error": "...", "kind": "..."}` on stdout; the app shows the message. The kinds are stable:

<!-- error-kinds -->
| Kind | Meaning |
|---|---|
| `not-set-up` | No configuration, or the key of this computer is gone; a daemon command does not start a daemon that would wait for the setup form. |
| `needs-yes` | It cannot be taken back, or not easily, and nobody could be asked: say `--yes`. |
| `entries-missing` | The file lost entries of its review log, a released version among them, and kalka could not put them back. Sync with a member who has them, or restore an earlier copy. |
| `not-running` | No daemon, and `--no-start` said not to start one. |
| `paused` | `join` while paused. |
| `no-shell` | `ui/show` with no desktop shell attached. |
| `format` | The file does not parse or is over limits (6.9). |
| `duplicate` | Two files hold this `kalka_id` (14). |
| `no-team` | The command needs a team and none is held. |
| `unknown-team` | No held team has that name or hash. |
| `ambiguous-team` | Several teams match; give the hash. |
| `project-gone` | The project folder is not there any more (spec 14.1): bring it back, or forget it in the switcher. |
| `project-unknown` | No project folder that was opened here has this id (spec 14.1): open the folder again. |
| `read-only` | The document lies in a project folder, which kalka only reads (spec 14.1): change it in the repository and review it in a pull request. |
| `not-member` | The person is not a member of that team (or you are not). |
| `not-team-owner` | Only a team owner may do this. |
| `not-owner` | Only the document's owner may do this; a team owner reassigns first (7.4). |
| `last-owner` | The change would leave the team without an owner. |
| `team-name-taken` | You already hold a team of that name; a member holds one team of a name (19.2). |
| `in-personal` | The document is in Personal; publish it first. |
| `not-shared` | The file lies in a team folder but is not a team document. |
| `disputed` | Ownership is disputed; a team owner reassigns first. |
| `text-missing` | A release refused: the latest version's text has not arrived on this computer (7.3). |
| `domain-exists` | The team already holds a document for that domain. |
| `not-approved` | A blueprint is proposed from its approved version; it has none. |
| `domain-not-held` | No released document of that domain is held here. |
| `already-decided` | The proposal was decided or superseded already. |
| `adopt-conflict` | An adopted item clashes with the domain: the id or term exists, or the changed item is gone. |
| `nothing-proposed` | A proposal would hold no items. |
| `open-proposals` | A domain moves only when every proposal on it is resolved. |
| `founding-unreachable` | No log the target team holds can carry the request to found a subdomain: propose it from a blueprint in that team. |
| `kalka-key-edited` | A release refused: `kalka_` keys were changed by hand; `kalka meta --undo` restores them (6.20). |
| `no-approval` | Seeds, domain documents and tombstones have no approval state (6.18). |
| `transfer-pending` | A transfer of this document is already pending. |
| `transfer-decided` | The transfer was already accepted, declined or withdrawn. |
| `unknown-transfer` | No pending transfer has that id. |
| `invite-token` | The link or token does not parse. |
| `invite-expired`, `invite-used`, `invite-email` | The invite has expired, was used, or names another email. |
| `rendezvous-mismatch` | The invite names another rendezvous server. |
| `rendezvous-silent` | The server to switch to did not answer; `--force` (or *Switch anyway*) switches regardless. |
| `no-plugin` | No plugin is installed for that scheme (10.2). |
| `no-plugin-settings` | The plugin has no settings that can be changed this way, or a form this kalka cannot show (10.6). |
| `plugin-value` | A value does not fit the plugin's form; `fields` says which. The plugin was not asked. |
| `plugin-rejected` | The plugin refused the settings and stored nothing; `fields` carries its messages. |
| `plugin-failed` | The plugin crashed, timed out, or answered with something else than the protocol says. |
| `error` | Anything else (a file that cannot be read, a network failure); the message says what. |
<!-- /error-kinds -->

## Exit codes

The same for every `kalka` command:

| Code | Meaning |
|---|---|
| 0 | Success. For `check` and `invariants`: no problems (unchecked rules and notes are allowed). |
| 1 | Failure: the command was refused (an error kind), or `check` and `invariants` found a blocking diagnostic or an error (a warning too with `--strict`), or `doctor` found a failed check. |
| 2 | Warnings only: `check`, `invariants` and `doctor`. |
| 3 | Usage error: an unknown command or option, or an option without its value. |
