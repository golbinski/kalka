---
kalka_kind: blueprint
kalka_parent: rewind
repo: openai/codex
base_sha: fbcfc5c19f3a8a77f6c282f4ef7a792c1849fc16
---

# Rewind the files with the conversation

Codex can go back to an earlier prompt. The conversation is then as it was, and the files are not. This plan puts both back, for [openai/codex#11626](https://github.com/openai/codex/issues/11626).

It builds on `thread/revert`, which Codex has today. That request already shuts the conversation down, writes the earlier history to a new file, and switches to it in one step. The old file stays. So the files can be put back at the one moment when nothing of the conversation runs, and the switch decides whether the rewind has happened.

```goals
goal G1: The files and the conversation are both as they were before the chosen prompt
goal G2: The user sees before a rewind which files it changes, and which it leaves alone
```

## Record what Codex writes

Without a record there is nothing to put back. Today Codex keeps this only in memory, and only until the turn ends. The community has already worked on this part: a [design](https://github.com/openai/codex/issues/11626) and a [branch](https://github.com/openai/codex/issues/44852) keep such records outside git.

```trace
lane code

step W1: A turn begins, and with it a list of the files it changes
  ref gh:codex-rs/core/src/session/turn.rs#L605-L610
  next W2
step W2: A patch is applied: Codex has the content before and after
  ref gh:codex-rs/core/src/tools/events.rs#L612-L624
  next W3: the patch is known exactly
  next W4: it is not
step W3: Save both contents in Codex's own folder, under the turn
  change new
  why Not in the user's git repository. An earlier undo changed what the user had staged (openai/codex#8214).
  ensures saved: the turn has a record of each change, or says that it misses some
  next W5
step W4: Note in the record that this file is missing
  change new
  why A record that is silent about a gap would promise too much
  ensures saved
  next W5
step W5: The turn ends
  requires saved
```

Commands can change files too. The record of a turn that ran commands says so, and the preview shows it. To record those changes as well is a later step, and it does not change the order below.

## Rewind

```trace
lane code

step B1: The user chooses an earlier prompt
  ref gh:codex-rs/tui/src/app_backtrack.rs#L555-L561
  next B2
step B2: Show what will happen to each file, and ask
  change new
  realizes G2
  next B3
step B3: Shut the conversation down, with the commands that still run
  ref gh:codex-rs/app-server/src/request_processors/thread_processor.rs#L2522-L2534
  ensures quiet: nothing of this conversation writes files any more
  next B4
step B4: Compare each file with what Codex wrote last, and leave out those that differ
  change new
  why B2 compared them too, but the user may have needed a minute to answer
  requires quiet
  ensures ours: each file on the list still is as Codex left it
  guards rewind#R1
  next B5
step B5: Save a note of this rewind: the files, their content now, and the history in use
  change new
  why If Codex stops after this, the note says what was under way
  ensures noted: the note says how to take the rewind back
  guards rewind#R3
  guards rewind#R4
  next B6
step B6: Put the files back
  change new
  requires quiet
  requires ours
  requires noted
  next B7
step B7: Write the earlier history to a new file, with a line for the model about each file that was left out
  ref gh:codex-rs/thread-store/src/local/revert_thread.rs#L125-L137
  change modified
  why The earlier history says how such a file looked then. The model has to know that it looks different now.
  next B8: it is written
  next B10: it failed
step B8: Switch to the new history
  ref gh:codex-rs/thread-store/src/local/revert_thread.rs#L139-L157
  next B9: it worked
  next B10: it failed
step B9: The rewind has happened
  ensures same: history and files tell the same story
  next B11
step B10: Put the files back as the note says
  change new
  why The history did not change, so the files must not either
  requires noted
  ensures same
  next B11
step B11: Load the conversation again
  ref gh:codex-rs/app-server/src/request_processors/thread_processor.rs#L2661-L2670
  requires same
  guards rewind#R2
  realizes G1
```

To undo a rewind is the same again: the note has the content of the files, and the old history is still there.

## Codex stops in the middle

```trace
lane code

step C1: Codex starts, and finds the note of a rewind
  change new
  ensures found: the note says how to take the rewind back
  next C2: the history in the note is still in use
  next C3: another one is
step C2: Take it back: put back the files that are as they were before the rewind, or as the rewind left them
  change new
  why Any other content is the user's, written since then
  requires found
  ensures agree: history and files tell the same story, or the model is told where they differ
  guards rewind#R1
  guards rewind#R3
  next C4
step C3: The rewind had happened: keep the note only for undo
  change new
  ensures agree
  next C4
step C4: Load the conversation
  requires agree
  guards rewind#R2
```
