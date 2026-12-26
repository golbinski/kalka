# Release and approve a plan

At the end your team has a new version of the plan, and everyone sees that it is approved. You own `hold-notice.md`, and a teammate has [commented on it](review.md).

## 1. Change the plan

Edit the file in the team's folder with any editor. Your teammate asked what happens when the email comes back, so add a line below step C2:

```text
  why the desk handles an email that comes back, not this step
```

Your teammates do not see this yet. kalka shows *Edits not released yet*.

## 2. Release it

Choose *Release v2…*. You can add a note, and name the comments this version answers. Teammates get the new version, and those comments are marked *incorporated in v2*.

Comments stay with the text they were written on. One on a section you changed says *on v1*.

## 3. Approve it

When the plan is ready to be built, choose *Approve v2…*. The dialog first shows what is still open, such as a goal nothing realizes. It is there to help you decide, and stops nothing.

Everyone now sees *Version 2 approved*. If you change the plan later, it says *changed since version 2 was approved*, until you approve again.

Only the owner approves. To let someone else decide, make them the owner: *More*, *Change owner…*.

## 4. Build it

The plan stays where it is while the work goes on. Whoever builds it, a person or an agent, records what turned out different as a *deviation*.

## The same with commands

```sh
kalka release ~/blueprints/lending/hold-notice.md -m "Say who handles an email that comes back"
kalka approve ~/blueprints/lending/hold-notice.md
```

Did a text go missing on the way? [Get it back](keep-safe.md).

Next: [use Jira](../jira.md).
