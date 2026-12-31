---
kalka_id: 7a9e5b04-3d12-4c68-b1f9-5e0c8d7a6b31
kalka_kind: blueprint
kalka_parent: 0d6a3c1e-84f7-4f0e-8a56-1c7a9e2b3f20
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# Wait with an abort source

The condition variable learns to take an abort source, as the semaphore does. A timeout stays as it is.

```goals
goal A1: A waiting task that is aborted gets the error of the abort
  realizes parent#G1
goal A2: A signal that comes after the abort wakes the next waiter
  realizes parent#G2
goal A3: The call looks like the one of the semaphore: the abort source is one more argument
  realizes parent#G4
```

```invariants
for seastar.sync

invariant one-way-to-stop: Every wait on this shard can be ended by an abort source
  why a task often waits for several things in turn, and is told to stop only once
```

```trace
lane idea

step I1: A task wants to wait, and may be told to stop
  realizes A3
  next I2
step I2: It waits in the line
  next I3: somebody wakes it
  next I4: it is told to stop
step I3: It goes on
step I4: It leaves the line with an error, and the others do not notice
  realizes A1
  realizes A2

lane code

step C1: Go on at once if the condition holds, or a signal is there already
  realizes I1
  ref gh:include/seastar/core/condition-variable.hh#L177-L188
  guards seastar.sync#no-wait-no-error
  next C2: neither
  next C9: one of them
step C2: Look whether the abort was asked for before
  realizes I1
  change new
  guards seastar.sync#too-late-to-subscribe
  next C3: it was not
  next C8: it was
step C3: Subscribe to the abort source
  realizes I1
  change new
  guards one-way-to-stop
  ensures subscribed: the abort source calls this waiter
  next C4
step C4: Stand at the end of the line
  realizes I2
  ref gh:src/core/condition-variable.cc#L38-L45
  ensures in-line: a signal can find this waiter
  next C5
step C5: Wait
  realizes I2
  requires in-line
  requires subscribed
  next C6: a signal comes
  next C7: the abort comes
step C6: A signal takes the waiter out of the line; look whether the condition holds
  realizes I2
  ref gh:include/seastar/core/condition-variable.hh#L162-L176
  requires in-line
  ends in-line
  guards seastar.sync#look-again
  next C10: it does not
  next C9: it does
step C10: Look whether the abort came while the condition was looked at
  realizes I2
  change new
  why The condition is code of the application, and may itself ask to abort
  guards seastar.sync#ends-once
  back C4: it did not
  next C8: it did
step C7: The abort source calls: leave the line
  realizes I4
  change new
  requires in-line
  ends in-line
  ends subscribed
  guards seastar.sync#gone-from-the-line
  guards seastar.sync#called-inside-the-abort
  next C8
step C8: End the wait with the error of the abort
  realizes I4
  change new
  guards seastar.sync#ends-once
step C9: End the subscription, and go on
  realizes I3
  change modified
  ends subscribed
  guards seastar.sync#ends-once
```
