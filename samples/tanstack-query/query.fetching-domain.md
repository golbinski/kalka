---
kalka_kind: domain
kalka_domain: query.fetching
kalka_parent: query
---

# How a fetch runs

A fetch is one run of the query function with all its retries. It can wait, be joined, or be cancelled.

```glossary
term retry: Another try of the same fetch after an error
  form retries
  form retried

term network mode: What a fetch does without a network: `online`, `always` or `offlineFirst`
  form networkMode

term signal: The `AbortSignal` that the query function gets; it is aborted when the fetch is cancelled

term cancel: To give up a fetch: what it returns is thrown away
  form cancelled
  form cancels

term join: To wait for the fetch that runs already instead of starting one
  form joins
  form joined
```

```invariants
invariant three-retries: A fetch that fails is retried three times by default, after 1, 2 and 4 seconds; never on a server, and not when it was started by `query`, `fetchQuery` or `prefetchQuery`

invariant retries-wait-for-focus: A retry waits while the window is hidden or the network is away, and goes on afterwards
  why nobody looks, or nobody can answer

invariant offline-waits: Without a network, a fetch is not started and not failed, but paused, and goes on by itself when the network is back

invariant joined-not-doubled: Who asks for a query that is being fetched joins that fetch; `refetch()` and `invalidateQueries` cancel it and start anew, but only if the query has data already

invariant leaving-does-not-cancel: When the last observer leaves, a running fetch goes on and its data is kept, but it is not retried any more
  why the answer is on its way, and may be needed again

invariant signal-makes-it-cancel: If the query function has taken the signal, the fetch is cancelled when the last observer leaves, and the query is as it was before

invariant cancel-goes-back: A cancelled fetch leaves no error: the query gets back the state it had before, or the data that was written by hand in the meantime

invariant promise-runs-on: Cancelling throws the result away, but does not stop a promise whose function ignores the signal
  why JavaScript cannot stop a promise
```

## Who starts, who joins, who cancels

| A fetch is running, and then | The query has no data yet | The query has data |
|---|---|---|
| another component mounts | joins | joins |
| the window gets the focus | joins | joins |
| the interval passes | joins | joins |
| `refetch()` of the result | joins | cancels it and starts a new one |
| `refetch({ cancelRefetch: false })` | joins | joins |
| `invalidateQueries`, `refetchQueries` | joins | cancels it and starts a new one |
| `fetchQuery`, `prefetchQuery` | joins | joins, if the data is stale |
| the key changes | the old fetch goes on for its own key, the new key is fetched | the same |

There is a trap in the first column: **an invalidation during the first fetch is lost.** The fetch is joined, and when it succeeds its data counts as fresh, although the server was asked before the change. Cancel first (`cancelQueries`), or refetch afterwards.

## The network modes

| | `online` (default) | `always` | `offlineFirst` |
|---|---|---|---|
| The first try without a network | waits, `paused` | runs | runs |
| Retries without a network | wait | run | wait |
| `refetchOnReconnect` by default | on | off | on |
| Meant for | requests to a server | a query function that needs no network | a service worker or an HTTP cache in between |

The network is believed to be there at the start. After that only the browser's `online` and `offline` events count, not `navigator.onLine`.

## Retries in detail

- `retry: 3` means up to four runs of the query function. `retry: (failureCount, error) => boolean` decides each time; `failureCount` is 0 after the first failure.
- The delay is 1 s, 2 s, 4 s, and never more than 30 s.
- All observers wait for the same tries. The options of whoever started the fetch count.
- A fetch that was cancelled is not retried.

## Where this was checked

In the code of TanStack Query 5.109.0, 1 January 2027:

- `three-retries`: [retryer.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/retryer.ts#L251), [retryer.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/retryer.ts#L87-L89), [queryClient.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryClient.ts#L623-L625)
- `retries-wait-for-focus`: [retryer.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/retryer.ts#L183-L186)
- `offline-waits`: [retryer.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/retryer.ts#L96-L100), [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L608-L615)
- `joined-not-doubled`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L725-L734)
- `leaving-does-not-cancel`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L647-L661)
- `signal-makes-it-cancel`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L651-L657)
- `cancel-goes-back`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L861-L866), [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L1009)
- `promise-runs-on`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L647-L648)
