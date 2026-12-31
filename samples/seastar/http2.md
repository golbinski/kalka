---
kalka_id: a4d7c613-2b98-4f05-9e7a-83c5d1f6b0e9
kalka_kind: blueprint
kalka_parent: [seastar.net.http, seastar.tasks]
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# HTTP/2 in the HTTP server

With HTTP/1.1, a client gets one reply after the other on a connection. HTTP/2 mixes many requests and replies on one connection. People have asked for it since 2020: [seastar#734](https://github.com/scylladb/seastar/issues/734). It is too much for one change, so the parts have plans of their own below this one.

```goals
goal G1: A client gets the replies to many requests at the same time, over one connection
goal G2: A handler written for HTTP/1.1 serves HTTP/2 without a change
goal G3: A client that speaks only HTTP/1.1 notices nothing
goal G4: A client cannot use up the memory or the time of a shard, whatever it sends
goal G5: Stopping the server loses no request that it began to serve
```

| Part | What it adds |
|---|---|
| Choose the version | Both ends agree on HTTP/1.1 or HTTP/2, before the first request |
| Read mixed requests | Give each request to its handler at once |
| Send replies as they are ready | Many handlers write to one connection |
| Limit what a client can ask for | Windows, and limits for everything that costs memory or time |
| Say goodbye | Stop the server without losing what it began |

## What changes for the whole server

The word *stream* already means one direction of a connection here. HTTP/2 uses it for something else, so its name is always written in full.

```glossary
for seastar.net.http

term HTTP/2 stream: One request and its reply inside an HTTP/2 connection, with a number of its own
  form HTTP/2 streams

term frame: One piece of what is sent over HTTP/2; it belongs to one HTTP/2 stream, or to the whole connection
  form frames

term window: How many bytes of a body the other end may still send, until it is told that there is room again
  form windows
```

```invariants
for seastar.net.http

invariant replies-in-order: With HTTP/1.1, the replies on a connection leave in the order of their requests; with HTTP/2, each carries the number of its request
  why the client has to know which reply belongs to which request

invariant body-before-the-next: With HTTP/1.1, the next request is read only after the body of the one before it, or the connection is closed
  why the rest of a body would be taken for a request

invariant few-replies-wait: What waits to be sent on a connection has a limit: ten replies with HTTP/1.1, the windows of the client with HTTP/2
  why a client that does not read would fill the memory of the shard

invariant bounded-by-connection: What one connection can make the server keep or do has a limit, also when the client breaks the rules
  why HTTP/2 makes it cheap to ask for much
```
