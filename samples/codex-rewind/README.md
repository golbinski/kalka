# Rewind in Codex

A plan for a feature that does not exist yet. [Codex](https://github.com/openai/codex) can go back to an earlier prompt, but the files stay as they are. To put them back too is among its most wanted features: [#11626](https://github.com/openai/codex/issues/11626).

The plan was written from the project's public code and the discussion there. The project's authors did not write or review it.

- `rewind-domain.md`: the words, and four rules a rewind has to keep
- `rewind-files-and-history.md`: what to record, the order of a rewind, and what happens when Codex stops in the middle

**Look at the order in the second trace.** The obvious order is another one: put the files back, then go back in the conversation. Written as a trace, kalka says about it:

```
step A2: unestablished quiet: not true on A1 → A2
step A6: unestablished same: not true on A1 → A2 → A3 → A6
```

The first line means: commands of the conversation may still run and write files while they are put back. The second: when going back in the conversation fails, the files are already changed.

In the plan the conversation is shut down first (B3), a note says how to take the rewind back (B5), and a failure does so (B10).
