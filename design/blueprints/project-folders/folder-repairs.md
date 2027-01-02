---
kalka_parent: 09372c02-7e40-4ee1-bf21-e3f062af904f
repo: golbinski/kalka
base_sha: 05a54e29bd7203f2fc17200ed352320f9a983e6a
kalka_implemented: 2027-01-02T16:38:49Z
---

# A folder without the team's notices, and a document opened by its name

## Context

Two things stand between a reader and a plan in a project folder. In the app, up to three notices about teams, their server and desktop notifications stand above it, although a folder has none of these. On a phone without a network they take half of the screen. And `kalka open` takes the folder but not the plan itself, which is what somebody has who was given its name, or an agent that has just written it.

## Goals

```goals
goal AC1: Above a document of a project folder stands only what concerns the folder, kalka itself or a text at risk
  realizes parent#G2

goal AC2: A document opens by its file name, in a folder that holds what it names
  realizes parent#G1
  realizes parent#G4

goal AC3: A file with nothing to show is refused in one sentence, and nothing opens
  realizes parent#G1
```

## What it brings to the domain

```invariants
for kalka.projects
invariant no-team-notices: A notice above a document of a project folder is about the folder, kalka itself or a text at risk, never about a team or the connection to one
  why a folder needs no network, and a warning that does not concern the page hides the one that does
```

## The notices

```trace
lane business

step B1: Someone opens a project folder in the app while the team's server cannot be reached
  realizes AC1
  next B2
step B2: They read the document, with one notice above it
  realizes AC1
  next B3: they leave the folder
step B3: In a team, Personal, Needs you or Settings they see what the teams need them to know
  realizes AC1

lane code

step C1: Ask the address, not the last folder, whether the page is one of a project folder
  realizes B1
  ref gh:web/src/App.tsx#L117-L128
  change modified
  next C2: it is
  next C3: it is not
step C2: Leave out the public cloud, paused sync, the unreachable server and the offer of notifications
  realizes B2
  ref gh:web/src/App.tsx#L524-L582
  change modified
  guards no-team-notices
  next C3: the address changes
step C3: Show them, as they are set now
  realizes B3
  ref gh:web/src/App.tsx#L524-L582
```

## The document

```trace
lane business

step B4: Someone gives kalka open a file
  realizes AC2
  next B5: it is a document
  next B6: it is not
step B5: They see the document, and everything it names
  realizes AC2
step B6: They read what is wrong with the file they gave
  realizes AC3

lane code

step C4: Look whether the file lies in the folder of blueprints
  realizes B4
  ref gh:internal/cli/open.go#L109-L133
  change new
  guards kalka.projects#own-place
  next C5: it does
  next C6: it does not
step C5: Start kalka if it does not run, and open the document where it belongs
  realizes B5
  ref gh:internal/cli/net.go#L509-L534
  change modified
step C6: Look at its ending, its keys and its blocks
  realizes B4
  ref gh:internal/cli/open.go#L56-L75
  change new
  next C7: nothing to show
  next C8: a document of kalka
step C7: Say so, and open nothing
  realizes B6
  ref gh:internal/cli/open.go#L76-L85
  change modified
step C8: Go up from the file's folder while something it names is not there, as check does
  realizes B5
  ref gh:internal/cli/check.go#L246-L305
  change modified
  guards kalka.projects#no-identity
  next C9
step C9: Open the folder that was found, at the document
  realizes B5
  ref gh:internal/cli/open.go#L109-L133
  change modified
  guards kalka.projects#reads-only
```

## Cases

- *Needs you*, *Settings* and the join screen, with a folder open last: the switcher still names the folder, but the page is not the folder's. The notices stand there.
- Something the file names is nowhere, up to the root of the repository, or the limit of files is reached on the way: the file's own folder, and the page says what is missing.
- The file lies in a folder whose name begins with a dot: a page over a folder further up would not list it. Its own folder is opened.
- The file does not parse: its own folder, and the page says what is wrong with it.
- The folder of blueprints that kalka was set up with holds what is missing: it does not count, since the page shows one folder.
- A link in the file system leads into the folder of blueprints, or out of it: the file belongs there either way.

## Out of scope

- What the notices say, and when they show in Personal and in teams.
- A single file on GitHub: its own folder is read, as now.
- *Open project folder…* in the app.

## What came out differently

- Where a file lies is looked at before what is in it: a plain note in Personal is a document there, so it opens, although it has no `kalka_` key.
- Two more files get a sentence of their own: one whose name begins with a dot, which no list shows, and one that ends in `.markdown`, which kalka does not read.
