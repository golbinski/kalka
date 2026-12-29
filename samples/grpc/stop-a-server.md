---
kalka_id: be4f5c36-0a4f-4dee-9905-268549e9f766
kalka_kind: blueprint
kalka_parent: 0f985dfe-b6d6-42cf-8a65-006b0e500ba4
repo: grpc/grpc
base_sha: c560bbe5a9dfd2fcc83d5666cebfd86b1dd9bdab
---

# Stop a server

An application that is replaced by a new version wants to end, but not in the middle of its work. It stops the server and says how long the running calls may take.

```goals
goal O1: No new call is taken
  realizes parent#G2
goal O2: Running calls get the grace period to end by themselves
  realizes parent#G2
goal O3: The server is gone when the grace period is over, whatever the calls do
  realizes parent#G2
goal O4: The application hears when the stop is done
  realizes parent#G3
```

```trace
lane operation

step Q1: Take no new work
  realizes O1
  next Q2
step Q2: Tell the clients, and let running calls end
  realizes O2
  next Q4: all have ended
  next Q3: the grace period is over
step Q3: End the calls that are still running
  realizes O3
  next Q4
step Q4: Say that the server has stopped
  realizes O4

lane code

step X1: Give every open request an event without a call, and end the waiting calls
  realizes Q1
  ref gh:src/core/server/server.cc#L1998-L2002
  guards call.server#R1
  next X2
step X2: Note that the server is stopping
  realizes Q1
  ref gh:src/core/server/server.h#L798-L803
  next X3
step X3: Close the listeners
  realizes Q1
  ref gh:src/core/server/server.cc#L2018-L2029
  next X4
step X4: Say goodbye on every connection
  realizes Q2
  ref gh:src/core/server/server.cc#L2006-L2015
  guards call#S3
  next X5: the last call on it has ended
  next X6: the grace period is over
step X5: Take a closed connection off the list
  realizes Q2
  ref gh:src/core/server/server.cc#L1306-L1320
  next X7
step X6: Close every connection that is left, with its calls
  realizes Q3
  ref gh:src/core/server/server.cc#L2031-L2046
  why The waiting is done by the application or its language. In C++ that is Server::Shutdown with a deadline, in Python stop(grace).
  guards call#S1
  next X5
step X7: Look whether something is still open, and give late requests their event
  realizes Q4
  ref gh:src/core/server/server.cc#L1860-L1887
  guards call.server#R1
  next X8: nothing is
  next X9: something is
step X8: Report the end of the stop
  realizes Q4
  ref gh:src/core/server/server.cc#L1888-L1894
  guards call.server#R2
step X9: Wait for the next connection or listener that closes
  realizes Q4
  ref gh:src/core/server/server.cc#L1870-L1887
  back X7: one has closed
```

## How a server stops without dropping anyone

```walkthrough
stop W1: A new version is ready
  says Our shop runs on five servers. We want to replace the first one.
    Two customers are downloading their invoices from it at the moment.
  shows Q1

stop W2: No new work
  says The server stops listening. Requests that wait for a call get the
    news that there will be none, so the threads behind them can go home.
  shows X1
  how Each request has a tag, and the tag comes back with success = 0.

stop W3: The door closes, the guests stay
  says Then the server says goodbye on each connection. That means "send me
    nothing new", and not "I am gone".
  shows X4
  how In HTTP/2 this is a GOAWAY without an error. What each side does
    with it is told in "Say goodbye on a connection".

stop W4: Without the goodbye
  says The clients would not know. They would keep sending new calls to a
    server that wants to leave, and it could never be finished.
  shows X9
  without X4

stop W5: One download is done
  says The first customer has the invoice. No other call runs on that
    connection, so it closes.
  shows X5

stop W6: The other one takes too long
  says We gave the server 30 seconds. They are over, and the second
    download is still running. Now it is ended, and the customer sees an
    error. That is what a grace period means.
  shows X6

stop W7: Nobody is left
  says No connection, no listener. Only now the application is told. It can
    throw the server away, and the new version can start.
  shows X8
```
