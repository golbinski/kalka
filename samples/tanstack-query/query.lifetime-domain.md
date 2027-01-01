---
kalka_kind: domain
kalka_domain: query.lifetime
kalka_parent: query
---

# How long data is kept

A query that nobody uses is not thrown away at once. Somebody may come back.

```glossary
term gc time: How long a query is kept after nobody uses it any more, `gcTime`; 5 minutes if nothing else is said
  form gcTime
  form cacheTime

term garbage collection: Removing a query from the cache because its gc time is over
  form garbage collected
```

```invariants
invariant used-is-kept: A query with an observer is never garbage collected, however old its data is, also if the observer is disabled

invariant clock-starts-when-unused: The gc time begins when the last observer leaves or the last fetch ends, and a new observer stops it

invariant longest-gc-time-counts: If observers say different gc times, the longest counts, and it never becomes shorter again for that query

invariant collected-is-forgotten: Who mounts after the collection begins without data, as for the first time

invariant gc-asks-nobody: Garbage collection never starts a fetch, and a fetch never waits for it
```

## What the two times do together

| | The component comes back before the gc time is over | After it |
|---|---|---|
| The data is fresh | shows it, no request | has to load, `pending` |
| The data is stale | shows it at once, and asks again in the background | has to load, `pending` |

- **`gcTime: 0`** removes the data as soon as nobody uses it. It does not mean "do not cache": while a component uses the query, the data is there, and others with the same key get it.
- **A gc time shorter than the stale time** wins: what was removed cannot be fresh.
- **Nothing in the cache lives longer than the page.** To keep it over a reload, it has to be stored, for example by `persistQueryClient`, and the gc time must then be at least as long as the stored data shall live.
- On a server the gc time is infinite by default; the whole query client is dropped after the request.
- `Infinity` means: never. A gc time of more than 24 days is too much for the timer of JavaScript: it ends at once, and the data is gone. Use `Infinity` then.

The gc time is no means against old data. To get new data, use the stale time or an invalidation.

## Where this was checked

In the code of TanStack Query 5.109.0, 1 January 2027:

- `used-is-kept`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L381-L385), [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L627-L628)
- `clock-starts-when-unused`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L959-L967)
- `longest-gc-time-counts`: [removable.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/removable.ts#L44-L47)
- `collected-is-forgotten`: [queryCache.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/queryCache.ts#L187-L197)
- `gc-asks-nobody`: [removable.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/removable.ts#L31-L33)
