---
kalka_parent: kalka/kalka.documents@v1
repo: golbinski/kalka-blueprint-sharing
base_sha: df86ce2a2d59c9d24b0124adde8bd11d60840d7c
---

# Decline a founding with a reason

## Context

When a plan proposes a subdomain that does not exist yet, an owner of the target team answers the request: *Found it* or *Decline*. The CLI takes a reason, `kalka found <file> <request> --decline --reason <text>`, and the plan's checker shows it under A010. The app's *Decline* sends none, so the planner reads "declined" and has to ask why.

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
  ref gh:web/src/Proposals.tsx#L196-L246
  change modified
  why the API helper already takes a reason; only the dialog never asks for one
```

The gap breaks kalka#app-and-cli.
