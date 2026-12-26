# Working on kalka

## `design/` is maintained with the code

`design/` holds kalka's own domains and plans, written in kalka. It is the design of this project, not a sample and not test data, and it only helps while it is true. Whoever changes kalka keeps it true, in the same change and without being asked.

1. **Before you build something new, or change how something works, write its plan** in `design/blueprints/`: goals, a trace, and `guards` for the rules it must keep. Run `kalka check --domain design design` and `kalka what-if` on it, and answer what they say.
2. **Before you change code that a plan points to, read that plan.** Before you change or delete a step with `guards`, see who else guards that invariant: `kalka invariants <domain document> --domain design`.
3. **A new word or rule goes into its domain document**, in the same commit as the code that brings it. A rule that is no longer true is changed or removed there. Never leave it standing.
4. **When it is built, the plan says what was built.** Remove the `change` lines, correct what came out differently, and point `ref` at the new code. A commit cannot name itself, so set `base_sha` in a commit after it.
5. **A repair, a refactoring or a change to the documentation needs no plan**, unless it moves code that a plan points to.
6. **In your summary, name the documents in `design/` you changed**, or say that none needed it.

Write only what is true of the code. A short plan is fine. A plan that repeats the request is not: say what the code does and which rules it keeps.

[design/README.md](design/README.md) says what is in the folder and how its files refer to each other and to the code.
