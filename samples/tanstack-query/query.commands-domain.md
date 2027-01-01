---
kalka_kind: domain
kalka_domain: query.commands
kalka_parent: query
---

# What the app can do by hand

The query client has commands that read or change the cache from outside of a component: after a mutation, in a route, in a handler.

```glossary
term filter: What tells a command which queries it is for: a part of the key, active or not, stale or not, or a function
  form filters

term write: To put data into a query by hand with `setQueryData`
  form writes
  form written
```

```invariants
invariant filter-by-beginning: A key in a filter matches every query whose key begins with it; an object in it matches every object that has at least these fields; `exact: true` wants the same key

invariant marks-all-fetches-active: `invalidateQueries` marks every query that matches, and fetches at once only the active ones; the others are fetched when somebody uses them again
  why nobody looks at the others now

invariant disabled-is-left-alone: `invalidateQueries` and `refetchQueries` never fetch a query whose observers are all disabled, nor a static one

invariant refetch-obeys: `refetch()` of a result fetches always, also if the query is disabled or its data is fresh

invariant write-is-like-a-fetch: Written data counts as if it had just been fetched: it is fresh, ends an invalidation and an error, and all observers see it

invariant write-does-not-stop-a-fetch: A write does not stop a fetch that is running: its answer replaces what was written
  why so cancel first, if the write shall stay

invariant write-undefined-is-nothing: Writing `undefined`, or an updater that returns it, does nothing

invariant get-does-not-ask: `getQueryData` only reads: it starts no fetch, and a component that uses it does not render when the data changes

invariant commands-do-not-throw: `invalidateQueries`, `refetchQueries` and `prefetchQuery` do not throw when a fetch fails; `fetchQuery`, `query` and `ensureQueryData` do
```

## Which command?

| Command | With data in the cache | Without | Mounted components |
|---|---|---|---|
| `invalidateQueries` | marks it stale; fetches it if it is active | the same | keep the old data until the new is there |
| `refetchQueries` | fetches it, also if it is fresh, and also if nobody uses it | the same | the same |
| `resetQueries` | back to the beginning: no data, or the initial data; then fetches the active ones | | fall back to `pending` |
| `removeQueries` | deletes it, asks nobody | nothing | **notice nothing** and keep showing the old data until they render with a new query |
| `cancelQueries` | gives up the running fetch, keeps the data | back to `pending`, `idle` | |
| `setQueryData` | replaces it, no request | makes the query | show the new data |
| `query`, `fetchQuery` | returns it if it is fresh, else fetches; stale time 0 by default | fetches | see the new data |
| `prefetchQuery` | as `fetchQuery`, but returns nothing and never throws | fetches | |
| `ensureQueryData` | returns it, **however old**; with `revalidateIfStale` it also asks again in the background | fetches | |
| `getQueryData` | returns it | `undefined` | |

For "the server has changed", `invalidateQueries` is nearly always the right one. `refetchQueries` without a filter asks for everything that was ever used and is still in the cache. `removeQueries` is for data that must not be seen any more, such as after a logout.

`refetchQueries({ type: 'active', stale: true })` fetches what is on the page and stale, as a mount would do; this is for a screen in React Native that gets the focus. `invalidateQueries({ refetchType: 'none' })` only marks. `'all'` also fetches what nobody uses, `'inactive'` only that.

`refetchOnMount: false` and an invalidation do not go together: the mark is set, but the next mount does not look at it.

## Prefetching

A prefetch puts data into the cache, and that is all. The component that mounts afterwards has its own stale time: with the default of 0, the data is stale already and is fetched a **second** time in the background. Give both the same stale time, best with shared `queryOptions`.

Without an observer, prefetched data is unused, and its gc time runs from the start.

## The promise of a command

`await invalidateQueries()` waits until the active queries have been fetched again, and does not tell if that failed. Without a network it returns at once. `refetchQueries({ … }, { throwOnError: true })` tells.

## Where this was checked

In the code of TanStack Query 5.109.0, 1 January 2027:

- `filter-by-beginning`: [utils.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/utils.ts#L344-L377)
- `marks-all-fetches-active`: [queryClient.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryClient.ts#L508-L517)
- `disabled-is-left-alone`: [queryClient.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryClient.ts#L555), [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L491-L497)
- `refetch-obeys`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L386-L392)
- `write-is-like-a-fetch`: [queryClient.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryClient.ts#L322), [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L1094-L1102)
- `write-does-not-stop-a-fetch`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L1001-L1005)
- `write-undefined-is-nothing`: [queryClient.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryClient.ts#L316-L318)
- `get-does-not-ask`: [queryClient.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryClient.ts#L198-L199)
- `commands-do-not-throw`: [queryClient.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryClient.ts#L559-L561), [queryClient.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryClient.ts#L703)
