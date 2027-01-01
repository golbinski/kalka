---
kalka_id: d2d2e1d2-d839-46ee-8cb7-649579220ce4
kalka_kind: blueprint
kalka_parent: [query.commands, query.fetching, query.mutations]
repo: TanStack/query
base_sha: 3412fe3f76f9b7915cf3477427fd3e3f4b059e13
---

# Show a change before the server confirms it

A todo is ticked off. It shall look ticked at once, and go back if the server says no. This is the way through the cache.

```goals
goal G1: The user sees the change at once
goal G2: A fetch that runs does not bring the old state back
goal G3: If it fails, the page shows again what was there
goal G4: In the end the page shows what the server has
```

```trace
lane app

step A1: The user ticks the todo
  next A2
step A2: The page shows it as done
  realizes G1
  realizes G2
  next A3
step A3: The server is asked to change it
  next A4: it says no
  next A5: it says yes
step A4: The page shows the old state again
  realizes G3
  next A5
step A5: The list is fetched again
  realizes G4

lane code

step C1: Cancel the fetches of the list, in `onMutate`, and wait for that
  realizes A1
  ref gh:packages/query-core/src/queryClient.ts#L470-L478
  ensures quiet: no fetch of the list is running
  guards query.fetching#cancel-goes-back
  next C2
step C2: Keep the present data
  realizes A1
  ensures kept: the data from before the change is kept
  next C3
step C3: Write the new data
  realizes A2
  ref gh:packages/query-core/src/queryClient.ts#L314-L320
  requires quiet
  guards query.commands#write-does-not-stop-a-fetch
  guards query.commands#write-is-like-a-fetch
  next C4
step C4: Call the mutation function, once
  realizes A3
  ref gh:packages/query-core/src/mutation.ts#L370
  guards query.mutations#not-retried
  next C5: it throws
  next C6: it returns
step C5: Write the kept data back, in `onError`
  realizes A4
  requires kept
  next C6
step C6: Invalidate the list, in `onSettled`
  realizes A5
  guards query.mutations#no-link-to-queries
  why what was shown was only a guess
```

## What people stumble over

- Without C1, a fetch that runs brings the old state back for a moment.
- Two changes shortly after each other: the invalidation of the first fetches the list while the second is not done yet, and its tick disappears for a moment. Invalidate only if no other mutation runs: `if (queryClient.isMutating({ mutationKey: ['todos'] }) === 1)`.
- The updater has to return a new object. If it changes the old one, C2 has kept nothing.
