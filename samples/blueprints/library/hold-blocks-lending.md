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

## Acceptance criteria

```goals
criterion AC1: The desk refuses a held copy to anyone but the queue head
  realizes parent#G2
  given a copy on hold for member A
  when the desk scans it for member B
  then the loan is refused with the name of the hold
```

## Invariants

```invariants
affects library.reservations#R1
```

## Trace

```trace
lane business

step B1: The desk scans a copy for a member
  covers AC1
  next B2
step B2: A held copy is refused to anyone else

lane code

step C1: Check for a hold before opening the loan
  realizes B1
  realizes B2
  ref gh:src/loans/desk.py#L12-L40
  guards library.reservations#R1
```

## Review log

### release · olga@example.org · 2026-11-21T14:00:00Z · § · rev:270ff86a · id:c5d1aaa190c8ae6533f0d6d9831f7fa6 · sig:nyi-JDH1znQGyFWqTltHAAcEqXrNxZVfZMV0hfHRiGkuL_hI435za7Cw3HNKwtX4APYg9rMDrHJt_Lq-Xg9jDg
v1 · plan:f51aafa4f287b5e04b9fc6d282beb79b7b76488c637964f3f1988e4d828732d7 · owner:olga@example.org

### approved · olga@example.org · 2026-11-21T16:00:00Z · § · rev:270ff86a · id:7c803bee16e864958a1bacc8d42b0ffa · sig:FQ8EmalLq_C_klI4-vABJ0jYADNN4C29D3M4WiQ__NKTVqQPXHpiuTfI1n7S3iGW5kI9lVJX1crdGwrRwzWFDg
approved: v1 · plan:f51aafa4f287b5e04b9fc6d282beb79b7b76488c637964f3f1988e4d828732d7
Reviewed with the desk staff.
