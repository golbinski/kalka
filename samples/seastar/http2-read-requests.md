---
kalka_id: 8f36a1c7-0e52-4d9b-a7f8-c4b2e5d90a13
kalka_kind: blueprint
kalka_parent: a4d7c613-2b98-4f05-9e7a-83c5d1f6b0e9
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# Read mixed requests

The frames of many requests arrive mixed on one connection. Each request goes to its handler as soon as its headers are there. The handlers run in the background: reading goes on without waiting for them. What happens when a handler is ready is in "Send replies as they are ready".

```goals
goal A1: A slow handler does not hold up the requests that come after it on the same connection
  realizes parent#G1
goal A2: A handler gets the same request object as today
  realizes parent#G2
```

```invariants
invariant unpacked-in-order: The headers of a connection are unpacked in the order they came, also those of a request that is refused
  why they are packed with what came before, and leaving one out garbles all that follow
```

```trace
lane idea

step I1: Requests arrive, mixed
  next I2
step I2: Each is given to its handler at once
  realizes A1
  realizes A2

lane code

step F1: Read the next frame
  realizes I1
  change new
  next F2: headers
  next F5: a piece of a body
  next F8: the client has closed the connection
step F2: Unpack the headers
  realizes I1
  change new
  guards unpacked-in-order
  guards seastar.net.http#refused-when-too-large
  ensures unpacked: the packing state is the same at both ends
  next F3: the request is fine
  next F4: it is refused
step F3: Open an HTTP/2 stream, and call the handler in the background
  realizes I2
  change new
  ref gh:src/http/httpd.cc#L425-L444
  requires unpacked
  guards seastar.tasks#lives-until-done
  back F1: always
step F4: Refuse this HTTP/2 stream only
  realizes I2
  change new
  requires unpacked
  guards seastar.net.http#every-request-is-answered
  back F1: always
step F5: Look for the HTTP/2 stream that the piece belongs to
  realizes I2
  change new
  next F6: it is open
  next F7: it is not, or not any more
step F6: Give the piece to its handler
  realizes I2
  change new
  back F1: always
step F7: Drop the piece, but count it for the window of the connection
  realizes I2
  change new
  why The client may have sent it before it heard that the request ended; a piece that is not counted would close the window for ever
  guards parent#bounded-by-connection
  back F1: always
step F8: Wait for the handlers that still run, and close the connection
  realizes I2
  change new
  guards seastar.net#closed-before-destroyed
```
