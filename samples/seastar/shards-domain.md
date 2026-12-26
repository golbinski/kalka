---
kalka_kind: domain
kalka_domain: shards
---

# Shards in Seastar

Seastar starts one thread for each processor core. Each thread owns its memory. A task may wait for another shard, but the thread then runs other tasks. The threads work together only by sending messages.

```glossary
term shard: One thread on one processor core, with its own memory
  form shards
term message: A function that one shard asks another to run, and later its result
  form messages
term turn: One round of the loop in which a shard runs what is ready and looks for more
  form turns
```

```invariants
invariant S1: A shard never sleeps while a message is waiting for it
  why nobody would wake it, and the sender would wait for an answer that does not come
invariant S2: A message is freed by the shard that created it
  why each shard owns its memory
```
