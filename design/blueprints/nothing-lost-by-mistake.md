---
kalka_parent: [kalka.documents, kalka.teams]
kalka_implemented: 2026-12-26T22:28:54Z
repo: golbinski/kalka
base_sha: ac93b50
---

# Nothing is lost by mistake

## Context

A project folder has version control behind it. Personal and team folders do not: a draft that is deleted is gone, and an agent that writes a whole file can take the review of a team document with it. kalka cannot stop anybody from deleting a file. So it keeps its own copies of the text, outside the blueprint folder, and uses them only to bring text back. How they are kept and for how long is in the [specification](../../specification.md), 14.2.

## Goals

```goals
goal G1: Whoever deleted or overwrote a text by mistake gets it back, on their own, within the days they set

goal G2: A team document that somebody deletes or rewrites by hand is whole again, with its review, before anybody has to ask

goal G3: Whoever deletes a draft on purpose does it in one step, as before

goal G4: Losing files never costs a team its versions or a person their membership
```

## Trace

```trace
lane business

step B1: Someone changes, deletes or overwrites a file in the blueprint folder
  next B2: it is a draft
  next B3: it is a team document
  next B4: a whole folder is gone
step B2: A deleted draft waits in the Trash, and an overwritten one has its earlier copy
  realizes G1
  realizes G3
step B3: A team document is put back round what was written, with its keys and its review
  realizes G1
  realizes G2
  next B5
step B4: kalka asks before it brings a folder back or lets a team go
  realizes G1
  realizes G4
step B5: The owner releases what was written, as the next version
  realizes G2
  realizes G4

lane code

step C1: See what is different from the last look at the folder, once a change has settled
  realizes B1
  ref gh:internal/core/copies.go#L422-L460
  next C2: the blueprint folder is there
  next C8: it is not there
step C2: Find a missing file elsewhere in the folder, by its id or its text
  realizes B1
  ref gh:internal/core/copies.go#L635-L719
  next C3
step C3: Keep the text that was there before the new one takes its place
  realizes B2
  ref gh:internal/copies/copies.go#L240-L273
  guards kalka.documents#text-is-kept
  ensures text-safe: the text from before is an earlier copy or in the Trash
  next C4: the document is a team's
  next C5: it is a draft that is gone
  next C9: the folder of a team is gone
step C4: Put the keys, the review log and a missing file back
  requires text-safe
  realizes B3
  ref gh:internal/core/mend.go#L48-L200
  guards kalka.documents#copies-decide-nothing
  guards kalka.teams#merge-keeps-entries
  next C7: the owner releases it
step C5: Move the last text to the Trash, and say so once for all of them
  realizes B2
  ref gh:internal/copies/copies.go#L440-L461
  guards kalka.documents#text-is-kept
  next C6
step C6: Remove what is past its time, counted in days this computer has seen
  realizes B2
  ref gh:internal/copies/copies.go#L635-L671
  guards kalka.documents#text-is-kept
step C7: Before a release, find every version of the document this computer knows
  realizes B5
  ref gh:internal/core/mend.go#L226-L329
  guards kalka.documents#version-once
step C8: Write nothing, and offer to try again, to restore or to choose another folder
  realizes B4
  ref gh:internal/core/trash.go#L533-L579
step C9: Name the team as before, and put nothing back until somebody chooses
  realizes B4
  ref gh:internal/core/copies.go#L504-L555
  guards kalka.teams#gone-team-is-named
```

## The key

```trace
lane business

step K1: A person whose key is gone is asked for it, and never becomes somebody else unnoticed
  realizes G4

lane code

step K2: Take the key's copy when the key is gone, and make no other key
  realizes K1
  ref gh:internal/identity/identity.go#L47-L74
```

## An agent rewrites a team document, and the review survives

```walkthrough
stop W1: Ewa's team has a plan with a review
  says The plan was released once, and Jan asked a question in it. His question
    and the version are in the review log, at the end of the file. The keys at
    its top say whose document it is.
  shows B1

stop W2: The agent writes a whole new file
  says Ewa asked an agent for a better text. It wrote the file from the first
    line to the last. The keys are gone, and so is Jan's question. kalka waits
    a moment, since an editor may still be saving.
  shows C1
  shows C2
  how A file is taken up when it did not change between two looks.

stop W3: The old text goes to a safe place first
  says Nothing takes the place of a text before that text has been kept. So
    Ewa can always go back to what she had this morning.
  shows C3
  shows kalka.documents#text-is-kept
  without C3

stop W4: The review comes back round the new text
  says kalka knows from its copy which document this file was. It puts the
    keys and the review log back and leaves the agent's words alone. For the
    team nothing has happened yet: the new text is an edit that is not
    released.
  shows C4
  shows kalka.teams#merge-keeps-entries
  how `wrap` keeps a key that the new text still has. The entries are merged
    as with a teammate's copy.

stop W5: Ewa releases it as version 2
  says Without the review log, kalka would have called this version 1 again.
    Jan's computer has another version 1, and the two would have been in
    dispute. So kalka looks up every version it knows before it signs.
  shows C7
  shows kalka.documents#version-once
```

## Cases

- An editor saves by writing a new file and renaming it: the file is missing for a moment only, so nothing is said.
- A file is renamed or moved to a subfolder: its copies move with it.
- A team document is moved out of its team's folder: it is put back in the team, and the moved file stays as a draft.
- Fifty files change within a second: each is looked at once it has settled, and there is one notice at most.
- A code fence that is never closed takes the review log into the text: kalka leaves the file alone until the fence is closed.
- The clock is set forward by a year: the days are counted in what this computer has seen, so nothing is removed early.
- The copies cannot be written, as when the disk is full: kalka says so and works on.
- Copies are switched off: a teammate brings a team document back, and kalka says that it is missing until then.
- A teammate's copy arrives before kalka has put a deleted file back: the file is put back first and then merged, so the unreleased edits stay.
- A document deleted for the team is restored: it is a new document, since no release above a deletion counts.

## Out of scope

- Copies are no versions. No state is computed from them, nothing links to them, and they never go to a teammate.
- The copies are on the same disk. Whoever loses the disk needs a backup.
- A project folder has no copies. Git does that.
