---
kalka_id: c2f41d88-09b6-4e57-a3cd-6b8e1f5a9042
kalka_kind: blueprint
kalka_parent: 0d6a3c1e-84f7-4f0e-8a56-1c7a9e2b3f20
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# Anything can end a wait

The condition variable says what something must be able to do to end a wait. An abort source, a timeout and whatever comes later learn it. The condition variable knows none of them.

```goals
goal P1: A waiting task that is aborted gets the error of the abort
  realizes parent#G1
goal P2: A signal that comes after the abort wakes the next waiter
  realizes parent#G2
goal P3: A task waits for two abort sources and a timeout at once, and the condition variable has no code for that
  realizes parent#G3
```

```glossary
for seastar.sync

term wait ender: Something that can end a wait early, as an abort source or a timeout
  form wait enders
```

```invariants
for seastar.sync

invariant enders-come-to-the-line: A condition variable knows no wait ender by name; each learns how to end a wait
  why otherwise every new wait ender needs a change in everything that waits

invariant all-enders-let-go: When a wait ends, all its wait enders let go of the waiter before the task goes on
  why the next one would end a wait that is over
```

```trace
lane idea

step I1: A task wants to wait, and names what may end the wait
  realizes P3
  next I2
step I2: It waits in the line
  next I3: somebody wakes it
  next I4: one of the wait enders ends it
step I3: It goes on
step I4: It leaves the line with an error, and the others do not notice
  realizes P1
  realizes P2

lane code

step D1: Go on at once if the condition holds, or a signal is there already
  realizes I1
  ref gh:include/seastar/core/condition-variable.hh#L177-L188
  guards seastar.sync#no-wait-no-error
  next D2: neither
  next D9: one of them
step D2: Ask each wait ender whether its time has come already
  realizes I1
  change new
  guards seastar.sync#too-late-to-subscribe
  guards enders-come-to-the-line
  next D3: none
  next D8: one of them
step D3: Give each wait ender a way to end this wait
  realizes I1
  change new
  guards enders-come-to-the-line
  ensures ready: every wait ender can end this wait
  next D4
step D4: Stand at the end of the line
  realizes I2
  ref gh:src/core/condition-variable.cc#L38-L45
  ensures lined-up: a signal can find this waiter
  next D5
step D5: Wait
  realizes I2
  requires lined-up
  requires ready
  next D6: a signal comes
  next D7: a wait ender calls
step D6: A signal takes the waiter out of the line; look whether the condition holds
  realizes I2
  ref gh:include/seastar/core/condition-variable.hh#L162-L176
  requires lined-up
  ends lined-up
  guards seastar.sync#look-again
  next D11: it does not
  next D9: it does
step D11: Look whether a wait ender called while the condition was looked at
  realizes I2
  change new
  why The condition is code of the application, and may itself ask to abort
  guards seastar.sync#ends-once
  back D4: none did
  next D10: one did
step D7: Leave the line
  realizes I4
  change new
  requires lined-up
  ends lined-up
  guards seastar.sync#gone-from-the-line
  next D10
step D10: Tell all wait enders to let go
  realizes I4
  change new
  ends ready
  guards all-enders-let-go
  next D8
step D8: End the wait with the error of the wait ender
  realizes I4
  change new
  guards seastar.sync#ends-once
step D9: Tell all wait enders to let go, and go on
  realizes I3
  change modified
  ends ready
  guards all-enders-let-go
  guards seastar.sync#ends-once
```
