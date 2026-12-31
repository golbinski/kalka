---
kalka_parent: kalka.documents
kalka_implemented: 2026-12-23T11:43:18Z
repo: golbinski/kalka
base_sha: 17a843618cce9d6d6e741f6d093c511b10a90641
---

# Adopt from a blueprint in the app

## Context

A domain owner may take items from an approved blueprint that never proposed them: its approver was not in the domain's team, or the domain was not held when it was approved. `kalka adopt <domain> --from <blueprint>` writes the proposal and the decision together, and the domain's page in the app does the same.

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

lane code

step C1: List the approved blueprints with unproposed items for this domain
  realizes B1
  ref gh:internal/core/adoption.go#L573-L601
  next C2
step C2: Show the decision form with the picked blueprint's items
  realizes B2
  ref gh:web/src/Proposals.tsx#L175-L226
  next C3
step C3: Write the proposal, then decide it as any other
  realizes B2
  ref gh:internal/core/adoption.go#L603-L634
  guards kalka.documents#decided-by-owner
  guards kalka#app-and-cli
  why the command and the page end in the same call, so neither can do more than the other
```
