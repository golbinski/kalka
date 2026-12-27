// Prints slides.html to kalka-presentation.pdf, with the browser of the
// site's tests (npm ci in site/; CHROME names another one):
//
//	node docs/presentation/print.mjs
import { createRequire } from 'node:module'
import { fileURLToPath } from 'node:url'

const here = (name) => new URL(name, import.meta.url)
const { chromium } = createRequire(here('../../site/package.json'))('playwright')
const browser = await chromium.launch(process.env.CHROME ? { executablePath: process.env.CHROME } : { channel: 'chrome' })
const page = await browser.newPage({ viewport: { width: 1280, height: 720 } })
await page.goto(here('slides.html').href)
// A slide does not show what does not fit.
const over = await page.$$eval('section', (all) => all.filter((s) => s.scrollHeight > s.clientHeight || s.scrollWidth > s.clientWidth).map((s) => s.id))
if (over.length > 0) throw new Error('too much on ' + over.join(', '))
await page.pdf({ path: fileURLToPath(here('kalka-presentation.pdf')), preferCSSPageSize: true, printBackground: true, tagged: true })
await browser.close()
