---
kalka_kind: domain
kalka_domain: query
---

# TanStack Query

An app shows data that belongs to a server. TanStack Query keeps a copy of it, shares the copy between all components that need it, and decides when to ask the server again. It never knows by itself that something changed on the server: it asks again at certain moments, or when it is told to.

```glossary
term query: One entry of the cache: a query key, the data, and what is known about them
  form queries

term query key: An array that names a query; two keys are the same if they have the same content, whatever the order of the fields in an object
  form query keys
  form key
  form keys

term query function: The function of the app that asks the server and returns the data
  form query functions
  form queryFn

term query cache: All queries of one query client, each under its key
  form cache

term query client: The object through which the app reads and changes the cache

term observer: One user of a query, such as one `useQuery` in one mounted component; it has its own options and its own result
  form observers

term data: What the query function returned last, or what was put in its place by hand

term fetch: One run of the query function, with its retries
  form fetches
  form fetched

term refetch: A fetch of a query that has data already
  form refetches
  form refetched

term active: Said of a query that has at least one observer that is not disabled

term inactive: Said of a query that has no such observer; its data stays in the cache for a while

term disabled: Said of an observer with `enabled: false`, or with `skipToken` as its query function
```

```invariants
invariant one-entry-per-key: There is one entry for each query key, and all observers of the key share its data, its error and its state
  why two components with the same key never show different answers of the server

invariant key-says-everything: What the query function depends on belongs into the key: a new key is another query, and a new query function under the same key starts no fetch
  why the cache compares keys, never functions

invariant one-fetch-at-a-time: A query runs at most one fetch at a time; whoever wants the same data meanwhile waits for that one
  why ten components that mount together cause one request

invariant asks-only-at-events: A query is fetched only when something happens: an observer mounts, gets another key or is enabled, the window gets the focus, the network comes back, an interval passes, or the app asks for it

invariant data-first: An observer of a query that has data gets that data at once, also while it is fetched again
```

## Two questions that are often mixed up

| Question | Option | Default | Domain |
|---|---|---|---|
| When is the data old enough to ask again? | `staleTime` | 0: at once | `query.freshness` |
| How long is data kept that nobody uses? | `gcTime` (before v5: `cacheTime`) | 5 minutes | `query.lifetime` |

They do not depend on each other. Data that is used is never thrown away, however old it is. Data that is not used any more can be stale and still in the cache: it is then shown at once, and fetched again at the same time.

## What may stand in a key

A key is compared as JSON. So everything in it must survive being written as JSON:

| In the key | What happens |
|---|---|
| the fields of an object in another order | the same key |
| `1` and `'1'` | two keys |
| `undefined` and `null` in a list | **the same key**, both become `null` |
| a field that is `undefined` | the same key as without the field |
| a function, or an object that has only functions | nothing is left of it: another function is the same key |

If two values must be told apart, put something into the key that differs as text, or give a `queryKeyHashFn` of your own.

## Where an option belongs

The options of `useQuery` belong to the observer, and two observers of one query can differ:

| Each observer for itself | Shared by all observers of the key |
|---|---|
| `enabled`, `staleTime`, `refetchOnMount`, `refetchOnWindowFocus`, `refetchOnReconnect`, `refetchInterval`, `select`, `placeholderData`, `notifyOnChangeProps`, `throwOnError` | the data and the state, `gcTime` (the longest counts), `initialData` (the first counts), `queryFn`, `retry`, `retryDelay`, `networkMode`, `meta`, `structuralSharing` (those of the observer that starts the fetch, else of the one that rendered last) |

Options are put together from the client's `defaultOptions`, then from `setQueryDefaults` for every key that begins like this one, in the order they were registered, then from the observer itself. The later one wins.

## What is not in here

The query function may do anything that returns a promise. TanStack Query knows nothing of HTTP: it does not look at status codes. `fetch` does not throw for a 404, so the query function has to throw, or the answer counts as data.

It is no normalized cache either: the same object under two keys is stored twice, and changing one does not change the other.

## Where this was checked

In the code of TanStack Query 5.109.0, 1 January 2027:

- `one-entry-per-key`: [queryCache.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryCache.ts#L185-L199)
- `key-says-everything`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L953-L957), [utils.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/utils.ts#L323-L335)
- `one-fetch-at-a-time`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L719-L737)
- `asks-only-at-events`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L113-L123), [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L594-L601), [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L540-L561)
- `data-first`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L636-L637)
