---
kalka_kind: blueprint
kalka_parent: shards.disk
repo: scylladb/seastar
base_sha: 7cbf032d587ea37b9f4abb23e7635d6af2de88ec
---

# Sleep when there is nothing to do

The hard part of Seastar's main loop. A shard that decides to sleep and a shard that sends it a message can act at the same moment. Each must see what the other did, or the message waits while its receiver sleeps. The sender's side is C4 of "Run a function on another shard".

A normal solution costs time on every message. Seastar puts the whole cost on the shard that goes to sleep, because it has nothing to do anyway.

```goals
goal G1: Work is done as soon as it is there
goal G2: An idle shard uses no processor time
```

```trace
lane idea

step B1: Look for work
  next B2: there is some
  next B3: there is none for a while
step B2: Do it
  realizes G1
  back B1: always
step B3: Make sure that others will wake this shard
  next B4
step B4: Sleep until something happens
  realizes G2
  back B1: woken

lane code

step C1: Look at every source of work: messages, disk, network, timers
  realizes B1
  ref gh:src/core/reactor.cc#L3479-L3490
  next C2: there is some
  next C3: there is none
step C2: Run the tasks that are ready
  realizes B2
  ref gh:src/core/reactor.cc#L3480
  back C1: always
step C3: Keep looking for a short time
  realizes B1
  ref gh:src/core/reactor.cc#L3507-L3510
  back C1: the time is not over
  next C4: the time is over
step C4: Mark this shard as sleeping
  realizes B3
  ref gh:src/core/reactor.cc#L3076
  ensures marked: senders can read that this shard sleeps
  next C5
step C5: Make every thread of the process see the mark
  realizes B3
  ref gh:src/core/reactor.cc#L3077-L3081
  requires marked
  ensures seen: whoever sends from now on sees the mark
  next C6: done
  next C9: another shard is doing this now
step C6: Look for messages once more
  realizes B3
  ref gh:src/core/reactor.cc#L3082-L3087
  requires seen
  ensures empty: no message came before the mark was seen
  guards shards#S1
  next C7: there is none
  next C9: there is one
step C7: Ask the other sources of work if the shard may sleep
  realizes B3
  ref gh:src/core/reactor.cc#L3559-L3572
  ensures agreed: every source will wake the shard
  guards shards.disk#D1
  next C8: all agree
  next C9: one has work
step C8: Sleep until something happens
  realizes B4
  ref gh:src/core/reactor.cc#L3511-L3516
  requires seen
  requires empty
  requires agreed
  next C9
step C9: Take the mark away
  realizes B4
  ref gh:src/core/reactor.cc#L3574-L3579
  ends marked
  ends seen
  ends empty
  ends agreed
  back C1: always
```
