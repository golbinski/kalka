---
kalka_kind: blueprint
kalka_parent: claims
repo: gastownhall/beads
base_sha: 5d87a77bc486c4dc2bde17df83a34272de3cf8a7
---

# Work on an issue

How agents take, hand over and finish work, written from the documentation alone. What the code answered is in the README, not here.

```goals
goal G1: Every issue is finished, also when a worker dies
goal G2: The slot can be used again after each holder
```

## Claim, work, close

```trace
lane documentation

step C1: Claim the issue: the worker is its assignee, it is in progress, and a lease begins
  ref gh:docs/multi-agent/coordination.md#L29-L38
  ensures leased: a lease of the worker that has the issue is running
  ensures owner: the worker is the one that has the issue
  guards claims#R1
  next C2
step C2: Work, and send a heartbeat before the lease ends
  ref gh:docs/cli-reference/heartbeat.md#L10-L18
  requires leased
  guards claims#R3
  next C6: it is done
  next C3: the worker is silent for too long
step C3: The lease ends
  ref gh:docs/cli-reference/reclaim.md#L12-L18
  ends leased
  next C4
step C4: A supervisor takes the issue back, and it is open again
  ref gh:docs/cli-reference/reclaim.md#L12-L18
  ends owner
  guards claims#R2
  next C5
step C5: Another worker claims it
  ref gh:docs/multi-agent/coordination.md#L124-L128
  ensures leased
  next C6: the first worker comes back and is done
step C6: Close the issue
  ref gh:docs/cli-reference/close.md
  requires owner
  realizes G1
```

## Hand an issue to another worker

```trace
lane documentation

step H1: The first worker claims the issue
  ref gh:docs/multi-agent/coordination.md#L56-L68
  ensures mine: a lease of the worker that has the issue now is running
  next H2
step H2: It assigns the issue to the second worker
  ref gh:docs/multi-agent/coordination.md#L56-L68
  ends mine
  next H3
step H3: The second worker claims what is already assigned to it
  ref gh:docs/multi-agent/coordination.md#L56-L68
  next H4
step H4: A supervisor takes back the issues whose lease has ended
  ref gh:docs/cli-reference/reclaim.md#L20-L23
  requires mine
  guards claims#R3
```

## Take turns with the slot

```trace
lane documentation

step S0: Create the slot
  ref gh:docs/cli-reference/merge-slot.md
  ensures free: nobody holds the slot
  next S1
step S1: Take the slot, if it is free
  ref gh:docs/cli-reference/merge-slot.md#L42-L52
  requires free
  ends free
  guards claims#R4
  next S2: the worker lives
  next S4: the worker dies
step S2: Resolve the conflicts
  next S3
step S3: Give the slot back
  ref gh:docs/cli-reference/merge-slot.md#L88-L93
  ensures free
  next S4
step S4: The next worker in the queue takes it
  ref gh:docs/cli-reference/merge-slot.md#L88-L93
  requires free
  guards claims#R4
  realizes G2
```
