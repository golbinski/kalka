---
kalka_kind: blueprint
kalka_parent: jobs
repo: NousResearch/hermes-agent
base_sha: 95e707d1a2d73f8624480957e192a7bdb4cb6e5b
---

# Start a job that is due

How a job that repeats gets from "due" to "done", for the scheduler that is built in.

```goals
goal G1: Every occurrence runs once, or the log says why it did not
goal G2: An occurrence survives a stop of the scheduler
```

## From due to done

```trace
lane code

step T1: Find the jobs that are due, and stamp each with its occurrence
  ref gh:cron/jobs.py#L3280-L3287
  ensures stamped: the stamp names this occurrence
  ensures sole: no other scheduler can start this occurrence
  next T2
step T2: Move the job on to its next occurrence
  ref gh:cron/jobs.py#L2717-L2723
  requires stamped
  next T3
step T3: Write the run into the ledger and give it to the pool of workers
  ref gh:cron/scheduler.py#L4117-L4142
  next T5: a worker is free
  next T4: none is, for over 5 minutes
step T4: Another scheduler sees the old stamp and starts the occurrence itself
  ref gh:cron/occurrences.py#L203-L207
  ends stamped
  ends sole
  next T5: a worker is free at last
step T5: Claim the job, and drop the stamp
  ref gh:cron/jobs.py#L2762-L2811
  requires sole
  ends stamped
  guards jobs#R1
  guards jobs#R4
  next T6
step T6: Run the job and deliver the answer
  ref gh:cron/scheduler.py#L3184-L3190
  ensures ran: this run has done its work
  next T7
step T7: Write the result to the job, only if the claim is still ours
  ref gh:cron/jobs.py#L2546-L2552
  guards jobs#R5
  next T8
step T8: Write the occurrence into the ledger as completed
  ref gh:cron/scheduler_bookkeeping.py#L133-L137
  requires ran
  realizes G1
```

## The scheduler stops before the claim

```trace
lane code

step S1: Move the job on, with the stamp written
  ref gh:cron/jobs.py#L2717-L2723
  ensures noted: the schedule or the stamp names the occurrence
  next S2
step S2: The scheduler stops, and nobody has claimed the job
  next S3
step S3: The next scan sees a stamp whose owner is gone
  ref gh:cron/jobs.py#L3174-L3194
  requires noted
  guards jobs#R3
  next S4
step S4: Put the occurrence back on the schedule, once
  ref gh:cron/jobs.py#L3188-L3193
  guards jobs#R2
  realizes G2
```

## A tick from the system's crontab, with no gateway

```trace
lane code

step H1: Find a job that is due
  ref gh:cron/jobs.py#L3212-L3214
  requires scheduled
  next H3: it is a little late
  next H2: it is later than its grace time
step H2: Move the job on to its next occurrence
  ref gh:cron/missed_runs.py#L88-L93
  ends scheduled: the schedule still names this occurrence
  next H3
step H3: Hold the job back, since no gateway answers, and drop the stamp
  ref gh:cron/scheduler_gateway_gate.py#L48-L64
  requires scheduled
  guards jobs#R2
  next H4
step H4: Start the job at the next tick that finds a gateway
  ref gh:cron/scheduler_gateway_gate.py#L66-L82
  realizes G1
```
