import { describe, expect, it } from 'vitest'
import { render } from './markdown'
import { wideStyle } from './wide'

// What is wider than the text of a document (spec 11.1).
describe('a wide thing in a document', () => {
  it('is never less than the text and never more than the pane', () => {
    expect(wideStyle(812.4)).toBe('min(100%, max(var(--text-w, 100%), 813px))')
  })
  it('is a table or code, each in a box of its own; a paragraph is not', () => {
    const boxes = (md: string) => (render(md).match(/<div class="wide">/g) ?? []).length
    expect(boxes('Some text.\n\n- one\n- two')).toBe(0)
    expect(boxes('| a |\n|---|\n| 1 |')).toBe(1)
    expect(boxes('```go\nx := 1\n```\n\n```\nplain\n```')).toBe(2)
    expect(render('| a |\n|---|\n| 1 |')).toMatch(/<div class="table-box"><table>[\s\S]*<\/table><\/div><\/div>/)
  })
})
