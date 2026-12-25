// Settings, Agents (docs/agents.md): each tool's state and button, the
// commands shown before they run, and the check after each edit.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { AgentsSection } from './Agents'
import { api, type Agents } from './api'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

const tool = (id: string, name: string, state: Agents['tools'][0]['state']) => ({
  id, name, state, connect: [`${id} plugin marketplace add /c/agents`, `${id} plugin install kalka@kalka`], disconnect: [],
})
const agents = (claude: Agents['tools'][0]['state'], more: Partial<Agents> = {}): Agents => ({
  tools: [tool('claude', 'Claude Code', claude), tool('copilot', 'Copilot CLI', 'not-found')], folder: '/c/agents', check_after_edit: false, on_path: true, ...more,
})

let host: HTMLDivElement
let root: Root
beforeEach(() => {
  host = document.createElement('div')
  document.body.appendChild(host)
  root = createRoot(host)
})
afterEach(() => {
  act(() => root.unmount())
  host.remove()
  vi.restoreAllMocks()
})
const show = async (a: Agents) => {
  vi.spyOn(api, 'agents').mockResolvedValue(a)
  await act(async () => root.render(<AgentsSection tick={0} />))
}
const row = (name: string) => host.querySelector(`section[aria-label="${name}"]`)!
const press = async (el: Element, text: string) => act(async () => [...el.querySelectorAll('button')].find((b) => b.textContent === text)!.click())
const checkbox = () => host.querySelector<HTMLInputElement>('input[type=checkbox]')!

it('shows the commands first, and runs them on a second click', async () => {
  const connect = vi.spyOn(api, 'connectAgent').mockResolvedValue(agents('connected'))
  await show(agents('not-connected'))
  expect(row('Claude Code').textContent).toContain('Not connected')
  expect(row('Copilot CLI').textContent).toContain('Not found on this computer')
  expect(row('Copilot CLI').querySelector('button')).toBeNull()
  expect(checkbox().disabled).toBe(true)
  await press(row('Claude Code'), 'Connect')
  expect(connect).not.toHaveBeenCalled()
  expect(row('Claude Code').querySelector('pre')!.textContent).toBe('claude plugin marketplace add /c/agents\nclaude plugin install kalka@kalka')
  await press(row('Claude Code'), 'Connect')
  expect(connect).toHaveBeenCalledWith('claude')
  expect([...row('Claude Code').querySelectorAll('button')].map((b) => b.textContent)).toEqual(['Disconnect'])
  expect(checkbox().disabled).toBe(false)
})

it('turns the check after each edit on, and says what is wrong', async () => {
  const set = vi.spyOn(api, 'checkAfterEdit').mockResolvedValue(agents('connected', { check_after_edit: true }))
  await show(agents('connected', { problem: 'agents run `kalka`, and it is not on your PATH', fix: 'run `kalka path add`' }))
  expect(host.textContent).toContain('When an agent saves a kalka file, it is told the errors at once.')
  expect(host.querySelector('.warn-text')!.textContent).toContain('it is not on your PATH. To fix it, run kalka path add.')
  await act(async () => checkbox().click())
  expect(set).toHaveBeenCalledWith(true)
  expect(checkbox().checked).toBe(true)
})

it('shows what the tool said when connecting fails', async () => {
  vi.spyOn(api, 'connectAgent').mockRejectedValue(new Error('claude plugin install failed:\nturned off here'))
  await show(agents('not-connected'))
  await press(row('Claude Code'), 'Connect')
  await press(row('Claude Code'), 'Connect')
  expect(host.querySelector('.error-box')!.textContent).toContain('turned off here')
})
