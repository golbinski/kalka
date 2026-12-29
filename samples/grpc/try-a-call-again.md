---
kalka_id: bdb59afb-9340-422a-8931-1c0ea7b3259c
kalka_kind: blueprint
kalka_parent: e864b190-57fc-4d89-adc0-72ecb84a5e4e
repo: grpc/grpc
base_sha: c560bbe5a9dfd2fcc83d5666cebfd86b1dd9bdab
---

# Try a call again

An attempt can fail without the application hearing of it. gRPC may hide a failure as long as nothing of an answer was passed on. There are two reasons to try again: the server never saw the call, or the service has said that this error is worth another try.

```goals
goal T1: A call that no server has seen is tried again, without asking anybody
  realizes parent#G2
goal T2: A service can say which errors are worth another try, and how many
  realizes parent#G2
goal T3: The application never gets parts of two answers
  realizes parent#G2
```

```trace
lane client

step A1: Send the call
  next A2: an answer begins
  next A3: it fails before that
step A2: Pass the answer on; from now on there is no way back
  realizes T3
  next A5
step A3: Decide whether another try can help
  realizes T1
  back A1: the server never saw the call
  next A4: the service allows another try
  next A5: it cannot
step A4: Pause
  realizes T2
  back A1: the pause is over
step A5: Tell the application how the call ended

lane code

step E1: Start an attempt, and send again what the application has given so far
  realizes A1
  ref gh:src/core/client_channel/retry_filter_legacy_call_data.cc#L1633-L1636
  next E2: an answer begins
  next E3: it ends without one
step E2: Commit, then pass the answer on
  realizes A2
  ref gh:src/core/client_channel/retry_filter_legacy_call_data.cc#L789-L848
  why Committing also frees what was kept for another try
  guards call#S2
  next E7: the attempt ends
step E3: Look how the attempt ended, and whether a server saw it
  realizes A3
  ref gh:src/core/client_channel/retry_filter_legacy_call_data.cc#L1069-L1122
  next E4: no server saw it
  next E5: a server did
step E4: Start the next attempt at once
  realizes A3
  ref gh:src/core/client_channel/retry_filter_legacy_call_data.cc#L1925-L1935
  why If it was sent but not seen, this is done only once
  back E1: always
step E5: Ask the retry policy of the service
  realizes A3
  ref gh:src/core/client_channel/retry_filter_legacy_call_data.cc#L531-L604
  guards call#S2
  next E6: one more is allowed
  next E7: no more
step E6: Wait as long as the server said, or a bit longer each time
  realizes A4
  ref gh:src/core/client_channel/retry_filter_legacy_call_data.cc#L1873-L1896
  back E1: the time is over
step E7: Commit, and pass on the status
  realizes A5
  ref gh:src/core/client_channel/retry_filter_legacy_call_data.cc#L1150-L1157
  guards call#S1
```

## Cases

- **Too much was sent:** what the application sends is kept for the next attempt. When that grows over the limit for one call, the call is committed, and gets no more tries.
- **The application cancels:** the call is committed first, so its failure starts no new attempt.
- **The service has no retry policy:** then only E4 can bring a second attempt.
