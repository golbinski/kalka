// Puts the drawn examples into the pages. Each is a shadow root written in
// the HTML, so the app's styles and the site's do not touch each other,
// and it shows without JavaScript.
import { defineMiddleware } from 'astro:middleware'
import { exampleHTML } from '../../web/src/ExampleServer'
import type { Checked, ExampleData } from '../../web/src/Example'
import list from './generated/examples.json'

const examples = new Map((list as unknown as (ExampleData & Checked)[]).map((e) => [e.id, e]))
const escape = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/"/g, '&quot;')

export const onRequest = defineMiddleware(async (_, next) => {
  const page = await next()
  if (!page.headers.get('content-type')?.includes('text/html')) return page
  const html = (await page.text()).replace(/<kalka-example data-id="([^"]*)">\s*<\/kalka-example>/g, (_, id: string) => {
    const ex = examples.get(id)
    if (!ex) throw new Error(`there is no example ${id}`)
    const data = JSON.stringify({ id: ex.id, name: ex.name, text: ex.text, beside: ex.beside }).replace(/</g, '\\u003c')
    // What is outside the template is not shown; the search finds it.
    return (
      `<kalka-example role="group" aria-label="Example: ${escape(ex.name)}"><template shadowrootmode="open">` +
      `<link rel="stylesheet" href="${import.meta.env.BASE_URL.replace(/\/$/, '')}/example.css"><link rel="stylesheet" href="${import.meta.env.BASE_URL.replace(/\/$/, '')}/frame.css">` +
      `<div class="ex-drawn">${exampleHTML(ex)}</div><div class="ex-live" hidden></div><script type="application/json">${data}</script></template><code>${escape(ex.text)}</code></kalka-example>`
    )
  })
  return new Response(html, { status: page.status, headers: page.headers })
})
