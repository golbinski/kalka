---
kalka_parent: 09372c02-7e40-4ee1-bf21-e3f062af904f
repo: golbinski/kalka
base_sha: e93ca4c92125188fba7654c1aa6812b803e249d6
kalka_implemented: 2027-01-02T10:15:21Z
---

# One command opens everything, and the page on the website says what it reads

## Context

A project folder has a badge, "read only", that reads like a missing permission. It is opened with a command of its own, `kalka view`, and on the website at `/kalka/view/`, as if that were another program. Whoever tries `kalka open docs/plans` gets an empty screen for joining a team.

## Goals

```goals
goal AC1: Whoever looks at a project folder knows that it is a folder, and where its documents are changed
  realizes parent#G3

goal AC2: One command opens whatever kalka can show, and says so when it can show nothing
  realizes parent#G1

goal AC3: A link to the page opens on a machine too, where the reader may see a private repository
  realizes parent#G5

goal AC4: The address of the page says what it can read, and a link given out before still works
  realizes parent#G5
```

## What it brings to the domain

```invariants
for kalka.projects
invariant links-stay: A link to a page on the website that was given out keeps leading to what it showed
  why it stands in issues and messages of other people, where nobody can change it
```

## Trace

```trace
lane business

step B1: Someone gives kalka open a folder, an address, a link or an invitation
  realizes AC2
  realizes AC3
  next B2: it is something kalka can show
  next B3: it is nothing of these
step B2: They see it, and above it that it is a project folder and where to change it
  realizes AC1
step B3: They read in one sentence what was given and what could have been
  realizes AC2
step B4: Someone follows a link to the page, an old one or a new one
  realizes AC4
  next B2

lane code

step C1: Look for a folder of that name, then an address on GitHub or a link to the page, then an invitation
  realizes B1
  ref gh:internal/cli/net.go#L511-L547
  change modified
  next C2: a folder or an address
  next C3: a link to the page
  next C5: nothing of these
step C2: Show the folder in the running app, or serve it from this process
  realizes B2
  ref gh:internal/cli/view.go#L27-L84
  change modified
  guards kalka.projects#no-identity
  next C4
step C3: Take repository, path and ref out of the link, check them, and keep the part behind # as it stands
  realizes B1
  ref gh:internal/github/address.go#L67-L71
  change modified
  guards kalka.projects#only-checked-parts
  next C2
step C4: Draw a folder before the name, and say once below where its documents are changed
  realizes B2
  ref gh:web/src/Viewer.tsx#L50-L70
  change modified
  guards kalka.projects#writes-refused
step C5: Say what was given and what it is not, and open nothing
  realizes B3
  ref gh:internal/daemon/client.go#L205-L216
  change modified
step C6: Lead an old address to the new one, with its query and the part behind #
  realizes B4
  ref gh:web/vite.page.config.ts#L12-L13
  change new
  guards links-stay
  guards kalka.projects#asks-only-github
  next C4: the page opened the folder
```

## Cases

- A folder on this machine is called like an address or an invitation: the folder goes first.
- A link to the page without a repository names nothing to open: an error that says so.
- A link to a single file, with a part behind `#`: that part says what is shown. Without one, the file is.
- `--standalone` and `--port` with the app or an invitation: an error, since both mean a page of its own.
- `kalka view` does what it did, and says once what the command is called now. Without a folder it names `kalka open .`, because `kalka open` alone opens the app.
- An invitation opened by the system, by a click on a link, still gets the join screen, which says what is wrong with it.
- A browser without JavaScript: the old page shows a link to the new one.

## Out of scope

- A page for another host than GitHub.
- The names of teams, Personal and project folders.

## What came out differently

- On a phone, the line of a folder read from GitHub still begins with *Read from …* and not with *Project folder.*: both do not fit into one row, and the icon above says that it is a folder.
- On a phone, a long name in the top bar is now cut, since the icon takes its place there too.
- An invitation that a newer kalka made gets its own error, because there the reader can do something: update kalka.
