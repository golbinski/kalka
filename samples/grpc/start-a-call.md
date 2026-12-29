---
kalka_id: 1718aaa2-8848-4185-be85-cbcdda15c920
kalka_kind: blueprint
kalka_parent: e864b190-57fc-4d89-adc0-72ecb84a5e4e
repo: grpc/grpc
base_sha: c560bbe5a9dfd2fcc83d5666cebfd86b1dd9bdab
---

# Start a call

The application gives a name and a function. The server behind the name is chosen for each call, as late as possible.

```goals
goal C1: A call goes to a server that is reachable now
  realizes parent#G1
goal C2: A call waits for a connection that is being made, and fails when connecting has failed
  realizes parent#G1
goal C3: An application can say that a call shall wait even then
  realizes parent#G1
```

```trace
lane client

step P1: Find out which servers there are, and what the call wants
  realizes C3
  next P2
step P2: Choose one of them for this call
  realizes C1
  next P3: there is one
  next P4: there is none yet
step P3: Send the call
step P4: Wait, or end the call when connecting has failed
  realizes C2
  back P2: something has changed

lane code

step S1: Look at what the resolver has found
  realizes P1
  ref gh:src/core/client_channel/client_channel_filter.cc#L1904-L1931
  next S3: there is a result
  next S2: not yet
  next S8: it failed
step S2: Wait with the other calls for the resolver
  realizes P4
  ref gh:src/core/client_channel/client_channel_filter.cc#L1813-L1826
  back S1: a result has come
step S3: Take over the settings of the service for this call
  realizes P1
  ref gh:src/core/client_channel/client_channel_filter.cc#L1828-L1870
  why A service can say how long its calls may take, and whether they shall wait
  next S4
step S4: Ask the picker for a server
  realizes P2
  ref gh:src/core/client_channel/client_channel_filter.cc#L2450-L2546
  next S5: it has one
  next S6: it has none yet
  next S8: connecting has failed
step S5: Create the call on a connection to that server
  realizes P2
  ref gh:src/core/client_channel/subchannel.cc#L1526-L1553
  guards call.channel#R1
  next S7: it is there
  next S6: it has just gone
step S6: Wait with the other calls for the next picker
  realizes P4
  ref gh:src/core/client_channel/client_channel_filter.cc#L2375-L2387
  back S4: there is a new picker
step S7: Send what the application has given so far
  realizes P3
  ref gh:src/core/client_channel/client_channel_filter.cc#L2762-L2771
step S8: End the call, unless it shall wait for a connection
  realizes P4
  ref gh:src/core/client_channel/client_channel_filter.cc#L2722-L2731
  guards call#S1
```

## How a call finds its way

```walkthrough
stop W1: A call to a name
  says Our program wants to know the price of a book. It calls the service
    "books". It does not know which machine will answer.
  shows P1

stop W2: Nobody knows the address yet
  says It is the first call, so the resolver is still at work. The call
    waits. That is no error, only a beginning.
  shows S2
  how All calls that wait here are tried again when the resolver has a
    result, in ReprocessQueuedResolverCalls.

stop W3: Three machines are behind the name
  says Now the picker is asked. It chooses one of the three for this call.
    The next call may get another one.
  shows S4
  how The picker is a small object that never changes. When a connection
    comes or goes, the channel gets a new picker.

stop W4: The machine goes away at that moment
  says The picker chose a machine whose connection was lost a moment ago.
    The picker could not know yet.
  shows S5
  how CreateCall returns nothing in that case, and this is not an error.

stop W5: So the call waits once more
  says A new picker is on its way, and it will know. The application
    notices none of this.
  shows S6

stop W6: What if all three are down
  says Then the picker says so, and our call ends with the reason. An
    application that would rather wait sets "wait for ready" on the call.
  shows S8
  how A picker that is still connecting makes the call wait. Only one that
    has failed ends it.

stop W7: The call is on its way
  says From here on it belongs to one connection. What happens when that
    connection breaks is told in "Try a call again".
  shows S7
```
