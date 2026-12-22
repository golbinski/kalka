// A goal that serves several goals is drawn under each, with what realizes
// it the first time only (spec 11.1).
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { expect, it } from 'vitest'
import type { Doc, GoalNode } from './api'
import { GoalsBlock, ownNodes } from './Goals'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

const leaf: GoalNode = { kind: 'goal', id: 'AC1', text: 'told once', state: 'unclaimed', doc: 'leaf', title: 'Leaf' }
const story: GoalNode = { kind: 'goal', id: 'S1', text: 'a hold is made', state: 'claimed', doc: 'story', title: 'Story', claimants: [leaf] }
const again: GoalNode = { ...story, claimants: undefined, repeat: true }
const own = (id: string, line: number, claimants: GoalNode[]): GoalNode => ({ kind: 'goal', id, text: id, state: 'claimed', own: true, doc: 'epic', line, claimants })

it('shows a shared goal in full first, then as shown above', async () => {
  // The tree has S1 in full under G3, below G1; the page draws G1 first.
  const g3 = own('G3', 4, [story])
  const doc = { rel: 'epic.md', entries: [], problems: [], invariants: [], traces: [], refs: {}, glossary: { state: 'none', terms: [] }, plan: { path: [], children: [], goals: [own('G1', 2, [g3, again])] } } as unknown as Doc
  const host = document.createElement('div')
  const root = createRoot(host)
  await act(async () => root.render(<GoalsBlock doc={doc} line={1} end={9} source="" />))
  const cards = [...host.querySelectorAll('.goal-card')].map((c) => c.textContent ?? '')
  expect(cards).toHaveLength(2)
  expect(cards[0]).toContain('told once')
  expect(cards[0]).not.toContain('shown above')
  expect(cards[1]).toContain('S1')
  expect(cards[1]).toContain('shown above')
  expect(cards[1]).not.toContain('told once')
  act(() => root.unmount())
})

it('stops drawing after 32 levels of other documents, and finds every own goal', async () => {
  let deep: GoalNode = { kind: 'goal', id: 'D40', text: 'the last', state: 'unclaimed', doc: 'd40' }
  for (let i = 39; i > 0; i--) deep = { kind: 'goal', id: `D${i}`, text: 't', state: 'claimed', doc: `d${i}`, claimants: [deep] }
  let chain = own('G5000', 5001, [deep])
  for (let i = 4999; i > 0; i--) chain = own(`G${i}`, i + 1, [chain])
  const doc = { rel: 'epic.md', entries: [], problems: [], invariants: [], traces: [], refs: {}, glossary: { state: 'none', terms: [] }, plan: { path: [], children: [], goals: [chain] } } as unknown as Doc
  expect(ownNodes(doc)).toHaveLength(5000)
  const host = document.createElement('div')
  const root = createRoot(host)
  await act(async () => root.render(<GoalsBlock doc={doc} line={5000} end={5002} source="" />))
  expect(host.textContent).toContain('D32')
  expect(host.textContent).toContain('more below')
  expect(host.textContent).not.toContain('D33')
  act(() => root.unmount())
})
