---
kalka_id: 79715f2d-564e-4caf-8ffb-9e9de366d6d7
kalka_kind: blueprint
kalka_parent: 7392fd76-75b6-47a8-a188-d8627f25b569
repo: quickfix-j/quickfixj
base_sha: d616d058a03e4708f9da7572f1c6f88b98faaf30
---

# Notice a dead connection

A broken network often says nothing. So each side sends something from time to time, and gets worried when it hears nothing.

Two threads are at work. One handles the messages, one looks at the clock. Both can close the connection.

```goals
goal D1: Nobody waits on a dead connection for longer than a few heartbeats
  realizes parent#G3
goal D2: The next connection can start as soon as this one is closed
  realizes parent#G3
```

```trace
lane protocol

step P1: Send a heartbeat when there was nothing else to send
  next P2: it stays silent on the other side
step P2: Ask: are you there?
  back P1: they answer
  next P3: they do not
step P3: Close the connection
  realizes D1
  next P4
step P4: Forget what was only true for this connection
  realizes D2

lane timer thread

step T1: Look at the clock
  realizes P1
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2034-L2054
  next T2: we have sent nothing for a while
  next T3: we have heard nothing for a while
  next T4: we have heard nothing for much longer
step T2: Send a heartbeat
  realizes P1
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2052-L2053
  back T1: always
step T3: Send a test request
  realizes P2
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2048-L2051
  back T1: always
step T4: Close the connection
  realizes P3
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2136-L2166
  next T5
step T5: Mark the session as logged off; remove the waiting messages and the note
  realizes P4
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2167-L2176
```

## The other thread

Nobody stops the message thread when the timer thread closes the connection. It may be in the middle of a message. What it does then comes after the cleaning in T5.

```trace
lane message thread

step M1: Finish the message that is being handled
  why It can still put a message aside or write a note
  next M2
step M2: Handle the messages that came in before the end
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L1942-L1949
  why Most are refused now, but a gap fill is not
  next M3: the mark for the end comes
  next M4: the mark was dropped
step M3: Read the mark, and clean up once more
  ref gh:quickfixj-core/src/main/java/quickfix/mina/AbstractIoHandler.java#L124-L134
  ensures clean: no waiting message and no note is left
  next M4
step M4: Handle the logon of the next connection
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2184
  requires clean
  realizes D2
```

The mark can be dropped: a thread that is [already stopping](https://github.com/quickfix-j/quickfixj/blob/d616d058a03e4708f9da7572f1c6f88b98faaf30/quickfixj-core/src/main/java/quickfix/mina/ThreadPerSessionEventHandlingStrategy.java#L199-L201) does not take it. kalka finds this way around M3: the next connection starts with what the last one left behind. The plan "Start clean at each logon" closes it.
