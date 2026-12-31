---
kalka_kind: domain
kalka_domain: seastar.lifecycle
kalka_parent: seastar
---

# Starting and stopping

A server stops in the opposite order of its start, and waits for what is still running.

```glossary
term exit task: Work that a program leaves with Seastar for the end
  form exit tasks
```

```invariants
invariant closed-first: What can be closed or stopped is closed before it is destroyed
  why a destructor cannot wait

invariant last-in-first-out: Exit tasks run in the opposite order of their coming, one after the other
  why what came later may use what came before

invariant no-late-exit-task: Nobody adds an exit task once stopping has begun

invariant first-shard-first: The first shard finishes its exit tasks before the others begin theirs
```

## Where this was checked

In Seastar's code and documentation of 31 December 2026:

- `closed-first`: [gate.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/gate.hh#L105), [sharded.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/sharded.hh#L591-L593)
- `last-in-first-out`: [reactor.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/reactor.cc#L2597-L2599)
- `no-late-exit-task`: [reactor.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/reactor.cc#L2581-L2584)
- `first-shard-first`: [reactor.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/reactor.cc#L2610-L2627)
