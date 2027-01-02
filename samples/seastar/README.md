# Seastar

A sample about a large real project, [Seastar](https://github.com/scylladb/seastar), a C++ framework for fast servers with about 100,000 lines. ScyllaDB and Redpanda are built on it. The sample was written from the project's public code and documentation. The project's authors did not write or review it.

It shows two things: how the promises of a large system fit into a tree of domains, and how plans for new features rest on that tree.

## Start with a story

[How a shard falls asleep](https://golbinski.github.io/kalka/github/?repo=golbinski/kalka&path=samples/seastar#/walkthrough/sleep-when-idle.md/1) is a walkthrough in nine stops. You need to know nothing about Seastar, and the code is one click away at every stop. On your machine: `kalka open samples/seastar`, *Sleep when there is nothing to do*, *Walkthrough*.

Try this: the last stop of *What if a message comes just then?* takes step C6 away, and kalka finds what goes wrong. Write `without C7` there instead, and see what it finds then.

## The domains: what Seastar promises

| Domain | What it is about |
|---|---|
| `seastar` | the words and the three rules that hold everywhere |
| `seastar.tasks` | futures and coroutines |
| `seastar.scheduling` | sharing the processor |
| `seastar.shards` | threads that work together by messages |
| `seastar.memory` | who allocates and who frees |
| `seastar.sync` | waiting, waking up, aborting |
| `seastar.disk` | the disk and its budget |
| `seastar.net` | connections, with `seastar.net.rpc` and `seastar.net.http` below it |
| `seastar.lifecycle` | starting and stopping |

There are 69 rules. They were taken from the documentation of 31 December 2026 and then looked up in the code. A few are promises that only the documentation makes. Every domain says at its end where each rule was found.

## The plans: how it works today

- `run-on-another-shard.md`, `sleep-when-idle.md`, `read-from-disk.md`: how the threads work together. They point at older code, of the commit they name.
- `answer-requests.md`: how the HTTP server answers the requests of a connection. kalka has a question about this one, and it is a real one, see below.

## The plans: what people ask for

These are open requests of the project. The plans are ours, not the project's.

| Plan | Request | What it shows |
|---|---|---|
| `abort-a-wait.md`, with two plans below it | [#3012](https://github.com/scylladb/seastar/issues/3012) | two designs for the same goals, side by side; neither reaches all of them |
| `move-a-connection.md` | [#1019](https://github.com/scylladb/seastar/issues/1019) | one plan that has to keep rules of four domains, and changes one |
| `spread-connections.md` | [#3514](https://github.com/scylladb/seastar/issues/3514) | a rule that decides between solutions, and a goal that only a measurement can prove |
| `http2.md`, with five plans below it | [#734](https://github.com/scylladb/seastar/issues/734) | a large feature in parts, with the rules that all parts share |

## What kalka asks

```console
$ kalka check samples/seastar
answer-requests.md:42: divergence: step C3: unestablished place: not true on C1 → C2 → C4 → C5 → C6 → C7 → back C2 → C3
```

A client may send many requests without waiting. Their replies stand in a line with ten places. Before a normal reply is put there, the server waits for a free place. An error reply is put there without waiting, and [when the line is full, it is dropped](https://github.com/scylladb/seastar/blob/9ffafc7d6febf9dfa75fdc2db74933a34c1cd29e/src/http/httpd.cc#L190-L198). So a client that sends a broken request after ten good ones may see the connection close without the reason. This was read in the code, and not tried.
