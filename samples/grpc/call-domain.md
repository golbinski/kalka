---
kalka_kind: domain
kalka_domain: call
---

# A gRPC call

A program calls a function that runs in another program, often on another machine. To the caller it should look like one call with one result, whatever happens to the network in between.

```glossary
term call: One function called by a client and run by a server
  form calls
term client: The side that makes the call
  form clients
term server: The side that runs the function
  form servers
term application: The program that uses gRPC, on either side
term status: How a call ended: fine, or with an error and a reason
term answer: What the server sends back for a call: headers, messages, and the status at the end
  form answers
term attempt: One try to get a call done; most calls need only one
  form attempts
term connection: One HTTP/2 connection between a client and a server; it carries many calls at the same time
  form connections
term goodbye: The message with which one side says that it will take no new calls on a connection; HTTP/2 names it GOAWAY
  form goodbyes
term channel: What a client uses to reach a service, whichever servers are behind it at the moment
  form channels
```

```invariants
invariant S1: Every call ends once for the application of the client, with one status
  why an application that never hears of its call waits forever
invariant S2: Once the application has seen something of an answer, the call is not tried again
  why a second answer could say something else
invariant S3: A connection that has said goodbye stays until the calls that run on it have ended
  why this is what lets a server stop without losing work
```
