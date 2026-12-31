---
kalka_parent: kalka.teams
kalka_implemented: 2026-11-16T09:47:26Z
repo: golbinski/kalka
base_sha: 17a843618cce9d6d6e741f6d093c511b10a90641
---

# A push during a round is not lost

## Context

Releasing a version asks for a push: a round of the team two seconds later, so that teammates who are online get it at once. A team has one round at a time, so a push that finds one running cannot start another. Dropping it would leave the release to the next periodic round, up to ten minutes later. So the round that ends looks whether a push was asked for meanwhile.

## Goals

```goals
goal AC1: A release reaches the teammates who are online within seconds,
    also when a round is running as it is made
```

## Trace

```trace
lane business

step B1: The owner releases a version
  next B2
step B2: Teammates who are online get it within seconds
  realizes AC1

lane code

step C1: Set the push flag, and start a round after PushDelay
  next C2
  realizes B1
  ref gh:internal/core/replicate.go#L1155-L1161
step C2: Return when a round of the team runs; else clear the flag and run
  next C3
  realizes B2
  ref gh:internal/core/replicate.go#L1269-L1291
  guards one-round
step C3: When a round ends, start another if the flag was set again
  realizes B2
  ref gh:internal/core/replicate.go#L1251-L1267
  guards kalka.teams#push-then-round
  why nothing else looks at the flag before the next periodic round
```

## Invariants

```invariants
invariant one-round: Two rounds of one team never run at the same time on one machine
  why both would fetch the same documents
```

## What to keep in mind

The push flag is cleared when a round **starts**, never when it ends. A push that arrives during a round sets it again, and that is what the end of the round sees. Clearing it at the end would look tidier and would lose the push. Every read and write of the flag is under `repl.mu`.

No round starts while the daemon is stopping, since stopping waits for the rounds that run. A paused daemon keeps the flag for its resume.

[TestPushDuringRound](gh:internal/core/replicate_test.go#L540-L592) makes a release while a round runs, and waits for it at the teammate for less than the time to the next periodic round.
