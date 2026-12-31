---
kalka_kind: domain
kalka_domain: seastar.sync
kalka_parent: seastar
---

# Waiting for each other

Tasks of one shard need no locks. They still have to wait: for their turn, for something to happen, or for others to finish.

```glossary
term waiter: A task that waits in a line until somebody wakes it
  form waiters

term semaphore: A number of units that tasks take and give back; who gets none waits
  form semaphores

term unit: One piece of what a semaphore gives out
  form units

term gate: A count of the tasks inside; once it is closed, nobody comes in
  form gates

term condition variable: A line of waiters that somebody wakes when something changed
  form condition variables

term abort source: A way to tell many operations at once that they should stop
  form abort sources

term subscription: A function that an abort source calls when it is asked to abort
  form subscriptions
```

```invariants
invariant served-in-order: A semaphore serves its waiters in the order they came
  why somebody who needs many units would never get them otherwise

invariant units-come-back: Units that were taken are given back, also when the work fails
  why the others would wait for ever

invariant no-wait-no-error: A wait that finds what it needs at once succeeds, also after an abort or a timeout

invariant ends-once: A waiter ends once: it is woken, or it times out, or it is aborted

invariant gone-from-the-line: A waiter that timed out or was aborted is no longer in the line
  why a wake-up meant for somebody else would be lost on it

invariant look-again: A woken waiter looks again whether what it waited for is true
  why another task may have changed it in between

invariant closed-gate: A closed gate lets nobody in

invariant waits-for-the-last: Closing a gate ends when the last task inside has left

invariant called-at-most-once: An abort source calls a subscription at most once

invariant called-inside-the-abort: A subscription runs inside the call that asks to abort: it does not wait, and does not throw

invariant too-late-to-subscribe: Who subscribes after the abort is not called, and has to look for himself
```

## Where this was checked

In Seastar's code and documentation of 31 December 2026:

- `served-in-order`: [semaphore.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/semaphore.hh#L234-L236), [semaphore.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/semaphore.hh#L239-L246)
- `units-come-back`: [semaphore.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/semaphore.hh#L547-L549)
- `no-wait-no-error`: [semaphore.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/semaphore.hh#L372-L382)
- `ends-once`: [condition-variable.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/condition-variable.hh#L136-L139), [condition-variable.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/condition-variable.cc#L47-L50)
- `gone-from-the-line`: [condition-variable.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/condition-variable.cc#L47-L50), [semaphore.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/semaphore.hh#L197-L199)
- `look-again`: [condition-variable.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/condition-variable.hh#L207)
- `closed-gate`: [gate.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/gate.hh#L112-L118)
- `waits-for-the-last`: [gate.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/gate.hh#L132-L137)
- `called-at-most-once`: [abort_source.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/abort_source.hh#L90-L95)
- `called-inside-the-abort`: [abort_source.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/abort_source.hh#L127-L138)
- `too-late-to-subscribe`: [abort_source.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/abort_source.hh#L69-L74)
