---
kalka_kind: domain
kalka_domain: seastar.memory
kalka_parent: seastar
---

# Memory

Seastar divides the memory between the shards when it starts. A shard allocates from its own part, without locks.

```glossary
term reclaimer: A function that gives memory back when a shard runs short of it
  form reclaimers
```

```invariants
invariant own-part: A shard allocates only from its own part of the memory
  why allocating needs no locks then

invariant back-to-its-owner: Memory freed on another shard goes back to the shard it came from

invariant address-names-the-shard: The address of an object says which shard it belongs to
  why freeing has to be fast

invariant reclaim-before-failing: A shard asks its reclaimers before it says that there is no memory
```

## Where this was checked

In Seastar's code and documentation of 31 December 2026:

- `own-part`: [memory.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/memory.cc#L1980-L1985)
- `back-to-its-owner`: [memory.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/memory.cc#L1114-L1126)
- `address-names-the-shard`: [memory.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/memory.cc#L302-L306)
- `reclaim-before-failing`: [memory.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/memory.cc#L875-L878)
