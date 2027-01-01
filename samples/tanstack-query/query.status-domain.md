---
kalka_kind: domain
kalka_domain: query.status
kalka_parent: query
---

# What is known about a query

Two things are told apart: do we have data, and is somebody asking right now. Each has its own word, and every mix can happen.

```glossary
term status: Do we have data? `pending`: none yet. `success`: yes. `error`: the last fetch failed for good

term fetch status: Is the query function running? `fetching`: yes. `paused`: it would, but there is no network. `idle`: no
  form fetchStatus

term pending: The status of a query without data whose first fetch has not failed yet

term paused: Said of a fetch that waits for the network or the focus

term background error: An error of a refetch: there is an error and there is data
  form background errors
```

```invariants
invariant pending-is-not-loading: `pending` says that there is no data, not that somebody is asking for it
  why a disabled query is pending for ever

invariant refetch-keeps-status: While data is fetched again, the status stays what it was; only the fetch status changes
  why a page with data must not fall back to a spinner

invariant error-keeps-data: A refetch that fails sets the error and keeps the data
  why old data is better than none

invariant error-after-the-last-try: The status becomes `error` only when the last retry has failed; before that, `failureCount` and `failureReason` tell of it

invariant undefined-is-no-data: A query function that returns `undefined` has failed, without a retry; `null` is data
  why `undefined` is how the cache says that there is nothing

invariant new-try-clears-first-error: When a query without data is fetched again after an error, it is pending again and its error is gone; with data, the error stays until the fetch succeeds
```

## Every mix of the two

| | `fetching` | `paused` | `idle` |
|---|---|---|---|
| `pending` | the first fetch runs: `isLoading` | no network since the start | disabled, or the first fetch was cancelled |
| `success` | has data, asks again: `isRefetching` | wants to ask again, no network | the normal state |
| `error` | tries again after a background error | as above | failed for good |

## The flags

| Flag | Is true when | Good for |
|---|---|---|
| `isPending` | there is no data, and no error | telling the types that data is there afterwards |
| `isLoading` | `isPending` and `isFetching` | a spinner; stays false for a disabled query |
| `isFetching` | the query function runs, also in the background | a small sign that something is going on |
| `isRefetching` | `isFetching` and not `isPending` | the same, but not for the first time |
| `isError` | the last fetch failed for good | |
| `isLoadingError` | `isError`, and there is no data | showing an error instead of the page |
| `isRefetchError` | `isError`, and there is data | showing a hint beside the old data |
| `isPaused` | the fetch waits for the network, or a retry for the focus | |
| `isPlaceholderData` | the data shown is a placeholder | |
| `isStale` | the data is stale for this observer; always false if it is disabled | |
| `isFetched` | data or an error came at least once, for anybody | |
| `isFetchedAfterMount` | the same, since this observer began with this key | not showing old data |
| `isSuccess` | there is data and the last fetch did not fail; also with a placeholder | |

`isInitialLoading` is the old name of `isLoading`. In version 4, `isLoading` was what `isPending` is now.

A background error puts the status to `error` although there is data. So a component that asks `isError` before it looks at `data` throws a good page away. Ask for `data` first.

With several tries: a fetch that fails three times and then succeeds never had `isError`. During the tries the query is `pending` and `fetching`, and `failureCount` counts.

## Where this was checked

In the code of TanStack Query 5.109.0, 1 January 2027:

- `pending-is-not-loading`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L721)
- `refetch-keeps-status`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L1079-L1085)
- `error-keeps-data`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L1016-L1032)
- `error-after-the-last-try`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L974-L979)
- `undefined-is-no-data`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L888-L896)
- `new-try-clears-first-error`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L1080-L1084)
