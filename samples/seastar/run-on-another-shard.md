---
kalka_kind: blueprint
kalka_parent: seastar.shards
repo: scylladb/seastar
base_sha: 7cbf032d587ea37b9f4abb23e7635d6af2de88ec
---

# Run a function on another shard

How `smp::submit_to` works. In each step, the first word says which side does it.

```goals
goal G1: The sender gets the result of a function that ran on another shard
```

```trace
lane idea

step B1: Sender: ask the other shard to run a function
  next B2
step B2: Receiver: run it
  next B3
step B3: Sender: get the result
  realizes G1

lane code

step C1: Sender: put the function in a message
  realizes B1
  ref gh:include/seastar/core/smp.hh#L312-L322
  ensures created: the message exists in the sender's memory
  next C2
step C2: Sender: let the task wait if too many messages are on their way already
  ref gh:src/core/reactor.cc#L3784-L3804
  why one busy shard must not flood another
  next C3
step C3: Sender: put up to 16 messages at once in the queue to the receiver
  realizes B1
  ref gh:src/core/reactor.cc#L3763-L3776
  requires created
  ensures queued: the receiver can find the message
  next C4
step C4: Sender: wake the receiver if it is marked as sleeping
  ref gh:src/core/reactor.cc#L3836-L3847
  why a sleeping shard does not look at its queues
  requires queued
  guards seastar.shards#no-lost-message
  next C5
step C5: Receiver: take the messages from the queue and run them
  realizes B2
  ref gh:src/core/reactor.cc#L3899-L3906
  requires queued
  ensures done: the message holds the result
  next C6
step C6: Receiver: put the message in the queue back, and wake the sender
  realizes B3
  ref gh:src/core/reactor.cc#L3806-L3824
  requires done
  guards seastar.shards#no-lost-message
  next C7
step C7: Sender: hand over the result and free the message
  realizes B3
  ref gh:src/core/reactor.cc#L3879-L3891
  requires done
  ends created
  guards seastar.shards#sender-frees-message
```
