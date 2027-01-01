---
kalka_kind: domain
kalka_domain: query.freshness
kalka_parent: query
---

# Fresh and stale

Stale does not mean wrong or gone. It means: at the next occasion, ask again.

```glossary
term stale time: How long data counts as fresh after it came, `staleTime`; 0 if nothing else is said
  form staleTime

term fresh: Said of data that is younger than the stale time and was not invalidated

term stale: Said of data that is not fresh; a query without data is always stale

term invalidated: Said of a query that somebody declared old, or whose last fetch failed
  form invalidate
  form invalidation

term static: A stale time of `'static'`: data that is there never becomes stale, by no means

term occasion: Something that makes an observer look whether its data is stale: it mounts, the window gets the focus, the network comes back, its key changes, or it is enabled
  form occasions
```

```invariants
invariant stale-starts-nothing: Data that becomes stale is not fetched for that reason; it is fetched at the next occasion
  why a page that nobody touches causes no requests

invariant fresh-is-not-asked: While data is fresh, no occasion fetches it, unless its option says `'always'`

invariant each-observer-its-own: Each observer measures freshness with its own stale time, against the one time at which the data came

invariant invalidated-beats-time: Invalidated data is stale, whatever the stale time says, also with `Infinity`; only `'static'` is stronger

invariant new-data-is-fresh: Data that comes in, by a fetch or by hand, ends an invalidation and starts the stale time again

invariant failed-is-stale: After a fetch that failed for good, the data stays, and is stale
  why the next occasion should try again

invariant disabled-never-asks: A disabled observer fetches at no occasion, and its data never counts as stale for it

invariant interval-has-its-own-clock: `refetchInterval` fetches whether the data is stale or not
```

## When is a query fetched?

For an observer that is not disabled:

| Occasion | No data yet | Fresh | Stale or invalidated | Option |
|---|---|---|---|---|
| The observer mounts | fetch | no | fetch | `refetchOnMount`: `true`, `false`, `'always'` |
| The window gets the focus | no data means stale: fetch | no | fetch | `refetchOnWindowFocus` |
| The network comes back | fetch | no | fetch | `refetchOnReconnect`; `false` by default with `networkMode: 'always'` |
| The key changes | fetch | no | fetch | none: `refetchOnMount: false` does not stop it |
| `enabled` goes from false to true | fetch | no | fetch | none |
| Time passes and the data becomes stale | | | **nothing** | |
| `staleTime` is given another value | | | nothing | |
| The component renders again | | | nothing | |
| The query function or `select` is another one | | | nothing | |
| The interval passes | fetch | fetch | fetch | `refetchInterval`; not while the window is hidden, unless `refetchIntervalInBackground` |

With `'always'` the option fetches fresh data too. `refetchOnMount: false` still fetches when there is no data. It also leaves invalidated data alone: a query that was invalidated while nobody used it is then **not** fetched when a component mounts again.

"The window gets the focus" means the `visibilitychange` event: another tab and back. A click from the developer tools into the page is none, and neither is a change between two windows that are both visible.

With several observers, one that finds the data stale is enough: the query is fetched, and all get the new data.

Each observer has its own interval, and it begins anew whenever new data comes, whoever fetched it. So with intervals of 1 and 5 seconds on one key, the query is fetched each second, and the interval of 5 seconds never comes to its end.

## The three values that look alike

| | `staleTime: Infinity` | `staleTime: 'static'` | `enabled: false` |
|---|---|---|---|
| First fetch, when there is no data | yes | yes | no |
| Mount, focus, reconnect | no | no, also with `'always'` | no |
| `invalidateQueries` | fetches | nothing happens | marks it, does not fetch |
| `refetch()` of the result | fetches | fetches | fetches |

## An example

`staleTime` is 60 seconds, and nothing else is set.

| Second | What happens | Request? |
|---|---|---|
| 0 | `<List>` mounts, no data | yes |
| 1 | the data comes | |
| 30 | `<Badge>` mounts with the same key | no, it gets the data at once |
| 61 | the data becomes stale | no |
| 90 | the user comes back from another tab | yes; both show the old data until the answer is there |
| 91 | the data comes, and is fresh until second 151 | |
| 100 | a mutation calls `invalidateQueries` | yes, although it is fresh |

## Where this was checked

In the code of TanStack Query 5.109.0, 1 January 2027:

- `stale-starts-nothing`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L526-L530)
- `fresh-is-not-asked`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L930-L931)
- `each-observer-its-own`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L966-L974)
- `invalidated-beats-time`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L577-L585)
- `new-data-is-fresh`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L1094-L1102)
- `failed-is-stale`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L1027-L1029)
- `disabled-never-asks`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L966-L974), [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L919-L935)
- `interval-has-its-own-clock`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L552-L559)
