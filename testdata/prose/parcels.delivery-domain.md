---
kalka_kind: domain
kalka_domain: parcels.delivery
kalka_parent: parcels
---

# Delivery

## Words

```glossary
term round: One trip of a courier
  form rounds

term redelivery: A second try to hand a parcel over
```

## What a courier does at the door

| At the door | The courier |
|---|---|
| somebody opens | hands it over |
| nobody opens | leaves a note, see [the rules](https://example.org/rules) |
| the address is wrong | brings it back |

The checks are made in this order:

1. the address
2. the name
3. the weight

### A note

```text
# We missed you
Your parcel is with your neighbour.
```

## Rules

```invariants
invariant three-tries: A parcel is tried at most three times
```

Left open on purpose: who pays for a fourth try.
