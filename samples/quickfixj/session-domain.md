---
kalka_kind: domain
kalka_domain: session
---

# A FIX session

Banks, brokers and exchanges send each other orders and trades with FIX. Two sides agree on one session. It lives longer than a connection: when the connection is lost, both sides connect again and go on where they stopped. Numbers make that possible.

```glossary
term session: What two sides agree on: who they are, and which number each of them is at
  form sessions
term connection: One network connection of a session; a session has many, one after the other
  form connections
term number: The place of a message in the order of its sender; the first one is 1
  form numbers
term next number: The number that we expect on the next message of the other side
  see number
term logon: The first message of each side on a connection
  form logons
term reset: Both sides start again at number 1
  form resets
term application: The program that uses the session to send and receive orders
term store: Where a side keeps its numbers and the messages it has sent
```

```invariants
invariant S1: The application gets the messages of the other side in the order of their numbers, each one once
  why an order that comes twice is bought twice
invariant S2: Two different messages never have the same number, until a reset
invariant S3: A message is in the store before it is sent
  why the other side may ask for it again
```
