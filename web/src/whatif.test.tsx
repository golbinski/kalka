// What if (spec 6.22): the window has the text of kalka what-if, and is
// offered for a document that has a trace.
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { api, type Doc, type Trace } from './api'
import { DocHeader } from './DocHeader'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

let host: HTMLDivElement
let root: Root
beforeEach(() => {
  HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
    this.open = true
  }
  HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) {
    this.open = false
  }
  host = document.createElement('div')
  document.body.appendChild(host)
  root = createRoot(host)
})
afterEach(() => {
  act(() => root.unmount())
  host.remove()
  vi.restoreAllMocks()
})

const doc = (traces: Partial<Trace>[], role = 'owner') =>
  ({ path: '/f/returns.md', rel: 'returns.md', title: 'Returns', role, self: 'ola@library.example', scope: 'personal', rev: '1', sections: [], headings: [], entries: [], problems: [], invariants: [], glossary: { state: 'none', ref: '', terms: [] }, traces, refs: {} }) as unknown as Doc
const buttons = () => [...document.querySelectorAll('button')]
const open = async (d: Doc) => {
  await act(async () => root.render(<DocHeader doc={d} reload={() => {}} />))
  await act(async () => buttons().find((b) => b.textContent?.startsWith('More'))!.click())
  return buttons().find((b) => b.textContent?.startsWith('What if'))
}

it('shows what the command prints, ready to copy', async () => {
  const get = vi.spyOn(api, 'whatIf').mockResolvedValue({ markdown: '# What if: Returns' })
  const item = await open(doc([{ index: 0, errors: [], divergences: [] }]))
  await act(async () => item!.click())
  expect(get).toHaveBeenCalledWith('returns.md')
  expect(document.querySelector('.agent-context')!.textContent).toBe('# What if: Returns')
  expect(document.body.textContent).toContain('The same as kalka what-if returns.md.')
  expect(buttons().map((b) => b.textContent)).toContain('Copy')
})

it('is not there without a trace', async () => {
  expect(await open(doc([]))).toBeUndefined()
})
