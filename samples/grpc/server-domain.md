---
kalka_kind: domain
kalka_domain: call.server
kalka_parent: call
---

# The server and its application

The server does not run a function by itself when a call arrives. The application asks for calls, one request for each call it is ready to take. Two queues meet here: calls that wait for a request, and requests that wait for a call.

```glossary
term request: What the application hands in to get the next call
  form requests
term waiting call: A call that has arrived while there was no request for it
  form waiting calls
term event: How the application hears that something is done; events come out of a completion queue
  form events
term stop: The application wants the server to end
  form stops
term grace period: The time that running calls get to end by themselves after a stop
```

```invariants
invariant R1: Every request gets one event: with a call, or saying that there will be none
  why a completion queue cannot be closed while a request in it has no event
invariant R2: The end of a stop is reported when no connection and no listener is left
  why after that the application throws the server away
```
