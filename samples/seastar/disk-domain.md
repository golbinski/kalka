---
kalka_kind: domain
kalka_domain: shards.disk
kalka_parent: shards
---

# The disk in Seastar

Seastar holds disk requests back itself, because a disk that is given too many at once answers all of them late.

```glossary
term disk request: One read or write that a shard wants from the disk
  form disk requests
term budget: How much a group of tasks may ask of the disk now; it fills up again with time
```

```invariants
invariant D1: A shard does not sleep while one of its disk requests waits for budget
  why budget comes back with time, and no event tells the shard
invariant D2: A disk request goes to the disk only when its group has the budget for it
```
