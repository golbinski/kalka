---
kalka_id: 6a9593b0-a59f-41c9-9057-f9b67e053a7e
kalka_kind: blueprint
kalka_parent: [query.lifetime, query.fetching]
repo: TanStack/query
base_sha: 3412fe3f76f9b7915cf3477427fd3e3f4b059e13
---

# Nobody uses a query any more

The last component with a query goes away.

```goals
goal G1: Who comes back soon finds the data
goal G2: Data that nobody uses does not fill the memory for ever
goal G3: An answer that is on its way is not wasted
```

```trace
lane app

step A1: The last component that uses a query is gone
  next A2
step A2: A running fetch is finished, or cancelled if the app can do that
  realizes G3
  next A3
step A3: The data stays for a while
  realizes G1
  next A4: nobody comes
step A4: It is removed
  realizes G2

lane code

step C1: Take the observer out of the query
  realizes A1
  ref gh:packages/query-core/src/queryObserver.ts#L170
  next C2: a fetch runs, and uses the signal
  next C3: a fetch runs without the signal
  next C4: no fetch runs
step C2: Cancel the fetch, and go back to the state before it
  realizes A2
  ref gh:packages/query-core/src/query.ts#L655
  guards query.fetching#signal-makes-it-cancel
  guards query.fetching#cancel-goes-back
  next C4
step C3: Let it run, but without retries
  realizes A2
  ref gh:packages/query-core/src/query.ts#L657
  guards query.fetching#leaving-does-not-cancel
  next C4
step C4: Start the clock of the garbage collection
  realizes A3
  ref gh:packages/query-core/src/removable.ts#L30-L34
  guards query.lifetime#clock-starts-when-unused
  guards query.lifetime#longest-gc-time-counts
  next C5: the time is over
step C5: Remove the query, if still nobody uses it and no fetch runs
  realizes A4
  ref gh:packages/query-core/src/query.ts#L381-L385
  guards query.lifetime#used-is-kept
  guards query.lifetime#collected-is-forgotten
  guards query.lifetime#gc-asks-nobody
```
