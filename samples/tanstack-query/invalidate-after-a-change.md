---
kalka_id: ee25c7c5-aa9f-4fd3-a5c7-2e5249b98b14
kalka_kind: blueprint
kalka_parent: [query.commands, query.freshness, query.fetching]
repo: TanStack/query
base_sha: 3412fe3f76f9b7915cf3477427fd3e3f4b059e13
---

# The app says that data is old

After a mutation the app calls `invalidateQueries({ queryKey: ['todos'] })`.

```goals
goal G1: Everything on the page that is about this data is new soon
goal G2: What is not on the page is new when it is shown again
goal G3: Nothing is asked that nobody needs now
```

```trace
lane app

step A1: The app says that all queries under a key are old
  next A2
step A2: They are marked
  realizes G2
  next A3
step A3: Those on the page are fetched, and keep their old data until then
  realizes G1
  realizes G3
  next A4
step A4: The promise of the command ends

lane code

step C1: Find the queries whose key begins like the one of the filter
  realizes A1
  ref gh:packages/query-core/src/utils.ts#L344-L377
  guards query.commands#filter-by-beginning
  next C2
step C2: Mark each as invalidated
  realizes A2
  ref gh:packages/query-core/src/query.ts#L692-L694
  guards query.freshness#invalidated-beats-time
  next C3
step C3: Keep only the active ones, without the disabled and the static
  realizes A3
  ref gh:packages/query-core/src/queryClient.ts#L555
  guards query.commands#marks-all-fetches-active
  guards query.commands#disabled-is-left-alone
  next C4
step C4: Look whether a fetch runs already
  realizes A3
  ref gh:packages/query-core/src/query.ts#L725-L734
  guards query.fetching#joined-not-doubled
  next C5: none, or the query has data
  next C6: the first fetch of the query
step C5: Cancel it if there is one, and start anew
  realizes A3
  ref gh:packages/query-core/src/query.ts#L726-L727
  next C7
step C6: Join it
  realizes A3
  ref gh:packages/query-core/src/query.ts#L731-L732
  why its answer may be older than the change, and it still ends the mark
  next C7
step C7: Wait for the fetches, and say nothing of errors
  realizes A4
  ref gh:packages/query-core/src/queryClient.ts#L559-L564
  guards query.commands#commands-do-not-throw
```

## What people stumble over

- Nothing is fetched: the key does not match (`['todo']` and `['todos']`, the number 1 and the text `'1'`), the query is disabled, no component uses it just now, or there are two query clients.
- Step C6: a change during the very first fetch. The fetch is joined, its answer may be from before the change, and it counts as fresh.
