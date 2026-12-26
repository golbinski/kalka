---
kalka_kind: blueprint
kalka_parent: alerting
repo: healthchecks/healthchecks
base_sha: 54c16e9243a4e43a695ca24b1d547f266aa7fe17
---

# From a missed job to an alert

How Healthchecks notices that a job did not run, and tells people. It describes the code as it is.

```goals
goal G1: People learn that a job did not run, soon after its grace time is over
```

```trace
lane business

step B1: A job sends a ping when it has run
  ensures deadline: the time by which the next ping must come is known
  back B1: the next ping is on time
  next B2: no ping, and the grace time is over
step B2: The check goes down
  requires deadline
  ensures down: the check is shown as down
  next B3
step B3: Every integration of the check is told
  requires down
  realizes G1

lane code

step C1: Store the ping, the status and alert_after in one transaction
  realizes B1
  ref gh:hc/api/models.py#L493-L541
  ensures deadline
  back C1: the next ping is on time
  next C2
step C2: Find a check whose alert_after has passed
  realizes B2
  ref gh:hc/api/management/commands/sendalerts.py#L135-L156
  requires deadline
  next C3: the check is down
  back C2: not down yet, so move alert_after
step C3: Set the status to down, if no other process did
  realizes B2
  ref gh:hc/api/management/commands/sendalerts.py#L164-L168
  ensures down
  next C4
step C4: Record the flip
  realizes B2
  ref gh:hc/api/management/commands/sendalerts.py#L170-L175
  requires down
  ensures recorded: there is a flip that nobody has processed
  next C5
step C5: Mark the flip as processed, if no other process did
  realizes B3
  ref gh:hc/api/management/commands/sendalerts.py#L110-L116
  requires recorded
  ensures claimed: no other worker takes this flip
  guards alerting#I1
  next C6
step C6: Send to each integration
  realizes B3
  ref gh:hc/api/management/commands/sendalerts.py#L35-L55
  requires claimed
  guards alerting#I2
```
