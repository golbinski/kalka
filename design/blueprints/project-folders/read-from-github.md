---
kalka_parent: 09372c02-7e40-4ee1-bf21-e3f062af904f
repo: golbinski/kalka
base_sha: 17a843618cce9d6d6e741f6d093c511b10a90641
---

# A project folder read from GitHub

## Context

Someone finds a gap in a public project with kalka and reports it as an issue. Its reader should see the trace with one click, without installing anything. And a person with kalka should not have to clone a repository to read its plans.

## Scope

A page on kalka's site that opens a folder of a repository from its address, and `kalka view` with such an address. Both show what `kalka view` shows of a local folder.

## Goals

```goals
goal AC1: A link opens the plans of a public repository in the browser,
    at the document and the step it names
  realizes parent#G5

goal AC2: The lines of code a step points at show beside it
  realizes parent#G5

goal AC3: A copied link shows the same in a year
  realizes parent#G5

goal AC4: When a folder cannot be read, the reader is told why and what to do
  realizes parent#G5

goal AC5: kalka view opens an address on GitHub, of a private repository too
    when gh is signed in
  realizes parent#G5
```

## Trace

```trace
lane business

step B1: Someone opens a link to a repository's plans, or gives kalka view the address
  realizes AC5
  next B2: it can be read
  next B5: it cannot
step B2: They see the plans, at the step the link names
  realizes AC1
  next B3
step B3: They read the code beside a step
  realizes AC2
  next B4
step B4: They pass on a link to what they see
  realizes AC3
step B5: They are told what is wrong and what to do
  realizes AC4

lane code

step C1: Take owner, name, ref and path from the address, and check each part
  realizes B1
  change new
  guards only-checked-parts
  next C2
step C2: Ask GitHub for the commit and the folder's files, then read the Markdown ones
  realizes B1
  change new
  guards asks-only-github
  guards says-what-it-left
  next C3: they are there
  next C7: GitHub refuses, or nothing is there
step C3: Open the files as a project folder, with nothing in the node that talks to peers
  realizes B2
  ref gh:internal/core/project.go#L45-L63
  change modified
  guards kalka.projects#no-identity
  guards kalka.projects#reads-only
  next C4
step C4: Answer the web UI's requests from that node, in the page or on a loopback port
  realizes B2
  ref gh:internal/daemon/project.go#L49-L85
  change modified
  guards kalka.projects#writes-refused
  next C5
step C5: Cut the lines a reference names out of the file at base_sha
  realizes B3
  ref gh:cmd/kalka-plugin-gh/main.go
  change modified
  guards kalka#plugins-stay-local
  next C6
step C6: Copy the address with the full commit as its ref
  realizes B4
  change new
step C7: Say in one sentence what failed, with a way on
  realizes B5
  change new
```

## Invariants

```invariants
invariant only-checked-parts: An address kalka asks for is built only from an owner, a name, a ref and a path that were checked first
  why whoever wrote the link chose them

invariant says-what-it-left: Files left out of a folder, because it holds too many or one is too large, are named on the page
  why a plan that is missing without a word looks as if it did not exist
```

The domain gains a promise:

```invariants
for kalka.projects

invariant asks-only-github: The page in the browser asks nobody but GitHub, and sends nothing it reads to anyone
  why people open plans of their own work with it
```

## Cases

- The branch moves while the files are read: every file is read at the one commit asked for first.
- Some files cannot be fetched: nothing is shown as if it were whole; the reader is told to try again.
- A document quotes HTML or a script: the page shows it as text, as the local page does.
- The page is opened again, or by someone else: nothing was kept, so it is read again.

## Out of scope

- Comparing a referenced file with the default branch: it costs requests, and GitHub gives a visitor few.
- `kalka check` with an address.
- Any other host than github.com in the page.
