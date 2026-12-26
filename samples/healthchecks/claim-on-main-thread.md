---
kalka_kind: blueprint
kalka_parent: alerting
repo: healthchecks/healthchecks
base_sha: d2a731efe76fbb384eaf8db88042f4140eeb96e8
---

# Mark a flip as processed before handing it over

The main loop can find the same flip several times, until a worker has started and marked it. So the main loop marks it again, before it hands it over.

```goals
goal G1: The main loop finds each flip once
```

```trace
lane code

step C1: Find a flip that is not processed
  ref gh:hc/api/management/commands/sendalerts.py#L104-L107
  ensures found: the main loop has a flip to hand over
  next C2
step C2: Mark the flip as processed, on the main thread
  requires found
  ensures claimed: the main loop does not find this flip again
  guards alerting#I1
  realizes G1
  next C3
  change new
step C3: Hand it to a worker, and look for the next one
  ref gh:hc/api/management/commands/sendalerts.py#L109-L111
  requires claimed
  back C1: a worker is free
  next C4
step C4: Send to each integration
  ref gh:hc/api/management/commands/sendalerts.py#L41-L49
  requires claimed
```
