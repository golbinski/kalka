---
kalka_id: 40454f43-435c-4f63-95b7-a729074f23a0
kalka_kind: blueprint
kalka_parent: 7392fd76-75b6-47a8-a188-d8627f25b569
repo: quickfix-j/quickfixj
base_sha: d616d058a03e4708f9da7572f1c6f88b98faaf30
---

# Answer a resend request

The other side misses some of our messages, and asks for them. We may miss some of theirs at the same time.

```goals
goal A1: The other side gets every order that it misses
  realizes parent#G1
goal A2: No old message about the session itself is sent again
  realizes parent#G2
goal A3: Both sides can miss messages at the same time, and nobody waits forever
  realizes parent#G1
```

```trace
lane protocol

step P1: They ask for our messages from one number to another
  realizes A3
  next P2
step P2: We send the orders again, with their old numbers and a mark that they are copies
  realizes A1
  next P3
step P3: We jump over everything else
  realizes A2

lane code

step C1: Answer now, also when their request came too early itself
  realizes P1
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L1336-L1349
  why If we first waited for their messages, and they for ours, nobody would start
  next C2
step C2: Read the messages from the store
  realizes P1
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2367-L2388
  next C3
step C3: Look at the next message
  realizes P2
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2395-L2411
  next C4: it is about the session itself
  next C5: it is an order
  next C8: there is none left
step C4: Leave it out, and remember where the hole begins
  realizes P3
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2413-L2416
  guards session.gaps#R2
  back C3: always
step C5: Mark it as a copy, and ask the application if it is still wanted
  realizes P2
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2418-L2420
  next C6: it is wanted
  next C4: it is too old
step C6: Send a gap fill for the hole before it, then the message with its old number
  realizes P2
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2421-L2432
  guards session#S2
  back C3: it was sent
  next C9: the connection is gone
step C8: Send a gap fill up to our present number
  realizes P3
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2440-L2475
step C9: Stop
  realizes P2
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2426-L2430
  why They will ask again on the next connection
```
