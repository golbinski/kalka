---
kalka_id: 3e9b7a60-1f24-4d8e-b0c5-7a2d91e4f803
kalka_owner: marek@example.org
kalka_team: team-lending
kalka_issue: jira:DEV-123
kalka_parent: 8d1c0f2a-4b7e-4c39-9a51-2e6f0b3d7c11
---

# Return creates a hold and notifies the queue head

## Scope

Returning a copy in the `loans` module, and a new `holds` module. Queue position (G3 of the epic) is out of scope.

## Goals

The acceptance level: each goal names the goal of the epic it realizes, `parent#<id>`, and the tests make it concrete.

```goals
goal AC1: When a copy whose title has two open reservations is returned,
    the queue head gets one email and the second member gets nothing
  realizes parent#G1

goal AC2: A copy on hold for one member is refused to any other member,
    and stays on hold
  realizes parent#G2
```

## Invariants

The plan adds no invariants of its own; it declares which domain and epic invariants it touches.

```invariants
affects library.reservations#R1
affects parent#E1
```

## Trace

```trace
lane business

step B1: A member returns a copy
  next B2
step B2: The copy is held for the queue head
  realizes AC2
  next B3
step B3: The queue head is told
  realizes AC1

lane code

step C1: Close the loan and free the copy
  realizes B1
  ref gh:src/loans/return.py#L18-L52
  guards library#L1
  next C2
step C2: Look up the queue for the title
  ref gh:src/holds/queue.py#L8-L30
  change new
  why the old return path never read reservations
  next C3: queue not empty
  next C5: queue empty
step C3: Create a hold for the queue head
  realizes B2
  change new
  guards library.reservations#R1
  next C4
step C4: Email the queue head unless already notified for this hold
  realizes B3
  change new
  guards parent#E1
step C5: Put the copy back on the shelf
  ref gh:src/loans/return.py#L54-L70
  why nobody is waiting, so the copy becomes available
```

One chain runs from the epic to the code: `parent#G1` ← `AC1` ← `B3` ← `C4`.

## Review log

### release · marek@example.org · 2026-11-20T09:30:00Z · § · rev:9adc0a1c · id:16e836d13dabb4fcd49434a9e3aba014 · sig:NLnYHyyUk9k67SmC5M3AFoBQoPhu9HVFv8k_boIPA47tZGf_bBhfvGJMcpNvl7-fjHIYW4-eVRZLImy3Z7lABA
v1 · plan:de638775cef446921316aa2650a75966f07c0910c2f06de710deb497bebf2903 · owner:marek@example.org

### approved · marek@example.org · 2026-11-20T11:30:00Z · § · rev:9adc0a1c · id:285665ac5c639837586e15b3d43592ca · sig:rk1GNmcFnfFFyG2xfIxGAg04Rto-vwPpckZ5RcbAhgdC-H8Jx5rk3tl1fRtAxGM_v7cM0GR-d7sV497TQnBiDQ
approved: v1 · plan:de638775cef446921316aa2650a75966f07c0910c2f06de710deb497bebf2903
Reviewed with the desk staff.
