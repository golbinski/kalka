// The program of the page and a kalka on the machine are asked the same about
// one folder, and must answer the same.
import assert from 'node:assert/strict'
import { execFileSync, spawn } from 'node:child_process'
import { mkdtemp, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { createInterface } from 'node:readline'
import { fileURLToPath } from 'node:url'
import { imitate } from './view.mjs'

const root = fileURLToPath(new URL('../../', import.meta.url))
const folder = 'samples/seastar'

/** onMachine starts kalka open on the folder and asks it. */
async function onMachine(tmp) {
  const kalka = join(tmp, 'kalka')
  execFileSync('go', ['build', '-o', kalka, './cmd/kalka'], { cwd: root })
  const run = spawn(kalka, ['open', folder, '--print', '--standalone'], { cwd: root, env: { ...process.env, KALKA_CONFIG_DIR: join(tmp, 'config') } })
  let page
  for await (const line of createInterface({ input: run.stdout })) if ((page = line.match(/http:\/\/\S+/)?.[0])) break
  const cookie = (await fetch(page, { redirect: 'manual' })).headers.getSetCookie().map((c) => c.split(';')[0]).join('; ')
  return {
    stop: () => run.kill(),
    ask: async (method, path) => {
      const r = await fetch(new URL(path, page), { method, headers: { cookie, origin: new URL(page).origin, 'content-type': 'application/json' }, ...(method === 'POST' && { body: '{}' }) })
      return { status: r.status, text: await r.text() }
    },
  }
}

/** inPage opens the folder in the page, and asks its program. */
async function inPage(browser, at) {
  const context = await browser.newContext()
  await imitate(context, [])
  const page = await context.newPage()
  // The page takes the program through this function, once.
  await page.addInitScript(() => {
    let take
    Object.defineProperty(globalThis, 'kalkaReady', { get: () => take && ((p) => take((globalThis.program = p))), set: (f) => (take = f) })
  })
  await page.goto(at('github/?repo=golbinski/kalka&path=' + folder))
  await page.locator('.source').waitFor()
  return { stop: () => context.close(), ask: (method, path) => page.evaluate(([m, p]) => globalThis.program.call(m, p, ''), [method, path]) }
}

export async function sameAnswers({ browser, at, test }) {
  await test('view: the page answers as a kalka on the machine does', async () => {
    const tmp = await mkdtemp(join(tmpdir(), 'kalka-answers-'))
    const machine = await onMachine(tmp)
    const page = await inPage(browser, at)
    try {
      const plain = (text) => JSON.stringify(JSON.parse(text, alike), null, 1)
      const same = async (method, path) => {
        const [a, b] = [await page.ask(method, path), await machine.ask(method, path)]
        assert.equal(plain(a.text), plain(b.text), `${method} ${path}`)
        assert.equal(a.status, b.status, `${method} ${path}`)
        return JSON.parse(a.text)
      }
      let documents = 0
      for (const list of ['blueprints', 'domains']) {
        for (const d of await same('GET', '/api/' + list)) {
          documents++
          const path = '?path=' + encodeURIComponent(d.rel)
          for (const what of ['doc', 'context', 'what-if', 'graph', 'domain-impact']) await same('GET', `/api/${what}${path}`)
          await same('GET', `/api/context${path}&full=1`)
        }
      }
      assert(documents > 1)
      for (const path of ['status', 'seeds', 'issues', 'waiting', 'unread', 'rules', 'doc?path=nothing.md', 'doc?v=x', 'graph?id=nobody', 'nothing']) await same('GET', '/api/' + path)
      await same('POST', '/api/entries')
    } finally {
      await page.stop()
      machine.stop()
      await rm(tmp, { recursive: true, force: true })
    }
  })
}

// What differs: where the folder came from and when, and what became of the
// references to code. The page reads them from GitHub, kalka with a plugin,
// and there is none here.
function alike(key, v) {
  if (['modified', 'activity', 'source', 'refs'].includes(key)) return undefined
  if (Array.isArray(v)) {
    const rest = v.filter((x) => x?.class !== 'unresolved' && x !== 'divergence:unresolved')
    return rest.length > 0 || v.length === 0 ? rest : undefined
  }
  // The system's words for a missing file, which the page's Go writes large.
  if (key === 'error') v = v.replace('No such file', 'no such file')
  return typeof v === 'string' ? v.replaceAll(root + folder, '<folder>').replaceAll('/seastar', '<folder>') : v
}
