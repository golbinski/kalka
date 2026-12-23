# kalka's own design

kalka's domains and plans, written in the kalka language and kept here as a project folder: the repository shares them and pull requests review them. They describe kalka itself, and using them is how the language is tried on a real project.

```
kalka view design
```

opens them in the browser, read only. `kalka check --domain design design` checks them, and `TestDesignFolder` keeps them passing with no problem.

## What is here

- `domains/`: the domain tree. `kalka` is the root; `kalka.language`, `kalka.documents`, `kalka.teams` and `kalka.projects` are below it.
- `blueprints/`: plans. `project-folders/` is a plan node with three stories: all are built, two with traces down to the code. The other two plans closed gaps between the app and the CLI; both are built.

This README is not listed by `kalka view`: it has no `kalka_` key and no typed block.

## Changing them

Edit the files and open a pull request; run `kalka check --domain design design` first. A plan that describes code links to it with `gh:` references at a `base_sha`; move the `base_sha` when you move the lines.

## Domains here have no version

A repository keeps one copy of each domain document, and its history is git's. So a domain document here names no version, and a plan pins it by name alone, `kalka_parent: kalka.projects`: it is read against the file as the folder holds it.

Change a domain in place. `kalka check --base main --domain design design` then says which plans use what you changed, with the text before and after; a change that is meant for them needs nothing more.
