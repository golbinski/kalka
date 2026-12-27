// An example of the documentation site that is being edited: the text in a
// box, and the drawing and the findings after each change.
import { useEffect, useRef, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { Example, type Checked, type ExampleData } from './Example'

export type Check = (name: string, text: string, beside: string[]) => Checked

/** editExample puts the editable example in the place of the drawn one.
 * close is called after Reset, to show the drawn one again. */
export function editExample(at: HTMLElement, ex: ExampleData, check: Check, close: () => void): void {
  const root = createRoot(at)
  root.render(
    <Editor
      ex={ex}
      check={check}
      close={() => {
        root.unmount()
        close()
      }}
    />,
  )
}

export function Editor({ ex, check, close }: { ex: ExampleData; check: Check; close: () => void }) {
  const [text, setText] = useState(ex.text)
  const [checked, setChecked] = useState(() => check(ex.name, ex.text, ex.beside))
  const [at, setAt] = useState<Record<number, number>>({})
  const box = useRef<HTMLTextAreaElement>(null)
  useEffect(() => box.current?.focus({ preventScroll: true }), [])
  return (
    <Example
      name={ex.name}
      checked={checked}
      at={at}
      go={(w, by) => setAt((a) => ({ ...a, [w]: Math.min(a[w] ?? 0, (checked.walkthroughs.find((x) => x.index === w)?.stops.length ?? 1) - 1) + by }))}
      bar={
        <span className="ex-edit">
          <span className="muted small">Your text stays in this browser.</span>
          <button type="button" onClick={close}>
            Reset
          </button>
        </span>
      }
    >
      <textarea
        ref={box}
        className="ex-text"
        aria-label="The plan, to edit"
        spellCheck={false}
        rows={text.split('\n').length + 1}
        value={text}
        onChange={(e) => {
          setText(e.target.value)
          setChecked(check(ex.name, e.target.value, ex.beside))
        }}
      />
    </Example>
  )
}
