---
kalka_parent: [kalka.projects, kalka.documents]
repo: golbinski/kalka
---

# One window, with a tree that is always there

## Context

Project folders had pages on ports of their own. In the desktop window a link to another port opens in the system browser, so there was no way back to the teams. The documents were listed twice, on pages of their own and in a rail beside an open document, and much of a wide window stayed empty.

## Goals

```goals
goal G1: A project folder, a team and Personal are scopes of one window,
    and changing between them leaves the page where it is

goal G2: The documents of the scope are always in sight in one place, the tree,
    with what needs the reader marked

goal G3: kalka starts with what needs the reader, whatever scope is open

goal G4: A document uses the width of the window, and its text stays readable
```

## Trace

```trace
lane business

step B1: A person chooses a team or a project folder in the switcher
  realizes G1
  next B2
step B2: The tree shows its documents, and the start pane what needs them
  realizes G2
  realizes G3
  next B3
step B3: They find a document in the tree, and open it or act on it
  realizes G2
  next B4
step B4: They read it across the width of the window
  realizes G4

lane code

step C1: Remember the folder, and name it by an id that stays the same
  change new
  realizes B1
  ensures known: the id is of a folder somebody opened here
  next C2
step C2: Refuse a path that is not plain, an id that is not known and every change
  change new
  requires known
  realizes B1
  ensures inside: the request reads this one folder and nothing else
  guards kalka.projects#writes-refused
  guards kalka.projects#reads-only
  guards kalka.projects#own-place
  next C3
step C3: Answer from the folder's node, opened when it is first asked
  change new
  requires inside
  realizes B1
  guards kalka.projects#no-identity
  next C4
step C4: Read the folder from the address, and send every request about a document there
  change new
  realizes B1
  guards kalka.projects#own-place
  next C5
step C5: Put blueprints, seeds and domains in one tree, in the order of their titles
  change new
  realizes B2
  next C6
step C6: Keep what is closed for each scope, and open the way to the open document
  change new
  realizes B2
  next C7
step C7: List what needs the reader over all teams, or say that nothing does
  change new
  realizes B2
  next C8
step C8: Move in the tree with the keyboard, filter it, and act on a row
  change new
  realizes B3
  guards kalka#app-and-cli
  next C9
step C9: Put the contents, the text and the notes side by side as the pane allows
  change new
  realizes B4
```

## Cases

- A folder that is gone: the page says so in its place, with *Forget this folder*. When the folder is back, it is read again.
- An address with an id kalka does not know shows the start pane and one sentence.
- A notification while a folder is open: its address names no folder, so it leads to the teams' document or to the start pane.
- A person changes the scope while an answer is on its way: the answer is dropped, because it names the document and the place it was asked for.
- Many tabs with a folder open: the page has one event stream, the daemon's, because a browser allows six connections to one address.
- `kalka view` on its own and kalka view in the browser serve one folder. They have the tree and the start pane, and no switcher.

## Out of scope

- Changing a document's place in the tree: `kalka_parent` decides it.
- Opening two documents side by side.
