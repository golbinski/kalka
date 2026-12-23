---
kalka_kind: domain
kalka_domain: lending
---
# Lending

## Glossary

```glossary
term copy: One physical item of a title that can be lent
  form copies
term loan: One copy handed to one member until its due date
  form loans
```

## Invariants

```invariants
invariant one-loan: A copy is on at most one loan at a time
  why two members would wait for the same copy
```
