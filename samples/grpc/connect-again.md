---
kalka_id: 32f1dc45-4ae7-4381-adb0-4d5c518e0874
kalka_kind: blueprint
kalka_parent: e864b190-57fc-4d89-adc0-72ecb84a5e4e
repo: grpc/grpc
base_sha: c560bbe5a9dfd2fcc83d5666cebfd86b1dd9bdab
---

# Connect again

The connection to one server, from the first try to the next one after a loss. When a server is down, all its clients notice it at the same time. They must not all come back at the same time.

```goals
goal N1: A lost connection comes back as soon as somebody needs it
  realizes parent#G1
goal N2: A server that is down is not run over by its clients
  realizes parent#G2
```

```trace
lane connection

step K1: Try to connect
  next K2: it works
  next K3: it does not
step K2: Carry calls until the connection is lost
  next K4
step K3: Pause, each time longer
  realizes N2
  next K4
step K4: Rest until somebody needs a connection
  realizes N1
  back K1: somebody does

lane code

step T1: Fix the earliest time for the next try, then start this one
  realizes K1
  ref gh:src/core/client_channel/subchannel.cc#L1341-L1363
  why The pause counts from the start of a try. A try that takes long has no pause after it.
  guards call.channel#R2
  next T2: connected
  next T3: failed
step T2: Put the connection on the list, and start the pauses from the beginning
  realizes K2
  ref gh:src/core/client_channel/subchannel.cc#L1424-L1524
  next T5: it is lost, or a goodbye came
step T3: Report the failure, and set a timer for the rest of the pause
  realizes K3
  ref gh:src/core/client_channel/subchannel.cc#L1385-L1420
  guards call.channel#R2
  next T4
step T4: The pause is over
  realizes K3
  ref gh:src/core/client_channel/subchannel.cc#L1331-L1339
  next T6
step T5: Take the connection off the list
  realizes K2
  ref gh:src/core/client_channel/subchannel.cc#L852-L908
  guards call.channel#R1
  next T6
step T6: Be idle, and connect when the channel asks for it
  realizes K4
  ref gh:src/core/client_channel/subchannel.cc#L1183-L1191
  back T1: a connection is wanted
```
