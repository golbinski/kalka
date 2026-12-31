// A program for the page is packed with zstd when the site is built, and no
// server has to do it. Browsers unpack zstd for an answer that names it, but
// not for a script, so fzstd does it here.
import { Decompress } from 'fzstd'

/** isPacked tells by its first bytes: a server may have unpacked the file. */
export const isPacked = (first?: Uint8Array) => first?.[0] === 0x28 && first[1] === 0xb5

/** unpacking gives each piece as soon as it can be read. A file that stops
 * in the middle is an error. */
export function unpacking(): TransformStream<Uint8Array, Uint8Array<ArrayBuffer>> {
  let z: Decompress
  let whole = false
  return new TransformStream({
    start(to) {
      z = new Decompress((piece, last) => {
        if (last) whole = true
        if (piece.length > 0) to.enqueue(piece as Uint8Array<ArrayBuffer>)
      })
    },
    transform: (piece) => z.push(piece),
    flush: () => {
      z.push(new Uint8Array(0), true)
      if (!whole) throw new Error('the file is not whole')
    },
  })
}
