---
kalka_kind: blueprint
kalka_parent: runs
repo: unclebob/agnesse
base_sha: 13961544a8352622a6d740254d67efbeba3da14c
---

# Run a parallel suite

How it works since 25 December 2026.

```goals
goal G1: Every test of the suite gets a result, also when another one crashes
goal G2: The run ends when somebody stops it
```

## A crash, with a sequential suite inside

```trace
lane code

step C1: Give the tests to the workers
  ref gh:src/agnesse/testrunner/run/SuiteTestRun.java#L107-L117
  next C2
step C2: Count the test as running, and run it
  ref gh:src/agnesse/testrunner/run/PerTestSystemTestRun.java#L73-L78
  ends quiet: no test is counted as running
  next C3: there is a result
  next C4: its Slim process crashes
step C3: Count the test as finished
  ref gh:src/agnesse/testrunner/MultipleTestsRunner.java#L223-L227
  ensures quiet
  next C5
step C4: Report the crash and go on with a new Slim process
  ref gh:src/agnesse/testrunner/MultipleTestsRunner.java#L229-L239
  guards runs#R2
  next C5
step C5: Wait for all workers, then run the sequential suite alone
  ref gh:src/agnesse/testrunner/run/SuiteTestRun.java#L125-L131
  guards runs#R1
  next C6
step C6: Wait until no test is counted as running
  ref gh:src/agnesse/testrunner/MultipleTestsRunner.java#L174-L184
  requires quiet
  realizes G1
```

## A stop, with more tests than workers

```trace
lane code

step S1: Put all tests into the queue of the workers
  ref gh:src/agnesse/testrunner/run/SuiteTestRun.java#L143-L166
  ends settled: every test in the queue has finished or was cancelled
  next S2: nobody stops the run
  next S3: somebody stops it
step S2: The workers run all tests
  ref gh:src/agnesse/testrunner/run/SuiteTestRun.java#L143-L166
  ensures settled
  next S4
step S3: Kill the Slim processes and empty the queue
  ref gh:src/agnesse/testrunner/run/SuiteTestRun.java#L61-L75
  guards runs#R2
  next S4
step S4: Wait for every test that was put into the queue
  ref gh:src/agnesse/testrunner/run/SuiteTestRun.java#L181-L196
  requires settled
  realizes G2
```
