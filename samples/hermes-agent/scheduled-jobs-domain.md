---
kalka_kind: domain
kalka_domain: jobs
---

# Scheduled jobs in Hermes Agent

Hermes Agent runs prompts on a schedule. The invariants are what its page about the scheduler, `cron-internals.md`, promises for a job that repeats.

```glossary
term job: A prompt with a schedule, kept in the store of an agent
  form jobs
term occurrence: One moment at which a job is due
  form occurrences
term stamp: The note `pending_slot` on a job: this occurrence was moved past, and nobody has claimed it yet
  form stamps
term claim: The note `fire_claim` on a job: who runs it now, and since when
  form claims
term ledger: The list of all runs, each with the occurrence it ran for
```

```invariants
invariant R1: An occurrence of a job that repeats runs at most once
invariant R2: Every occurrence runs, or a log line says why it was skipped
invariant R3: A lost occurrence is restored at most once
invariant R4: A job that is paused, disabled or finished never starts
invariant R5: A run that lost its claim never writes over the run that has it now
```
