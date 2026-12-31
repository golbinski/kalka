---
kalka_id: d18e4f5b-93a6-4c70-b5e1-27a0c8f6d3e4
kalka_kind: blueprint
kalka_parent: a4d7c613-2b98-4f05-9e7a-83c5d1f6b0e9
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# Say goodbye

When the server stops, it tells the client the number of the last request it will still answer. The client can safely send the later ones to another server.

```goals
goal A1: Each request that the server began is answered
  realizes parent#G5
goal A2: The client knows for certain which requests were not begun
  realizes parent#G5
goal A3: Stopping ends, even when a client does not play along
```

```trace
lane idea

step I1: The server is told to stop
  next I2
step I2: It tells the client what it will still answer
  realizes A2
  next I3
step I3: It finishes that, and closes the connection
  realizes A1
  realizes A3

lane code

step J1: Accept no more connections
  realizes I1
  ref gh:src/http/httpd.cc#L376-L389
  next J2
step J2: Say goodbye, with the highest number there is
  realizes I2
  change new
  why Requests may be on their way already; a real number now would lose them
  next J3
step J3: Wait as long as a message needs there and back
  realizes I2
  change new
  why Then every request sent before the client heard the goodbye is here
  ensures all-here: no more requests are on their way
  next J4
step J4: Say goodbye again, with the number of the last request that came
  realizes I2
  change new
  requires all-here
  guards seastar.net.http#started-is-finished
  next J5
step J5: Wait for the handlers that still run
  realizes I3
  change new
  guards seastar.net.http#started-is-finished
  next J6: all have ended
  next J7: the time for stopping is over
step J7: Give up those that still run
  realizes I3
  change new
  why A client that never reads would keep the server from stopping
  next J6
step J6: Close the connection
  realizes I3
  change modified
  ref gh:src/http/httpd.cc#L376-L389
  guards seastar.net#closed-before-destroyed
```
