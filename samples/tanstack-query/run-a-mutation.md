---
kalka_id: ced219b6-674d-4c78-84d7-7f4539b9b61a
kalka_kind: blueprint
kalka_parent: query.mutations
repo: TanStack/query
base_sha: 3412fe3f76f9b7915cf3477427fd3e3f4b059e13
---

# A mutation runs

From `mutate` to the last callback.

```goals
goal G1: The app can react to each call, whatever became of the component
goal G2: The component can react as long as it is there
goal G3: What has to be in order can be put in order
```

```trace
lane app

step A1: The component calls `mutate` with its variables
  next A2
step A2: The mutation waits if it has to
  realizes G3
  next A3
step A3: The server is asked
  next A4
step A4: The callbacks of `useMutation` run
  realizes G1
  next A5
step A5: The mutation is no longer pending, and the callbacks of the call run
  realizes G2

lane code

step C1: Make a new mutation, and leave the one before
  realizes A1
  ref gh:packages/query-core/src/mutationObserver.ts#L226-L236
  guards query.mutations#each-call-is-new
  next C2
step C2: Say `pending`, and run `onMutate`
  realizes A1
  ref gh:packages/query-core/src/mutation.ts#L344-L368
  guards query.mutations#callbacks-are-waited-for
  next C3
step C3: Look whether it may start: the network, and its turn in the scope
  realizes A2
  ref gh:packages/query-core/src/mutationCache.ts#L227-L243
  guards query.mutations#side-by-side
  guards query.mutations#offline-mutations-wait
  next C4
step C4: Call the mutation function
  realizes A3
  ref gh:packages/query-core/src/mutation.ts#L321
  guards query.mutations#not-retried
  next C5: it returns
  next C6: it throws
step C5: Run `onSuccess`, then `onSettled`, and wait for each
  realizes A4
  ref gh:packages/query-core/src/mutation.ts#L373-L411
  guards query.mutations#callbacks-are-waited-for
  guards query.mutations#callbacks-of-the-hook-always
  next C6: one of them throws
  next C7: all are done
step C6: Run `onError`, then `onSettled`, and wait for each
  realizes A4
  ref gh:packages/query-core/src/mutation.ts#L408-L468
  guards query.mutations#a-failing-callback-fails-it
  next C7
step C7: Say `success` or `error`
  realizes A5
  ref gh:packages/query-core/src/mutation.ts#L406-L407
  next C8: last call, and still mounted
  next C9: else
step C8: Run the callbacks of the call
  realizes A5
  ref gh:packages/query-core/src/mutationObserver.ts#L263
  guards query.mutations#callbacks-of-the-last-call
  next C9
step C9: Let the next mutation of the scope start
  realizes A2
  ref gh:packages/query-core/src/mutation.ts#L467
  guards query.mutations#side-by-side
```
