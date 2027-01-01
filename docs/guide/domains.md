# Share terms and invariants

At the end, two plans use one definition of a word and one rule, both from a document of their own.

## 1. Find what plans share

One plan says *member*, another says *borrower*. Each explains the word, and both rely on the same rule: nobody gets two emails a day about one loan. When the rule changes, somebody has to find every plan.

## 2. Move it to a domain document

A **domain document** holds the words and rules that several plans share. Create `docs/plans/library.md`:

````markdown
---
kalka_kind: domain
kalka_domain: library
---
# The library

```glossary
term member: A person with a valid library card
  form members
  alias borrower

term loan: One copy given to one member until a due date
  form loans
```

```invariants
invariant L1: A member gets at most one email a day about the same loan
  why members who get many emails read none
```
````

`alias` is a word people also use, and plans should not.

## 3. Name it in a plan

Say `kalka_parent: library` at the top of each plan that uses it. This is `docs/plans/reminders.md`:

````markdown
---
kalka_parent: library
---
# Remind members before a loan ends

A borrower gets an email the day before.

```trace
lane business

step B1: A loan ends tomorrow
  next B2
step B2: The member gets an email
  changes loan
```
````

```console
$ kalka check docs/plans
docs/plans/reminders.md:6:3: warning: alias-used (MODEL16): "borrower" is an alias in the library glossary; write "member"
docs/plans/reminders.md:13: divergence: step B2: unguarded-change loan: add guards library#L1?
  library#L1: A member gets at most one email a day about the same loan
2 files checked: 1 warning, 1 divergence
```

kalka now knows the shared words and the rule. It asks whether B2, which changes something about a loan, keeps the rule.

## 4. Answer it

Use the agreed word, and say that the step keeps the rule:

```diff
-A borrower gets an email the day before.
+A member gets an email the day before.
```

```diff
   changes loan
+  guards library#L1
```

```console
$ kalka check docs/plans
2 files checked: no problems
```

In the app, *member* and *loan* are now links in every plan, with their definition.

## 5. Change a shared rule

In a repository, a change to the domain document is a pull request like any other. Ask first which plans it touches:

```sh
kalka check docs/plans --base main
```

## 6. See who guards a rule

A shared rule is often kept by several plans together. Before you change or delete a step with `guards`, look who else guards its rule, since other plans may rely on it:

```console
$ kalka invariants docs/plans/library.md --domain docs/plans
L1  A member gets at most one email a day about the same loan
    guarded by:
      reminders.md
        B2  The member gets an email
```

In the app, the rule on the domain's page lists the same steps, and each opens its trace.

When a plan brought or changed the rule in a `for` block, both also name that plan, and when it was implemented. That is where to read why the rule is there.

Once a plan is marked as implemented (step 7), its steps stand apart. With a built plan `late-fees.md` it would say:

```text
L1  A member gets at most one email a day about the same loan
    guarded by:
      reminders.md
        B2  The member gets an email
    guarded when built by:
      late-fees.md
        A3  Send one email for all books that are late
```

*guarded by* lists the steps of plans that are neither implemented nor archived. *guarded when built by* lists those of implemented plans, and says what was true when the plan was built: kalka does not know whether the code still does it. kalka reads what the plans say, and does not notice when a step goes away.

**A rule that is about to change.** When an open plan changes the rule in a `for` block, the rule says so, with the planned text:

```text
L1  A member gets at most one email a day about the same loan
    would be changed by:
      weekly-mail.md
        A member gets at most one email a week about the same loan
```

That is no mistake: several people plan at once. If your plan guards the rule, read the new text and ask whether your step still keeps it. But when two open plans give one rule different texts, only one can hold. Then `kalka check` warns in both, and names the other. Agree on one text, or archive one of the plans. In a team, the domain's owner also sees the other text in *Decide…*.

## 7. Keep it true

The domain is the design of your system: what holds, whichever plan brought it. A plan is over when it is built. So a domain also says, in prose, what cannot be a rule: what this part is for, how it fits with the others, what you decided against.

When a plan is built, mark it, and look whether the domain's text is still true:

```diff
 ---
 kalka_parent: library
+kalka_implemented: 2026-03-02T09:00:00Z
 ---
```

In a team, `kalka implemented <file>` writes that line. The plan then stands apart, under *Implemented*, and keeps its text: it tells why the system is as it is. An agent can draft the change to the domain; its owner decides.

**A rule that is not built yet.** In a repository a rule goes into the domain in the commit that builds it, and stands in the plan's `for` block until then. So what the domain says is built. In a team the domain's owner adopts the rules of an approved plan before the code exists. Until the plan is marked as implemented, such a rule says *pending implementation*, and a changed one also says what holds until then.

**A rule added by hand.** While adopting a plan, its owner may add a rule that the plan only has as a goal. The release dialog asks which plan it belongs to. You can leave that empty, and say it later: *Link to a plan…* on the rule, or `kalka link`.

Do not put a trace into a domain. It follows the code, and is soon out of date. Plans are the place for it.

## 8. Bigger domains

Domains can have domains above them, `library.reservations` below `library`, and a plan can suggest a change to one: see [Domain documents](../writing-blueprints.md#domain-documents). In a team, domain documents also have versions ([Documents](../documents.md)).

Next: [create a team](team.md).
