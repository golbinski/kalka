# The session model

This document says as a model what two members' kalka do when they connect, what each holds afterwards, and which properties that has. It is for people who change the protocol, and for tests that check it. It continues [release-model.md](release-model.md).

**It is informative.** [protocol-rendezvous.md](protocol-rendezvous.md), [peer-protocol.md](peer-protocol.md) and the [specification](../specification.md) (8, 9, 20.3) define kalka here. Where this model and the program disagree, section 5 says so.

What is left out: how two computers reach each other (ICE, TURN), the PeerJS messages, invites, and the encoding.

## 1. What a member holds

A member's **replica** of a team has four parts:

- the **log**: a set of operations;
- for each document its **entries**: a set, or only the releases when the document is deleted;
- the **versions** kept: a set of texts of releases that count;
- the **file** of each document: one text.

The first three only grow by what arrives, except that a version leaves when its release stops counting, and entries other than releases leave with a deletion. Both are kept aside on the computer. The file is not exchanged as such: which text it should show follows from the log and the entries (release-model.md, and specification 7.5).

*In words:* everything two members exchange is a set, and merging is the union. So neither the order in which things arrive nor how often they arrive matters. What does not follow from the sets alone is **what a member does because of them**: bringing the file up to date, and making the release they owe as a new owner. These are the **reactions**.

## 2. The handshake

Each side shows its key and a fresh number (`hello`), then signs its own fingerprint of the encrypted channel, the other side's fingerprint and the other side's number (`auth`). A side goes on when the signature fits the key shown and the fingerprints it sees itself, and when the key belongs to the ID it connected to.

*In words:* the signature is worth nothing on another channel or at another time. The rendezvous server knows neither side's private key, so it can keep the two apart, but cannot stand between them.

After the handshake the answering side checks the key against its team log. Someone the log does not count gets the same answer as for a team that does not exist.

## 3. A session

`A` calls `B` for one team:

| | Step | What it does |
|---|---|---|
| 1 | Compare | Log heads and one digest over documents and versions. Equal: done. |
| 2 | Log | Each side sends the operations the other lacks; `A` first. Each takes the union, checks that the other is still a member, and reacts. |
| 3 | Inventory | One line per document and per version kept. |
| 4 | Wants | Each side asks for what it lacks or holds differently, at most 200 of each kind. |
| 5 | Documents | Each side merges what it asked for, one document at a time. |
| 6 | Versions | Each side keeps the texts whose releases count now. |
| 7 | React | Releases a new owner owed, when a document completed what they waited for. |

A session can end after any message. What was taken until then stays.

A **round** is a few sessions with members who are online: at the start, when someone comes online, after a change, and about every ten minutes.

## 4. Properties

**Alloy** means a command of `formal/alloy/session.als` ([formal/README.md](../formal/README.md)), with up to 6 ends, installations, signatures and so on. **Go** means `TestSessionHistories`: four members with real folders run the program's own sessions over a channel in memory. They release, hand over, comment, reassign, delete and change a team owner at random; sessions break off after a random message, and kalka is started again.

| | Property | Checked by |
|---|---|---|
| S1 | A side that goes on after the handshake is connected to whoever holds the key it was shown. | Alloy `N1` |
| S2 | That needs the fingerprints in what is signed: without them, an attacker can stand between two installations. | Alloy `N2`, an example; `TestChannelBindingDetectsMITM` |
| S3 | A document leaves only to someone the sender's log counts as a member of its team, and Personal never does. | `TestStrangerIsNotMember`, `TestMemberWithOtherKeyRefused`, `TestTeamIsolation`, `TestPersonalNeverLeaves` |
| S4 | Members who have met, directly or through others, hold the same log, documents and versions, wherever earlier sessions broke off. | Go |
| S5 | Then every file shows the version that counts, and no new owner is still awaited. | Go; not always, see section 5 |
| S6 | A comment on a document that is there is never lost. | Go |
| S7 | A session with nothing to exchange ends after step 1. | Go: S4 compares the same digest |

S4 needs everyone to be reached now and then: a round picks members at random, so any two who are regularly online at the same time meet. That is argued, not checked.

`KALKA_HISTORIES=60 go test ./internal/core -run TestSessionHistories -v` runs more histories than the default.

## 5. Discrepancies

Places where the program differs from the model or from the other documents, until it is decided which side is right.

1. **A reaction is lost when the session breaks off, or kalka stops, after the log or the documents were taken.** Marek reassigns a document to Olga, and calls her. Olga's kalka takes the operation, and the connection breaks before it answers. It never brings the files up to date and never makes Olga's release: from then on both sides hold the same, so later sessions end at step 1, and only another change of the log helps. The specification (7.3) says that Olga's kalka releases as soon as it holds the operation. The same happens when the connection breaks after step 5 and Olga's release waited for a document that step brought.
2. **Refused documents can keep others from arriving.** A side asks for the first 200 documents it lacks, by id. When it refuses 200 of them each time, it never asks for the ones after them, and starts the next round at once, without end. Two hundred is far more than happens by accident.
3. **A member who is two versions behind gets the text in between only with the next session.** The specification (20.3) and peer-protocol.md say that a side also asks for the versions of a document it is about to receive. The program does that only for a document it does not hold at all.
