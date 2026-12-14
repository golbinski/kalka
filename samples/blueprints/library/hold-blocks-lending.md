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

## Invariants

```invariants
affects library.reservations#R1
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

### release · olga@example.org · 2026-11-21T14:00:00Z · § · rev:c2afacf6 · id:298db14c245dee7fda0f95d525b9eb6f · sig:5FLcLFzvss8qMcZ0FudF51jA6kr0du8inKiIqg4LEyxLWR54mhXVmNKOT6IptmO4iW3aTy0kVUWaY9b3MSWuCQ
v1 · plan:f0598b970f02bc7ffc60c7567c843ae80c50ee9a77f60323df70647ab67176b1 · owner:olga@example.org

### approved · olga@example.org · 2026-11-21T16:00:00Z · § · rev:c2afacf6 · id:67ec4fe8f66b7628bc2e25296ded745b · sig:_qzYzXd_zHB380RS_o0Elc42ak4CDCNvS9PWx1TfJ37CAIBdCDiF9elDEbOMeOJDq7IIVVb-cni1F0DNcA6NCQ
approved: v1 · plan:f0598b970f02bc7ffc60c7567c843ae80c50ee9a77f60323df70647ab67176b1
Reviewed with the desk staff.
