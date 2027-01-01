---
kalka_kind: domain
kalka_domain: query.react
kalka_parent: query
---

# In React

The hooks, and what they do together with Suspense and error boundaries.

```glossary
term suspend: To show the fallback of the next Suspense boundary instead of the component
  form suspends
  form suspended

term error boundary: A React component that shows something else when a component below it throws
  form error boundaries

term suspense query: A query used through `useSuspenseQuery`: its component renders only with data
  form suspense queries
```

```invariants
invariant fetch-after-render: `useQuery` starts a fetch after the component was rendered, and the first render says already that it is fetching

invariant suspends-only-without-data: A suspense query suspends only when it has no data: for a new key too, but never for a refetch

invariant throws-only-without-data: An error of a suspense query goes to the error boundary if its component has no data to show; an error of a refetch does not

invariant suspended-is-fresh-for-a-second: A suspense query has a stale time of at least one second
  why the component mounts after it was suspended, and would ask again at once

invariant suspense-cannot-be-disabled: A suspense query has no `enabled`, no `skipToken` and no placeholder
  why its type promises that data is there

invariant boundary-must-be-reset: After an error was thrown, a component that mounts again does not fetch until the error boundary was reset through `QueryErrorResetBoundary`
  why it would throw and fetch for ever

invariant one-client: Every hook uses the query client of the provider above it, and the client must be made once
  why a client made in each render has an empty cache in each render
```

## `throwOnError`

Without it, an error is only in the result. With `throwOnError: true`, each error is thrown to the next error boundary, also that of a refetch, although there is data. To throw only when there is nothing to show: `throwOnError: (error, query) => query.state.data === undefined`. This is what suspense queries do.

## Suspense and the order of requests

Two `useSuspenseQuery` in one component run one after the other: the first suspends, and the second is not reached before the first has its data. To run them at the same time, use `useSuspenseQueries`, two components beside each other, or prefetch before. Two `useQuery` in one component do run at the same time.

A selector that throws counts as an error too. If it throws the first time, this component has no data, and the error goes to the error boundary. If it has worked before and throws later, for example because it now looks for another item, the component goes on showing **what it selected before**, with `status` being `error`, and no boundary. To show the boundary whenever you want, throw while rendering: `if (error && !isFetching) throw error`.

When the key of a suspense query changes, the fallback is shown again instead of the page. To keep the page until the new data is there, change the key inside `startTransition`, or use `useDeferredValue`. `placeholderData` does not exist here.

If the component that suspends is thrown away by React, everything in it is gone, also a query client that was made there without a Suspense boundary in between. So do not make the client in a component that suspends, and not in the body of a component without `useState`.

## What `useQuery` gives to `useEffect`

`data` keeps its object as long as its content is the same, so it can be in the list of an effect. The whole result is a new object at each render, and cannot. `refetch`, `mutate` and `mutateAsync` stay the same functions.

## Several queries

`useQueries` takes a list of any length. `combine` makes one value of all results. It runs again when a result changed or when it is another function, so an inline `combine` runs at each render. The results stand in the order of the list, whichever is ready first. `combine` gets the same object as long as its result is the same as JSON; an object of a class, a `Map` or a `Set` is new each time. The same key twice in one list is a mistake, and gives a warning. A new key in the list gets a new observer, so `placeholderData: keepPreviousData` has nothing of before to show there.

A query that needs the result of another: `enabled: !!userId`. While it waits, it is `pending` and `idle`.

## Where this was checked

In the code of TanStack Query 5.109.0, 1 January 2027:

- `fetch-after-render`: [useBaseQuery.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/react-query/src/useBaseQuery.ts#L104-L109), [useBaseQuery.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/react-query/src/useBaseQuery.ts#L113-L124)
- `suspends-only-without-data`: [suspense.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/react-query/src/suspense.ts#L68-L74)
- `throws-only-without-data`: [suspense.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/react-query/src/suspense.ts#L18-L26)
- `suspended-is-fresh-for-a-second`: [suspense.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/react-query/src/suspense.ts#L40-L52)
- `suspense-cannot-be-disabled`: [useSuspenseQuery.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/react-query/src/useSuspenseQuery.ts#L91-L94)
- `boundary-must-be-reset`: [errorBoundaryUtils.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/react-query/src/errorBoundaryUtils.ts#L47-L52)
- `one-client`: [QueryClientProvider.tsx](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/react-query/src/QueryClientProvider.tsx#L20-L32)
