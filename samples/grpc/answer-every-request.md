---
kalka_id: 02861b5c-5c7b-4879-afad-defe50cde714
kalka_kind: blueprint
kalka_parent: 0f985dfe-b6d6-42cf-8a65-006b0e500ba4
repo: grpc/grpc
base_sha: c560bbe5a9dfd2fcc83d5666cebfd86b1dd9bdab
---

# Answer every request

An application asks for a call on one thread and stops the server on another. Now and then the request gets no event at all. The completion queue can then never be closed, and the program hangs at its end: [grpc/grpc#43934](https://github.com/grpc/grpc/issues/43934).

The request looks whether the server is stopping, and is put in the queue after that. The stop empties the queue. If all of the stop happens between the look and the queue, nobody is left who would find the request.

This plan is the repair that the issue proposes, put in its place on the map.

```goals
goal B1: A request that is made during a stop gets its event
  realizes parent#G3
```

```trace
lane idea

step I1: Look whether the server is stopping
  next I2: it is not
  next I4: it is
step I2: Put the request in the queue
  next I3
step I3: Look again, because a stop may have passed in between
  realizes B1
  next I4: it is stopping now
step I4: Give the request its event
  realizes B1

lane code

step Y1: Look whether the server is stopping
  realizes I1
  ref gh:src/core/server/server.cc#L2108-L2112
  next Y2: it is not
  next Y5: it is
step Y2: Put the request in the queue
  realizes I2
  ref gh:src/core/server/server.cc#L866-L868
  next Y3
step Y3: Look again whether the server is stopping
  realizes I3
  change new
  why Either the stop finds the request in the queue, or the request finds the stop
  guards call.server#R1
  next Y4: it is stopping now
step Y4: Empty the queues once more, as the stop does
  realizes I4
  ref gh:src/core/server/server.cc#L1897-L1906
  change modified
  why Which of the two takes the request out does not matter, only one of them can
  guards call.server#R1
step Y5: Give the request an event without a call
  realizes I4
  ref gh:src/core/server/server.cc#L1849-L1856
```

## A request nobody finds

```walkthrough
stop W1: Two threads
  says One thread asks for the next call. At the same moment, another one
    stops the server.
  shows Y1
  how The two do not hold a common lock here, so their steps can mix.

stop W2: The server is not stopping yet
  says Our request looks, and sees nothing special. So it may go on. Then
    its thread is paused by the system for a moment.
  shows I1

stop W3: The whole stop passes by
  says The stop empties the queue. Our request is not in it yet. The stop
    looks for connections, finds none, and reports that it is done.
  shows call.server#R2

stop W4: Then the request goes in the queue
  says Nobody will ever look into this queue again. The thread that waits
    for the event waits forever.
  shows Y2
  without Y3

stop W5: One more look
  says With the new step, the request looks again after it is in the queue.
    Now it sees the stop, and takes care of itself.
  shows Y3
```
