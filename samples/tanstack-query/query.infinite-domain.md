---
kalka_kind: domain
kalka_domain: query.infinite
kalka_parent: query
---

# Infinite queries

An infinite query keeps a list of pages under one key. It is one query, not one for each page.

```glossary
term page: What one run of the query function returned in an infinite query
  form pages

term page param: What tells the query function which page to get, such as a cursor or a number
  form page params
  form pageParam
```

```invariants
invariant one-query-for-all-pages: All pages are one entry of the cache, with one status and one fetch at a time

invariant refetched-from-the-first: A refetch gets all pages again, one after the other, and each page param is computed from the page before
  why an item that was added or removed would otherwise appear twice or never

invariant all-or-nothing: New pages are shown when all of them are there; if one fails for good, all old pages stay

invariant no-param-no-page: There is no next page when `getNextPageParam` returns `undefined` or `null`, and `fetchNextPage` then gets nothing

invariant next-page-cancels-a-refetch: `fetchNextPage` cancels a refetch that is running and gets only the next page
  why one query has one fetch at a time

invariant max-pages-drops-the-far-end: With `maxPages`, a page too many is dropped at the other end, and a refetch gets only the pages that are kept
```

## `fetchNextPage` while something is running

| What runs | `fetchNextPage()` | `fetchNextPage({ cancelRefetch: false })` |
|---|---|---|
| nothing | gets the next page | gets the next page |
| a refetch of all pages | cancels it: the old pages stay as they are, the next page is added | **does nothing of its own**: waits for the refetch, and gets no next page |
| another `fetchNextPage` | cancels it and asks for the same page again | waits for that one; one page is added, not two |
| the first fetch | waits for it, and gets no next page | the same |

So two calls in a row never give two pages. The documentation says that `cancelRefetch: false` makes fetching at the same time possible. In the code, the second call is dropped in silence. Ask `hasNextPage && !isFetching` before the call, as the documentation also recommends.

A cancelled refetch stops asking for further pages only if the query function uses the signal. If it does not, one request after the other goes out, and the answers are thrown away.

## Details

- The data is `{ pages, pageParams }`. Who writes it by hand must keep this shape, with both lists of the same length.
- The first page param is `initialPageParam`; a refetch begins with the page param of the first page that is kept.
- After many pages, each refetch costs as many requests. `maxPages` limits it, and then `getPreviousPageParam` is needed to go back.
- To go back to one page, write the first page with `setQueryData`, or use `resetQueries`.
- When a page fails in a refetch, its retry goes on at that page, and does not begin again at the first one.
- An infinite query and a normal query must not have the same key: they share one entry, and its data has the wrong shape for one of them.
- `isFetchingNextPage` is true only for a fetch that `fetchNextPage` started. A refetch has `isRefetching`.

## Where this was checked

In the code of TanStack Query 5.109.0, 1 January 2027:

- `one-query-for-all-pages`: [infiniteQueryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/infiniteQueryObserver.ts#L118)
- `refetched-from-the-first`: [infiniteQueryBehavior.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/infiniteQueryBehavior.ts#L103-L122)
- `all-or-nothing`: [infiniteQueryBehavior.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/infiniteQueryBehavior.ts#L116-L120)
- `no-param-no-page`: [infiniteQueryBehavior.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/infiniteQueryBehavior.ts#L61-L63), [infiniteQueryBehavior.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/infiniteQueryBehavior.ts#L192)
- `next-page-cancels-a-refetch`: [infiniteQueryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/infiniteQueryObserver.ts#L165-L174), [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L475)
- `max-pages-drops-the-far-end`: [utils.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/utils.ts#L601-L612)
