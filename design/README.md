# kalka's own design

kalka's domains and plans, written in the kalka language and kept here as a project folder: the repository shares them and pull requests review them. They describe kalka itself, and using them is how the language is tried on a real project.

```
kalka view design
```

opens them in the browser, read only. `kalka check --domain design design` checks them, and `TestDesignFolder` keeps them passing with no problem.

## What is here

- `domains/`: the domain tree. `kalka` is the root; `kalka.language`, `kalka.documents`, `kalka.teams` and `kalka.projects` are below it.
- `blueprints/`: plans. `project-folders/` is a plan node with three stories: two describe what is built, with traces down to the code; `versions-in-a-repository.md` is open. The other two plans closed gaps between the app and the CLI; both are built.

This README is not listed by `kalka view`: it has no `kalka_` key and no typed block.

## Changing them

Edit the files and open a pull request; run `kalka check --domain design design` first. A plan that describes code links to it with `gh:` references at a `base_sha`; move the `base_sha` when you move the lines.

## Until domain versions work in a repository

A repository keeps one copy of each domain document, and kalka does not yet read the repository's history (`blueprints/project-folders/versions-in-a-repository.md`). Until it does:

- every domain document says `kalka_version: 1`, and plans pin `@v1`;
- change a domain in place, and say in the pull request what it changes for the plans that use it;
- pins name the team `kalka`, which stands for no team: a project folder has none.
