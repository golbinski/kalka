---
kalka_kind: domain
kalka_domain: seastar
---

# Seastar

Seastar is a C++ framework for fast servers. It starts one thread for each processor core and never lets that thread wait. Each thread has its own memory and its own work, and the threads work together only by sending messages.

These words and rules hold everywhere in Seastar. Each part has a domain of its own below this one.

```glossary
term shard: One thread on one processor core, with its own memory
  form shards

term task: A piece of work that a shard runs until it ends or gives way
  form tasks

term turn: One round of the loop in which a shard runs what is ready and looks for more
  form turns
```

```invariants
invariant one-task-at-a-time: A shard runs one task at a time, and nothing interrupts it
  why the data of a shard needs no locks

invariant never-block: A task never makes the thread of its shard wait
  why nothing else on that shard would run meanwhile

invariant nothing-shared: Shards do not write to the same memory, unless a domain says where and why; they send messages
  why with many cores, each write to shared memory slows all of them down
```

## Where this was checked

In Seastar's code and documentation of 31 December 2026:

- `one-task-at-a-time`: [reactor.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/reactor.cc#L2803-L2816)
- `never-block`: [tutorial.md](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/doc/tutorial.md#L33)
- `nothing-shared`: [tutorial.md](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/doc/tutorial.md#L50), [smp.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/smp.hh#L408)
