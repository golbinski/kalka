---
kalka_parent: 09372c02-7e40-4ee1-bf21-e3f062af904f
kalka_implemented: 2026-12-28T07:38:34Z
repo: golbinski/kalka
base_sha: 93dbd41442b31d24bfc84b0b904bf6421f9750e6
---

# Open project folder… in the app

## Scope

The switcher's project rows, the daemon answering for the folders opened from them, and a folder that is gone. What a folder shows is in `kalka-view.md`; the tree and the start pane are in `../one-window.md`.

## Goals

```goals
goal AC1: Open project folder… in the switcher opens the folder in the same window
  realizes parent#G2

goal AC2: The switcher lists the last ten project folders opened, latest first,
    marks one that is gone, and forgets one on request
  realizes parent#G2

goal AC3: The switcher leads back to the teams, and a folder that is gone says so in its place
  realizes parent#G2
```

## Trace

```trace
lane business

step B1: A person picks a folder under Open project folder…
  realizes AC1
  next B2
step B2: The window shows the folder, and it moves to the top of the list
  realizes AC1
  realizes AC2
  next B3
step B3: They choose a team in the switcher, and are back
  realizes AC3

lane code

step C1: List, open and forget project folders over the local API
  realizes B1
  ref gh:internal/daemon/project.go#L252-L288
  next C2
step C2: Answer for each folder under its own path, behind the daemon's token
  realizes B2
  ref gh:internal/daemon/project.go#L121-L146
  guards kalka.projects#own-place
  next C3
step C3: Tell the pages what changed in a folder, and that it is gone
  realizes B3
  ref gh:internal/daemon/project.go#L180-L232
  next C4
step C4: List the folders in the switcher, and say in its place that one is gone
  realizes B3
  ref gh:web/src/Projects.tsx#L21-L119
```
