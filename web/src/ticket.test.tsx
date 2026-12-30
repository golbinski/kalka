// @vitest-environment jsdom
// The ticket reminds, or marks (spec 6.8, 11.3): the questions in Needs you
// and their answers, Undo on a notice, and the standing order in the menu.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { api, type Doc, type WaitingItem } from './api'
import { WhenDone } from './Issue'
import { Needs } from './Needs'
import { noticeHref } from './notify'

let host: HTMLDivElement
let root: Root
beforeEach(() => {
  host = document.createElement('div')
  document.body.appendChild(host)
  root = createRoot(host)
  vi.spyOn(api, 'unread').mockResolvedValue([])
  vi.spyOn(api, 'joins').mockResolvedValue([])
  vi.spyOn(api, 'transfers').mockResolvedValue([])
})
afterEach(() => {
  act(() => root.unmount())
  host.remove()
  vi.restoreAllMocks()
})
const button = (label: string) => [...host.querySelectorAll('button')].find((b) => b.textContent === label)
const click = (label: string) => act(async () => button(label)!.click())

const PATH = '/f/parcels/redelivery.md'
const item = (more: Partial<WaitingItem>): WaitingItem => ({ kind: 'ticket', team: 'h', team_name: 'parcels', at: '2026-12-30T10:00:00Z', target: '#/doc/x', title: 'Redelivery', path: PATH, kalka_id: 'k1', message: 'DEV-123 is done. Mark “Redelivery” as implemented?', ...more })
const needs = async (items: WaitingItem[], onUndo = vi.fn(), notices: Parameters<typeof Needs>[0]['notices'] = []) => {
  vi.spyOn(api, 'waiting').mockResolvedValue(items)
  await act(async () => root.render(<Needs reloadKey={0} notices={notices} onRestore={() => {}} onUndo={onUndo} idle={null} />))
}

it.each([
  ['mark', 'Mark as implemented', true],
  ['unmark', 'Take the mark away', false],
] as const)('answers a ticket that asks to %s', async (ask, label, on) => {
  const implement = vi.spyOn(api, 'implement').mockResolvedValue({ implemented: on, domains: [{ node: 'parcels/delivery', skipped: 'you do not hold it' }] } as never)
  await needs([item({ ask })])
  expect(host.textContent).toContain('DEV-123 is done')
  await click(label)
  expect(implement).toHaveBeenCalledWith(PATH, on)
  expect(host.textContent).toContain('Not told yet: parcels/delivery (you do not hold it)')
})

it('archives the plan of a dropped ticket, or puts it off', async () => {
  const archive = vi.spyOn(api, 'archive').mockResolvedValue({ archived: true } as never)
  const later = vi.spyOn(api, 'ticketLater').mockResolvedValue({ ok: true })
  await needs([item({ ask: 'archive' })])
  await click('Not now')
  expect(later).toHaveBeenCalledWith(PATH)
  await click('Archive')
  expect(archive).toHaveBeenCalledWith(PATH, true)
})

it('offers no answer that would be refused', async () => {
  await needs([item({ ask: 'mark', blocked: 'it has edits that are not released' })])
  expect(button('Mark as implemented')).toBeUndefined()
  expect(button('Not now')).toBeDefined()
  expect(host.querySelector('a[href="#/doc/x"]')).not.toBeNull()
})

it('undoes a mark a standing order set', async () => {
  const undo = vi.fn()
  await needs([], undo, [{ kind: 'marked', title: 'Redelivery', message: 'DEV-123 is done', path: PATH, team: 'parcels', at: '2026-12-30T10:00:00Z' }])
  await click('Undo')
  expect(undo).toHaveBeenCalledWith(PATH)
  expect(noticeHref({ kind: 'ticket', title: '', message: '', team: 'parcels' })).toBe('#/needs')
})

it('gives the standing order, and takes it back when it is refused', async () => {
  const order = vi.spyOn(api, 'orderMark').mockRejectedValueOnce(new Error('only the owner decides')).mockResolvedValue({ ok: true })
  const doc = { ticket: { on: false }, issue: { payload: 'DEV-123' } } as unknown as Doc
  await act(async () => root.render(<WhenDone doc={doc} path={PATH} />))
  const box = host.querySelector('input')!
  await act(async () => box.click())
  expect(order).toHaveBeenCalledWith(PATH, true)
  expect(box.checked).toBe(false)
  expect(host.textContent).toContain('only the owner decides')
  await act(async () => box.click())
  expect(box.checked).toBe(true)
})
