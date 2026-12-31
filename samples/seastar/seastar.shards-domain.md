---
kalka_kind: domain
kalka_domain: seastar.shards
kalka_parent: seastar
---

# Shards and messages

Seastar starts one thread for each processor core. A task may wait for another shard, but its own shard then runs other tasks.

```glossary
term message: A function that one shard asks another to run, and later its result
  form messages

term guest: An object that is used on one shard and belongs to another
  form guests

term service group: Messages that share one limit on how many run at a time
  form service groups
```

```invariants
invariant no-lost-message: A shard never sleeps while a message is waiting for it
  why nobody would wake it, and the sender would wait for an answer that does not come

invariant sender-frees-message: A message is freed by the shard that created it
  why each shard owns its memory

invariant sees-what-came-before: A shard that gets a message sees everything the sender wrote before sending it

invariant dies-at-home: A guest is destroyed on the shard it belongs to
  why its memory and its other parts are there

invariant no-calls-in-a-circle: A message never waits for another one of its own service group
  why when the limit is reached, both would wait for ever

invariant stopped-on-every-shard: A service that runs on all shards is stopped on all of them before it is destroyed
```

## Where this was checked

In Seastar's code and documentation of 31 December 2026:

- `no-lost-message`: [reactor.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/core/reactor.cc#L3078-L3093)
- `sender-frees-message`: [smp.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/smp.hh#L276-L277)
- `sees-what-came-before`: [smp.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/smp.hh#L211-L212)
- `dies-at-home`: [sharded.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/sharded.hh#L963-L972)
- `no-calls-in-a-circle`: [smp.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/smp.hh#L98-L106)
- `stopped-on-every-shard`: [sharded.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/sharded.hh#L591-L593)
