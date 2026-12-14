---
kalka_id: 5d2e8a10-3c6f-4b9e-a7d4-1f0e6b8c2a93
kalka_kind: domain
kalka_domain: library.reservations
kalka_parent: team-lending/library@v2
kalka_version: 1
kalka_owner: marek@example.org
---

# Reservations

The reservation queue subdomain. A domain name is a path in the tree (`library.reservations`) and starts with the parent's name. It pins `library@v2`; a new version of the parent bumps nothing here, it only shows "parent newer".

## Glossary

```glossary
term queue: The ordered list of open reservations for one title
  form queues
  see reservation

term queue head: The member whose reservation is first in the queue
  see queue
  see member

term hold: A copy set aside for the queue head after a return
  form holds
  form held
  see copy
  see queue head
```

## Invariants

R2 speaks of a loan, a term of the domain above: the term's hover lists it among the rules that mention it.

```invariants
invariant R1: A copy on hold is lent only to the member it is held for
  why otherwise the queue head loses the copy they waited for

invariant R2: A loan of a copy whose title has open reservations cannot be renewed
  why renewing would keep the queue waiting indefinitely
```
