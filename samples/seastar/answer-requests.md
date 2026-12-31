---
kalka_id: 5b1f7c52-6a0e-4b0d-9f0a-2a4c1d0f7e11
kalka_kind: blueprint
kalka_parent: seastar.net.http
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# Answer the requests of a connection

How Seastar's HTTP server works today, before anything new. Two things happen at the same time on a connection: one side reads requests and puts replies in a line, the other takes them out of the line and sends them. The line has ten places, so that a client that does not read cannot fill the memory.

```goals
goal G1: A client gets one reply for each of its requests, in their order
goal G2: A client that does not read its replies costs little memory
```

```trace
lane idea

step B1: A client sends requests, one after the other
  next B2
step B2: The server makes a reply for each, one after the other
  next B3
step B3: The replies leave in the same order
  realizes G1
  realizes G2

lane code

step C1: A client connects, and the line for its replies is empty
  realizes B1
  ref gh:include/seastar/http/httpd.hh#L149
  ensures place: there is a free place in the line
  next C2
step C2: Read the next request, up to the end of its headers
  realizes B1
  ref gh:src/http/httpd.cc#L200-L213
  next C3: it is broken, or too large
  next C4: it is fine
  next C8: the client has closed the connection
step C3: Put an error reply in the line, and read no more requests
  realizes B2
  ref gh:src/http/httpd.cc#L190-L198
  requires place
  guards seastar.net.http#every-request-is-answered
  guards seastar.net.http#refused-when-too-large
  guards seastar.net.http#one-length
  next C8
step C4: Read the body, or leave it to the handler
  realizes B2
  ref gh:src/http/httpd.cc#L282-L286
  next C5
step C5: Wait until the line has a free place
  realizes B2
  ref gh:src/http/httpd.cc#L287
  ensures place
  guards seastar.net.http#few-replies-wait
  next C6
step C6: Let the handler make the reply, and put it in the line
  realizes B2
  ref gh:src/http/httpd.cc#L425-L444
  requires place
  ends place
  guards seastar.net.http#every-request-is-answered
  guards seastar.net.http#replies-in-order
  next C7
step C7: Look whether the whole body was read
  realizes B2
  ref gh:src/http/httpd.cc#L294-L316
  guards seastar.net.http#body-before-the-next
  back C2: it was, and the client may go on
  next C8: it was not, or this was the last request
step C8: Send what is still in the line, and close the connection
  realizes B3
  ref gh:src/http/httpd.cc#L75-L87
  guards seastar.net.http#replies-in-order
  guards seastar.net#closed-before-destroyed
```
