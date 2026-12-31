---
kalka_parent: kalka
kalka_implemented: 2026-12-28T20:23:28Z
repo: golbinski/kalka
base_sha: b9ec668d09399b60a7f3c49cb083758c28bfdf8d
---

# An update that can be seen

## Context

After a click on *Restart to update* a button turned grey, the window closed, and nothing was on the screen until the new kalka opened. A download said only that it runs, and the new kalka did not say that it is new.

## Goals

```goals
goal G1: From the click to the new window, a person can tell that the update goes on, and what comes next

goal G2: An update that fails says so, and kalka goes on as it was

goal G3: Whoever has a new version knows it, once
```

## Trace: from the click to the new version

```trace
lane business

step B1: A person asks for the update, in Settings, from the tray or in a terminal
  realizes G1
  next B2: it is not downloaded yet
  next B3: it is
step B2: They see how much has arrived, and go on working
  realizes G1
  realizes G2
  next B3
step B3: They read that the window closes and opens again by itself
  realizes G1
  realizes G2
  next B4
step B4: The new kalka says which version it is, until they close the message
  realizes G3

lane code

step C0: Take the click once; from the tray, bring the window up first
  ref gh:internal/daemon/update.go#L301-L316
  realizes B1
  guards kalka#restart-is-asked
  next C1: it is not downloaded yet
  next C2: it is
step C1: Count what arrives, and tell the page a few times a second
  ref gh:internal/daemon/update.go#L179-L191
  realizes B2
  next C2
step C2: Say that the update is being installed, and leave a moment to read it
  ref gh:internal/daemon/update.go#L323-L329
  realizes B3
  next C3
step C3: Replace the program and stop; when that fails, the update is ready again and the error is shown
  ref gh:internal/daemon/update.go#L330-L338
  realizes B3
  next C4
step C4: Compare the version with the one that ran here last, and keep the new one
  ref gh:internal/daemon/update.go#L349-L365
  realizes B4
```

## Cases

- The update is downloaded in the background, without a click: only Settings shows how far it is, and nothing restarts.
- The size is not known: the bar moves without a number.
- A second click while it is installed does nothing.
- kalka does not come back in two minutes, seen in a browser: the page says to open it from its icon.
- The window is hidden and the click is in the tray: the window comes up first, where the person was.
- An older version is installed by hand, or which one ran last is not known: nothing is said.
- Between the two versions no window is there. A program of its own would have to show it, and is not worth it.

## Tests

- `internal/daemon/update_test.go`: the bytes that arrive, the states up to the restart, an installation that fails, and what counts as updated.
- `web/src/updating.test.tsx`: the bar, the message while it is installed, the wait that is too long, and the message afterwards.
