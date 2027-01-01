---
kalka_kind: domain
kalka_domain: query.result
kalka_parent: query
---

# What a component sees

Between the cache and a component stands the observer. It can show something in place of missing data, pick a part, and keep quiet when nothing of interest changed.

```glossary
term result: What `useQuery` returns: data, error and flags, computed for one observer
  form results

term initial data: Data given with the options that is put into the cache as if it had been fetched, `initialData`
  form initialData

term placeholder: Data that one observer shows while there is none, `placeholderData`; it is not in the cache
  form placeholderData
  form placeholders

term selector: A function that picks or changes the data for one observer, `select`
  form select
  form selectors

term structural sharing: Keeping the old object, or the parts of it, when new data has the same content

term tracked field: A field of the result that the component has read
  form tracked fields
```

```invariants
invariant initial-data-is-real: Initial data goes into the cache, counts as fetched at that moment, and is used only if the query has no data

invariant placeholder-is-not-stored: A placeholder is seen by one observer only, never enters the cache, and never stops a fetch

invariant placeholder-only-while-pending: A placeholder is shown only while the query is pending; when the fetch fails for good, it is gone

invariant select-changes-only-the-view: A selector changes what one observer sees; the cache keeps the whole data

invariant select-runs-when-needed: A selector runs again only if the data or the function itself is another one

invariant same-content-same-object: New data with the same content is the same object as before
  why so an effect or a memo that depends on it does not run again

invariant only-what-was-read: A component renders again only if a field of the result changed that it has read
```

## Initial data or placeholder?

| | `initialData` | `placeholderData` |
|---|---|---|
| Is in the cache, for all observers | yes | no, only for this one |
| `getQueryData` finds it | yes | no |
| `status` | `success` | `success`, and `isPlaceholderData` is true |
| Counts for the stale time | yes: with `staleTime: 60_000`, nothing is fetched for a minute | no: the query is fetched in any case |
| How old it is | `initialDataUpdatedAt`, or now | |
| If the query has data already | ignored | ignored |
| If the fetch fails | stays, with an error beside it | disappears: `status` is `error`, no data |
| With `enabled: false` | shown | shown |
| Good for | real and complete data that came from elsewhere | something to look at until the data is there |

The first observer that brings initial data wins. Another component with the same key and other initial data gets that of the first one. Changing `initialData` later changes nothing.

## The data of the key before

When the key changes, the new query has no data, and the result is `pending`. With `placeholderData: keepPreviousData`, or `(previous) => previous`, the observer shows the data of the key before until the new data is there. `status` is `success` and `isPlaceholderData` is true meanwhile. This works only inside one observer: a component that is mounted anew, for example because of a React `key`, has no data of before. In version 4 this was the option `keepPreviousData: true`.

## Selectors

- An inline function is another one at each render, so it runs at each render. A function outside the component, or one in `useCallback`, runs only when the data changes.
- The result of a selector goes through structural sharing too. A component that selects `data.length` does not render when an item changes.
- A selector that throws gives this observer the status `error`. The query itself is fine, and other observers see nothing of it.
- `getQueryData`, `setQueryData` and the callbacks of the cache see the data before the selector.

## Fields that are read

`const { data, error } = useQuery(…)` reads two fields: a change of `isFetching` does not render this component. `const { data, ...rest } = useQuery(…)` reads all of them, and so does a linter that prints the object. `notifyOnChangeProps: 'all'` turns it off.

Structural sharing works for plain objects and arrays, as in JSON. A `Date`, a `Map` or an object of a class counts as new each time. It is the reason not to change data in place: the cache compares with the same object, and sees no change.

## No callbacks on `useQuery`

`onSuccess`, `onError` and `onSettled` do not exist on `useQuery` since version 5; mutations still have them. For one message for each failed fetch, use `new QueryCache({ onError: (error, query) => … })`: it is called once for each fetch, not once for each observer, and only after the last retry. For a state that depends on data, compute it while rendering.

## Where this was checked

In the code of TanStack Query 5.109.0, 1 January 2027:

- `initial-data-is-real`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L1110-L1150), [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L370-L379)
- `placeholder-is-not-stored`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L640-L646)
- `placeholder-only-while-pending`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L644)
- `select-changes-only-the-view`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L682-L702)
- `select-runs-when-needed`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L686-L687)
- `same-content-same-object`: [utils.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/utils.ts#L393-L437)
- `only-what-was-read`: [queryObserver.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryObserver.ts#L809-L816)
