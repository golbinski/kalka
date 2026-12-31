// @ts-expect-error the project has no types of Node
import { zstdCompressSync } from 'node:zlib'
import { expect, it } from 'vitest'
import { isPacked, unpacking } from './unpack'

const raw = new Uint8Array(400_000).map((_, i) => (i * i) >> 7)
const packed = new Uint8Array(zstdCompressSync(raw))

const same = (b: Uint8Array) => b.length === raw.length && b.every((x, i) => x === raw[i])

async function unpack(b: Uint8Array, step: number): Promise<Uint8Array> {
  const source = new ReadableStream<Uint8Array>({
    start(to) {
      for (let i = 0; i < b.length; i += step) to.enqueue(b.subarray(i, i + step))
      to.close()
    },
  })
  const out: number[] = []
  const r = source.pipeThrough(unpacking()).getReader()
  for (let p = await r.read(); !p.done; p = await r.read()) for (const x of p.value) out.push(x)
  return new Uint8Array(out)
}

it('unpacks what arrives in pieces of any size, and says when some is missing', async () => {
  expect(isPacked(packed)).toBe(true)
  expect(isPacked(new Uint8Array([0, 0x61, 0x73, 0x6d]))).toBe(false)
  expect(isPacked(undefined)).toBe(false)
  for (const step of [7, 1000, 65536, packed.length]) expect(same(await unpack(packed, step)), `${step} bytes at a time`).toBe(true)
  for (const cut of [2, packed.length >> 1, packed.length - 1]) await expect(unpack(packed.subarray(0, cut), 1000)).rejects.toThrow()
})
