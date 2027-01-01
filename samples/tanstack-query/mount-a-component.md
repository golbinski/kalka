---
kalka_id: 5be69a94-ceb6-4de7-8c79-fb8092f9baa7
kalka_kind: blueprint
kalka_parent: [query.freshness, query.status, query.result, query.lifetime, query.react]
repo: TanStack/query
base_sha: 3412fe3f76f9b7915cf3477427fd3e3f4b059e13
---

# A component mounts

What happens between `useQuery` in a component that is new on the page and the data on the screen.

```goals
goal G1: The component shows data at once if there is any
goal G2: The server is asked only if the data is missing or stale
goal G3: Components that mount together cause one request
```

```trace
lane app

step A1: A component with `useQuery` is rendered for the first time
  next A2: there is data
  next A3: there is none
step A2: It shows the data
  realizes G1
  next A4
step A3: It shows that it is loading
  next A4
step A4: It is mounted, and the server is asked if need be
  realizes G2
  realizes G3
  next A5: the server was asked
step A5: It shows the new data, if something in it changed

lane code

step C1: Put the options together: defaults of the client, of the key, of the component
  realizes A1
  ref gh:packages/query-core/src/queryClient.ts#L1105-L1109
  next C2
step C2: Find the query of this key, or make one; with initial data if there is some
  realizes A1
  ref gh:packages/query-core/src/queryCache.ts#L185-L199
  guards query#one-entry-per-key
  guards query.result#initial-data-is-real
  next C3
step C3: Compute the result for this render, already as `fetching` if a fetch will come
  realizes A2
  realizes A3
  ref gh:packages/query-core/src/queryObserver.ts#L614-L631
  guards query.react#fetch-after-render
  guards query#data-first
  next C4
step C4: Show a placeholder if there is no data
  realizes A3
  ref gh:packages/query-core/src/queryObserver.ts#L640-L685
  guards query.result#placeholder-is-not-stored
  guards query.result#placeholder-only-while-pending
  next C5
step C5: After the render, subscribe the observer, and stop the garbage collection
  realizes A4
  ref gh:packages/query-core/src/queryObserver.ts#L113-L123
  guards query.lifetime#used-is-kept
  next C6
step C6: Look whether the data is missing or stale
  realizes A4
  ref gh:packages/query-core/src/queryObserver.ts#L899-L909
  guards query.freshness#fresh-is-not-asked
  guards query.freshness#disabled-never-asks
  guards query.freshness#each-observer-its-own
  next C7: it is
  next C9: it is not
step C7: Start a fetch, or join the one that runs
  realizes A4
  ref gh:packages/query-core/src/query.ts#L719-L737
  guards query#one-fetch-at-a-time
  next C8
step C8: Store the data, and keep the old object if the content is the same
  realizes A5
  ref gh:packages/query-core/src/query.ts#L399-L408
  guards query.freshness#new-data-is-fresh
  guards query.result#same-content-same-object
  next C9
step C9: Render the components that have read a field that changed
  realizes A5
  ref gh:packages/query-core/src/queryObserver.ts#L809-L816
  guards query.result#only-what-was-read
```

## What people stumble over

- React's StrictMode mounts each component twice in development. The second mount joins the fetch of the first, so there is one request; but with a query function that uses the signal, the first one is cancelled and there are two.
- A parent and a child with the same key: the parent mounts, its data comes, and only then the child mounts. With the default stale time of 0 that is a second request. It is no mistake, but what stale means.
