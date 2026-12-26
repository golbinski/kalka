---
name: kalka-walkthrough
description: Explain how something works, stop by stop, as a walkthrough in a kalka plan. Use when the user asks for a walkthrough, or to be walked through a plan, a process or code, and the project has kalka documents or the user names kalka.
---

# Write a walkthrough

A walkthrough tells one way through a trace as a story. A person reads one stop at a time and builds up the picture. The trace stays the source: every stop shows steps of it, and each step leads to its code.

## 1. Have the trace first

Look for the plan that describes what the user asks about. If there is none, write it from the code first: goals, invariants and a trace, as in *Describing a system that exists* in the `kalka` skill. Put it beside the project's other plans; if there are none, ask where. A lane in the words of the business goes above the code. Give every code step its `ref`, also when you cannot tell the `repo`: without it the reader never sees the code. Run `kalka check <file>` before you go on. Never tell a story that no trace holds.

Then open every `ref` you will use. You explain what the code does, not what its names suggest.

Does a step say something else than its code? Correct that step, and tell the user which one and why. Add only the steps your story needs, and leave the rest of the plan as it is. Does an invariant hold only sometimes? If it is the plan's, correct it. If it is a domain's, leave it, and tell the user.

## 2. Write the block

It goes at the end of the plan, under a new heading of its own. That heading is the title of the story, so it says what the story is about.

````markdown
## How a member is reminded

```walkthrough
stop W1: Some members already have their email
  says The job may have stopped halfway and started again. A second
    email about the same loan would only annoy the member. So the job
    leaves out everybody it has reminded today.
  shows C2
  how The filter runs before the first email goes out.
```
````

| Line | Says |
|---|---|
| `stop W1: <text>` | one stop: what happens, in a few words |
| `says` | the story, in the words of the people who use the system |
| `shows X` | a step, goal or invariant the stop is about, own or named as in `guards`. Repeat it for more. A step above brings the code steps that realize it |
| `how` | one or two sentences beside the code: which line matters, and why. Code names belong here and nowhere else |
| `without X` | the story as if step X did nothing. kalka shows what then goes wrong |

## 3. Make it a good story

- **One idea in each stop.** About ten stops at most. For more, write a second walkthrough.
- **The problem before its solution.** First the message that gets lost, then the step that prevents it.
- **The normal case first.** Every "what if" is a walkthrough of its own, under its own heading, of two to four stops.
- **Short sentences and everyday words.** Two to four in `says`. Explain a word of the trade the first time, or do without it. One picture for one thing, kept through the whole story.
  - Not: "The worker marks the check down in one guarded update."
  - But: "Now the job counts as down. If another worker did this a moment ago, this one leaves it alone."
- **Say what it costs, and who pays,** where that is the reason for doing it this way.
- **Say only what the steps and the code say.** If the reason is not written anywhere, leave it out or ask.
- **Leave out what the story does not need.** `kalka check --verbose` names the steps you left out. Decide about each.

## 4. Check it

1. `kalka check --verbose <file>`. A `without` that finds nothing: the trace does not say what the step is for. Add that to the trace if it is true (`ensures` here and `requires` where it is needed, or `guards`). If nothing true can be added, take the `without` out. Never invent an invariant for it. What a `without` finds is shown at its stop in the app.
2. Read only the stop texts and `says`, from first to last. Somebody who never saw the code must be able to follow.
3. Compare every sentence with the code once more. Does one say that something cannot happen, or who wins? Then find the line that makes it so, and think the case through. kalka cannot tell whether the story is true.

Then answer in a few lines, and do not tell the story again: what it is about, how to open it (`kalka view <folder>`, the plan, *Walkthrough*), what you corrected in the plan, and what you left out or were not sure of.
