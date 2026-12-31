---
kalka_id: 09372c02-7e40-4ee1-bf21-e3f062af904f
kalka_parent: [kalka.projects, kalka.documents]
kalka_implemented: 2026-12-28T10:16:08Z
---

# Project folders

## Context

kalka began as a way for a team to share plans between their machines. Its language (domains, goals, invariants and traces) is just as useful where plans already live with the code, in a folder of a repository that pull requests review. There, kalka's own sharing, comments and approvals get in the way: the repository already shares the files, and the pull request is the review.

A project folder is that case. kalka reads it and shows it as it shows a team, and changes nothing.

## Goals

```goals
goal G1: Anyone who clones a repository reads its plans in kalka at once, with no setup

goal G2: Someone who runs kalka opens a project folder from the app, beside their teams

goal G3: The review of a project folder's documents stays in pull requests
    where the repository's own rules apply

goal G4: A plan in a project folder reads the domain words it was written against,
    as a team document reads the version it pins

goal G5: Someone who is given a link reads a plan of a repository, with nothing installed
```

The stories below each say what is built for these goals.

## Invariants

```invariants
invariant own-cookie: A project page never signs the main page out, or the other way round
  why a browser sends one cookie to every port of a host, and kalka view on its own is open beside the app
```

## Out of scope

- Writing to a project folder, even read marks: the repository decides what is in it.
- Anything a team needs: members, sync, comments, approvals, publishing, notifications.
- Mixing a project folder into a team: copy its files into the team folder instead.
