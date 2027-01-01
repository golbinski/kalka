---
kalka_kind: domain
kalka_domain: kalka.teams
kalka_parent: kalka
---

# Teams

Who shares documents, and how they travel: the team log, the machines of the members, and the rounds that keep every replica the same. The full description is the [peer-to-peer protocol](../../docs/peer-protocol.md), the [team log](../../docs/teamlog.md) and the [rendezvous protocol](../../docs/protocol-rendezvous.md).

## Glossary

```glossary
term team log: The signed operations of a team: members, owners, reassignments and transfer decisions
  see roster

term roster: The members and team owners a team log gives when it is replayed

term team owner: A member who may change the roster and reassign any document of the team
  form team owners
  alias admin

term invite: A code a team owner gives to let one person join the team
  form invites
  alias invite code

term joiner: The person an invite was made for, from opening it until they are a member

term replica: A member's copy of a team document
  form replicas

term round: One pass of sync for a team: reach the members online, compare what each holds, send and fetch what differs
  form rounds
  alias sync cycle

term push: A round asked for because something changed here, run at once instead of at the next periodic round
  form pushes

term peer: Another member's machine, known by the key the team log binds to their email
  form peers

term rendezvous: The server that introduces machines and relays their traffic; it stores nothing and sees no content
  alias kalka server

term probe: The question to a peer, about once a minute, whether it is online
  form probes

term transfer: A copy or move of a document into another team, accepted there by a team owner
  form transfers
```

## Invariants

```invariants
invariant same-roster: Every member who replays the same team log gets the same roster

invariant merge-keeps-entries: A merge never drops a valid entry either replica holds, unless the document is deleted, when its tombstone keeps only the releases; an incoming entry that is damaged or not signed for the team is left out
  why entries are the review; replicas meet in any order

invariant push-then-round: A push is always followed by a round that starts after it
  why an owner who releases expects teammates online to have it within seconds

invariant server-sees-nothing: The rendezvous stores nothing and sees no document
  why the server is not trusted

invariant proof-stays-here: The proof and the token of a connection to the rendezvous are in no error, log or page
  why people send screenshots and logs to somebody who helps them

invariant asking-opens-nothing: A probe opens no connection to the peer, and the peer answers it at once
  why every member is asked about once a minute, and a connection costs both sides much more

invariant own-server-as-strict: Our own rendezvous refuses every message that the public PeerJS cloud is known to refuse
  why a kalka that works in our tests must also work there, and the public cloud drops messages without saying so

invariant teams-apart: Nothing crosses from one team to another except a transfer the receiving team accepts

invariant gone-team-is-named: A team whose folder is gone is still named, and its name is not free, until the person restores it or lets it go
  why the person is still a member, and a new team of the same name would hide what was lost
```
