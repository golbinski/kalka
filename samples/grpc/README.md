# gRPC: one call that ends once

With [gRPC](https://github.com/grpc/grpc) a program calls a function that runs on another machine. This sample is a map of what its C++ core does for that, on both sides: finding a server, connecting again, trying again, serving, and stopping without losing work.

The plans were written from the project's public code and documents. The project's authors did not write or review them.

| Read | To see |
|---|---|
| `make-a-call.md`, `run-a-server.md` | the two halves; the other plans are their parts |
| `start-a-call.md` | with a story: **how a call finds its way** |
| `connect-again.md`, `try-a-call-again.md` | what is repaired without the application noticing it, and where that ends |
| `serve-a-call.md` | how calls and requests for calls find each other |
| `stop-a-server.md` | with a story: **how a server stops without dropping anyone** |
| `say-goodbye.md` | the hard part: how both sides give up a connection while calls run on it |
| `answer-every-request.md`, `hold-the-connection.md` | two open problems on this map, each with a change and a story |
| `call-domain.md`, `channel-domain.md`, `server-domain.md` | the words and rules: for both sides, for the client, for the server |

**What kalka says about the program of today,** in `say-goodbye.md`:

```
step M6: unestablished held: not true on M1 → M3 → M4 → M5 → M6
```

gRPC has a new HTTP/2 code that is still off. With it, a running call does not hold its connection. A goodbye from the server takes the connection off the client's list, and then nobody holds it any more.

This is [#44193](https://github.com/grpc/grpc/issues/44193), "the new server ignores the grace period". On the map, the new server takes the same way as the old one. The step that differs is in the new client. That client's behaviour was reported before, in [#44136](https://github.com/grpc/grpc/pull/44136); the map shows that the two are one problem.

**Tried in the code.** A server sent 25 messages, one each 0.1 seconds. After one second it was stopped with a grace period of 3 seconds.

| server | client | messages that arrived | the stop took |
|---|---|---|---|
| today | today | 25 | 1.4 s |
| new | today | 25 | 1.4 s |
| today | new | 10, then "Orphaned" | 0.01 s |
| new | new | 10, then "Orphaned" | 0.01 s |
| today or new | new, with the change in `hold-the-connection.md` | 25 | 1.4 s |

With 60 messages, which is longer than the grace period, the stop took 3.0 seconds, also with the change.

A server can also close a connection because of its age. With the new client, the running call was lost there too: 10 of 30 messages. With the change it got all 30, and the next call went to a new connection at once.

In [#43934](https://github.com/grpc/grpc/issues/43934), a request that is made during a stop sometimes gets no event. Both were started at the same time, 300,000 times: 21 requests never got one. With the change that the issue proposes, every request got its event.

This was done with gRPC at the commit in `base_sha`, on Linux, without encryption and without gRPC's own tests. The changes are the smallest that show the idea.
