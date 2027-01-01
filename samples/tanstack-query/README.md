# TanStack Query

A sample about a popular library, [TanStack Query](https://github.com/TanStack/query) (known as React Query), version 5.109. It describes how its core and its React hooks behave today. It was written from the public code and documentation of 1 January 2027. The project's authors did not write or review it.

It shows how a library with many options that act on each other becomes a small set of words, rules and tables. The documentation for React has about 146,000 words, this map has about 12,000.

## Where to begin

- `query-domain.md`: the two questions that are often mixed up, `staleTime` and `gcTime`.
- `mount-a-component.md`: what happens between `useQuery` and the data on the screen.
- `query.freshness-domain.md`: a table of when a query is fetched, and when not.

## The domains

| Domain | What it is about |
|---|---|
| `query` | the words, the key, and which option belongs to whom |
| `query.freshness` | fresh, stale, invalidated, and when the server is asked again |
| `query.status` | `status` and `fetchStatus`, and all the flags |
| `query.fetching` | retries, cancelling, joining, no network |
| `query.lifetime` | how long unused data is kept |
| `query.result` | initial data, placeholders, `select`, and what makes a component render |
| `query.commands` | invalidate, refetch, reset, remove, write, prefetch |
| `query.infinite` | lists of pages |
| `query.mutations` | changes, callbacks and their order |
| `query.react` | Suspense and error boundaries |
| `query.hydration` | from a server to the browser |

There are 75 rules. Each was looked up in the code, and the surprising ones were tried out. Types, the persister plugins and the adapters for other frameworks are not in here.

## Three things that surprise

- `fetchNextPage({ cancelRefetch: false })` during a refetch gets **no** next page. See `query.infinite-domain.md`.
- An invalidation during the very first fetch is lost. See step C6 in `invalidate-after-a-change.md`.
- Data written by hand during a fetch survives `cancelQueries`. See `query.fetching-domain.md`.

## What kalka says

```console
$ kalka check samples/tanstack-query
fetch-with-retries.md:29: divergence: step A4: scattered: C2 runs among C3, C5, C6 and C7
mount-a-component.md:48: divergence: step C3: merged: realizes A2 and A3
run-a-mutation.md:24: divergence: step A2: scattered: C4 runs between C3 and C9
suspend-a-component.md:55: divergence: step C4: merged: realizes A3 and A4
```

None of them is a mistake. They say where the code is cut in another way than the story: one computation in the code decides both what to show with data and what to show without, and a retry calls the same function as the first try. While the plans were written, kalka found a real one: the first version of `change-the-key.md` let the component leave the old query before it showed the new one. The code does it the other way round.
