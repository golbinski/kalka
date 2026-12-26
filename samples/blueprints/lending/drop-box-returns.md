---
kalka_parent: lending/loans@v1
---

# Take returns at a drop box

## Context

Copies come back only while the desk is open. A drop box that reads the barcode closes the loan at any hour, and the member first in the queue need not wait for the desk to open to learn it.

## Goals

```goals
goal G1: The member with the first hold on a title knows the same day that a copy is kept for them
```

## Plan

The box reads the barcode, closes the loan and drops the copy in a bin. When a member has a hold on the title, they get a notice; otherwise the copy waits for the shelf. The desk sees each morning who was told.

```trace
lane business

step B1: A member returns a copy at the drop box
  ensures returned: the loan is closed
  ensures sorted: the desk can see which copies to keep and which to shelve
  next B2: a member has a hold on the title
  next B3: nobody waits
  change modified
step B2: The first member in the queue is told a copy is kept for them
  requires returned
  requires waiting: a member has a hold on the title
  ensures told: the member knows the copy is kept for them
  realizes G1
step B3: The copy goes back on the shelf
  requires returned

lane service

step S1: Close the loan when the box reads the barcode
  next S2: title has a hold
  next S3: no hold
  realizes B1
  ensures returned
  guards loans#I1
  change new
step S2: Send the member with the first hold a notice
  next S4
  realizes B2
  requires returned
  ensures told
  changes notice
  change new
step S3: Mark the copy as due for the shelf
  next S4
  realizes B3
  requires returned
  change new
step S4: List for the desk who was told overnight
  requires told
  why the desk answers when the member calls before opening
  change new
```

Read the list beside the trace as questions about this plan. *told* holds only where S2 ran, so S4 has to cope with a morning when nobody was. No service step says which copies to keep, though B1 promises it. S2 sends a notice and does not say it keeps the domain's limit on notices. When nobody waits the flow ends without a goal, which is right.
