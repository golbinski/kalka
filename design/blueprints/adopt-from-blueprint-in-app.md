---
kalka_parent: kalka/kalka.documents@v1
repo: golbinski/kalka-blueprint-sharing
base_sha: df86ce2a2d59c9d24b0124adde8bd11d60840d7c
---

# Adopt from a blueprint in the app

## Context

A domain owner may take items from an approved blueprint that never proposed them: its approver was not in the domain's team, or the domain was not held when it was approved. The CLI has it, `kalka adopt <domain> --from <blueprint>`, which writes the proposal and the decision together. The app has no control for it, so an owner who works in the app cannot do it at all.

## Goals

```goals
goal G1: A domain owner adopts items from an approved blueprint in the app,
    as kalka adopt --from does

goal AC1: From a domain document, Adopt from a blueprint… lists the approved blueprints
    whose for blocks name this domain and that have nothing proposed here
  realizes G1

goal AC2: Picking one opens the usual decision dialog with its items,
    and deciding writes the proposal and the decision together
  realizes G1
```

## Trace

```trace
lane business

step B1: The domain owner opens Adopt from a blueprint… on the domain document
  realizes AC1
  next B2
step B2: They pick an approved blueprint and decide each item
  realizes AC2
  guards kalka.documents#decided-by-owner

lane code

step C1: List the approved blueprints with unproposed items for this domain
  realizes B1
  change new
  next C2
step C2: Reuse the decision dialog with the blueprint's items
  realizes B2
  ref gh:web/src/Proposals.tsx#L91-L151
  change modified
  next C3
step C3: Send the decision with the blueprint instead of a proposal id
  realizes B2
  ref gh:internal/cli/adopt.go#L95-L165
  why the daemon already does it for kalka adopt --from; the app needs the same request
```

The gap breaks kalka#app-and-cli.
