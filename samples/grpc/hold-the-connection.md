---
kalka_id: e7682f2c-60d9-40bd-9fcf-8ffc45849790
kalka_kind: blueprint
kalka_parent: e864b190-57fc-4d89-adc0-72ecb84a5e4e
repo: grpc/grpc
base_sha: c560bbe5a9dfd2fcc83d5666cebfd86b1dd9bdab
---

# Hold the connection while a call runs

A server stops with a grace period of 5 seconds, and the running calls are gone after 5 milliseconds: [grpc/grpc#44193](https://github.com/grpc/grpc/issues/44193). The issue looks for the reason in the new server. On the map, the new server does what the old one does. It is the new client that ends the calls, when the goodbye comes.

That the new client does this was reported before, in [grpc/grpc#44136](https://github.com/grpc/grpc/pull/44136). The change there let the client report the goodbye only after the last call. It was not taken: until then, the client would keep sending new calls to a connection that is closing. Here the list lets go at once, and only the running call holds on.

```goals
goal A1: A goodbye does not end the calls that run on the connection
  realizes parent#G3
goal A2: The connection is closed after its last call
  realizes parent#G3
```

```trace
lane idea

step I1: A running call holds its connection
  realizes A1
  next I2
step I2: The list lets go of the connection, the call does not
  next I3
step I3: The last call lets go, and the connection closes
  realizes A2

lane code

step Z1: Take hold of the connection for the new call
  realizes I1
  change new
  ref gh:src/core/client_channel/subchannel.cc#L762
  ensures held: the calls that run on a connection hold it
  next Z2
step Z2: Hand the call over to the connection
  realizes I1
  ref gh:src/core/client_channel/subchannel.cc#L763
  next Z3
step Z3: A goodbye comes: take the connection off the list
  realizes I2
  ref gh:src/core/client_channel/subchannel.cc#L852-L908
  guards call.channel#R1
  next Z4
step Z4: The call runs on, and ends with its own status
  realizes I2
  ref gh:src/core/ext/transport/chttp2/transport/http2_client_transport.cc#L484-L490
  requires held
  guards call#S3
  next Z5
step Z5: The call has ended: let go of the connection
  realizes I3
  change new
  why Before this, the connection would never close, or close too early
  next Z6
step Z6: Nobody holds the connection: close it
  realizes I3
  ref gh:src/core/ext/transport/chttp2/transport/http2_client_transport.cc#L223-L233
```

## Who ended the download?

```walkthrough
stop W1: A download is running
  says A customer downloads a film. The server is about to be replaced, and
    has given its running calls five seconds.
  shows Z2

stop W2: The server says goodbye
  says "No new calls, please." It goes on sending the film. The server does
    everything right.
  shows call#S3

stop W3: The client tidies up
  says The client takes the connection off its list, so that no new call
    goes there. That is right, too.
  shows Z3

stop W4: But who holds the connection now?
  says Without the new step, only the list did. The connection is thrown
    away, and the download with it. The customer sees "Orphaned".
  shows Z4
  without Z1
  how The last reference is gone, so Orphan() runs on the transport, and
    closes all its streams.

stop W5: The server looks guilty
  says It sees a connection that was closed after a few milliseconds, and
    no call is left. So it stops at once. From outside, it seems to have
    forgotten the five seconds.
  shows I2

stop W6: With the new step
  says The download holds the connection itself. The list can let go, and
    the film is sent to the end.
  shows Z1

stop W7: The last one turns off the light
  says When the download is done, it lets go. Nobody else holds the
    connection, so it closes.
  shows Z5
```

## Cases

- **The application closes the channel:** the list lets go in the same way. A running call should then go on, too. This was not tried.
- **The server closes old connections from time to time:** it says goodbye first, so this is the same case, without anybody stopping a server. Tried: the running call ended well on the old connection, and the next call got a new one.
- **A call that the server did not see any more:** the code of today marks it, so that it is tried again. The new code does not do that yet. It needs a plan of its own.
