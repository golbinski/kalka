# Beads

A sample about a real project, [Beads](https://github.com/gastownhall/beads), an issue tracker for AI agents. It was written from the project's public documentation. The project's authors did not write or review it.

- `claims-domain.md`: the words, and four rules the documentation promises
- `work-on-an-issue.md`: how agents take, hand over and finish work, on 27 December 2026

This plan was written before anybody opened the code. So what kalka says about it are questions, and the code had the answers:

| Question | Answer in the code |
|---|---|
| C6: may a worker close an issue that somebody else has now? | No, Beads refuses that. |
| H4: does the second worker get a lease of its own? | No. If it dies early, its issue is never taken back. This is a bug, reported as [#8996](https://github.com/gastownhall/beads/issues/8996). |
| S4: who frees the slot when its holder dies? | Nobody. The project knows it: [#5158](https://github.com/gastownhall/beads/issues/5158). |

That is what a plan is for: it costs little to ask before there is code, or before you read it.
