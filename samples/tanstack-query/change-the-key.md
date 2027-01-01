---
kalka_id: ca4ef00b-2112-467a-88d2-0dddecc4dc58
kalka_kind: blueprint
kalka_parent: [query.freshness, query.fetching, query.result]
repo: TanStack/query
base_sha: 3412fe3f76f9b7915cf3477427fd3e3f4b059e13
---

# The key changes

A component shows a list with a filter or a page number. The number stands in the key. The user goes to the next page.

```goals
goal G1: The component shows the data of the new key, never that of the old one by mistake
goal G2: The data of the old key is kept for the way back
goal G3: The user does not see an empty page if the app does not want that
```

```trace
lane app

step A1: The component renders with another key
  next A2: this key is in the cache
  next A3: it is not
step A2: It shows the data of the new key at once
  realizes G1
  next A4
step A3: It shows that it is loading, or the data of the key before
  realizes G1
  realizes G3
  next A4
step A4: The server is asked for the new key, if its data is missing or stale
  next A5
step A5: The old key waits in the cache
  realizes G2

lane code

step C1: While rendering, find the query of the new key, or make one
  realizes A1
  ref gh:packages/query-core/src/queryObserver.ts#L290-L291
  guards query#key-says-everything
  guards query#one-entry-per-key
  next C2: it has data
  next C3: it has none
step C2: Use its data
  realizes A2
  ref gh:packages/query-core/src/queryObserver.ts#L636-L637
  guards query#data-first
  next C4
step C3: Use the placeholder, which may be the data of the key before
  realizes A3
  ref gh:packages/query-core/src/queryObserver.ts#L661-L669
  guards query.result#placeholder-only-while-pending
  next C4
step C4: After the render, look whether the new query is stale
  realizes A4
  ref gh:packages/query-core/src/queryObserver.ts#L946-L959
  guards query.freshness#fresh-is-not-asked
  next C5: it is
  next C6: it is not
step C5: Fetch it
  realizes A4
  ref gh:packages/query-core/src/queryObserver.ts#L241
  next C6
step C6: The old query has one observer less
  realizes A5
  ref gh:packages/query-core/src/queryObserver.ts#L852-L853
  guards query.fetching#leaving-does-not-cancel
  guards query.fetching#signal-makes-it-cancel
```

## What people stumble over

- There is no way to give a parameter to `refetch()`. It asks for the same key again. Put the parameter into the key, and change it: that is the fetch.
- A value that the query function uses and that is not in the key: the function with the new value is not called, and the old data stays.
- While somebody types, each letter is a key, and each key a request. Delay the value before it goes into the key. The answers cannot overtake each other, since each belongs to its own key.
