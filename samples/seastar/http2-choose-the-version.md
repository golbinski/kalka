---
kalka_id: 5e0b9d21-6c3f-4a87-b2d4-1f7e8a90c3b6
kalka_kind: blueprint
kalka_parent: a4d7c613-2b98-4f05-9e7a-83c5d1f6b0e9
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# Choose the version

The client says that it can speak HTTP/2, and the server picks. Over TLS both do it while they agree on the keys (ALPN). Without TLS, the client simply begins with a fixed text that no HTTP/1.1 request can begin with.

```goals
goal A1: Over TLS, a client that offers HTTP/2 gets it, when the server has it switched on
  realizes parent#G1
goal A2: A client that says nothing about HTTP/2 is served as today
  realizes parent#G3
```

```trace
lane idea

step I1: A client connects
  next I2
step I2: Both ends agree on a version
  realizes A1
  realizes A2

lane code

step E1: Accept the connection
  realizes I1
  ref gh:src/http/httpd.cc#L131-L136
  next E2: TLS is used
  next E4: TLS is not used
step E2: Finish the TLS handshake, and offer both versions in it
  realizes I2
  change modified
  ref gh:src/http/httpd.cc#L353-L369
  next E3
step E3: Ask TLS which version was picked
  realizes I2
  change new
  ref gh:include/seastar/net/tls.hh#L618-L624
  next E5: HTTP/2
  next E6: HTTP/1.1, or nothing
step E4: Read the first bytes, and keep them
  realizes I2
  change new
  why Only they say which version it is, and an HTTP/1.1 request needs them too
  guards seastar.net#every-byte-once
  ensures first-bytes: the bytes that were read are still there for whoever goes on
  next E5: the fixed text of HTTP/2
  next E6: anything else
step E5: Go on with HTTP/2
  realizes I2
  change new
step E6: Go on with HTTP/1.1, as today
  realizes I2
  ref gh:src/http/httpd.cc#L138-L151
  guards seastar.net.http#replies-in-order
```
