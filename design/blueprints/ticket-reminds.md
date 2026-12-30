---
kalka_parent: kalka.documents
repo: golbinski/kalka
base_sha: 04bb24110ab964851f481422615a903daa7c12ad
kalka_implemented: 2026-12-30T16:49:28Z
---

# The ticket reminds the owner to mark a plan as implemented

## Context

A plan that is built should be marked as implemented, and its owner forgets. The issue tracker often knows: the ticket was closed. But a ticket is also closed when nobody will do the work, and its status alone does not say which.

## Goals

```goals
goal G1: The owner is asked to mark a plan when its ticket is done, and to archive it when the ticket was dropped

goal G2: Who wants it has kalka set the mark, for one plan or for all, and can undo it

goal G3: Nobody is asked twice about the same state of a ticket
```

## What it brings to the domain

```glossary
for kalka.documents
term outcome: What a tracker says of a closed ticket, done or dropped; nothing when it does not say
  form outcomes

term standing order: The owner's word that kalka marks a plan as implemented once its ticket is done, for one plan or for all of the owner's
  form standing orders
```

```invariants
for kalka.documents
invariant order-is-the-owners: Only a standing order of the document's owner lets the state of a ticket change a document, and only the mark as implemented
  why a tracker is not under review, and a plan is

invariant order-is-local: A standing order is kept on its owner's computer and ends when the document gets another owner
```

## Trace: from a closed ticket to the mark

```trace
lane business

step B1: Somebody closes the ticket of an approved plan
  next B2: not done, or no standing order
  next B3: done, and a standing order
step B2: The owner reads in Needs you what became of the ticket, and marks, archives or waits
  realizes G1
  realizes G3
  next B4: the ticket is opened again
step B3: The plan is marked, and the owner is told and can undo it
  realizes G2
  next B4: the ticket is opened again
step B4: The owner is asked whether to take the mark away
  realizes G1

lane code

step C1: Ask the trackers once an hour about the tickets of the owner's plans, one batch for each
  change new
  realizes B1
  guards order-is-the-owners
  next C2
step C2: Read from the status and the outcome which question it is
  change new
  realizes B2
  next C3: to ask
  next C4: to mark
  next C6: the plan is marked
step C3: Put the question into Needs you and notify once, unless it was put off
  change new
  realizes B2
step C4: Mark the plan as its owner would, and say so with Undo
  change new
  realizes B3
  guards kalka.documents#implemented-is-approved
  guards order-is-the-owners
  next C5: the owner takes the mark away
step C5: End the standing order for this plan, so the same ticket does not mark it again
  change new
  realizes B3
  guards order-is-local
step C6: See that a ticket is open which was closed while the plan was marked
  change new
  realizes B4
```

## Decisions

- The outcome is a field of `issue_meta` that a plugin declares like the others. The protocol keeps its number: a plugin that does not know the field says nothing, and kalka asks.
- Jira has no field that says it reliably. A closed issue may have no resolution, above all in a team-managed project, and a site can have resolutions of its own. The plugin has two lists, of names that mean done and names that mean dropped. For any other name it says nothing.
- *Not now* holds while the ticket stays in the same status with the same outcome. A comment on the ticket brings no question back.
- Only a ticket kalka saw closed while the plan was marked can be *opened again*. Who marks a plan before its ticket is closed is not asked.
- Taking the mark away, by *Undo* or in the menu, ends the standing order for that plan, also when there is one for all plans. The owner can give it again.
- What kalka knows about the tickets and the orders is in one file in the configuration folder, never in a document.

## What came out differently

- kalka also asks about the tickets of plans that are marked already. Otherwise it could not see that one was opened again.
- Taking the mark away while the ticket is open leaves the standing order as it is. The owner only follows the ticket, and the next time it is done the plan is marked again.
- A page that shows a plan while kalka marks it goes with the file to its new place.
