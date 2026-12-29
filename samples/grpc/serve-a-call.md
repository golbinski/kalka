---
kalka_id: ed9a5a9e-4ee0-442f-8222-e16c56e2fe17
kalka_kind: blueprint
kalka_parent: 0f985dfe-b6d6-42cf-8a65-006b0e500ba4
repo: grpc/grpc
base_sha: c560bbe5a9dfd2fcc83d5666cebfd86b1dd9bdab
---

# Serve a call

A call has arrived, and the application has asked for one. These two things happen in any order, on different threads. Whoever comes first waits for the other.

```goals
goal V1: A call and a request find each other, whichever comes first
  realizes parent#G1
goal V2: A server that cannot keep up says so, and does not collect calls without end
  realizes parent#G3
```

```trace
lane server

step D1: The application asks for a call
  next D3
step D2: A call arrives
  next D3
step D3: Bring the two together, or let the first one wait
  realizes V1
  next D4: both are there
  next D5: the call has waited too long
step D4: Give the call to the application
step D5: End the call
  realizes V2

lane code

step H1: Take the request of the application
  realizes D1
  ref gh:src/core/server/server.cc#L2108-L2124
  guards call.server#R1
  next H2
step H2: Put it in the queue, and look for a waiting call
  realizes D3
  ref gh:src/core/server/server.cc#L866-L926
  next H6: a call was waiting
  next H4: a call arrives later
step H3: Take the call that has arrived
  realizes D2
  ref gh:src/core/server/server.cc#L2454-L2466
  next H4: the server is open
  next H7: it is stopping
step H4: Take a request out of the queue
  realizes D3
  ref gh:src/core/server/server.cc#L928-L939
  next H6: there is one
  next H5: there is none
step H5: Look once more under the lock, then let the call wait
  realizes D3
  ref gh:src/core/server/server.cc#L940-L969
  why Without the second look, a request could come in just before the call waits, and both would wait
  next H6: a request comes
  next H7: too many are waiting
step H6: Publish the call as the event of the request
  realizes D4
  ref gh:src/core/server/server.cc#L2425-L2452
  guards call.server#R1
step H7: End the call
  realizes D5
  ref gh:src/core/server/server.cc#L2476-L2480
```

This is the path of the older call code. The newer one does the same in `MatchRequest` and `MatchAndPublishCall`.
