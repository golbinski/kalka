// A small action menu (spec 11.1): "More" on a blueprint, "⋯" on a team
// member. A button that opens a list of actions, each with an optional line
// of consequence; Up and Down move, Escape closes and returns to the
// button, a click outside closes it. Destructive items come last, in red,
// after a separator.
import { useEffect, useRef, useState, type CSSProperties, type ReactNode, type RefObject } from 'react'
import { act, type ActionId } from './actions'

export interface MenuItem {
  label: string
  sub?: string
  danger?: boolean
  /** Draw a separator above the item. */
  sep?: boolean
  /** A heading above the item, over it and those that follow. */
  head?: string
  /** One of several choices, and whether it is the one in force. */
  checked?: boolean
  /** The action this item carries, for the parity check. */
  action?: ActionId
  onSelect: () => void
}

export function Menu({ label, items, title, className = '' }: { label: ReactNode; items: MenuItem[]; title?: string; className?: string }) {
  const [open, setOpen] = useState(false)
  const box = useRef<HTMLDivElement>(null)
  const button = useRef<HTMLButtonElement>(null)
  if (items.length === 0) return null
  return (
    <div className={'menu ' + className} ref={box}>
      <button ref={button} type="button" aria-expanded={open} aria-haspopup="true" aria-label={title} title={title} onClick={() => setOpen(!open)}>
        {label}
      </button>
      {open && (
        <MenuList
          items={items}
          within={box}
          onClose={(back) => {
            setOpen(false)
            if (back) button.current?.focus()
          }}
        />
      )}
    </div>
  )
}

/** MenuList is the open list. It closes on a choice, on a click outside of
 * within, and on Escape, which says to go back to where it was opened. */
export function MenuList({ items, within, style, onClose }: { items: MenuItem[]; within?: RefObject<HTMLElement | null>; style?: CSSProperties; onClose: (back: boolean) => void }) {
  const list = useRef<HTMLDivElement>(null)
  const close = useRef(onClose)
  close.current = onClose
  useEffect(() => {
    const box = within ?? list
    const outside = (e: MouseEvent) => {
      if (box.current && !box.current.contains(e.target as Node)) close.current(false)
    }
    document.addEventListener('mousedown', outside)
    list.current?.querySelector<HTMLElement>('button')?.focus()
    return () => document.removeEventListener('mousedown', outside)
  }, [within])
  const onKey = (e: React.KeyboardEvent) => {
    if (e.key === 'Escape') {
      e.preventDefault()
      e.stopPropagation()
      close.current(true)
      return
    }
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
    const all = [...(list.current?.querySelectorAll<HTMLElement>('button') ?? [])]
    e.preventDefault()
    e.stopPropagation()
    const i = all.indexOf(document.activeElement as HTMLElement)
    all[e.key === 'ArrowDown' ? (i + 1) % all.length : (i - 1 + all.length) % all.length]?.focus()
  }
  return (
    <div className="menu-list" ref={list} style={style} onKeyDown={onKey}>
      {items.map((it, i) => (
        <div key={i}>
          {it.sep && <hr />}
          {it.head && <div className="menu-head">{it.head}</div>}
          <button
            type="button"
            className={'menu-item' + (it.danger ? ' danger-text' : '') + (it.checked === undefined ? '' : ' choice')}
            aria-pressed={it.checked}
            {...(it.action ? act(it.action) : {})}
            onClick={() => {
              close.current(false)
              it.onSelect()
            }}
          >
            {it.label}
            {it.sub && <span className="menu-sub">{it.sub}</span>}
          </button>
        </div>
      ))}
    </div>
  )
}
