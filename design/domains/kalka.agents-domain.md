---
kalka_kind: domain
kalka_domain: kalka.agents
kalka_parent: kalka
---

# Agents

What kalka sets up on a computer so that a coding agent knows the language and the commands, and what it promises while doing so. The full description is [docs/agents.md](../../docs/agents.md).

## Glossary

```glossary
term agent guide: What an agent needs to know to write, check and implement a plan, kept in kalka and changing with it
  form agent guides

term skill: A text an agent sees the description of and reads when it needs it; kalka has one for writing plans, one for reviewing them and one for telling them as a walkthrough
  form skills
  see agent guide

term agent tool: A program agents run in that kalka can connect: Claude Code or GitHub Copilot CLI
  form agent tools

term agent folder: The folder in kalka's configuration that holds the skills, which every connected tool reads in place
  form agent folders

term connect: Having a tool read the agent folder, by the tool's own commands
  form connected
  form connects

term check after edit: A setting that has a connected tool run the checker on each file its agent saves
```

## Invariants

```invariants
invariant own-commands: kalka connects a tool by running the tool's own commands, and never edits the tool's settings
  why the settings belong to the person and the tool, and their format to the tool's next version

invariant asked-first: Nothing is written and no command of a tool is run to connect it before the person connects it

invariant newer-stays: An older kalka never replaces the agent folder a newer one wrote
  why two copies of kalka on one computer would take turns, and agents would forget what they knew

invariant hook-is-silent: A failure of the check after an edit is never told to the agent and never stops it
  why the agent works on something else, and cannot repair kalka

invariant hook-tells-errors: The check after an edit tells an agent only what is blocking or an error
  why a plan in progress always has warnings and notes
```
