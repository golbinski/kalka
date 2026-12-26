# Lending

An invented sample: four small plans of a lending library on one domain. It shows versions of a domain, a proposal and its adoption, and what warnings look like.

Read it in this order:

1. `loans-domain.md`: the words and seven rules, at version 2. Its review log shows how the seventh came in: a plan proposed it, the owner adopted it, and release 2 brought it. Version 1 is kept in `.kalka/snapshots/`, and the plans still read that one
2. `online-renewals.md`: the plan that proposed the rule. No step guards its own rule N2, and `kalka check` says so
3. `hold-notices.md`: two words the domain asks to avoid, each with a warning that names the right one
4. `overdue-reminders.md`: three levels of one process, with steps that are new and one that goes away
5. `drop-box-returns.md`: steps that say what they need and make true, and four places where that does not add up

```sh
kalka check samples/lending
kalka invariants samples/lending/loans-domain.md --domain samples/lending
```

Warnings are shown here on purpose. There is no code to link to.
