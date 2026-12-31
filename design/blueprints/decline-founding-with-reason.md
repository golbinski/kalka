---
kalka_parent: kalka.documents
kalka_implemented: 2026-12-23T11:50:28Z
repo: golbinski/kalka
base_sha: 17a843618cce9d6d6e741f6d093c511b10a90641
---

# Decline a founding with a reason

## Context

When a plan proposes a subdomain that does not exist yet, an owner of the target team answers the request: *Found it* or *Decline*. A decline may carry a reason, from the app as from `kalka found <file> <request> --decline --reason <text>`, and the plan's checker shows it under `proposal-declined` (DOC31). Without one, the planner reads "declined" and has to ask why.

## Goals

```goals
goal AC1: Decline on a request to found a subdomain asks for an optional reason
    and sends it with the answer

goal AC2: The plan that asked shows the reason with the declined items, as the CLI's reason shows
```

## Trace

```trace
lane business

step B1: A team owner declines a request to found a subdomain, saying why
  realizes AC1
  next B2
step B2: The planner sees the reason beside the declined items
  realizes AC2

lane code

step C1: Ask for the reason before sending the answer
  realizes B1
  ref gh:web/src/Proposals.tsx#L276-L305
  guards kalka#app-and-cli
  next C2
step C2: Report the declined items with the reason, at the plan's block
  realizes B2
  ref gh:internal/check/fors.go#L379-L384
```
