---
kalka_parent: kalka.teams
kalka_implemented: 2026-11-15T23:52:13Z
repo: golbinski/kalka
base_sha: 17a843618cce9d6d6e741f6d093c511b10a90641
---

# Joining a team

How an invite becomes a member, at the level a person sees and in the code.

## Goals

```goals
goal AC1: The person a team owner invited opens the link and becomes a member,
    also when the owner's machine is offline at that moment

goal AC2: Someone whose invite no longer works, or is not theirs, is told why
```

## From invite to member

```mermaid
sequenceDiagram
  participant O as Owner's kalka
  participant J as Joiner's kalka
  J->>O: hello with a proof of the secret
  O->>O: check proof, email and expiry
  O-->>J: the team log, naming the joiner
  J->>O: first round: ask for documents
```

```trace
lane business

step J1: The owner makes an invite for a person's email
  next J2
step J2: The joiner opens the link
  next J3
step J3: The owner's kalka checks that it is the invited person
  next J4
step J4: The joiner becomes a member
  realizes AC1
  next J5
step J5: The joiner gets the team's documents

lane code

step K1: Make a token with a secret and an expiry, and keep a record of it
  next K2
  realizes J1
  ref gh:internal/core/teams.go#L343-L381
step K2: Read the token and queue the join
  next K3
  realizes J2
  ref gh:internal/core/join.go#L170-L204
step K3: Try the owner's machine once a minute
  next K4
  back K3: owner offline, until the invite expires
  realizes J2
  ref gh:internal/core/join.go#L235-L258
  why the owner may be offline when the link is opened
step K4: Prove the secret without sending it
  next K5
  ref gh:internal/teamlog/invite.go#L155-L162
  why the proof covers both machines' keys, so a recorded one is worth nothing to a third
step K5: Check proof, use, expiry and email; add the member to the team log
  next K6
  realizes J3
  realizes J4
  ref gh:internal/core/join.go#L540-L615
step K6: Keep the log only if it starts at the invited team and names the joiner, then ask for a round
  realizes J5
  ref gh:internal/core/join.go#L440-L487
  guards kalka.teams#same-roster
  why the first round needs the log before it can ask for documents
```

## When the invite is refused

```trace
lane business

step R1: The joiner opens a link that no longer works, or is not theirs
  next R2
step R2: The joiner is told why, and asks for a new one
  realizes AC2

lane protocol

step P1: A bye with the reason: invite-expired, invite-used, invite-email or another
  next P2
  realizes R1
step P2: The join stays in the list as failed, with the reason
  realizes R2

lane code

step X1: The owner's kalka answers with the reason
  next X2
  realizes P1
  ref gh:internal/core/join.go#L542-L592
step X2: Record the failure and tell the joiner
  realizes P2
  ref gh:internal/core/join.go#L312-L341
```

## What happens in between

- The owner's kalka adds the member and the connection breaks before the log arrives: the join tries again, and an invite presented by the key that used it is answered with the log once more.
- The person is a member already: the invite is refused as used.
- The owner is no longer a team owner: the invite is refused, and the log is not touched.
