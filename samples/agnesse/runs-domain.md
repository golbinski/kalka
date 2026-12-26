---
kalka_kind: domain
kalka_domain: runs
---

# Runs in AgNesse

AgNesse is a wiki whose pages are acceptance tests. AI agents write the pages, run them and read the results. The invariants are what its README promises.

```glossary
term suite: A page whose child pages are tests; it says whether they may run in parallel
  form suites
term Slim process: The separate process in which a test runs
  form Slim processes
term worker: One of the places where a parallel suite runs a test, with its own Slim process
  form workers
```

```invariants
invariant R1: A sequential suite never overlaps parallel work
invariant R2: After a crash, a stop or the end of a suite, no worker keeps a Slim process that is no longer needed
```
