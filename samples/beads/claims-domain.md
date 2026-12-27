---
kalka_kind: domain
kalka_domain: claims
---

# Claims in Beads

Beads keeps the work of several AI agents as issues. The invariants are what its documentation promises.

```glossary
term issue: A piece of work that agents share
  form issues
term worker: An agent that takes issues and works on them
  form workers
term claim: An issue is in progress and names the worker that has it
  form claims
term lease: How long a claim lasts without a sign of life; it is kept in a table of its own
  form leases
term slot: The one issue that says who may resolve merge conflicts now
  form slots
```

```invariants
invariant R1: Of several workers that claim one issue, one gets it
invariant R2: The issue of a worker that died goes back to the ready list
invariant R3: A worker that is alive is not robbed of its issue
invariant R4: One worker at a time holds the slot
```
