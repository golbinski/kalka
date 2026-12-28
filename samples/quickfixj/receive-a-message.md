---
kalka_id: bf76f5f0-326f-488d-a9d1-7010b7ce5627
kalka_kind: blueprint
kalka_parent: 7392fd76-75b6-47a8-a188-d8627f25b569
repo: quickfix-j/quickfixj
base_sha: d616d058a03e4708f9da7572f1c6f88b98faaf30
---

# Receive a message

Every message passes here, and one comparison decides: is its number the one we expect?

```goals
goal M1: The application gets a message as soon as all messages before it are there
  realizes parent#G2
goal M2: A message that is missing is asked for
  realizes parent#G1
goal M3: A message that comes a second time does no harm
  realizes parent#G2
```

```trace
lane protocol

step P1: Compare the number of the message with the next number
  next P2: it is the next number
  next P4: it is higher
  next P6: it is lower
step P2: Give the message to the application, and expect the number after it
  realizes M1
  next P3
step P3: Look for a waiting message with that number
  back P2: there is one
step P4: Keep the message, it waits
  next P5
step P5: Ask for the messages in between, unless that has been done
  realizes M2
  back P1: the missing messages come
step P6: Leave out a message that was sent again and is known, or end the session
  realizes M3

lane code

step C1: Check that the session is ready for this message, and compare the numbers
  realizes P1
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L1824-L1847
  next C2: it is the next number
  next C6: it is higher
  next C9: it is lower
step C2: Remove the note when the gap is closed, or ask for the next part of it
  realizes P5
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L1856-L1873
  next C3
step C3: Give the message to the application
  realizes P2
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L1882
  guards session#S1
  next C4
step C4: Expect the number after it
  realizes P2
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L1138
  why It comes after C3. If the application fails, the message is still missing and will be asked for.
  next C5
step C5: Take the waiting message with that number
  realizes P3
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2477-L2500
  back C1: there is one
step C6: Put the message with the waiting messages
  realizes P4
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2527
  next C7: there is a note
  next C8: there is none
step C7: Do not ask again
  realizes P5
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2529-L2539
  why Two answers to the same question would only cost time
  back C1: the missing messages come
step C8: Send a resend request, and write the note
  realizes P5
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L2563-L2590
  guards session.gaps#R1
  back C1: the missing messages come
step C9: Leave out a copy, or log out when it is no copy
  realizes P6
  ref gh:quickfixj-core/src/main/java/quickfix/Session.java#L1886-L1895
  guards session#S1
```

## How a lost message comes back

```walkthrough
stop W1: Everything is numbered
  says A bank sends us trades: number 3, number 4. Each side counts what
    it sends. So we always know which number has to come next.
  shows C1
  how The whole decision is this one comparison.

stop W2: Number 5 is missing
  says Now number 6 arrives. We expected 5. It may have got lost when the
    connection broke. We cannot give 6 to the application yet.
  shows session#S1

stop W3: Number 6 has to wait
  says We put it aside. It is a good message, it only came too early.
  shows C6
  how The waiting messages are found by their number.

stop W4: We ask for the missing one
  says We send the bank a resend request: please send from number 5 on.
  shows C8
  how The same method also writes the note, with the numbers that were
    asked for.

stop W5: Number 7 comes, and we do not ask again
  says The bank has our question already. Number 7 waits next to number 6.
    This is what the note is for.
  shows C7
  how The log says "Already sent ResendRequest". This is a good thing, as
    long as the note is true.

stop W6: Number 5 arrives
  says It is the number we expect, so the application gets it at once.
  shows C3

stop W7: The others follow by themselves
  says After 5 we expect 6, and it is already here. Then 7. The
    application sees 5, 6, 7 and never knows that something was missing.
  shows C5
```
