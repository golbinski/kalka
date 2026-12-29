---
kalka_id: 0f985dfe-b6d6-42cf-8a65-006b0e500ba4
kalka_kind: blueprint
kalka_parent: call.server
repo: grpc/grpc
base_sha: c560bbe5a9dfd2fcc83d5666cebfd86b1dd9bdab
---

# Run a server

What the server does with the calls that arrive, until the application stops it. This is the plan above the others of the server.

```goals
goal G1: A call and an application that is ready for it find each other
goal G2: A server can be stopped at any time without losing the calls it works on
goal G3: Whoever waits for something from the server gets an answer
```

| Part | What happens there |
|---|---|
| Serve a call | Calls that arrive meet the requests of the application. |
| Stop a server | New calls go elsewhere, running calls get time to end. |
| Answer every request | A change: a request that is made during a stop gets its event too. |
