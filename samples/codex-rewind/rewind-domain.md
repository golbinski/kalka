---
kalka_kind: domain
kalka_domain: rewind
---

# Going back in Codex

Codex works in turns: a prompt, then the work it leads to. A user goes back to an earlier prompt to try again.

```glossary
term turn: One prompt and the work Codex did for it
  form turns
term history: What the model knows of the conversation; it is saved in a file
  form histories
term rewind: Going back to an earlier prompt, with the history and the files
  form rewinds
term record: What Codex wrote to a file in a turn, with the content before and after
  form records
```

```invariants
invariant R1: A rewind never overwrites or deletes work that Codex did not write
invariant R2: The model's history and the files on disk tell the same story, or the model is told where they differ
invariant R3: A rewind that stops halfway is finished or taken back when Codex starts again
invariant R4: Every rewind can be undone
```
