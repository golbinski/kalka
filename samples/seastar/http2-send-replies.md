---
kalka_id: 2c74d0ea-95b1-4e68-83af-b6f91d7c5e20
kalka_kind: blueprint
kalka_parent: a4d7c613-2b98-4f05-9e7a-83c5d1f6b0e9
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# Send replies as they are ready

Many handlers finish in any order, and all want to write to the same connection. Headers must go out in the order they were packed. Bodies take turns.

```goals
goal A1: A reply that is ready does not wait for one that is not
  realizes parent#G1
goal A2: A handler gives back the same reply object as today
  realizes parent#G2
```

```invariants
invariant packed-is-sent: Headers that were packed are sent in the same order, with nothing left out
  why the client unpacks each with what came before
```

```trace
lane idea

step I1: A handler has made its reply
  realizes A2
  next I2
step I2: The reply leaves, mixed with the others
  realizes A1

lane code

step R1: Look whether the client still wants the reply
  realizes I1
  change new
  next R2: it does
  next R6: it has cancelled the request
step R2: Wait until nobody else writes
  realizes I2
  change new
  guards seastar.net#one-write-at-a-time
  ensures alone: this reply is the only one that writes
  next R3
step R3: Pack the headers, and send them at once
  realizes I2
  change new
  requires alone
  guards packed-is-sent
  guards seastar.net.http#every-request-is-answered
  guards seastar.net.http#replies-in-order
  next R4
step R4: Send one piece of the body, and let the others write
  realizes I2
  change new
  requires alone
  ends alone
  guards seastar.net.http#few-replies-wait
  next R5: there is more
  next R6: that was all
step R5: Wait again until nobody else writes
  realizes I2
  change new
  guards seastar.net#one-write-at-a-time
  ensures alone
  back R4: always
step R6: Close the HTTP/2 stream
  realizes I2
  change new
```
