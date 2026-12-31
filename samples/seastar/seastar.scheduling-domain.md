---
kalka_kind: domain
kalka_domain: seastar.scheduling
kalka_parent: seastar
---

# Sharing the processor

Work of different kinds runs on the same shard. Groups keep one kind from taking all the time of the others.

```glossary
term scheduling group: Tasks of one kind that share processor time as one
  form scheduling groups

term shares: How much of the processor a scheduling group gets, compared with the others

term time slice: The longest time a scheduling group runs before the next one gets its chance
  form time slices
```

```invariants
invariant time-by-shares: Scheduling groups that have work get processor time in proportion to their shares

invariant spare-time-is-used: Time that one scheduling group does not need goes to those that have work

invariant no-saved-time: A scheduling group without work does not save up time for later
  why it would push all others aside when it wakes up

invariant stays-in-its-group: A new task runs in the scheduling group of the task that made it, unless it is told otherwise

invariant one-slice-at-a-time: A scheduling group gives way after one time slice when others have work
```

## Where this was checked

In Seastar's code and documentation of 31 December 2026:

- `time-by-shares`: [reactor.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/reactor.cc#L1095-L1099), [reactor.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/reactor.cc#L1107-L1112)
- `spare-time-is-used`: [reactor.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/reactor.cc#L3319-L3338)
- `no-saved-time`: [reactor.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/reactor.cc#L3192-L3205)
- `stays-in-its-group`: [task.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/task.hh#L53)
- `one-slice-at-a-time`: [reactor.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/reactor.cc#L2820-L2822)
