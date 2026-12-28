// What is wider than the text of a document (spec 11.1): a trace, a table,
// code, a diagram. Inside .wide such a thing starts where the text starts,
// takes the width it needs, and only what does not fit there moves it to
// the left, up to the whole pane. styles.css has the rest.

/** wideStyle is the width of a thing that would like px of it: never less
 * than the text, never more than the pane. */
export function wideStyle(px: number): string {
  return `min(100%, max(var(--text-w, 100%), ${Math.ceil(px)}px))`
}
