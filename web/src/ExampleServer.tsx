// Draws an example of the documentation site as HTML while the site is
// built, so that a page needs no JavaScript to show it.
import { renderToStaticMarkup } from 'react-dom/server'
import { Example, Plan, type Checked, type ExampleData } from './Example'

export function exampleHTML(ex: ExampleData & Checked): string {
  return renderToStaticMarkup(
    <Example
      name={ex.name}
      checked={ex}
      bar={
        <span className="ex-edit">
          <span className="muted small">Your text stays in this browser.</span>
          <button type="button" data-edit>
            Edit
          </button>
        </span>
      }
    >
      <Plan text={ex.text} />
    </Example>,
  )
}
