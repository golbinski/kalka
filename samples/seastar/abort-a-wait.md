---
kalka_id: 0d6a3c1e-84f7-4f0e-8a56-1c7a9e2b3f20
kalka_kind: blueprint
kalka_parent: seastar.sync
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# End a wait on a condition variable early

A semaphore can be told to stop waiting. A condition variable cannot: [seastar#3012](https://github.com/scylladb/seastar/issues/3012). People write a detour, or a condition variable of their own. Everybody wants to change it, and the maintainers do not agree how.

Two plans below this one do the same thing in two ways. They share these goals, so that the difference can be seen.

```goals
goal G1: A task that waits on a condition variable goes on at once when it is told to stop
goal G2: No wake-up is lost when a waiter leaves the line early
goal G3: A new way to end a wait needs no change to the condition variable
goal G4: Somebody who knows how to wait on a semaphore has nothing new to learn
```

| Plan | Who proposed it | Reaches |
|---|---|---|
| Wait with an abort source | gusev-p and others in the discussion | G1, G2, G4 |
| Anything can end a wait | avikivity, who maintains Seastar | G1, G2, G3 |

Neither reaches all four. That is what the discussion is about.
