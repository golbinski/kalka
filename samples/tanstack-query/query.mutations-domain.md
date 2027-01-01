---
kalka_kind: domain
kalka_domain: query.mutations
kalka_parent: query
---

# Mutations

A mutation changes something on the server. It is not tied to a query: what the change means for the cache, the app has to say.

```glossary
term mutation: One call of `mutate` with its variables, its state and its result
  form mutations

term mutation function: The function of the app that asks the server to change something
  form mutationFn

term variables: What was given to `mutate`; one value, so an object for several things

term scope: A name that makes mutations run one after the other

term optimistic update: Showing a change before the server has confirmed it
  form optimistic updates
```

```invariants
invariant no-link-to-queries: A mutation changes no query by itself; the app invalidates or writes

invariant each-call-is-new: Each `mutate` makes a new mutation; the hook shows the last one only, and the ones before go on

invariant not-retried: A mutation that fails is not retried by default
  why asking twice could change twice

invariant callbacks-are-waited-for: The callbacks of `useMutation` run one after the other, each waits for the promise of the one before, and the mutation is pending until the last one is done

invariant callbacks-of-the-hook-always: The callbacks of `useMutation` run for every call, also if the component is gone

invariant callbacks-of-the-last-call: The callbacks given to `mutate` run only for the last call, and only if the component is still mounted; nobody waits for them
  why they belong to the component, not to the change

invariant a-failing-callback-fails-it: If `onMutate`, `onSuccess` or `onSettled` throws after the server said yes, the mutation counts as failed and `onError` runs

invariant side-by-side: Mutations run at the same time; those with the same scope run one after the other, in the order of the calls

invariant offline-mutations-wait: Without a network a mutation is paused, and runs when the network is back
```

## The order of the callbacks

| | Where | Waited for | Runs if the component is gone |
|---|---|---|---|
| 1 | `onMutate` of the `MutationCache`, then of `useMutation` | yes | yes |
| 2 | the mutation function | yes | yes |
| 3 | `onSuccess` or `onError` of the `MutationCache`, then of `useMutation` | yes | yes |
| 4 | `onSettled` of the `MutationCache`, then of `useMutation` | yes | yes |
| | **now `isPending` ends, `isSuccess` or `isError` begins** | | |
| 5 | `onSuccess` or `onError` of the call of `mutate`, then its `onSettled` | no | no |
| 6 | the promise of `mutateAsync` ends | | yes |

So whether a button is busy until the list is new, one word decides:

```tsx
onSuccess: () => queryClient.invalidateQueries({ queryKey: ['todos'] })     // returned: pending until it is fetched
onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['todos'] }) } // not returned: done at once
```

Put what belongs to the change (invalidate) into `useMutation`, and what belongs to the screen (close a dialog, go to another page) into the call of `mutate`. If the navigation stands in `useMutation`, it also takes the user away when they have left already.

## Three calls in a row

`mutate(1)`, `mutate(2)`, `mutate(3)`: three requests at the same time. `onSuccess` of `useMutation` runs three times, `onSuccess` of the calls once, for 3. `data`, `variables` and `isPending` are those of 3, also if 1 is still running. To see all of them, use `useMutationState`. To do something after each call, use `mutateAsync` and its promise.

`mutate` returns nothing and throws nothing. `mutateAsync` returns a promise, and whoever uses it must catch its error, also if there is an `onError`.

While a mutation runs, its callbacks are those of the last render, so they see the present props. If the component is gone, they are those of its last render.

## Two hooks do not share

Two components that call `useMutation` with the same `mutationKey` have two hooks with two states: `isPending` of one says nothing about the other. The key is for finding mutations (`useMutationState`, `useIsMutating`) and for defaults.

## Without a network

Paused mutations are started again in the order in which they were called, but **all at the same time**: the second does not wait for the first. If the order matters, give them a scope. After a reload of the page only mutations can go on whose function is known from `setMutationDefaults`, since a function cannot be stored.

## An optimistic update

In the cache: cancel the running fetches, keep the old data, write the new, put the old back if it fails, and invalidate at the end. Each step has its reason in `optimistic-update.md`. Without the cache: show `variables` while `isPending`. This needs no way back.

## Where this was checked

In the code of TanStack Query 5.109.0, 1 January 2027:

- `no-link-to-queries`: [mutation.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/mutation.ts#L381-L386)
- `each-call-is-new`: [mutationObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/mutationObserver.ts#L226-L232)
- `not-retried`: [mutation.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/mutation.ts#L330)
- `callbacks-are-waited-for`: [mutation.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/mutation.ts#L370-L412)
- `callbacks-of-the-hook-always`: [mutation.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/mutation.ts#L370-L412)
- `callbacks-of-the-last-call`: [mutationObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/mutationObserver.ts#L263), [mutationObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/mutationObserver.ts#L196)
- `a-failing-callback-fails-it`: [mutation.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/mutation.ts#L408-L421)
- `side-by-side`: [mutationCache.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/mutationCache.ts#L227-L243)
- `offline-mutations-wait`: [mutationCache.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/mutationCache.ts#L372-L380), [queryClient.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryClient.ts#L116-L121)
