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
```

N1 is meant for the loans domain: the desk and the account page renew by the same rule.

```invariants
invariant N2: A member sees why a renewal was refused, in the words of the loans domain

invariant N3: Every renewal leaves exactly one audit line
```

N2 is guarded by no step yet: the refusal message is written in the account page, which the trace does not show.

## Critical sections

The renewal count is read and written in one transaction, so two renewals at the same moment cannot both pass the check.

## Operations

Watch the refusal rate in the first week: a sudden rise means the hold check reads the wrong title. Rolling back hides the button; renewals already made stay.

## Review log

### release · olga@example.org · 2026-11-12T10:00:00Z · § · rev:1449ff9a · id:27671138c98491e52d77d671c3aa5538 · sig:VFGmP0ln6fKRxXXYWEmIBpeeiiL-xzT6tmGUr0vt6Pr40AKjPVmbwAcIPu-oT9Lhb6CxA6xEzM6U0cnMM9wUBw
v1 · plan:d55bcf05c2934b4eda08a91d7538efb80c9b265d7c43d444612b7a6dd2ad307b · owner:olga@example.org

### approved · olga@example.org · 2026-11-13T15:00:00Z · § · rev:1449ff9a · id:21e21477186ac7811026916965d22acc · sig:60xMzM34KFyonZL33FxLd_7TelSIChzfahaz_EbcajFLTCHrh0DGq6jrUY1SKszlA8nfCF77Lacbax3qncpqDg
approved: v1 · plan:d55bcf05c2934b4eda08a91d7538efb80c9b265d7c43d444612b7a6dd2ad307b
Reviewed with the desk staff.
