# What kalka finds

kalka reads a plan written in Markdown and shows where it does not hold together, before anyone writes code.

This plan, `hold-notice.md`, lets a library member know that a copy is kept for them:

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

It has a goal, the process in the words of the library, and the code for each step. It reads well, and one thing is missing:

```console
$ kalka check hold-notice.md
hold-notice.md:13: divergence: step B2: dropped told: no step in code ensures it
1 file checked: 1 divergence
```

The library promises that the member is told. The code only picks the member.

## A plan can also explain itself

A trace shows everything at once. For somebody who sees the system for the first time, a plan can also tell its story, one stop at a time. Read [How a shard falls asleep](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/seastar#/walkthrough/sleep-when-idle.md/1): nine stops through the code of a real project, with nothing to install.

## Go on

- **[Your first plan](first-plan.md)**: write this plan, find the gap and close it.
- **[Install](../install.md)**: get kalka for your system.
