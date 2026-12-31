// Runs before the page is drawn. The address says whether a folder is asked
// for: then index.html shows that kalka loads, and the program comes at
// once, beside the page's own script.
if (new URLSearchParams(location.search).get('repo')) {
  document.documentElement.classList.add('opens')
  const l = document.createElement('link')
  l.rel = 'preload'
  l.as = 'fetch'
  // As fetch asks, so that the browser uses the one answer.
  l.crossOrigin = 'anonymous'
  l.href = 'kalka.wasm.zst'
  document.head.append(l)
}
