---
kalka_kind: domain
kalka_domain: seastar.net.rpc
kalka_parent: seastar.net
---

# Calls between servers (RPC)

A client runs a function on a server as if it were its own. Many calls share one connection.

```glossary
term call: A function that a client asks a server to run, with a number of its own
  form calls

term verb: The number that says which function a call means
  form verbs

term answer: The result of a call, or its error, sent back with the number of the call
  form answers

term permit: The memory that a call may use on the server
  form permits

term RPC stream: A connection of its own that belongs to another one and carries many pieces of data
  form RPC streams
```

```invariants
invariant number-used-once: The number of a call is never used again on its connection
  why a late answer would end the wrong call

invariant answers-in-any-order: Answers come in any order, and find their call by its number

invariant features-first: Both ends agree on the features of a connection before the first call

invariant memory-first: The server starts a call only when it has a permit for it
  why many large calls would use up the memory of the shard

invariant permit-until-answered: A call keeps its permit until its answer is sent

invariant late-calls-are-dropped: A call whose time is over before it gets its permit is not run
  why nobody waits for its answer

invariant unknown-verb-is-answered: A call with an unknown verb gets an error, and the connection goes on
  why servers of two versions talk to each other

invariant stream-ends-with-its-parent: An RPC stream ends when the connection it belongs to ends

invariant stop-waits-for-calls: Stopping the server ends when the calls that run have ended
```

## Where this was checked

In Seastar's code and documentation of 31 December 2026:

- `number-used-once`: [rpc.md](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/doc/rpc.md#L116), [rpc.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/rpc/rpc.hh#L609)
- `answers-in-any-order`: [rpc.md](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/doc/rpc.md#L187), [rpc.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/rpc/rpc.cc#L904)
- `features-first`: [rpc.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/rpc/rpc.cc#L1319-L1321)
- `memory-first`: [rpc.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/rpc/rpc.cc#L177)
- `permit-until-answered`: [rpc_impl.hh](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/include/seastar/rpc/rpc_impl.hh#L720-L722)
- `late-calls-are-dropped`: [rpc.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/rpc/rpc.cc#L190)
- `unknown-verb-is-answered`: [rpc.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/rpc/rpc.cc#L1337-L1340)
- `stream-ends-with-its-parent`: [rpc.md](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/doc/rpc.md#L68), [rpc.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/rpc/rpc.cc#L1400-L1407)
- `stop-waits-for-calls`: [rpc.cc](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/rpc/rpc.cc#L1486-L1491)
