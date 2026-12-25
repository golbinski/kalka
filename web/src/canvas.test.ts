// What is kept in sight on a canvas (spec 11.1).
import { expect, it } from 'vitest'
import { beside } from './Canvas'
import { scrollWithin } from './util'

const area = { w: 1000, h: 600 }
const side = { x: 600, y: 12, w: 388, h: 500 }

it('moves a box clear of the panel, no further than needed', () => {
  const at = { x: 0, y: 0, s: 1 }
  expect(beside(at, { x: 300, y: 50, w: 380, h: 400 }, area, [side], 12)).toEqual({ s: 1, x: 584 - 680, y: 0 })
  expect(beside(at, { x: 100, y: 50, w: 380, h: 400 }, area, [side], 12)).toEqual(at)
  // A panel on the left, and a scaled drawing.
  expect(beside({ x: 0, y: 0, s: 0.5 }, { x: 100, y: 200, w: 400, h: 100 }, area, [{ x: 12, y: 12, w: 340, h: 300 }], 12).x).toBe(368 - 50)
})

it('stays above a panel across the area', () => {
  const low = { x: 12, y: 300, w: 976, h: 288 }
  expect(beside({ x: 0, y: 0, s: 1 }, { x: 100, y: 200, w: 400, h: 200 }, area, [low], 12)).toEqual({ s: 1, x: 0, y: -120 })
})

it('leaves a direction in which the box does not fit', () => {
  expect(beside({ x: 5, y: 7, s: 1 }, { x: 300, y: 50, w: 380, h: 900 }, area, [side], 12)).toEqual({ s: 1, x: 584 - 680, y: 7 })
  expect(beside({ x: 5, y: 7, s: 1 }, { x: 0, y: 50, w: 900, h: 100 }, area, [side], 12)).toEqual({ s: 1, x: 5, y: 7 })
})

it('scrolls a list to a row, and nothing else', () => {
  const at = (top: number, bottom: number) => ({ scrollTop: 100, getBoundingClientRect: () => ({ top, bottom }) }) as unknown as HTMLElement
  const after = (row: [number, number]) => {
    const box = at(0, 200)
    scrollWithin(box, at(...row))
    return box.scrollTop
  }
  expect(after([50, 80])).toBe(100)
  expect(after([230, 260])).toBe(168)
  expect(after([-40, -10])).toBe(52)
  expect(after([150, 500])).toBe(242) // taller than the list: its top
})
