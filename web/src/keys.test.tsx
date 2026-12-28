// @vitest-environment jsdom
// The keyboard in the switcher and in a menu (spec 11.1): Up and Down move,
// Escape closes and returns to the button.
import { act, type ReactElement } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { api, type Team } from './api'
import { Menu } from './Menu'
import { Switcher } from './Switcher'
;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

let host: HTMLDivElement
let root: Root
beforeEach(() => {
  host = document.createElement('div')
  document.body.appendChild(host)
  root = createRoot(host)
  vi.spyOn(api, 'projects').mockResolvedValue([])
})
afterEach(() => {
  act(() => root.unmount())
  host.remove()
  vi.restoreAllMocks()
})

const press = (key: string) => act(async () => void document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true })))
const noop = () => {}
const focused = () => document.activeElement!.textContent

async function walk(el: ReactElement, first: string, next: string) {
  await act(async () => root.render(el))
  const button = host.querySelector('button')!
  await act(async () => button.click())
  expect(focused()).toBe(first)
  await press('ArrowDown')
  expect(focused()).toBe(next)
  await press('ArrowUp')
  expect(focused()).toBe(first)
  // Up from the first goes to the last.
  await press('ArrowUp')
  expect(focused()).not.toBe(first)
  await press('ArrowDown')
  expect(focused()).toBe(first)
  await press('Escape')
  expect(button.getAttribute('aria-expanded')).toBe('false')
  expect(document.activeElement).toBe(button)
}

it('moves through a menu', () =>
  walk(
    <Menu
      label="More"
      items={[
        { label: 'Archive', onSelect: () => {} },
        { label: 'Split off a seed…', onSelect: () => {} },
        { label: 'Delete for the team…', onSelect: () => {} },
      ]}
    />,
    'Archive',
    'Split off a seed…',
  ))

it('moves through the switcher', () =>
  walk(<Switcher teams={[{ team: 'a'.repeat(64), name: 'lending' }, { team: 'b'.repeat(64), name: 'returns' }] as Team[]} joins={[]} scope="personal" where="Personal" folders={[]} onFolders={noop} onCreated={noop} />, 'Personal', 'lending'))
