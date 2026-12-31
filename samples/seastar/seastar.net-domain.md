---
kalka_kind: domain
kalka_domain: seastar.net
kalka_parent: seastar
---

# Connections

One shard serves a connection from the beginning to the end. Which one is decided when the connection comes in.

```glossary
term connection: Two programs that send each other bytes; here, the end that one shard holds
  form connections

term listener: A place where new connections come in
  form listeners

term stream: One direction of a connection, read or written in pieces
  form streams
```

```invariants
invariant stays-on-its-shard: A connection stays on the shard it was given to when it came in
  why its streams, its buffers and its waiting tasks are there

invariant evenly-spread: A new connection goes to the shard with the fewest, unless the listener was told otherwise
  why one busy shard makes the whole server slow

invariant nobody-listens: A connection that nobody accepts any more is closed

invariant one-write-at-a-time: A write to a stream starts only after the one before is done
  why the bytes would mix

invariant every-byte-once: What one end wrote arrives at the other end once, in order, or the connection fails

invariant closed-before-destroyed: A stream that was written to is closed before it is destroyed
  why the last bytes would be lost without a word
```

## Where this was checked

In Seastar's code and documentation of 31 December 2026:

- `stays-on-its-shard`: [posix-stack.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/net/posix-stack.cc#L731-L747)
- `evenly-spread`: [posix-stack.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/net/posix-stack.hh#L68-L76), [api.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/net/api.hh#L348-L360)
- `nobody-listens`: [posix-stack.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/net/posix-stack.cc#L846-L847)
- `one-write-at-a-time`: [iostream.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/iostream.hh#L241-L243)
- `every-byte-once`: [iostream-impl.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/iostream-impl.hh#L85-L88)
- `closed-before-destroyed`: [iostream.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/core/iostream.hh#L578-L584)
