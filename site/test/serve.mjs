// The built site, served below /kalka/ as GitHub Pages does.
import { createServer } from 'node:http'
import { readFile } from 'node:fs/promises'
import { extname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

export const dist = fileURLToPath(new URL('../dist/', import.meta.url))
const types = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.json': 'application/json', '.svg': 'image/svg+xml', '.wasm': 'application/wasm' }
/** slow, when set, sends a file in pieces: slow(path, body, res) says when. */
export const pace = { slow: null }
export const server = createServer(async (req, res) => {
  let path = decodeURIComponent(new URL(req.url, 'http://x').pathname)
  try {
    if (!path.startsWith('/kalka/') || path.includes('..')) throw new Error('outside')
    path = path.slice('/kalka/'.length)
    if (path === '' || path.endsWith('/')) path += 'index.html'
    const body = await readFile(join(dist, path))
    if (await pace.slow?.(path, body, res)) return
    res.writeHead(200, { 'Content-Type': types[extname(path)] ?? 'application/octet-stream' }).end(body)
  } catch {
    res.writeHead(404).end()
  }
})
await new Promise((done) => server.listen(0, '127.0.0.1', done))
export const origin = `http://127.0.0.1:${server.address().port}`
export const at = (page) => `${origin}/kalka/${page}`
