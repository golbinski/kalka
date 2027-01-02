# Samples

## Real projects

Plans of eleven projects that people use: what plans look like for real code, and what kalka says about them.

| Sample | What it is about | Look at it for |
|---|---|---|
| [healthchecks](healthchecks/README.md) | Alerts that must not be sent twice | what `kalka check` finds in a change that was really made, and undone a year later |
| [certmagic](certmagic/README.md) | Saving a certificate and its key | the question `kalka what-if` asks about a step that can stop halfway |
| [seastar](seastar/README.md) | A framework for fast servers, whose threads sleep without missing a message | a large system: a tree of eleven domains with 69 rules, plans for four open feature requests that rest on it, and a walkthrough that explains the hardest part stop by stop |
| [agnesse](agnesse/README.md) | Test runs that wait for something that never comes | two gaps found in current code, not in its history |
| [hermes-agent](hermes-agent/README.md) | Scheduled jobs that must run once, not twice and not never | rules taken from a project's documentation, and two places where its code does not keep them |
| [beads](beads/README.md) | Agents that take work, hand it over, and sometimes die | a plan written before the code was opened: three questions from kalka, and the answers |
| [codex-rewind](codex-rewind/README.md) | Going back to an earlier prompt, with the files | a plan for a feature that does not exist yet: steps marked as new, and an order that kalka helped to find |
| [conan](conan/README.md) | A download that is killed, and the cache after it | a plan for a change, tried in the code: killed at every step, before and after |
| [quickfixj](quickfixj/README.md) | Trading programs that must not lose an order, or get one twice | the map of a whole part of a program: a plan above five others, a domain with a subdomain, two walkthroughs, and a change that adds a rule |
| [grpc](grpc/README.md) | One call that ends once, whatever happens on the way | a map of both sides of a large program: two halves with their own words, and four stories. Two open problems are places on it |
| [tanstack-query](tanstack-query/README.md) | When an app asks the server again, and when not | a whole library with many options that act on each other: eleven domains with 75 rules and tables, and a plan for each thing that happens |

Start with healthchecks. It is small.

Open one in the browser, with nothing to install:
[healthchecks](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/healthchecks),
[certmagic](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/certmagic),
[seastar](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/seastar),
[agnesse](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/agnesse),
[hermes-agent](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/hermes-agent),
[beads](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/beads),
[codex-rewind](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/codex-rewind),
[conan](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/conan),
[quickfixj](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/quickfixj),
[grpc](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/grpc),
[tanstack-query](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/tanstack-query).

Or start with a story: [how a shard falls asleep](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/seastar#/walkthrough/sleep-when-idle.md/1), the walkthrough of seastar.

## A lending library

Two invented samples show what a team does with its plans.

| Sample | Look at it for |
|---|---|
| [library](library/README.md) | an epic with two stories, approvals, and a domain with a subdomain |
| [lending](lending/README.md) | versions of a domain, a proposal and its adoption, and what warnings look like |

## On your machine

Open one in the app:

```sh
kalka open samples/seastar
```

Or check it:

```sh
kalka check samples/seastar
```

`kalka samples` opens them all in the app, also when you have no copy of this repository.

## Where the real ones come from

They were written from the projects' public code, documentation and commit messages. In healthchecks and certmagic the outcome was known. The gaps in agnesse and hermes-agent were found while their plans were written. The one in beads was found by asking kalka's question to the code. codex-rewind, conan, one plan of quickfixj and two of grpc describe something that is not built. They contain no code of the projects. The projects' authors did not write or review them. Every `ref` line points to the code at the commit in `base_sha`, so it stays right when the project moves on.

kalka's own design is not here. It is in [design](../design/README.md), and grows with kalka.
