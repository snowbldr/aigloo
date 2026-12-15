// The wordmark: the word in ice, with snow that settles on the tops of its
// letters. Motion is the Web Animations API, off for reduced motion.

import {
  defs, feComponentTransfer, feFuncA, feGaussianBlur, feMerge, feMergeNode, feMorphology, feOffset, filter, g, linearGradient, mask, rect, stop, svg, text
} from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/svgelements.mjs'

const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches

// Snow settles on the tops of the letters while you read.
// The cap is built from copies of the word, each narrower than the last and
// lifted a little higher, with the word itself cut away. That leaves only
// the upward-facing edges, thickest in the middle of each top and thinning
// to its ends, and a blur cut at half strength rounds the layers into one
// mound. At rest every copy lies on the word, hidden behind it; the lifts
// grow together, so the snow piles up rather than slides in.
const LAYERS = [{ narrow: 0, lift: 5 }, { narrow: 4, lift: 9 }, { narrow: 9, lift: 12 }]

export const makeWordmark = word => {
  const capped = text({ class: 'wm-cap', x: 300, y: 128, 'text-anchor': 'middle' }, word)
  const offsets = LAYERS.map((l, i) => feOffset({ in: `n${i}`, dx: 0, dy: 0, result: `o${i}` }))
  const lay = p => offsets.forEach((o, i) => o.setAttribute('dy', (-LAYERS[i].lift * p).toFixed(2)))
  const el = svg({ class: 'wordmark', viewBox: '0 0 600 160', role: 'img', 'aria-label': word },
    defs(
      mask({ id: 'not-word', maskUnits: 'userSpaceOnUse', x: 0, y: 0, width: 600, height: 160 },
        rect({ x: 0, y: 0, width: 600, height: 160, fill: '#fff' }),
        text({ class: 'wm-text', x: 300, y: 128, 'text-anchor': 'middle', fill: '#000' }, word)
      ),
      filter({ id: 'mound', x: '-5%', y: '-30%', width: '110%', height: '160%' },
        ...LAYERS.map((l, i) => l.narrow
          ? feMorphology({ in: 'SourceGraphic', operator: 'erode', radius: `${l.narrow} 0.5`, result: `n${i}` })
          : feOffset({ in: 'SourceGraphic', dx: 0, dy: 0, result: `n${i}` })),
        ...offsets,
        feMerge(...LAYERS.map((l, i) => feMergeNode({ in: `o${i}` }))),
        feGaussianBlur({ stdDeviation: 2.6, result: 'soft' }),
        feComponentTransfer({ in: 'soft' }, feFuncA({ type: 'linear', slope: 9, intercept: -3.6 }))
      ),
      linearGradient({ id: 'wm-ice', x1: 0, y1: 0, x2: 0, y2: 1 },
        stop({ offset: '0', 'stop-color': '#d8f0fc' }),
        stop({ offset: '0.6', 'stop-color': '#7fbde2' }),
        stop({ offset: '1', 'stop-color': '#3f86b8' })
      )
    ),
    text({ class: 'wm-text', x: 300, y: 128, 'text-anchor': 'middle', fill: 'url(#wm-ice)' }, word),
    g({ mask: 'url(#not-word)' }, g({ filter: 'url(#mound)' }, capped))
  )
  // Filter attributes cannot be driven by element.animate, so the pile
  // grows frame by frame, easing out over nine seconds.
  const settle = () => {
    if (still()) { lay(1); return }
    const start = performance.now() + 600
    const step = now => {
      const t = Math.min(1, Math.max(0, (now - start) / 9000))
      lay(1 - Math.pow(1 - t, 3))
      if (t < 1) requestAnimationFrame(step)
    }
    requestAnimationFrame(step)
  }
  return { el, settle }
}
