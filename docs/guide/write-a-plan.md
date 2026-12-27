# Write a plan

At the end you have a plan that says what you want, how it works and what must never go wrong, and kalka has checked that the parts fit. You start with plain text and add a block only where it helps.

## 1. Start with plain text

Say what the plan is about and where it stops. Create `docs/plans/hold-notice.md`:

```markdown
# Tell the next reader that a copy waits

Today a returned copy goes back on the shelf, and the next member in the
queue finds out by chance. We keep it for them and tell them.

## Scope

Touches the `loans` and `holds` modules. Does not change the catalogue.

## Goals

## Plan
```

This is a plan already, and you can stop here for a small change. kalka has nothing to compare yet:

```console
$ kalka check docs/plans
1 file checked: none has a kalka key or block
```

## 2. Say what you want

Write each goal as something that is true when the work is done, not as a task:

````diff
 ## Goals
 
+```goals
+goal G1: The first member in the queue knows that a copy is kept for them
+goal G2: A copy kept for a member is not lent to anyone else
+```
+
````

## 3. Tell the process

Use the words of the people who work with it, one step for each thing that happens. Leave the code out for now:

````diff
 ## Plan
+
+```trace
+lane business
+
+step B1: A member returns a copy
+  next B2
+step B2: The copy is kept for the first member in the queue
+  next B3
+step B3: The member is told
+  realizes G1
+```
````

`realizes` says which step reaches a goal. Check now, and kalka misses something:

```console
$ kalka check docs/plans
docs/plans/hold-notice.md:14: warning: goal-unclaimed (MODEL36): goal G2: no step of the trace realizes it; name it with realizes G2 on the step of the first lane where it is reached
1 file checked: 1 warning
```

No step keeps the second goal. B2 does, so say it:

```diff
 step B2: The copy is kept for the first member in the queue
+  realizes G2
   next B3
```

## 4. Add the code

Now add a second lane for what the code will do. Each step names what it carries out, and where it is:

```diff
 step B3: The member is told
   realizes G1
+
+lane code
+
+step C1: Close the loan
+  realizes B1
+  ref gh:src/loans/returns.py#L30-L77
+  next C2
+step C2: Set the copy aside for the first reservation
+  realizes B2
+  change new
+  next C3
+step C3: Send the email
+  realizes B3
+  change new
```

`change new` marks what does not exist yet, so it needs no `ref`.

## 5. Say what must never go wrong

An invariant holds whatever the code does. Write it down, and name it in the step that keeps it true. The finished `docs/plans/hold-notice.md`:

````markdown
# Tell the next reader that a copy waits

Today a returned copy goes back on the shelf, and the next member in the
queue finds out by chance. We keep it for them and tell them.

## Scope

Touches the `loans` and `holds` modules. Does not change the catalogue.

## Goals

```goals
goal G1: The first member in the queue knows that a copy is kept for them
goal G2: A copy kept for a member is not lent to anyone else
```

## Invariants

```invariants
invariant N1: A copy is kept for at most one member at a time
  why two members would come for the same copy
```

## Plan

```trace
lane business

step B1: A member returns a copy
  next B2
step B2: The copy is kept for the first member in the queue
  realizes G2
  next B3
step B3: The member is told
  realizes G1

lane code

step C1: Close the loan
  realizes B1
  ref gh:src/loans/returns.py#L30-L77
  next C2
step C2: Set the copy aside for the first reservation
  realizes B2
  guards N1
  change new
  next C3
step C3: Send the email
  realizes B3
  change new
```
````

```console
$ kalka check docs/plans
1 file checked: no problems
```

Without the line `guards N1`, kalka would warn that no step keeps the invariant.

When somebody new has to understand the process, the plan can also tell it as a story, stop by stop: [Explain it step by step](walkthrough.md).

What else a plan can hold, such as how to roll it back, is in [Writing blueprints](../writing-blueprints.md#the-sections).

Next: [read a trace](read-a-trace.md).
