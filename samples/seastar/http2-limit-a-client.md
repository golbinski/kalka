---
kalka_id: b7c95e08-41da-4f32-8c6b-e90d3a2f7164
kalka_kind: blueprint
kalka_parent: a4d7c613-2b98-4f05-9e7a-83c5d1f6b0e9
repo: scylladb/seastar
base_sha: 9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e
---

# Limit what a client can ask for

With HTTP/1.1, the line for ten replies was the limit. With HTTP/2, a client can open many requests at once, cancel them right away, or send headers that never end. In 2023, large sites were attacked by requests that were opened and cancelled at once ("rapid reset", CVE-2023-44487).

```goals
goal A1: A client that does not read its replies makes the server keep at most its windows
  realizes parent#G4
goal A2: A client that opens and cancels requests very fast is disconnected
  realizes parent#G4
goal A3: Headers that never end are refused before they fill the memory
  realizes parent#G4
```

```trace
lane idea

step I1: A client asks for something that costs memory or time
  next I2
step I2: The server compares it with a limit
  next I3: it is below
  next I4: it is above
step I3: The server does it
  realizes A1
step I4: The server refuses, or closes the connection
  realizes A2
  realizes A3

lane code

step G11: Tell the client the limits when the connection begins
  realizes I1
  change new
  next G12: it opens a request
  next G13: it sends more headers
  next G14: it cancels a request
  next G15: a reply has something to send
step G12: Count the requests whose handlers still run, also those cancelled
  realizes I2
  change new
  why A cancelled request costs until its handler ends, and counting only open ones was the hole of 2023
  guards parent#bounded-by-connection
  next G16: too many
  next G17: fine
step G13: Count the bytes of the headers before they are unpacked, and after
  realizes I2
  change new
  why A few bytes can unpack to many
  guards seastar.net.http#refused-when-too-large
  guards parent#bounded-by-connection
  next G16: too many
  next G17: fine
step G14: Count how many requests were cancelled lately
  realizes I2
  change new
  guards parent#bounded-by-connection
  next G16: too many
  next G17: fine
step G15: Take what is to be sent from the window of the client
  realizes I2
  change new
  guards seastar.net.http#few-replies-wait
  next G17: there is room
  next G18: there is none
step G16: Close the connection, and say why
  realizes I4
  change new
  guards seastar.net#closed-before-destroyed
step G17: Go on
  realizes I3
step G18: Stop asking the handler for more, until the client makes room
  realizes I3
  change new
  guards seastar.net.http#few-replies-wait
  next G17: it does
  next G16: it does not for a long time
```
