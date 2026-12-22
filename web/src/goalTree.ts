import type { GoalNode } from './api'

/** goalNodes are the nodes of a goal tree in the order it is written, at
 * any depth: a loop, since a chain of goals may be longer than calls nest.
 * into says whether to go below a node. */
export function* goalNodes(ns: GoalNode[], into: (n: GoalNode) => boolean = () => true): Generator<GoalNode> {
  const todo = [...ns].reverse()
  for (let n = todo.pop(); n; n = todo.pop()) {
    yield n
    if (into(n)) todo.push(...[...(n.claimants ?? [])].reverse())
  }
}
