---
kalka_kind: domain
kalka_domain: query.hydration
kalka_parent: query
---

# From a server to the browser

Data that was fetched on a server is sent with the page, and the cache in the browser begins with it.

```glossary
term dehydrate: To turn the queries of a cache into plain data that can be sent
  form dehydrated

term hydrate: To put such data into another cache
  form hydrated
  form hydration
```

```invariants
invariant newer-wins: Hydration replaces the data of a query only if the data that comes is newer
  why a user who goes back must not get the old page over the new data

invariant age-travels-along: Hydrated data keeps the time at which the server fetched it, and the stale time counts from there

invariant only-success-is-sent: By default only queries with the status `success` and paused mutations are dehydrated; errors are not

invariant one-client-per-request: On a server each request needs its own query client
  why one user would see the data of another

invariant no-functions-travel: Hydrated queries have no query function until an observer brings one
  why a function cannot be sent
```

## Why is it fetched again in the browser?

The default stale time is 0, so data from the server is stale when the page arrives, and the first component that mounts asks again. Set a stale time above 0, such as a minute, as a default of the client. `refetchOnMount: false` also stops it, but then also every later mount.

## `initialData` instead?

For one component it works. It has three weak points: it has to be handed down to the component, it does not know how old the data is unless `initialDataUpdatedAt` says so, and it never replaces data that is in the cache already, even if it is newer. Hydration has none of them.

## On the server

There are no retries on a server, and nothing is garbage collected. `useQuery` does not fetch there, since effects do not run: a query has to be prefetched, or be a suspense query in a framework that streams.

A query that is still pending can be sent too. Its fetch is taken over by hydration, before any component is there, so a retry in the browser follows the options of the query client or of the `HydrationBoundary`, and not those of `useQuery`. This works with `shouldDehydrateQuery` that lets `pending` through. Its promise travels, and the browser waits for that instead of asking.

## Where this was checked

In the code of TanStack Query 5.109.0, 1 January 2027:

- `newer-wins`: [hydration.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/hydration.ts#L357-L360)
- `age-travels-along`: [hydration.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/hydration.ts#L184-L193)
- `only-success-is-sent`: [hydration.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/hydration.ts#L219-L221), [hydration.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/hydration.ts#L209-L211)
- `one-client-per-request`: [removable.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/removable.ts#L46)
- `no-functions-travel`: [query.ts](https://github.com/TanStack/query/blob/3412fe3f76f9b7915cf3477427fd3e3f4b059e13/packages/query-core/src/query.ts#L741-L748)
