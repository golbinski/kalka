---
kalka_id: 839daede-7c3d-42c5-8895-64f3b7eb0fc7
kalka_kind: blueprint
kalka_parent: 7392fd76-75b6-47a8-a188-d8627f25b569
repo: quickfix-j/quickfixj
base_sha: d616d058a03e4708f9da7572f1c6f88b98faaf30
---

# Start clean at each logon

A session can be logged on and still deliver nothing, forever: [quickfix-j/quickfixj#1114](https://github.com/quickfix-j/quickfixj/issues/1114). The log says "Already sent ResendRequest", but the other side never got that request on this connection.

The note and the waiting messages are true for one connection, and for numbers that nobody has reset. Today only the end of a connection removes them. That can go wrong in two ways:

- **The end comes too early.** The timer thread closes the connection and cleans up. The message thread is still busy, and writes a new note after that. The mark for the end of the connection cleans up once more, but only if it comes.
- **There is no end.** A logon can reset the numbers in the middle of a connection. Then waiting message 5 is taken for the new number 5.

So the plan does not repair each place that can leave something behind. It cleans up where the next numbers begin.

```invariants
for session.gaps

invariant R3: The note and the waiting messages belong to the connection and the numbers since the last logon
  why number 5 before a reset and number 5 after it are two messages
```

```goals
goal N1: What was missing before a lost connection is asked for on the next one
  realizes parent#G1
goal N2: The application never gets a message from before a reset under a new number
  realizes parent#G2
```

```trace
lane idea

step B1: A connection ends, or the numbers are reset
  next B2
step B2: Whatever is left from before is removed
  next B3
step B3: A gap is found and asked for as if it were the first time
  realizes N1
  next B4
step B4: Only messages of this connection wait
  realizes N2

lane code

step C1: The connection ends while a message is being handled
  realizes B1
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2136-L2182
  next C2
step C2: Receive a logon, on a new connection or with a reset
  realizes B1
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2184-L2249
  next C3
step C3: Remove the waiting messages and the note
  realizes B2
  change new
  why The logon is handled by the message thread, so nothing can come in between
  ensures fresh: the note and the waiting messages are from this logon or later
  guards R3
  next C4
step C4: A message comes too early: put it with the waiting messages
  realizes B3
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2527
  next C5: there is a note
  next C6: there is none
step C5: Do not ask again
  realizes B3
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2529-L2539
  requires fresh
  ensures asked: the other side was asked on this connection
  next C7
step C6: Send a resend request, and write the note
  realizes B3
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2563-L2590
  ensures asked
  guards session.gaps#R1
  next C7
step C7: Wait for the missing messages
  realizes B3
  requires asked
  next C8
step C8: Take the waiting message with the next number
  realizes B4
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2477-L2500
  requires fresh
  guards session#S1
```

## Why the note alone is not enough

The fix that the issue proposes is to write the note only when the request was sent. That helps where the send fails. But the send can work, and the connection can end before the note is written. Then the note is wrong again. And it does nothing for the waiting messages.

```walkthrough
stop V1: A trade is missing, and we ask for it
  says The connection was away for a moment. After the logon we see that
    three trades are missing. We send a resend request.
  shows C6
  how First the message is sent. Then the note is written. Between these
    two lines, another thread can close the connection.

stop V2: The connection breaks
  says The timer thread closes it and removes the note. A moment later our
    thread writes it. Nobody will read our request now, but the note says
    that we have asked.
  shows C1

stop V3: We log on again
  says The other side is at a higher number. The three trades are still
    missing.
  shows C2

stop V4: Without the new step, we believe the old note
  says We ask nobody, and wait for an answer to a question that was never
    heard. Every new trade is put aside. The session looks healthy.
  shows C5
  without C3

stop V5: The new step removes it
  says The logon is the moment where a new count begins. What was noted
    before says nothing about it.
  shows C3
```

## Cases

- **Logon with NextExpectedMsgSeqNum:** the logon itself asks for the gap. The note is written after the new step, so it stays.
- **A reset throws messages away.** What was missing before it stays missing. That is what a reset means, and not part of this plan.
- **The end of the old connection comes late,** after the new logon: it closes the new connection. The next one works.
