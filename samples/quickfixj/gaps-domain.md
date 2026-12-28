---
kalka_kind: domain
kalka_domain: session.gaps
kalka_parent: session
---

# Missing messages

A side that sees number 7 when it expects 5 knows that 5 and 6 are missing. It asks for them, and keeps 7 until they are there.

```glossary
term gap: The numbers between the next number and a message that came too early
  form gaps
term resend request: The message that asks the other side for the numbers of a gap
  form resend requests
term note: What a side remembers about its last resend request, so that it does not ask twice
  form notes
term waiting message: A message that came too early and is kept until the gap is closed
  form waiting messages
term gap fill: A message that says "go on at number N", instead of messages that need not be sent again
  form gap fills
```

```invariants
invariant R1: While there is a gap, the other side has been asked for it on this connection
  why nobody else notices that something is missing
invariant R2: A heartbeat, a logon or another message about the session itself is never sent again; a gap fill takes its place
  why sent again it would act twice, or act on a connection that is over
```
