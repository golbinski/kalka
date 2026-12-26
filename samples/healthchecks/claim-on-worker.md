---
kalka_kind: blueprint
kalka_parent: alerting
repo: healthchecks/healthchecks
base_sha: fd75049e0c11daf0dde1c3d0f0f1b0cf05726bd0
---

# Mark a flip as processed on the worker

A worker first needs a database connection. So let the worker mark the flip, once it has one: then no flip is claimed long before work on it starts.

```goals
goal G1: A flip is claimed only when a worker can start on it
```

```trace
lane code

step C1: Find a flip that is not processed
  ref gh:hc/api/management/commands/sendalerts.py#L96-L99
  ensures found: the main loop has a flip to hand over
  next C2
step C2: Hand it to a worker, and look for the next one
  ref gh:hc/api/management/commands/sendalerts.py#L108-L110
  requires found
  requires claimed
  back C1: a worker is free
  next C3
  change modified
step C3: Mark the flip as processed, on the worker
  ensures claimed: the main loop does not find this flip again
  guards alerting#I1
  realizes G1
  next C4
  change new
step C4: Send to each integration
  ref gh:hc/api/management/commands/sendalerts.py#L42-L50
  requires claimed
```
