// Packs a file with zstd, which Go's standard library cannot write:
// node pack.mjs <file> <packed>.
import { readFileSync, writeFileSync } from 'node:fs'
import { constants as c, zstdCompressSync } from 'node:zlib'

if (!zstdCompressSync) throw new Error('this Node has no zstd; it takes Node 24')
const [from, to] = process.argv.slice(2)
const raw = readFileSync(from)
// The window is 2 MB: fzstd, which unpacks this in the page, moves it once
// for each block. The largest it takes saves 17 kB and takes twice as long.
const params = { [c.ZSTD_c_compressionLevel]: 22, [c.ZSTD_c_windowLog]: 21 }
writeFileSync(to, zstdCompressSync(raw, { pledgedSrcSize: raw.length, params }))
