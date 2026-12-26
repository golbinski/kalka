# What if

`kalka check` compares what a plan says with itself. It cannot notice what the author forgot: a notice that bounces, a step that runs twice, a job that stops halfway.

`kalka what-if <file>` lists four fixed questions to ask of the steps of a trace, with what the plan already says about each step. A person or an agent answers them. The list is no check: it finds no problems, has no rules and no severities, and `kalka check` prints the same with or without it. How to go through it, and where an answer is written, is in [Writing blueprints](writing-blueprints.md#ask-what-if).

## 1. The questions

| Name | The question |
|---|---|
| `missing` | What if it does not happen when it should? |
| `unwanted` | What if it happens when it should not, or a second time? |
| `mistimed` | What if it happens too early, too late or in another order? |
| `halfway` | What if it stops halfway? |

`halfway` is asked only of a step with two effects or more, counting its `ensures`, `ends` and `changes` lines. The other three are asked of every step that is asked about.

The four are adapted from STPA (Nancy Leveson and John Thomas, *STPA Handbook*, 2018), which lists four ways an action can be unsafe. Its fourth is about an action that lasts too long or stops too soon; here it is one that stops halfway.

## 2. Which steps are asked about

In a trace without errors, a step is asked about when all of these hold:

1. It is live: not `change removed`.
2. No live step `realizes` it. Where a lower step does, the question belongs there.
3. If any step of the block has a `change`, this one is `change new` or `change modified`.

The other live steps are named at the end with the reason. Removed steps are not. `--step <id>` asks about one step whatever these say.

## 3. What is said about a step

Everything comes from the block and from the documents the plan rests on. *Later* and *earlier* mean that a route along `next` and `back` leads there, in the same lane. Only live steps are named, in the order of the block. A loop can make a step later than itself.

| The step has | What is said |
|---|---|
| `requires` | the text of the condition, and the earlier steps that `ensures` it. With none: that the lane assumes it ([trace.md](trace.md), section 3) or, when it does not, that no earlier step ensures it |
| `ensures` | the text of the condition, and the later steps that `requires` it, or that none does |
| `ends` | the same, but only the later steps that a route reaches before a step `ensures` the condition again |
| `changes` | the term, and the invariants that mention it and are not in `guards`: those *unguarded-change* reports ([trace.md](trace.md), 5.5) |
| `guards` | what the invariant says |
| a goal it serves | each goal that the step, or a step reached by following `realizes` upwards, names, with its text and that step |

Where a domain version or a plan above is not here, the list says so, says that the invariants for `changes` were not looked for, and prints the rest.

## 4. The command

```
kalka what-if <file> [--step <id>] [--domain <path>] [--json]
```

It reads files as `kalka context` does: no running kalka, no setup, and it writes nothing. It prints Markdown, the same on every run and every machine. A block with errors is named and skipped. The exit code is 0 whenever the file could be read; a `--step` that no trace has is an error.

`--json` has the same content: `questions` once, and per trace its `steps`, each with the names of the questions to `ask` and the facts above as fields, and `left_out` with a reason, `realized-below` or `unchanged`.

In the app, *More*, *What if* in the document view shows the same text, for a document that has a trace.
