// A small line diff, to show how an earlier copy differs from the text now.

/** A line of the two texts together: in both, only in the earlier copy, or
 * only in the text now. */
export interface DiffLine {
  op: 'same' | 'earlier' | 'now'
  text: string
}

// Beyond this the middle is shown as replaced as a whole.
const MOST = 4_000_000

const lines = (s: string) => s.replace(/\r\n/g, '\n').replace(/\n$/, '').split('\n')

/** lineDiff compares earlier with now by their longest common lines. */
export function lineDiff(earlier: string, now: string): DiffLine[] {
  const a = lines(earlier)
  const b = lines(now)
  let start = 0
  while (start < a.length && start < b.length && a[start] === b[start]) start++
  let end = 0
  while (end < a.length - start && end < b.length - start && a[a.length - 1 - end] === b[b.length - 1 - end]) end++
  const x = a.slice(start, a.length - end)
  const y = b.slice(start, b.length - end)
  const same = (text: string): DiffLine => ({ op: 'same', text })
  const out: DiffLine[] = a.slice(0, start).map(same)
  let i = 0
  let j = 0
  if (x.length * y.length <= MOST) {
    // len[p][q] is how many lines x from p and y from q have in common.
    const len = Array.from({ length: x.length + 1 }, () => new Int32Array(y.length + 1))
    for (let p = x.length - 1; p >= 0; p--) {
      for (let q = y.length - 1; q >= 0; q--) len[p][q] = x[p] === y[q] ? len[p + 1][q + 1] + 1 : Math.max(len[p + 1][q], len[p][q + 1])
    }
    while (i < x.length && j < y.length) {
      if (x[i] === y[j]) {
        out.push(same(x[i]))
        i++
        j++
      } else if (len[i + 1][j] >= len[i][j + 1]) out.push({ op: 'earlier', text: x[i++] })
      else out.push({ op: 'now', text: y[j++] })
    }
  }
  while (i < x.length) out.push({ op: 'earlier', text: x[i++] })
  while (j < y.length) out.push({ op: 'now', text: y[j++] })
  return out.concat(a.slice(a.length - end).map(same))
}
