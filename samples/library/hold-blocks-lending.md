---
kalka_id: 6a4d2c81-7e3f-4b05-9c1a-58d0e2f4b6a7
kalka_owner: olga@example.org
kalka_team: team-lending
kalka_issue: jira:DEV-124
kalka_parent: 8d1c0f2a-4b7e-4c39-9a51-2e6f0b3d7c11
---

# The desk refuses to lend a held copy

## Scope

The lending desk in the `loans` module: when a copy on hold is scanned for another member, the loan is refused. A sibling of DEV-123 under the epic DEV-100; together they claim its goal G2.

## Goals

```goals
goal AC1: The desk refuses a copy on hold to anyone but the queue head,
    naming the hold
  realizes parent#G2
```

## Trace

```trace
lane business

step B1: The desk scans a copy for a member
  next B2
step B2: A held copy is refused to anyone else
  realizes AC1

lane code

step C1: Check for a hold before opening the loan
  realizes B1
  realizes B2
  ref gh:src/loans/desk.py#L12-L40
  guards library.reservations#R1
```

## Review log

### release · olga@example.org · 2026-11-21T14:00:00Z · § · rev:762a0593 · id:29fe2837b1c28bf54942b980259a71a4 · sig:lG1LNZWZSnfgKoD-ciZQRjYRneLFY3kqBnQE8XSkjfozlln3BGdGqfY7Ev7pf_b3UQYTLTbrJlN59Y1UPSaACQ
v1 · plan:e6100dce0ec5dc725dd1279028d0fc426415607b01d1965166092d1658769144 · owner:olga@example.org

### approved · olga@example.org · 2026-11-21T16:00:00Z · § · rev:762a0593 · id:6de9559b3e07ec58539b946aba649414 · sig:B0u0Qz5YsZX_ElsruwDz2NO8ryU01bvibqjKrP_fGHyM7rENn7apqQB1IvxPSYQ4VBiiERZYkwy7R-pULVbCCQ
approved: v1 · plan:e6100dce0ec5dc725dd1279028d0fc426415607b01d1965166092d1658769144
Reviewed with the desk staff.
