---
kalka_id: f3307213-fe6b-4a34-9287-a27d0b0c0221
kalka_kind: blueprint
kalka_parent: [query.hydration, query.freshness, query.commands]
repo: TanStack/query
base_sha: 3412fe3f76f9b7915cf3477427fd3e3f4b059e13
---

# A page that the server has filled

The server fetches, sends the page with the data, and the browser goes on from there.

```goals
goal G1: The first page that the user sees has its data
goal G2: The browser does not ask again for what has just come
goal G3: Newer data in the browser is not replaced by older data
```

```trace
lane app

step A1: The server fetches the data for the page
  next A2
step A2: It sends the page and the data
  next A3
step A3: The browser takes the data into its cache before the components render
  realizes G1
  realizes G3
  next A4
step A4: The components mount, and ask only for what is stale
  realizes G2

lane code

step C1: Fetch into a query client that belongs to this request alone
  realizes A1
  ref gh:packages/query-core/src/queryClient.ts#L703
  guards query.hydration#one-client-per-request
  guards query.commands#commands-do-not-throw
  next C2
step C2: Turn the queries with data into plain objects, each with its age
  realizes A2
  ref gh:packages/query-core/src/hydration.ts#L184-L193
  guards query.hydration#only-success-is-sent
  guards query.hydration#age-travels-along
  next C3
step C3: Put new queries into the cache during the render, and wait with the known ones until after it
  realizes A3
  ref gh:packages/react-query/src/HydrationBoundary.tsx#L131-L147
  guards query.hydration#newer-wins
  next C4
step C4: Mount the observers, which bring the query function
  realizes A4
  ref gh:packages/query-core/src/query.ts#L741-L748
  guards query.hydration#no-functions-travel
  next C5
step C5: Look whether the data is stale by the time of the server
  realizes A4
  ref gh:packages/query-core/src/query.ts#L586
  guards query.freshness#fresh-is-not-asked
```
