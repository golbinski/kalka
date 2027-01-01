---
kalka_kind: domain
kalka_domain: parcels
---

# Parcels

A parcel goes from a sender to a receiver. The words follow [the postal union](https://example.org/words "Words of the post"), and the desk has [a list](desk.md).

## Words

```glossary
term parcel: A thing that is sent, with one label
  form parcels

term label: The sheet that says where a parcel goes
  form labels

term depot: A building where parcels wait
  form depots

term scale: What weighs a parcel
```

## What a label looks like

```text
# 4711
To: 12 Mill Lane
```

The line that begins with `#` is the number. Every depot can read it.

## What is always true

```invariants
invariant one-label: A parcel has one label
  why two labels send it to two places
```
