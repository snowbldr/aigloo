// The wordmark: the word in ice, with snow that settles on the tops of its
// letters. Motion is the Web Animations API, off for reduced motion.

import {
  defs, feDisplacementMap, feMorphology, feTurbulence, filter, g, linearGradient, mask, rect, stop, svg, text
} from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/svgelements.mjs'

const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches

// Snow settles on the tops of the letters while you read.
// The cap is the word nudged up a few pixels with the word itself cut away,
// which leaves exactly the upward-facing edges, roughened into lumps. It is
// shrunk a little before it is roughened, so at rest it hides wholly behind
// the letters and no snow peeks out under them before it rises.
export const makeWordmark = word => {
  const lift = 13
  const capped = text({ class: 'wm-cap', x: 300, y: 128, 'text-anchor': 'middle' }, word)
  const el = svg({ class: 'wordmark', viewBox: '0 0 600 160', role: 'img', 'aria-label': word },
    defs(
      mask({ id: 'not-word', maskUnits: 'userSpaceOnUse', x: 0, y: 0, width: 600, height: 160 },
        rect({ x: 0, y: 0, width: 600, height: 160, fill: '#fff' }),
        text({ class: 'wm-text', x: 300, y: 128, 'text-anchor': 'middle', fill: '#000' }, word)
      ),
      filter({ id: 'lumps', x: '-5%', y: '-20%', width: '110%', height: '140%' },
        feMorphology({ in: 'SourceGraphic', operator: 'erode', radius: 4, result: 'thin' }),
        feTurbulence({ type: 'fractalNoise', baseFrequency: 0.09, numOctaves: 2, seed: 4, result: 't' }),
        feDisplacementMap({ in: 'thin', in2: 't', scale: 7, xChannelSelector: 'R', yChannelSelector: 'G' })
      ),
      linearGradient({ id: 'wm-ice', x1: 0, y1: 0, x2: 0, y2: 1 },
        stop({ offset: '0', 'stop-color': '#d8f0fc' }),
        stop({ offset: '0.6', 'stop-color': '#7fbde2' }),
        stop({ offset: '1', 'stop-color': '#3f86b8' })
      )
    ),
    text({ class: 'wm-text', x: 300, y: 128, 'text-anchor': 'middle', fill: 'url(#wm-ice)' }, word),
    g({ mask: 'url(#not-word)' }, g({ filter: 'url(#lumps)' }, capped))
  )
  const settle = () => {
    if (still()) { capped.setAttribute('transform', `translate(0 ${-lift})`); return }
    capped.animate([{ transform: 'translateY(0)' }, { transform: `translateY(${-lift}px)` }],
      { duration: 9000, delay: 600, easing: 'cubic-bezier(.2,.6,.3,1)', fill: 'both' })
  }
  return { el, settle }
}
