---
kalka_id: e864b190-57fc-4d89-adc0-72ecb84a5e4e
kalka_kind: blueprint
kalka_parent: call.channel
repo: grpc/grpc
base_sha: c560bbe5a9dfd2fcc83d5666cebfd86b1dd9bdab
---

# Make a call

What the client does between the moment an application makes a call and the moment it has a status. This is the plan above the others of the client. It says what they are for.

```goals
goal G1: A call finds a server that is there, or says why there is none
goal G2: Trouble on the way is repaired where nobody can notice the repair
goal G3: Giving up a connection does not harm the calls that run on it
```

| Part | What happens there |
|---|---|
| Start a call | From a name to a connection, and waiting where something is not there yet. |
| Connect again | A lost connection comes back, but not too fast. |
| Try a call again | Some failures can be hidden from the application, some must not be. |
| Say goodbye on a connection | What both sides do with a connection that takes no new calls. |
| Hold the connection while a call runs | A change: a goodbye must not end the calls that still run. |
