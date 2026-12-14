---
kalka_id: a62e0f14-9b3c-4d71-8f25-1c0e7b94d6a8
kalka_team: lending
kalka_owner: olga@example.org
kalka_reference: kalka-blueprint@v2
kalka_parent: lending/loans@v1
---

# Members renew loans online

## Context

Members renew by phone or at the desk; the desk spends an hour a day on it. This plan lets a member renew from their account page, with the same rules as the desk.

## Scope

The account page and the renewal service. Notices and the catalogue stay as they are.

## Plan

A member opens their loans, picks one and renews it. The renewal service applies the rules of the loans domain and moves the due date on; the account page shows the new due date, or why the renewal was refused.

```trace
lane business

step B1: A member picks a loan on their account page
  next B2
step B2: The renewal is refused if the title has a hold or the loan was renewed twice
  next B3: allowed
  guards loans#I2
  guards loans#I3
step B3: The due date moves on and the member sees it
  guards N1

lane code

step C1: renew(loan) checks holds, then the renewal count
  next C2
  realizes B2
step C2: renew() writes the new due date and an audit line in one transaction
  realizes B3
  guards N1
  guards N3
```

## Verification plan

```invariants
for loans

invariant N1: An online renewal and a desk renewal of the same loan give the same due date
  verified-by Test: renew from the account page and at the desk, compare
```

N1 is meant for the loans domain: the desk and the account page renew by the same rule.

```invariants
affects loans#I2
affects loans#I3

invariant N2: A member sees why a renewal was refused, in the words of the loans domain
  verified-by Reviewer: read every refusal message on the account page

invariant N3: Every renewal leaves exactly one audit line
```

N2 is guarded by no step yet: the refusal message is written in the account page, which the trace does not show. N3 has no test yet; the audit table has none.

## Critical sections

The renewal count is read and written in one transaction, so two renewals at the same moment cannot both pass the check.

## Operations

Watch the refusal rate in the first week: a sudden rise means the hold check reads the wrong title. Rolling back hides the button; renewals already made stay.

## Review log

### release · olga@example.org · 2026-11-12T10:00:00Z · § · rev:1907cfb7 · id:f3e915453bd316f3149c8dec84ada2e3 · sig:0nHZxOxqrynTXFV-HIXC7BvAYyd1WUFma3n3hXOe1ljqEkXBJhnYrHVeKk0nf-D8__lzMe9M_PBu3Pxy7FsPAg
v1 · plan:23d15d4c83b26363e364522e6bc7432dff095d4d7d5e660f7069615ac8b3c4db · owner:olga@example.org

### approved · olga@example.org · 2026-11-13T15:00:00Z · § · rev:1907cfb7 · id:b402bca2203628b71bdc72f99058359d · sig:y71B6PMKI3j7T9oo7nUbtw0pTlEjEm9ZTeaikdZMV8mDI0UESQljUXwU2NPjr6dk4tvN6PDHTMzRpoER2hTDDg
approved: v1 · plan:23d15d4c83b26363e364522e6bc7432dff095d4d7d5e660f7069615ac8b3c4db
Reviewed with the desk staff.
