// Speed probe for list loading. It is on only in a build made with
// VITE_PERF=1 (VITE_PERF=1 mise run build); otherwise every call does nothing.
//
// One run is one list load:
//   fetch  - the List binding call, until its data arrives;
//   render - from the data until the cards are painted (two animation frames).
// The last runs show in a corner badge and stay in window.__perf for scripts.

const enabled = import.meta.env.VITE_PERF === '1'

let badge = null
const runs = []

// listStart begins a run for one list level (games, collections, decks, cards).
export function listStart(level) {
  if (!enabled) {
    return null
  }
  return { level, t0: performance.now(), t1: 0, n: 0 }
}

// listFetched marks the List binding's answer: n items.
export function listFetched(run, n) {
  if (!run) {
    return
  }
  run.t1 = performance.now()
  run.n = n
}

// listRendered is called once the framework has put the cards in the DOM.
// The run ends after two frames, when the browser has painted them.
export function listRendered(run) {
  if (!run || !run.t1) {
    return
  }
  requestAnimationFrame(() =>
    requestAnimationFrame(() => {
      const t2 = performance.now()
      record({
        level: run.level,
        n: run.n,
        fetch: Math.round(run.t1 - run.t0),
        render: Math.round(t2 - run.t1),
        total: Math.round(t2 - run.t0),
      })
    }),
  )
}

function record(entry) {
  runs.push(entry)
  window.__perf = runs
  // eslint-disable-next-line no-console -- the probe's output, for scripts
  console.info('[perf]', JSON.stringify(entry))
  showBadge()
}

function showBadge() {
  if (!badge) {
    badge = document.createElement('div')
    badge.style.cssText =
      'position:fixed;left:8px;bottom:28px;z-index:9999;padding:6px 8px;border-radius:6px;' +
      'font:12px/1.4 monospace;white-space:pre;pointer-events:none;' +
      'background:var(--db-ink);color:var(--db-paper);opacity:0.9'
    document.body.appendChild(badge)
  }
  const lines = runs
    .slice(-5)
    .map(r => `${r.level} n=${r.n}  fetch ${r.fetch}  render ${r.render}  total ${r.total} ms`)
  badge.textContent = ['list speed (VITE_PERF)', ...lines].join('\n')
}
