# Publish and review a plan

At the end your teammate has read your plan and commented on it, right beside the text. The plan is `hold-notice.md` from [Your first plan](../start/first-plan.md).

## 1. Put the plan into your folder

Copy `hold-notice.md` into `personal/` in your blueprint folder. *Personal* is only on your computer: nobody else sees what is in it.

## 2. Publish it

Open the plan in kalka and choose *Publish to team…*. kalka moves the file from *Personal* to the team's folder, and makes you its owner. Every teammate gets a copy.

If the plan has errors, kalka shows them first and asks whether to publish anyway.

## 3. Your teammate comments

They find the plan under *Needs you*, which is what kalka starts with. A comment can go on a section, a goal, a step or a few selected words. Take step C2: "What if the email comes back?"

There are two kinds:

- a **comment** is a question or a remark;
- a **deviation** says that the code turned out different from the plan.

Comments are kept in the plan's file, signed, at the end under `## Review log`. Do not edit them there.

## 4. Read what came back

The plan is now under *Needs you* for you, and has a dot in the tree at the left, with the comments beside the text. You can answer each one. Only you, the owner, can change the plan itself; how you do that is the next page.

## The same with commands

```sh
# You
kalka publish ~/blueprints/personal/hold-notice.md --team lending

# Your teammate
kalka waiting                                # what needs them
kalka comment ~/blueprints/lending/hold-notice.md --anchor tell-the-next-reader-that-a-copy-waits#C2 \
  -m "What if the email comes back?"
```

`--anchor` names the place: the heading in lower case with dashes, then `#` and the step.

Next: [release and approve](release.md).
