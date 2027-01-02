# Your first plan

In a few minutes you have a plan in your repository, a gap that kalka found in it, and the plan without the gap. You need the `kalka` command ([install it](../install.md#to-check-plans-in-a-repository)) and a text editor. There is no account and nothing to set up.

## 1. Write the plan

In your repository, or in any folder, create the file `docs/plans/hold-notice.md`:

````markdown
# Tell the next reader that a copy waits

```goals
goal G1: The first member in the queue knows that a copy is kept for them
```

```trace
lane business

step B1: A member returns a copy
  ensures returned: the loan is closed
  next B2
step B2: The first member in the queue is told
  requires returned
  ensures told: the member knows the copy is kept for them
  realizes G1

lane code

step C1: Close the loan
  realizes B1
  ref gh:src/loans/returns.py#L30-L77
  ensures returned
  next C2
step C2: Pick the first member in the queue
  realizes B2
  ref gh:src/holds/queue.py#L12-L40
  requires returned
```
````

The first block says what the plan is for. The second tells the process twice: in the words of the library, and in the code. `realizes` links the two.

## 2. Check it

```console
$ kalka check docs/plans
docs/plans/hold-notice.md:13: divergence: step B2: dropped told: no step in code ensures it
1 file checked: 1 divergence
```

## 3. Read what it found

Step B2 `ensures` that the member is told. C2 carries out B2, so it should keep that promise. But C2 only picks the member, and no other step tells them.

kalka does not know whether that is a mistake. Perhaps the plan forgot to send a message, or perhaps it forgot to say so. You decide.

## 4. Fix it

Say that C2 also sends the message. Change its text, and add the promise as its last line:

```diff
-step C2: Pick the first member in the queue
+step C2: Pick the first member in the queue and send them an email
   realizes B2
   ref gh:src/holds/queue.py#L12-L40
   requires returned
+  ensures told
```

Check again:

```console
$ kalka check docs/plans
1 file checked: no problems
```

## 5. Look at it

```sh
kalka open docs/plans/hold-notice.md
```

This opens the plan in kalka, in the folder that holds it. Choose *Trace*: the library's steps are on the left, the code's on the right, and lines join what belongs together. If kalka was not running, it opens in your browser; stop it with Ctrl+C.

Next: [write a plan of your own](../guide/write-a-plan.md).
