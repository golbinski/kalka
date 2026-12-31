---
kalka_kind: blueprint
kalka_parent: seastar.disk
repo: scylladb/seastar
base_sha: 7cbf032d587ea37b9f4abb23e7635d6af2de88ec
---

# Read from the disk

What happens between a task that wants to read and the disk.

```goals
goal G1: A task gets the data it asked for
goal G2: Busy groups of tasks do not slow the others down
```

```trace
lane idea

step B1: A task asks for data
  next B2
step B2: The request waits for its turn
  realizes G2
  next B3
step B3: The disk reads
  next B4
step B4: The task gets the data
  realizes G1

lane code

step C1: Split a request that is too long
  realizes B1
  ref gh:src/core/io_queue.cc#L1564-L1589
  next C2
step C2: Work out what each part costs the disk
  realizes B2
  ref gh:src/core/io_queue.cc#L1519-L1530
  ensures priced: the cost of the request is known
  next C3
step C3: Put it in the queue of its group
  realizes B2
  ref gh:src/core/io_queue.cc#L1556-L1560
  next C4
step C4: Every turn, share the new budget between the groups
  realizes B2
  ref gh:src/core/io_queue.cc#L1650-L1670
  next C5
step C5: Send the group's requests as long as its budget lasts
  realizes B2
  ref gh:src/core/io_queue.cc#L1684-L1705
  requires priced
  guards seastar.disk#within-budget
  back C4: the budget is used up
  next C6: sent
step C6: Hand the request to the kernel
  realizes B3
  ref gh:src/core/io_queue.cc#L1714-L1719
  next C7
step C7: Give the result to the task that waits
  realizes B4
  ref gh:src/core/io_queue.cc#L940-L948
```
