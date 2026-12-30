# Tests

An agent that builds a plan writes its tests from the code it has just written. They then prove that the code does what it does, not that it does what the plan says. The plan already holds what those tests need: the ways through the process, the goals and the invariants.

`kalka tests <file>` lists them, in the words of the business. The list is a baseline: testing starts there and does not end there. It knows nothing about sizes, times, threads or the errors of a library, so whoever builds the plan adds those.

The list is no check. It finds nothing and has no rules, and kalka does not know which of the tests exist.

## 1. What is said about a test

```
### B1 → B2 (changed)

- Start: A member returns a copy at the drop box
- When: a member has a hold on the title
- End: The first member in the queue is told a copy is kept for them
- G1: The member with the first hold on a title knows the same day that a copy is kept for them
- Always `loans#I1`: A copy is on at most one loan at a time
```

| Line | What it says |
|---|---|
| heading | the route, written as in findings ([trace.md](trace.md), 5.5), and `(changed)` when a step of the route, or one that `realizes` it directly or through others, has a `change` |
| *Start*, *End* | the first and the last live step. Where the route ends with a `back`, *End* says where it goes on: `Pause, then again from A1: Send the call` |
| *When* | the labels along the route, in order |
| a goal | each goal that a live step of the route `realizes` |
| *Always* | each invariant that a live step of the route, or a live step that realizes one, `guards`. It holds at the end of every test of the route |

Where a domain version or a plan above is not here, the list says so, and prints *not here* in place of a text.

After the routes of a trace come the *unestablished* conditions of all its lanes, under **The plan does not keep this**. A test of such a route fails until the plan and the code are repaired.

## 2. Which routes

The first lane only: the lower lanes tell the same in more detail. The routes together use each `next` and each `back` of the lane at least once. They are not every combination, which would be too many.

1. The steps are taken in the order of the block, and the edges of each in the order written, `next` before `back`.
2. An edge on no route yet gets one: the shortest way along `next` from a start to it, the edge, and, unless it is a `back`, the shortest way along `next` to an end. An end has neither `next` nor `back`. Where none can be reached, the route goes to the nearest step with a `back` and stops with that.
3. Of two ways as long, the one is taken whose step comes first in the block where they part.
4. Then, in the order they were found, each route goes whose edges are all on others.
5. A start with no edge is a route of its own.
6. The routes are listed by the place of their start in the block, and otherwise in the order they were found.

A removed step stays in the flow ([trace.md](trace.md), section 3) but gives no start, end, goal or invariant. A route with no live step is not listed.

## 3. The command

```
kalka tests <file> [--domain <path>] [--json]
```

It reads files as `kalka what-if` does: no running kalka, no setup, and it writes nothing. It prints Markdown, the same on every run and every machine. A trace with errors is named and skipped. The exit code is 0 whenever the file could be read.

`--json` has the same content: per trace its `tests`, each with `route`, `changed`, `start`, `when`, `end`, `goals` and `always`, and its `findings`.
