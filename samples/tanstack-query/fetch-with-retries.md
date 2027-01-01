---
kalka_id: c5a69aa8-b5ff-441c-8454-317617fae72a
kalka_kind: blueprint
kalka_parent: [query.fetching, query.status, query.freshness]
repo: TanStack/query
base_sha: 3412fe3f76f9b7915cf3477427fd3e3f4b059e13
---

# A fetch runs, fails and tries again

One fetch from its start to its end.

```goals
goal G1: A short trouble of the network is never seen by the user
goal G2: A real error is shown, and old data stays
goal G3: Nothing is asked while nobody looks or no network is there
```

```trace
lane app

step A1: Something asks for a fetch
  next A2
step A2: The server is asked
  next A3: it answers
  next A4: it fails
step A3: The data is there
  realizes G1
step A4: It is asked again, a few times
  realizes G1
  realizes G3
  next A3: it answers
  next A5: it fails for the last time
step A5: The error is there, beside the old data if there is some
  realizes G2

lane code

step C1: Say `fetching`, or `paused` without a network; the status stays if there is data
  realizes A1
  ref gh:packages/query-core/src/query.ts#L1079-L1085
  guards query.status#refetch-keeps-status
  guards query.status#new-try-clears-first-error
  next C2: it may run
  next C3: there is no network
step C2: Call the query function
  realizes A2
  ref gh:packages/query-core/src/retryer.ts#L237
  next C4: it returned data
  next C5: it threw
  next C8: it returned `undefined`
step C3: Wait for the network
  realizes A4
  ref gh:packages/query-core/src/retryer.ts#L309
  guards query.fetching#offline-waits
  next C2: the network is back
step C4: Store the data, and say `success` and `idle`
  realizes A3
  ref gh:packages/query-core/src/query.ts#L897-L906
  guards query.freshness#new-data-is-fresh
step C5: Look whether to try again
  realizes A4
  ref gh:packages/query-core/src/retryer.ts#L251-L269
  guards query.fetching#three-retries
  guards query.fetching#leaving-does-not-cancel
  next C6: yes
  next C8: no, or nobody is there any more
step C6: Count the failure, and wait 1, 2, then 4 seconds
  realizes A4
  ref gh:packages/query-core/src/retryer.ts#L268-L272
  guards query.status#error-after-the-last-try
  next C7
step C7: Wait until the window is visible and the network is there
  realizes A4
  ref gh:packages/query-core/src/retryer.ts#L183-L186
  guards query.fetching#retries-wait-for-focus
  back C2: until the tries are used up
step C8: Say `error` and `idle`, keep the data, and count it as stale
  realizes A5
  ref gh:packages/query-core/src/query.ts#L1016-L1032
  guards query.status#error-keeps-data
  guards query.status#undefined-is-no-data
  guards query.freshness#failed-is-stale
```
