---
kalka_id: 7392fd76-75b6-47a8-a188-d8627f25b569
kalka_kind: blueprint
kalka_parent: session.gaps
repo: quickfix-j/quickfixj
base_sha: d616d058a03e4708f9da7572f1c6f88b98faaf30
---

# A session survives a lost connection

What QuickFIX/J does so that no order is lost and none comes twice, however often the connection breaks. This is the plan above the others. It says what they are for.

```goals
goal G1: Every message reaches the application of the other side, also when the connection was lost in between
goal G2: The application never gets a message twice, or before one with a lower number
goal G3: A dead connection is noticed, and replaced
```

| Part | What happens there |
|---|---|
| Log on | Both sides say which number they are at. A gap shows here first. |
| Receive a message | Each number is compared with the next number. Early messages wait. |
| Answer a resend request | The other side sends again what is missing. |
| Notice a dead connection | Silence is measured, and the connection is closed. |
| Start clean at each logon | A change: what one connection leaves behind must not disturb the next. |
