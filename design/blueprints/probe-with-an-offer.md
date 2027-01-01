---
kalka_parent: kalka.teams
repo: golbinski/kalka
base_sha: 0a7a5c13174d00190de252fad7b6a83335620795
kalka_implemented: 2027-01-01T16:16:40Z
---

# A member is asked with an offer whether they are online

## Context

kalka asked with a CANDIDATE that belonged to no connection. Since the end of December 2026 the public PeerJS cloud drops such a message and says nothing. So no member was ever seen online there, and nothing was synced at the moment they came. Our own server let the message pass, so no test failed.

## Goals

```goals
goal G1: On the public PeerJS cloud a person sees which members are online, and a change reaches them soon after they come

goal G2: The next message of kalka that the cloud would drop fails in our own tests
```

## What it brings to the domain

```invariants
for kalka.teams
invariant asking-opens-nothing: A probe opens no connection to the peer, and the peer answers it at once
  why every member is asked about once a minute, and a connection costs both sides much more
invariant own-server-as-strict: Our own rendezvous refuses every message that the public PeerJS cloud is known to refuse
  why a kalka that works in our tests must also work there, and the public cloud drops messages without saying so
```

## Who is online

```trace
lane business

step B1: kalka asks each member about once a minute whether they are online
  next B2
step B2: The member's kalka answers, and the person sees them online
  realizes G1
  next B3: they were not online before
step B3: A round with their teams starts
  realizes G1

lane code

step C1: Ask with the least offer the cloud accepts, under a connection id no session has
  realizes B1
  ref gh:internal/rtc/probe.go#L36-L63
  change modified
  guards asking-opens-nothing
  next C2
step C2: Answer such an offer with an empty candidate of the same connection, before a connection is made
  realizes B2
  ref gh:internal/rtc/endpoint.go#L369-L377
  change modified
  guards asking-opens-nothing
  next C3
step C3: Note that the member is online, and start a round if they were not before
  realizes B3
  ref gh:internal/core/daemon.go#L599-L616
```

## What tells us when the cloud gets stricter

```trace
lane business

step B4: A change to what kalka sends is tried on our own server, which is as strict as the cloud
  realizes G2
  next B5
step B5: Every day the same is tried on the live cloud
  realizes G2

lane code

step C4: Refuse an offer that describes no connection, and drop messages that belong to no offer
  realizes B4
  ref gh:internal/rendezvous/signal.go#L205-L238
  change modified
  guards own-server-as-strict
  guards kalka.teams#server-sees-nothing
  next C5
step C5: Check that two kalkas connect and see each other online
  realizes B5
  ref gh:internal/rtc/cloud_test.go#L17-L58
  change modified
```

## Cases

- The member is not there: the server says so after about five seconds, as before.
- An offer opens the way for a minute. Connecting takes at most half of that.
- A client that loses its connection and comes back within that minute goes on where it was.
- A server remembers at most 1,024 offers of one client, and no longer than a minute. It is in memory only, like all it knows.
- A kalka from before this change takes the question for a connection, and gives up after 30 seconds. Both sides need the new version.

## Out of scope

- Another public server, or one of our own for everybody.

## What came out differently

- Nothing. What the cloud accepts was measured before the code was written; [peerjs.md](../../docs/peerjs.md) has the rules.
