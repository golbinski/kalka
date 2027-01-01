---
kalka_id: d4224f1f-8461-4c2a-8bca-a9279088c830
kalka_kind: blueprint
kalka_parent: [query.freshness, query.fetching, query.mutations]
repo: TanStack/query
base_sha: 3412fe3f76f9b7915cf3477427fd3e3f4b059e13
---

# The user comes back to the window

The user was in another tab, or without a network, and comes back.

```goals
goal G1: What the user sees is new again soon after they are back
goal G2: Fresh data causes no requests
goal G3: What was waiting goes on
```

```trace
lane app

step A1: The window is visible again, or the network is back
  next A2
step A2: Mutations that were waiting go on
  realizes G3
  next A3
step A3: Stale data on the page is fetched again in the background
  realizes G1
  realizes G2

lane code

step C1: Hear of it from the browser: `visibilitychange`, or `online`
  realizes A1
  ref gh:packages/query-core/src/focusManager.ts#L28
  next C2
step C2: Start the paused mutations, and wait for them
  realizes A2
  ref gh:packages/query-core/src/queryClient.ts#L116-L121
  guards query.mutations#offline-mutations-wait
  next C3
step C3: Ask each query for an observer that wants new data
  realizes A3
  ref gh:packages/query-core/src/query.ts#L595-L596
  guards query.freshness#fresh-is-not-asked
  guards query.freshness#disabled-never-asks
  guards query#asks-only-at-events
  next C4
step C4: Fetch it, or join the fetch that runs; a paused fetch goes on
  realizes A3
  ref gh:packages/query-core/src/query.ts#L594-L601
  guards query#one-fetch-at-a-time
  guards query.fetching#offline-waits
```

## What people stumble over

- Only queries with an observer are looked at. A query that nobody uses is fetched when somebody uses it again.
- In React Native there is no window. The app tells the focus with `focusManager.setFocused` and the network with `onlineManager.setEventListener`.
