---
kalka_id: 91c0e7ab-5f3d-4a86-8e24-d7b36f0a1c55
kalka_kind: blueprint
kalka_parent: [seastar.net.rpc, seastar.shards]
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# Move a connection to the shard it is meant for

A client of ScyllaDB wants shard 3 of the server, because the data is there. It says so with the number of its own port. Between the two, a router may change that number, and the connection lands on another shard. Then every call takes a detour through the server: [seastar#1019](https://github.com/scylladb/seastar/issues/1019).

The maintainers agree that a connection should be able to move, and see the difficulty: what was read already is spread over several objects. This plan moves it at the one moment when almost nothing is spread yet, before the first call.

```goals
goal G1: A client that names a shard is served by that shard, whatever is between them
goal G2: A client and a server that do not know of this still understand each other
goal G3: No call and no byte is lost when a connection moves
```

```invariants
for seastar.net

invariant stays-on-its-shard: A connection changes its shard at most once, and only before its first call
  why its streams, its buffers and its waiting tasks are there

invariant moves-whole: A connection moves with every byte that was read from it and not used
```

```trace
lane idea

step I1: The client says which shard it wants
  realizes G2
  next I2
step I2: The server moves the connection there
  realizes G1
  realizes G3
  next I3
step I3: The client gets its answer from the right shard, and begins

lane code

step C1: Client: send the wanted shard with the features
  realizes I1
  change new
  ref gh:src/rpc/rpc.cc#L794-L800
  next C2
step C2: Server: read the features, before anything is answered
  realizes I1
  ref gh:src/rpc/rpc.cc#L1262-L1269
  guards seastar.net.rpc#features-first
  ensures silent: nothing was sent and no call was read on this connection
  next C3: another shard is wanted
  next C10: this one is, or none is named
step C3: Server: look whether this connection can move
  realizes I2
  change new
  why With TLS, the keys and counters of the connection are inside a library that cannot hand them over
  next C4: it can
  next C10: it uses TLS, or there is no such shard
step C4: Server: let go of the socket, and keep the bytes that were read and not used
  realizes I2
  change new
  ref gh:include/seastar/core/internal/pollable_fd.hh#L221
  requires silent
  guards moves-whole
  guards seastar.net#stays-on-its-shard
  guards seastar.net#closed-before-destroyed
  ensures leftover: the bytes that were read too early are kept
  ensures loose: no shard uses the socket
  next C6
step C6: Server: send the socket and the bytes to the wanted shard
  realizes I2
  change new
  requires loose
  requires leftover
  guards seastar#nothing-shared
  guards seastar.shards#no-calls-in-a-circle
  next C7: a server runs there
  next C12: it is stopping
step C7: Wanted shard: make a connection from them, that gives the kept bytes first
  realizes I2
  change new
  requires leftover
  ends loose
  guards moves-whole
  guards seastar.net#every-byte-once
  guards seastar.shards#dies-at-home
  next C8
step C8: Wanted shard: give the connection a number that names this shard
  realizes I2
  change new
  ref gh:src/rpc/rpc.cc#L1447-L1452
  why The shard is part of the number, and an RPC stream finds its connection by it
  guards seastar.net.rpc#stream-ends-with-its-parent
  next C9
step C9: Count the connection for this shard, and no longer for the other
  realizes I2
  change new
  ref gh:include/seastar/net/posix-stack.hh#L77-L80
  guards seastar.net#evenly-spread
  next C10
step C10: Answer the features, with the number of the connection
  realizes I3
  change modified
  ref gh:src/rpc/rpc.cc#L1263-L1269
  ends silent
  next C11
step C11: Read calls and answer them
  realizes I3
  ref gh:src/rpc/rpc.cc#L1322-L1355
step C12: Close the socket, as when nobody listens
  change new
  why The connection belongs to no shard at this moment, and nobody else would close it
  requires loose
  guards seastar.net#nobody-listens
```

## What this plan found out

- **The number of a connection holds its shard.** So the connection needs a new number after it moved, and the answer that carries the number must come from the new shard. Moving a connection later, which the discussion also considers, would change the number while RPC streams already use it.
- **TLS stays out.** Such a connection is served where it came in, as today.
