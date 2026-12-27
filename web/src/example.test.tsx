// The examples of the documentation site (site/): a walkthrough below the
// trace, as it is written into the page and as it is edited.
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { expect, it } from 'vitest'
import type { Walkthrough } from './api'
import type { Checked, ExampleData } from './Example'
import { Editor } from './ExampleClient'
import { exampleHTML } from './ExampleServer'

;(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true

const trace = { index: 0, line: 1, end_line: 3, lanes: [], nodes: [], divergences: [], graph: 0 } as unknown as Checked['traces'][0]
const walk = (texts: string[]): Walkthrough => ({
  index: 0,
  line: 9,
  title: 'How it works',
  stops: texts.map((text, i) => ({
    id: `W${i + 1}`,
    text,
    line: 10 + i,
    says: `The story of \`${text}\`.`,
    how: 'Beside the code.',
    shows: [{ ref: 'C1', kind: 'step', id: 'C1', text: 'Find the loans', trace: 0 }],
    without: i ? [{ ref: 'C2', kind: 'step', id: 'C2', text: 'Leave some out', trace: 0 }] : undefined,
    finds: i ? [{ name: 'invariant-unguarded', item: 'N1', text: 'no step guards it', says: 'No step of this plan `guards` this any more', about: 'One email a day' }] : undefined,
  })),
})
const ex: ExampleData = { id: 'x', name: 'reminders.md', text: 'one two', beside: [] }
const checked = (text: string): Checked => ({ lines: '', says: 'no problems', traces: [trace], walkthroughs: text ? [walk(text.split(' '))] : [] })

it('writes every stop into the page, the first one in sight', () => {
  const at = document.createElement('div')
  at.innerHTML = exampleHTML({ ...ex, ...checked(ex.text) })
  expect([...at.querySelectorAll('.ex-stop')].map((s) => [s.querySelector('h4')!.textContent, s.classList.contains('now')])).toEqual([['one W1', true], ['two W2', false]])
  expect(at.querySelector('.walk-find')!.textContent).toContain('any more: One email a day')
  // Nothing here leads into the app, and there is no code to show.
  expect(at.querySelectorAll('.ex-walk a')).toHaveLength(0)
  expect(at.textContent).not.toContain('Beside the code')
  at.innerHTML = exampleHTML({ ...ex, ...checked('') })
  expect(at.querySelector('.ex-walk')).toBeNull()
})

it('goes through the stops while the text is edited', async () => {
  const host = document.createElement('div')
  const root = createRoot(host)
  await act(async () => root.render(<Editor ex={ex} check={(_, text) => checked(text)} close={() => {}} />))
  const now = () => host.querySelector('.ex-stop.now h4')!.textContent
  const press = (name: string) => act(async () => [...host.querySelectorAll('button')].find((b) => b.textContent === name)!.click())
  await press('Back')
  expect(now()).toBe('one W1')
  await press('Next')
  await press('Next')
  expect(now()).toBe('two W2')
  const box = host.querySelector('textarea')!
  const type = (text: string) =>
    act(async () => {
      Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')!.set!.call(box, text)
      box.dispatchEvent(new Event('input', { bubbles: true }))
    })
  // React hears events of what is in the document.
  document.body.append(host)
  await type('three')
  expect(now()).toBe('three W1')
  await type('four five')
  expect(now()).toBe('five W2')
  await act(async () => root.unmount())
  host.remove()
})
