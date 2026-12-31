---
kalka_kind: domain
kalka_domain: seastar.disk
kalka_parent: seastar
---

# The disk

Seastar holds disk requests back itself, because a disk that is given too many at once answers all of them late.

```glossary
term disk request: One read or write that a shard wants from the disk
  form disk requests

term budget: How much a group of tasks may ask of the disk now; it fills up again with time
```

```invariants
invariant awake-for-budget: A shard does not sleep while one of its disk requests waits for budget
  why budget comes back with time, and no event tells the shard

invariant within-budget: A disk request goes to the disk only when its group has the budget for it

invariant budget-by-need: Groups get budget by what they have waiting, and at most by their shares

invariant nobody-gets-nothing: A group with a waiting disk request always gets some budget

invariant one-shared-counter: All shards take the budget of a disk from one shared counter, and tell it only of large changes
  why the disk is one for all; small changes are kept back to keep the counter quiet

invariant memory-stays: The memory of a disk request stays where it is until the request is done
  why the disk writes into it by itself

invariant fits-the-blocks: Place, length and memory of a disk request fit the blocks of the disk

invariant safe-after-flush: What was written is safe from a crash only after a flush
```

## Where this was checked

In Seastar's code and documentation of 31 December 2026:

- `awake-for-budget`: [reactor.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/reactor.cc#L2979-L3008)
- `within-budget`: [io_queue.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/io_queue.cc#L294)
- `budget-by-need`: [io-scheduler.md](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/doc/io-scheduler.md#L126), [io_queue.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/io_queue.cc#L691)
- `nobody-gets-nothing`: [io-scheduler.md](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/doc/io-scheduler.md#L191)
- `one-shared-counter`: [shared_token_bucket.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/util/shared_token_bucket.hh#L58-L60), [io-scheduler.md](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/doc/io-scheduler.md#L200-L201)
- `memory-stays`: [file.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/file.hh#L367)
- `fits-the-blocks`: [file.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/file.hh#L443)
- `safe-after-flush`: [file.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/file.hh#L472-L476)
