---
kalka_id: ba6b9d38-cb00-408e-95b0-2d3eb617825d
kalka_kind: blueprint
kalka_parent: 7392fd76-75b6-47a8-a188-d8627f25b569
repo: quickfix-j/quickfixj
base_sha: d616d058a03e4708f9da7572f1c6f88b98faaf30
---

# Log on

The side that connects sends its logon first. This plan follows that side.

```goals
goal L1: After the logons, both sides know whether they miss a message
  realizes parent#G1
goal L2: After a reset, both sides count from 1
  realizes parent#G2
```

```trace
lane protocol

step P1: We connect, and send a logon with our number
  next P2
step P2: They answer with a logon and their number
  next P3: it says that the numbers are reset
  next P4: it does not
step P3: Both sides start again at 1
  realizes L2
  next P4
step P4: We compare their number with the next number
  realizes L1
  next P5
step P5: Messages can flow in both directions

lane code

step C1: Wait until it is time to try, and check that the application allows it
  realizes P1
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2003-L2012
  next C2
step C2: Write our logon, reset first if it is configured, and send it
  realizes P1
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2092-L2122
  next C3
step C3: Check their logon: the time of day, the names, the number
  realizes P2
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2184-L2226
  next C4: it says that the numbers are reset
  next C5: it does not
step C4: Set the numbers in the store to 1
  realizes P3
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2228-L2233
  next C5
step C5: Mark the session as logged on
  realizes P5
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2249
  next C6: their number is the next number
  next C7: it is higher
step C6: Expect the number after it
  realizes P4
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2319-L2322
  next C8
step C7: Treat the logon like every message that comes too early
  realizes P4
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2307-L2318
  guards session.gaps#R1
  next C8
step C8: Tell the application that the session is ready
  realizes P5
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2355-L2364
```

## Logged on, but not yet compared

kalka remarks that P5 is scattered: the code marks the session as logged on (C5) before it has compared the numbers and before the side that was called has sent its own logon. Something that runs in between may take the session for ready. This has happened with a heartbeat, which took the number of the logon: [#902](https://github.com/quickfix-j/quickfixj/issues/902). It is repaired in the timer, and the order is still the same.
