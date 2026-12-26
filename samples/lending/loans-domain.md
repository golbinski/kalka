---
kalka_kind: domain
kalka_id: 3f9c2a71-5d0e-4b8a-9e16-c47d20b58a93
kalka_domain: loans
kalka_team: lending
kalka_owner: dana@example.org
kalka_version: 2
---

# Loans

The shared language of a lending library's loans desk, and what must always hold. Its review log shows an adoption: the online renewals plan proposed N1 when it was approved, the owner adopted it as I7, and version 2 carries it. Version 1 is kept in `.kalka/snapshots/`, as a team folder keeps released versions, so the plans pinning `lending/loans@v1` still read it.

## Glossary

```glossary
term member: Someone with a library card, who may borrow copies
  form members
  alias patron
  alias patrons

term copy: One physical item of a title, with its own barcode
  form copies

term loan: One copy lent to one member, from the day it leaves the desk until it is returned
  form loans
  alias borrowing
  alias borrowings

term due date: The day a loan ends unless it is renewed
  form due dates

term renewal: Moving a loan's due date on by one loan period, without the copy coming back
  form renewals
  alias extension
  alias extensions
  see hold

term hold: A member's place in the queue for a title; the next copy returned is kept for the first hold
  form holds
  alias reservation
  alias reservations

term title: A book, film or other work the library holds, of which it has one or more copies
  form titles
  see copy

term overdue loan: A loan whose due date has passed and whose copy is not back
  form overdue loans
  alias late loan
  alias late loans
  see due date

term notice: A message the library sends a member about a loan or a hold
  form notices
  alias notification
  alias notifications
```

## Invariants

```invariants
invariant I1: A copy is on at most one loan at a time
  why the barcode names the copy; two loans of one copy mean one of them is wrong

invariant I2: A loan is renewed at most twice
  why other members wait for popular titles; two renewals keep a loan under nine weeks

invariant I3: A loan is not renewed while another member has a hold on its title
  why a hold is a promise to the next member

invariant I4: A member has at most ten loans

invariant I5: A member with an overdue loan cannot borrow another copy
  why the copy that is out is waiting for someone else

invariant I6: A member gets at most one notice a day about the same loan
  why a daily stream of messages is read as noise and the next one is ignored

invariant I7: An online renewal and a desk renewal of the same loan give the same due date
```

## Parts

- **Desk**: lending, return and renewal at the counter.
- **Catalogue**: titles and copies. Knows nothing about members.
- **Notices**: the messages members get about due dates and holds.

## Review log

### release · dana@example.org · 2026-11-10T09:00:00Z · § · rev:b787da9d · id:e5bb486064b640f9b0b8411f9e33c6d4 · sig:oZgQwa-rTHJwo1FdYqIlJ7coSK0ZEmFmwPbGzVQhrzPn-G-BkG34fd0CCPokDwxz3qcy1kTXWHeZcmNQ3vW6CQ
v1 · plan:ebf918c0b0b48d704a9b52a96fac9ecb20f98f9ef71c2f031d68b9f5a5f2e683 · owner:dana@example.org

### proposal · olga@example.org · 2026-11-13T15:00:01Z · § · rev:b787da9d · id:3c52d7651930d55e50c3d8c461773e4c · sig:nOQHXQtdDwg0Po7-jTWq1aafLewN59oHdbOmVO8QRS3I-MpX39VxAZAQ-Kw-UVJPAFMHcvKk8dSuS2E6EJkSDg
proposal · target:loans · source:lending/a62e0f14-9b3c-4d71-8f25-1c0e7b94d6a8@v1 · plan:ab1f8ab2cba20834566963c03ff18c43203041e13567015258f2ed4fd7cc49da
item · invariant · N1 · new · hash:f64f03686db357ff
    invariant N1: An online renewal and a desk renewal of the same loan give the same due date

### decision · dana@example.org · 2026-11-14T11:00:00Z · § · rev:b787da9d · id:9b9003ceb049c79496d36ad5b719b670 · sig:396_hKayo6wEKO_7p6L7XRtyrbUZwF17X36kfda3y8Nsdg3Gb1C34yHldCqnNhtvMd78BCuCZTOYTE-VUspYCQ
decision · re:3c52d7651930d55e50c3d8c461773e4c · on:v1
adopted · N1 · as:I7

### release · dana@example.org · 2026-11-14T16:00:00Z · § · rev:d95c4720 · id:92103d578ec26ec5435299a7d582643d · sig:5n-DYAV7VQ9yHjedKWixbQUI_imWyFPAYu5ERBFc8v1D_M25DbvJKDaaMaP2q04RILLhKCRqfRE3k6M4dPikAA
v2 · plan:5ec944c0a8cd04fea370103a92ba43e68d6fd0af5ecb17a0049c94528482603c · owner:dana@example.org · follows:e5bb486064b640f9b0b8411f9e33c6d4
incorporates: 9b9003ceb049c79496d36ad5b719b670
Adopted the online renewals rule as I7.
