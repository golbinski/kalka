---
kalka_id: ed6731e5-c521-494c-93a2-4e64f5545a8c
kalka_kind: blueprint
kalka_parent: e864b190-57fc-4d89-adc0-72ecb84a5e4e
repo: grpc/grpc
base_sha: c560bbe5a9dfd2fcc83d5666cebfd86b1dd9bdab
---

# Say goodbye on a connection

A server that wants to leave cannot just close its connections: calls run on them. So it says goodbye first. From then on, both sides let the connection run empty, and close it after its last call.

```goals
goal F1: The client sends its next calls somewhere else
  realizes parent#G3
goal F2: Calls that run on the connection go on until they end
  realizes parent#G3
goal F3: A call that the server did not see any more is tried again
  realizes parent#G2
```

## What the server does

```trace
lane both sides

step J1: Say that no new calls are taken
  realizes F1
  next J2
step J2: Agree on the last call
  realizes F3
  next J3
step J3: Let the running calls end
  realizes F2
  next J4
step J4: Close the connection

lane server code

step L1: Send a goodbye that names no last call yet, and a ping
  realizes J1
  ref gh:src/core/ext/transport/chttp2/transport/chttp2_transport.cc#L2104-L2123
  why Calls that the client has sent just now are still on their way. A last call named now would leave them out.
  next L2
step L2: The ping comes back, so send the goodbye with the last call
  realizes J2
  ref gh:src/core/ext/transport/chttp2/transport/chttp2_transport.cc#L2125-L2158
  why The client has read the first goodbye before it answered the ping. After that it sent no new call.
  next L3: calls are running
  next L4: there are none
step L3: Let them run, and look after each one whether it was the last
  realizes J3
  ref gh:src/core/ext/transport/chttp2/transport/chttp2_transport.cc#L2455-L2469
  guards call#S3
  next L4: it was the last
step L4: Close the connection
  realizes J4
  ref gh:src/core/ext/transport/chttp2/transport/chttp2_transport.cc#L841
```

## What the client does

A client keeps its open connections on a list. After a goodbye the list lets go, so somebody else must hold the connection for the calls that run on it.

gRPC has two HTTP/2 codes: the one of today, and a new one that is off until `GRPC_EXPERIMENTS=ph2_client` turns it on. They differ in one step.

```trace
lane client code

step M1: Send a call to a connection from the list
  ref gh:src/core/client_channel/client_channel_filter.cc#L2450-L2546
  next M2: the code of today
  next M3: the new code
step M2: The call takes hold of the connection
  ref gh:src/core/client_channel/subchannel.cc#L331-L335
  ensures held: the calls that run on a connection hold it
  next M4
step M3: The call is handed over to the connection
  ref gh:src/core/client_channel/subchannel.cc#L762-L764
  next M4
step M4: A goodbye comes; end the calls that the server did not see
  ref gh:src/core/ext/transport/chttp2/transport/chttp2_transport.cc#L1361-L1376
  why They are marked as not seen, so they can be tried again
  realizes F3
  next M5
step M5: Take the connection off the list
  ref gh:src/core/client_channel/subchannel.cc#L852-L908
  realizes F1
  guards call.channel#R1
  next M6
step M6: The other calls run on
  realizes F2
  requires held
  guards call#S3
  next M7
step M7: The last call has ended
  ref gh:src/core/client_channel/subchannel.cc#L391-L409
  next M8
step M8: Nobody holds the connection: close it
  ref gh:src/core/ext/transport/chttp2/transport/chttp2_transport.cc#L835-L839
```

M4 is what the code of today does. The new code does not mark the calls that the server did not see.

With the new code, nobody holds the connection after M5. It is closed at once, and all its calls end with the status UNAVAILABLE and the text "Orphaned". The plan "Hold the connection while a call runs" adds the missing step.
