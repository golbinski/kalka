---
kalka_kind: domain
kalka_domain: call.channel
kalka_parent: call
---

# The channel of a client

Servers come and go behind the name of a service. The channel follows them, so that a call need not care. It chooses the connection for a call at the last moment.

```glossary
term resolver: Turns the name of a service into addresses and settings
  form resolvers
term picker: Chooses the server for a call; there is a new one whenever the connections change
  form pickers
term pause: The time after a failed try to connect; it gets longer with each failure
  form pauses
```

```invariants
invariant R1: No new call starts on a connection after its goodbye
  why the server would not answer it
invariant R2: The pauses between tries to connect grow, up to a limit
  why a server that comes back would be run over by all its clients at once
```
