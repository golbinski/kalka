---
kalka_id: 8dc7e98f-affd-4bd2-9984-88db44f6f11b
kalka_kind: blueprint
kalka_parent: [query.react, query.status]
repo: TanStack/query
base_sha: 3412fe3f76f9b7915cf3477427fd3e3f4b059e13
---

# A suspense query

A component with `useSuspenseQuery`, from the first render to the data, or to the error boundary.

```goals
goal G1: The component renders only with data
goal G2: An error without data reaches the error boundary
goal G3: After a click on "try again" it is tried again
```

```trace
lane app

step A1: The component is rendered
  next A2: there is no data
  next A3: there is
step A2: The fallback is shown, and the server is asked
  next A3: the data is there
  next A4: it failed for good
step A3: The component is shown
  realizes G1
step A4: The error boundary is shown
  realizes G2
  next A5
step A5: The user wants to try again
  realizes G3
  back A1: until it works

lane code

step C1: Switch it on, take the placeholder away, and make the stale time at least a second
  realizes A1
  ref gh:packages/react-query/src/useSuspenseQuery.ts#L91-L94
  guards query.react#suspense-cannot-be-disabled
  guards query.react#suspended-is-fresh-for-a-second
  next C2
step C2: Look whether the query is pending
  realizes A1
  ref gh:packages/react-query/src/suspense.ts#L68-L74
  guards query.react#suspends-only-without-data
  next C3: it is
  next C4: it is not
step C3: Throw the promise of the fetch, so that React shows the fallback
  realizes A2
  ref gh:packages/react-query/src/useBaseQuery.ts#L132
  back C2: until the fetch has ended
step C4: Look for an error without data that was not reset
  realizes A3
  realizes A4
  ref gh:packages/react-query/src/errorBoundaryUtils.ts#L96-L101
  guards query.react#throws-only-without-data
  next C5: there is one
step C5: Throw it to the error boundary
  realizes A4
  ref gh:packages/react-query/src/useBaseQuery.ts#L151
  next C6: the user wants to try again
step C6: Reset the boundary, so that the next mount may fetch
  realizes A5
  ref gh:packages/react-query/src/errorBoundaryUtils.ts#L49-L51
  guards query.react#boundary-must-be-reset
  back C2: until it works
```
