# Learn from real projects

Eleven sets of plans about code that people use. Each opens in your browser, with the lines of code beside its steps.

| Open | What it shows |
|---|---|
| [Healthchecks](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/healthchecks) | A change that was really made, and undone a year later. kalka finds in its plan what went wrong. Start here: it is small. |
| [CertMagic](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/certmagic) | A step that can stop halfway, and the question `kalka what-if` asks about it. |
| [Seastar](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/seastar) | A large system: a tree of domains with 69 rules, and plans for four open feature requests that rest on it. It has a walkthrough. |
| [AgNesse](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/agnesse) | Two gaps in code as it is today. |
| [Hermes Agent](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/hermes-agent) | Rules taken from a project's documentation, and two places where its code does not keep them. |
| [Beads](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/beads) | A plan written before the code was opened. kalka asks three questions, and one of them led to a bug. |
| [Rewind in Codex](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/codex-rewind) | A plan for a feature that does not exist yet, and an order of steps that kalka helped to find. |
| [A killed download in Conan](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/conan) | A plan for a change to existing code, with what happened when it was tried. |
| [Sessions in QuickFIX/J](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/quickfixj) | The map of a whole part of a trading library: a plan above five others, two domains, and a change with a story about why the first idea is not enough. |
| [Calls in gRPC](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/grpc) | The map of both sides of a large program, with four stories. Two open problems have their place on it, and for one of them it points to another part than the report. |
| [TanStack Query](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/tanstack-query) | The map of a whole library, known as React Query: a tree of domains with 75 rules, and tables that say what happens when options meet. |

They were written from the projects' public code and documentation. The projects' authors did not write or review them.

## Let one explain itself

In Seastar each thread, called a shard, sleeps when it has no work. Other shards send it messages. What if one comes just while it falls asleep?

[How a shard falls asleep](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/seastar#/walkthrough/sleep-when-idle.md/1) tells it in nine stops. Read a stop, press *Next*, and choose *Show me how* where you want to see the code.

The second story is about the message that comes just then. Its last stop takes a step away: before a shard sleeps, it looks once more for messages. What if somebody removes that, because it looks like a repetition? kalka shows it at the stop: the shard sleeps, and on that route nobody made sure that no message is waiting.

A walkthrough is written into the plan. [Explain it step by step](walkthrough.md) says how to get one for your own.

## More to read

- [library](../../samples/library/README.md) and [lending](../../samples/lending/README.md) are invented. They show what a team does with its plans: approvals, versions and proposals.
- [kalka's own design](../../design/README.md) is written in kalka too, and changes with its code.

## In the app

Choose *Open samples* in the switcher, or run `kalka samples`. All samples open as one project folder. The folder belongs to kalka: a change you make there is lost.

To change a sample or publish it to a team, copy its file into Personal. A plan of the library or of lending also names a team and an owner, and has a review log. To publish it, first remove the lines `kalka_team` and `kalka_owner`, and the section *Review log*.

Next: [show a plan to somebody](share.md).
