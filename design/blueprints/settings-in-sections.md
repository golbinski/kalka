---
kalka_parent: [kalka, kalka.teams]
kalka_implemented: 2026-12-28T12:37:36Z
repo: golbinski/kalka
base_sha: 8c8f5776b62dadc1bb12d211ffab1a90cb0d68a1
---

# Settings in sections

## Context

Settings was one long column. Whoever wanted to change one thing read all of it, and nothing led back to the document they came from. While the server could not be reached, the page showed the error of the network library, with the proof and the token of the connection in it.

## Goals

```goals
goal G1: A person who wants to change something gets to it without reading the rest

goal G2: What leads to Settings leads to the section it is about, and Settings leads back

goal G3: A screenshot, a log or an error sent to somebody else gives nobody's connection away
```

## Trace: from a wish to the setting, and back

```trace
lane business

step B1: A person opens Settings, or a notice leads them to its section
  realizes G2
  next B2: they know the section
  next B3: they know a word
step B2: The menu names five sections, and marks one that needs something
  realizes G1
  next B4
step B3: They search, and a hit leads to the setting
  realizes G1
  next B4
step B4: They change it, reading one sentence
  realizes G1
  next B5
step B5: They go back to where they were
  realizes G2

lane code

step C1: Read the section from the address, General where none or an unknown one is named
  ref gh:web/src/util.ts#L102-L103
  realizes B1
  next C2
step C2: Draw every section and show one, so that the search and the marks know all of them
  ref gh:web/src/Settings.tsx#L203-L224
  realizes B2
  guards kalka#app-and-cli
  next C3: something is typed
  next C4: nothing is
step C3: Look for the words in the names and the texts on the page, those behind More too
  ref gh:web/src/Settings.tsx#L81-L90
  realizes B3
  why a list of its own would forget the next setting
  next C4
step C4: Send the change to the daemon, and show what it answers
  ref gh:web/src/Settings.tsx#L124-L140
  realizes B4
  next C5
step C5: Go to the address that was open before Settings
  ref gh:web/src/App.tsx#L355-L367
  realizes B5
```

## Trace: an error of the connection

```trace
lane business

step D1: The server cannot be reached, and the person reads which one and that kalka keeps trying
  realizes G3

lane code

step K1: Take the cause out of the library's error, without the address that carries the proof
  ref gh:internal/rtc/signaling.go#L94-L104
  realizes D1
  guards kalka.teams#proof-stays-here
  why every place that shows an error gets it from here
  next K2
step K2: Say it in one sentence, with the cause behind Details
  ref gh:web/src/Sync.tsx#L9-L22
  realizes D1
```

## Cases

- A narrow window has no room for the menu beside a section: `#/settings` is the menu, and each section leads back to it.
- Settings is the first page that is opened, from a notification: × leads to the start pane.
- Escape goes back only when no field and no dialog has the focus; in the search field it empties the field.
- A plugin that was never set up, or a tool that is not connected, needs nothing and has no mark.
- The words are found in a text behind *More*: the hit opens it.
- Email and folder are changed with `kalka setup`, not here.

## Tests

- `web/src/settings.test.tsx`: addresses, the menu's marks, the search, the way back, and that every setting is on the page.
- `internal/rtc/signaling_test.go`: no error of the client has the proof or the token in it, whatever goes wrong.
