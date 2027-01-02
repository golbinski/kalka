// The page on the website, in each engine that Playwright has and BROWSERS
// names: the bar moves, a sample opens, a download that breaks off
// says so, and an old link shows what it did.
import assert from 'node:assert/strict'
import playwright from 'playwright'
import { at, pace, server } from './serve.mjs'
import { imitate, moved } from './view.mjs'

const program = 'github/kalka.wasm.zst'
const sample = at('github/?repo=golbinski/kalka&path=samples/seastar')

async function engine(name) {
  const browser = await playwright[name].launch(name === 'chromium' && process.env.CHROME ? { executablePath: process.env.CHROME } : name === 'chromium' ? { channel: 'chrome' } : {})
  const trouble = []
  const open = async () => {
    const context = await browser.newContext({ viewport: { width: 1200, height: 800 } })
    await imitate(context, [])
    const page = await context.newPage()
    page.on('pageerror', (e) => trouble.push(e.message))
    return page
  }
  try {
    let go
    const half = new Promise((done) => (go = done))
    pace.slow = async (path, body, res) => {
      if (path !== program) return false
      res.writeHead(200, { 'Content-Type': 'application/octet-stream', 'Content-Length': body.length })
      res.write(body.subarray(0, body.length >> 2))
      await half
      res.end(body.subarray(body.length >> 2))
      return true
    }
    const page = await open()
    await page.goto(sample)
    await page.getByText(/^0\.\d of \d\.\d MB$/).waitFor()
    const bar = await page.getByRole('progressbar', { name: 'Loading kalka' }).evaluate((e) => e.position)
    assert(bar > 0.2 && bar < 0.3, `${name}: the bar is at ${bar}`)
    go()
    await page.locator('.source').getByText('golbinski/kalka, samples/seastar').waitFor()
    await page.goto(sample + '#/doc/read-from-disk.md')
    await page.getByRole('heading', { name: 'Read from the disk' }).first().waitFor()

    pace.slow = async (path, body, res) => {
      if (path !== program) return false
      res.writeHead(200, { 'Content-Length': body.length })
      res.write(body.subarray(0, 500_000), () => setTimeout(() => res.destroy(), 200))
      return true
    }
    const broken = await open()
    await broken.goto(sample)
    await broken.getByRole('alert').getByText('did not load in full').waitFor()
    pace.slow = null
    await broken.getByRole('button', { name: 'Try again' }).click()
    await broken.locator('.source').waitFor()
    await moved(await open(), at)
    assert.deepEqual(trouble, [])
    console.log('ok', name, browser.version())
  } finally {
    pace.slow = null
    await browser.close()
  }
}

try {
  for (const name of (process.env.BROWSERS ?? 'chromium').split(' ')) await engine(name)
} finally {
  server.close()
}
