---
kalka_kind: domain
kalka_domain: seastar.tasks
kalka_parent: seastar
---

# Futures and coroutines

A task that needs something later gets a future for it and gives way. When the result is there, the task goes on.

```glossary
term future: A result that may not be there yet
  form futures

term promise: The other end of a future, where the result is put in
  form promises

term coroutine: A function that can give way in the middle and go on later
  form coroutines
```

```invariants
invariant one-reader: A future is read once, by one reader
  why reading takes the result out

invariant errors-in-the-future: An operation that fails says so in its future, and does not throw
  why a caller that only looks at the future would miss it, and its cleanup would not run

invariant dropped-promise: A promise that is dropped without a result gives its future an error
  why somebody may be waiting for it

invariant no-silent-error: An error that nobody read is written to the log

invariant lives-until-done: What an operation uses lives until its future has a result
  why the operation goes on after the call returned

invariant long-loops-give-way: A loop that can take long gives way when its time is used up
  why a shard that does not come around keeps all others waiting
```

## Where this was checked

In Seastar's code and documentation of 31 December 2026:

- `one-reader`: [tutorial.md](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/doc/tutorial.md#L1120)
- `errors-in-the-future`: [tutorial.md](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/doc/tutorial.md#L873)
- `dropped-promise`: [future.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/future.cc#L70-L75)
- `no-silent-error`: [future.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/future.hh#L613), [future.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/future.cc#L195-L198)
- `lives-until-done`: [tutorial.md](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/doc/tutorial.md#L1009)
- `long-loops-give-way`: [preempt.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/preempt.hh#L66-L72)
