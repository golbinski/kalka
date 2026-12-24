// Keywords and finding names on the page, as the file writes them.
import { createContext, useContext, type ReactNode } from 'react'
import { CLASSES, KEYWORDS, plain, type DivergenceClass, type Keyword } from './words'

/** Kw is a keyword, with its help on hover. */
export function Kw({ k }: { k: Keyword }) {
  return (
    <span className="kw" title={KEYWORDS[k]}>
      {k}
    </span>
  )
}

/** Words is a sentence whose `marked` words are quotations of the file. */
export function Words({ text }: { text: string }) {
  return (
    <>
      {text.split('`').map((s, i) =>
        i % 2 ? (
          <span key={i} className="kw">
            {s}
          </span>
        ) : (
          s
        ),
      )}
    </>
  )
}

/** classHelp is a class in a sentence. */
export const classHelp = (c: string) => (c in CLASSES ? plain(CLASSES[c as DivergenceClass]) : undefined)

/** The condition being followed through the trace, and how to follow one. */
export interface Follow {
  name: string
  toggle: (name: string) => void
}
export const FollowContext = createContext<Follow | undefined>(undefined)

/** Condition is a condition's name; selecting it shows the steps that name it. */
export function Condition({ name, title }: { name: string; title?: string }): ReactNode {
  const f = useContext(FollowContext)
  if (!f) return <span className="mono" title={title}>{name}</span>
  const on = f.name === name
  return (
    <button
      type="button"
      className={'cond' + (on ? ' on' : '')}
      aria-pressed={on}
      title={title}
      onClick={(e) => {
        e.stopPropagation()
        f.toggle(name)
      }}
    >
      {name}
    </button>
  )
}
