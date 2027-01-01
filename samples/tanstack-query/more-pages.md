---
kalka_id: 35c307ce-4663-478e-9c9a-3b55a6e7a2c7
kalka_kind: blueprint
kalka_parent: [query.infinite, query.fetching, query.status]
repo: TanStack/query
base_sha: 3412fe3f76f9b7915cf3477427fd3e3f4b059e13
---

# Fetch the next page, and refetch them all

A list with a button "more". Later the user comes back to the window, and the list is stale.

```goals
goal G1: The next page is added to those that are there
goal G2: A refetch shows a list without gaps and without doubles
goal G3: The user never sees half of a refetch
```

```trace
lane app

step A1: The user wants more
  next A2
step A2: One more page is there
  realizes G1
  next A3: later, the list is stale
step A3: All pages are fetched again, one after the other
  realizes G2
  next A4
step A4: The new list replaces the old one
  realizes G3

lane code

step C1: Cancel a fetch that runs, if there is data
  realizes A1
  ref gh:packages/query-core/src/infiniteQueryObserver.ts#L165-L174
  guards query.infinite#next-page-cancels-a-refetch
  next C2
step C2: Compute the page param from the last page
  realizes A1
  ref gh:packages/query-core/src/infiniteQueryBehavior.ts#L99
  guards query.infinite#no-param-no-page
  next C3: there is one
step C3: Get the page, add it, and drop the first one if there are too many
  realizes A2
  ref gh:packages/query-core/src/infiniteQueryBehavior.ts#L82-L87
  guards query.infinite#max-pages-drops-the-far-end
  guards query.infinite#one-query-for-all-pages
  next C4: later, for a refetch
step C4: Begin with the page param of the first page that is kept
  realizes A3
  ref gh:packages/query-core/src/infiniteQueryBehavior.ts#L108-L113
  guards query.infinite#refetched-from-the-first
  next C5
step C5: Get a page, and compute the next page param from it
  realizes A3
  ref gh:packages/query-core/src/infiniteQueryBehavior.ts#L116-L118
  guards query.infinite#refetched-from-the-first
  back C5: until as many are there as before
  next C6: all are there
  next C7: one failed for good
step C6: Replace the whole list
  realizes A4
  ref gh:packages/query-core/src/query.ts#L897
  guards query.infinite#all-or-nothing
step C7: Keep the old list, and say `error`
  realizes A4
  ref gh:packages/query-core/src/query.ts#L1016-L1032
  guards query.infinite#all-or-nothing
  guards query.status#error-keeps-data
```
