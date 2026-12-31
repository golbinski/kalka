---
kalka_id: 3e8d2f90-7c14-4b5a-9d63-f0a4b1c6e278
kalka_kind: blueprint
kalka_parent: [seastar.net, seastar.shards]
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# Spread short connections evenly

A server with many short connections gives shard 0 up to three times as many as the others: [seastar#3514](https://github.com/scylladb/seastar/issues/3514). Shard 0 accepts all connections and counts them. When one of its own ends, it knows at once. When one of another shard ends, a message has to come first. So the others always look busier than they are, and shard 0 gives itself the next one.

Two people proposed to let every shard change the counters directly. Both times the maintainer said no, because of the rule `seastar#nothing-shared`. He proposed what this plan describes: every shard accepts connections and counts its own, so that the mistakes point in all directions.

```goals
goal G1: With tens of thousands of short connections a second, no shard gets clearly more than the others
goal G2: No shard waits for another to accept a connection
```

```invariants
for seastar.net

invariant evenly-spread: A new connection goes to the shard with the fewest of those that its listener gave out, unless the listener was told otherwise
  why one busy shard makes the whole server slow

invariant own-count: A listener counts only the connections it gave out itself, on its own shard
  why a counter for all would be written by all shards
```

```trace
lane idea

step I1: Every shard can take in new connections
  realizes G2
  next I2
step I2: It gives each to a shard that has few of its connections
  realizes G1
  next I3
step I3: It hears when a connection has ended

lane code

step C1: Open a listener for the same address on every shard
  realizes I1
  change modified
  ref gh:src/net/posix-stack.cc#L920-L934
  guards own-count
  next C2
step C2: The system gives a new connection to one of the listeners
  realizes I1
  ref gh:src/net/posix-stack.cc#L810-L814
  next C3
step C3: Choose the shard with the fewest connections of this listener
  realizes I2
  change modified
  ref gh:include/seastar/net/posix-stack.hh#L68-L76
  guards seastar.net#evenly-spread
  guards own-count
  ensures counted: the listener counts this connection for its shard
  next C4
step C4: Of several with the fewest, take the next one after the last choice
  realizes I2
  change new
  why With few connections all counts are equal, and the first shard would win every time
  guards seastar.net#evenly-spread
  next C5
step C5: Send the connection to the chosen shard
  realizes I2
  ref gh:src/net/posix-stack.cc#L741-L747
  guards seastar#nothing-shared
  next C6: a server runs there
  next C7: nobody listens there any more
step C6: Serve the connection until it ends
  realizes I2
  guards seastar.net#stays-on-its-shard
  next C7
step C7: Tell the listener that counted it
  realizes I3
  change modified
  ref gh:include/seastar/net/posix-stack.hh#L103-L111
  requires counted
  guards seastar#nothing-shared
  next C8
step C8: The listener counts one less
  realizes I3
  change modified
  ref gh:include/seastar/net/posix-stack.hh#L65-L67
  why The message still comes late, but each listener is wrong in its own favour, and no longer all for shard 0
  requires counted
  ends counted
  guards own-count
```

## What this plan cannot say

Whether it works is a question of numbers: how late the messages come, how many shards there are, how the system deals out connections. The issue has [a test that measures it](https://github.com/scylladb/seastar/issues/3514): 153,509 connections on shard 0, and about 82,000 on each of the other three. The goal G1 needs that test. A trace can show that nothing is forgotten, not that "clearly more" will not happen.
