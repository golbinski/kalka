---
kalka_parent: [kalka.projects, kalka.documents]
kalka_implemented: 2026-12-28T12:19:59Z
repo: golbinski/kalka
base_sha: 3a688308348546dd297bcd14ff8803b2bf7ca072
---

# One window, with a tree that is always there

## Context

Project folders had pages on ports of their own. In the desktop window a link to another port opens in the system browser, so there was no way back to the teams. A click on a notification brought the window up and led nowhere. The documents were listed twice, on pages of their own and in a rail beside an open document, and much of a wide window stayed empty.

## Goals

```goals
goal G1: A project folder, a team and Personal are scopes of one window,
    and changing between them leaves the page where it is

goal G2: The documents of the scope are always in sight in one place, the document tree,
    with what needs the reader marked

goal G3: kalka starts with what needs the reader, whatever scope is open

goal G4: A document uses the width of the window, and its text stays readable

goal G6: Where a scope holds the plans of several domains, the tree says which plan belongs to which

goal G5: Whoever installed kalka can look at the samples as a project folder,
    before setup too, and Personal holds only what the person put there
```

## Trace: scopes and the tree

```trace
lane business

step B1: A person chooses a team or a project folder in the switcher
  realizes G1
  next B2
step B2: The tree shows its documents, and the start pane what needs them
  realizes G2
  realizes G3
  realizes G6
  next B3
step B3: They find a document in the tree, and open it or act on it
  realizes G2
  next B4
step B4: They read it across the width of the window
  realizes G4

lane code

step C1: Remember the folder, and name it by an id that stays the same
  ref gh:internal/daemon/project.go#L107-L112
  realizes B1
  ensures known: the id is of a folder somebody opened here
  next C2
step C2: Refuse a path that is not plain, an id that is not known and every change
  ref gh:internal/daemon/project.go#L125-L150
  requires known
  realizes B1
  ensures inside: the request reads this one folder and nothing else
  guards kalka.projects#writes-refused
  guards kalka.projects#reads-only
  guards kalka.projects#own-place
  next C3
step C3: Answer from the folder's node, opened when it is first asked
  ref gh:internal/daemon/project.go#L152-L219
  requires inside
  realizes B1
  guards kalka.projects#no-identity
  next C4
step C4: Read the folder from the address, and send every request about a document there
  ref gh:web/src/util.ts#L21-L117
  realizes B1
  guards kalka.projects#own-place
  next C5
step C5: Put blueprints, seeds and domains in one tree by title, or the plans by domain
  ref gh:web/src/treeModel.ts#L85-L166
  realizes B2
  next C6
step C6: Keep what is closed for each scope, and open the way to the open document
  ref gh:web/src/Tree.tsx#L178-L198
  realizes B2
  next C7
step C7: List what needs the reader over all teams, or say that nothing does
  ref gh:web/src/Needs.tsx#L17-L159
  realizes B2
  next C8
step C8: Move in the tree with the keyboard, filter it, and act on a row
  ref gh:web/src/Tree.tsx#L236-L280
  realizes B3
  guards kalka#app-and-cli
  next C9
step C9: Put the contents, the text and the notes side by side as the pane allows
  ref gh:web/src/wide.ts#L1-L10
  realizes B4
```

## Trace: the samples

```trace
lane business

step S1: A person asks for the samples, in the app, in a terminal or at the end of the installer
  realizes G5
  next S2
step S2: They read them as the project folder samples, and can forget it like any other
  realizes G5

lane code

step K1: Make the folder samples beside the configuration hold what this kalka has, and nothing else
  ref gh:samples/samples.go#L24-L51
  realizes S1
  ensures current: the folder holds the samples of this version
  guards kalka.projects#reads-only
  why a sample that a new version changed or dropped would stay as it was
  next K2: kalka runs and is set up
  next K3: it does not
step K2: Remember it as a project folder, and show it in the window
  ref gh:internal/daemon/api.go#L152-L165
  requires current
  realizes S2
  guards kalka.projects#own-place
step K3: Serve it as kalka view does, or say how to
  ref gh:internal/cli/samples.go#L15-L52
  requires current
  realizes S2
  guards kalka.projects#no-identity
```

## Cases

- A folder that is gone: the page says so in its place, with *Forget this folder*. When the folder is back, it is read again.
- Nothing needs the reader and there is no notice: the start pane is an empty page, with kalka's mark and how to go on in the middle of the room the bars and banners leave. As soon as there is a list, or a folder or a team is gone, that stands at the top, without the mark.
- An address with an id kalka does not know shows the start pane and one sentence.
- A notification while a folder is open: its address names no folder, so it leads to the teams' document or to the start pane.
- The desktop window keeps what it wants a page to do until the page says that it runs (`tellShellReady` in `web/src/shell.ts`). Without that a notification, the tray and a `kalka://` link only bring the window up.
- A narrow window has no room beside the page: the tree is below the start pane, and opens over any other page.
- A person changes the scope while an answer is on its way: the answer is dropped, because it names the document and the place it was asked for.
- A plan that names several domains stands under the first. One whose domain is not in the scope stands under that domain's name, and one that names none under *No domain*, last.
- A person asks for no groups where the domains are the default: that is remembered too.
- Somebody changes a file in the samples' folder: the change is gone when the samples are opened again or kalka starts. The guide says to copy a file into Personal instead.
- kalka is updated while the samples are in the switcher: the daemon brings the folder up to date when it starts. A folder nobody asked for is not made.
- Files in `personal/samples/`, where kalka once copied the samples, are the person's. Nothing touches them.
- Many tabs with a folder open: the page has one event stream, the daemon's, because a browser allows six connections to one address.
- `kalka view` on its own and kalka view in the browser serve one folder. They have the tree and the start pane, and no switcher.

## Tests

- `internal/daemon/project_test.go`: a folder's path reaches nothing else, in both directions and with `..`.
- `samples/samples_test.go`: the folder holds the samples and nothing else, after a change and after another version. `internal/cli/samples_cmd_test.go`: before setup, and with kalka running.
- `web/src/folders.test.tsx`: changing scopes, a notification while a folder is open, a folder that is gone, old addresses, a narrow window. `web/src/nav.test.tsx`: the tree, its marks, filter, actions and keys.
- The desktop window was tried on macOS with a temporary build that clicks in it: a folder opened, a notification's address and the tray while it was open, and back to a team, all without loading the page anew. The system's own notification was not clicked, and Windows and Linux were not tried.

## Out of scope

- Changing a document's place in the tree: `kalka_parent` decides it.
- Opening two documents side by side.
