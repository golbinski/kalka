# Working on kalka

## `design/` is maintained with the code

`design/` holds kalka's own domains and plans, written in kalka. It is the design of this project, not a sample and not test data, and it only helps while it is true. Whoever changes kalka keeps it true, in the same change and without being asked.

1. **Before you build something new, or change how something works, write its plan** in `design/blueprints/`: goals, a trace, and `guards` for the rules it must keep. Run `kalka check --domain design design` and `kalka what-if` on it, and answer what they say.
2. **Before you change how something works, read its domain** in `design/domains/`: it says what holds. And with `kalka invariants` find the plans its rules come from. A plan marked as implemented tells why it came to be so, with the code of its time.
3. **A new word or rule goes into its domain document**, in the same commit as the code that brings it. A rule that is no longer true is changed or removed there. Never leave it standing.
4. **When it is built, mark the plan**: write `kalka_implemented: <UTC time>` into its frontmatter. It keeps its `change` lines and its `base_sha`. What came out differently is said in a short section at its end. The rules that hold from now on are in the domain, in the same commit, and its prose is true again.
5. **A repair, a refactoring or a change to the documentation needs no plan**, unless it changes a word or a rule of a domain.
6. **In your summary, name the documents in `design/` you changed**, or say that none needed it.

A domain holds no trace: that follows the code, and is soon out of date. A short plan is fine. A plan that repeats the request is not: say what the code will do and which rules it keeps.

[design/README.md](design/README.md) says what is in the folder and how its files refer to each other and to the code.

## The size of the web viewer

A visitor of `kalka view` in the browser waits for its program, so `viewLimit` in [tools/site/main.go](tools/site/main.go) says how large it may be. When the build says that it is larger, find what came in with `GOOS=js GOARCH=wasm go list -deps ./tools/site/view`, and leave it out if the page does not need it. If it does, say what came in and ask. An agent does not raise the limit by itself.
