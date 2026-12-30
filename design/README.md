# kalka's own design

kalka's domains and plans, written in the kalka language and kept here as a project folder: the repository shares them and pull requests review them. They describe kalka itself, and using them is how the language is tried on a real project.

```
kalka view design
```

opens them in the browser, read only. `kalka check --domain design design` checks them, and `TestDesignFolder` keeps them passing with no problem.

## What is here

- `domains/`: the domain tree. `kalka` is the root; `kalka.language`, `kalka.documents`, `kalka.teams`, `kalka.projects` and `kalka.agents` are below it.
- `blueprints/`: plans. `project-folders/` is a plan node with its stories below it; the others stand alone. One with `kalka_implemented` is built, and stays as it was; the app lists it under *Implemented*. An older plan without `change` lines and without that key was rewritten when it was built, and describes the code of its `base_sha`.

This README is not listed by `kalka view`: it has no `kalka_` key and no typed block.

## Changing them

The folder is only worth reading while it is true, so it changes with the code: whoever changes kalka, a person or an agent, changes it in the same pull request. [AGENTS.md](../AGENTS.md) has the rule in full:

1. A new feature, or a change to how something works, starts with its plan here: goals, a trace, and `guards` for the rules it must keep. `kalka check --domain design design` and `kalka what-if` ask about it before the code does.
2. Before changing how something works, read its domain, and with `kalka invariants` find the plans its rules come from.
3. A new word or rule goes into its domain document in the commit that brings it, and one that is no longer true leaves it.
4. Once built, a plan gets `kalka_implemented` and keeps its `change` lines and `base_sha`. A short section at its end says what came out differently, and the rules that hold from now on are in the domain.
5. A repair, a refactoring or a change to the documentation needs no plan, unless it changes a word or a rule of a domain.
6. A summary of the change names the documents here that changed.

A plan links to code with `gh:` references at a `base_sha`, the commit whose lines it names: for a new plan, the code it starts from. Once the plan is implemented, neither moves.

## Tests name the rules they check

A comment just above a test, in Go or TypeScript, names the rules of these domains it checks:

```go
// kalka: kalka.documents#decided-by-owner
func TestAdoption(t *testing.T) {
```

`TestRulesNamedByTests` fails when a test names a rule that is not here, so rename both together. `go test ./internal/cli -run TestRulesNamedByTests -v` lists the rules no test names. After changing a rule, search for its name to find the tests to look at. A name says that the test checks the rule, not that the rule is proven.

## Domains here have no version

A repository keeps one copy of each domain document, and its history is git's. So a domain document here names no version, and a plan pins it by name alone, `kalka_parent: kalka.projects`: it is read against the file as the folder holds it.

Change a domain in place. `kalka check --base main --domain design design` then says which plans use what you changed, with the text before and after; a change that is meant for them needs nothing more.
