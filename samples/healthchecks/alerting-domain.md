---
kalka_kind: domain
kalka_domain: alerting
---

# Alerting in Healthchecks

Healthchecks watches scheduled jobs. A job sends a ping when it has run. When the ping does not come, Healthchecks tells the people who asked.

```glossary
term check: One job that Healthchecks watches
  form checks
term ping: The signal a job sends to say that it ran, started or failed
  form pings
term grace time: How long a ping may be late before the check goes down
term flip: One recorded change of a check's status, from which alerts are sent
  form flips
term integration: One way to tell people, such as email or a chat channel
  form integrations
```

```invariants
invariant I1: One flip is processed by one worker only
  why several sendalerts processes may run, and nobody wants the same alert twice
invariant I2: A check that goes up from new or paused sends no alert
  why nothing was wrong before
```
