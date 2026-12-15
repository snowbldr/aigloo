// The igloo: a dome of snow blocks seen from the front, drawn as a real
// sphere so blocks curve, shrink toward the edges and catch the light from
// the upper left. Courses spiral up the dome the way a real igloo is laid.
// Every motion here uses the browser's own Web Animations API.

import { fnstate } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fntags.mjs'
import {
  circle, clipPath, defs, ellipse, feColorMatrix, feGaussianBlur, feTurbulence, filter, g,
  linearGradient, path, radialGradient, rect, stop, svg, text, title as svgTitle
} from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/svgelements.mjs'

const VW = 1000
const VH = 640
const CX = 500
const GROUND = 500
const R = 330
const SY = 1.04
const LIGHT = norm([-0.55, 0.62, 0.56])
const EDGES = [0, 10, 19.5, 29, 38.5, 48, 57, 65.5, 73.5, 81]
const DOOR_LON = 47

const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches

function norm (v) { const l = Math.hypot(...v); return v.map(x => x / l) }
const rad = d => d * Math.PI / 180
const point = (lat, lon) => [
  CX + R * Math.cos(rad(lat)) * Math.sin(rad(lon)),
  GROUND - R * SY * Math.sin(rad(lat))
]
const f1 = n => Math.round(n * 10) / 10

// Light on the block's face, 0 (in shadow) to 1 (facing the light).
const shade = (lat, lon) => {
  const n = [Math.cos(rad(lat)) * Math.sin(rad(lon)), Math.sin(rad(lat)), Math.cos(rad(lat)) * Math.cos(rad(lon))]
  return Math.max(0, n[0] * LIGHT[0] + n[1] * LIGHT[1] + n[2] * LIGHT[2])
}

const snowColour = (t, jitter) => {
  const dark = [78, 136, 178]
  const light = [247, 252, 255]
  const k = Math.min(1, Math.max(0, 0.18 + 0.86 * Math.pow(t, 0.85) + jitter))
  return `rgb(${dark.map((d, i) => Math.round(d + (light[i] - d) * k)).join(',')})`
}

// A patch of the sphere between two latitudes and two longitudes.
const patch = (lat0, lat1, lon0, lon1, steps = 8) => {
  const top = []
  const bottom = []
  for (let j = 0; j <= steps; j++) {
    const lon = lon0 + (lon1 - lon0) * j / steps
    top.push(point(lat1, lon))
    bottom.push(point(lat0, lon))
  }
  const pts = top.concat(bottom.reverse())
  return 'M' + pts.map(([x, y]) => `${f1(x)} ${f1(y)}`).join('L') + 'Z'
}

// Small carved marks, one per skill, drawn in a 20 by 20 box around 0,0.
const GLYPHS = {
  evolve: 'M0 0a1.2 1.2 0 1 1 2.4 0a3.4 3.4 0 1 1-6.8 0a5.6 5.6 0 1 1 11.2 0a7.6 7.6 0 1 1-15.2 0',
  'print-coupons': 'M-7 7v-4h4v4zM-2 7v-8h4v8zM3 7v-12h4v12z',
  'print-debug': 'M-1.5-1.5m-5.5 0a5.5 5.5 0 1 0 11 0a5.5 5.5 0 1 0-11 0M2.6 2.6L7.5 7.5',
  fixparty: 'M-7 7L1.5-1.5M1.5-1.5a4.6 4.6 0 1 0 2.4-6l2.6 2.6-1.6 3.6-3.6 1.6-2.6-2.6',
  'before-optimizing': 'M-8 5a8 8 0 0 1 16 0M0 5L4.5-1.5M-6 5h1M5 5h1',
  'grounded-research': 'M0-5v12M0-5c-3-2-6-2-8 0v12c2-2 5-2 8 0c3-2 6-2 8 0v-12c-2-2-5-2-8 0',
  encounter: 'M0-8L7.5 4.5H-7.5ZM0-8V0M-7.5 4.5L0 0L7.5 4.5'
}

// Where the skill blocks sit: a course and a longitude near the front,
// clear of the doorway.
const SLOTS = [[2, -48], [2, -10], [3, -30], [3, 14], [4, -8], [4, 32], [5, -26]]

const blocksOf = () => {
  const out = []
  for (let k = 0; k < EDGES.length - 1; k++) {
    const lat0 = EDGES[k]
    const lat1 = EDGES[k + 1]
    const mid = (lat0 + lat1) / 2
    const n = Math.max(6, Math.round(27 * Math.cos(rad(mid))))
    const step = 360 / n
    const offset = ((k * 0.41) % 1) * step
    const dLat = 0.55
    const dLon = 0.95 / Math.cos(rad(mid))
    for (let i = 0; i < n; i++) {
      const a = -180 + offset + i * step
      const b = a + step
      if (b <= -90 || a >= 90) continue
      const lon0 = Math.max(-90, a + dLon)
      const lon1 = Math.min(90, b - dLon)
      if (lon1 - lon0 < 1) continue
      const lonC = (lon0 + lon1) / 2
      out.push({ k, lat0: lat0 + dLat, lat1: lat1 - dLat, lon0, lon1, lat: mid, lon: lonC, a, b })
    }
  }
  return out
}

export const makeIgloo = ({ skills, rules, chosen }) => {
  const blocks = blocksOf()
  const skillAt = new Map()
  SLOTS.forEach(([k, lon], i) => {
    const hit = blocks.find(b => b.k === k && b.a <= lon && lon < b.b)
    if (hit && skills[i]) skillAt.set(hit, skills[i])
  })

  const layer = g({ class: 'fx' })
  const blockEls = []

  const puff = (x, y, count = 6, spread = 1) => {
    if (still()) return
    for (let i = 0; i < count; i++) {
      const c = circle({ cx: f1(x), cy: f1(y), r: f1(1.4 + Math.random() * 2.8), class: 'powder' })
      layer.append(c)
      const dx = (Math.random() - 0.5) * 46 * spread
      const dy = -(4 + Math.random() * 20) * spread
      c.animate([
        { transform: 'translate(0,0) scale(0.6)', opacity: 0.95 },
        { transform: `translate(${f1(dx * 0.6)}px,${f1(dy)}px) scale(1.4)`, opacity: 0.7, offset: 0.45 },
        { transform: `translate(${f1(dx)}px,${f1(dy * 0.4 + 6)}px) scale(1.9)`, opacity: 0 }
      ], { duration: 700 + Math.random() * 500, easing: 'cubic-bezier(.15,.7,.3,1)' }).finished.then(() => c.remove())
    }
  }

  const pick = (item, el, b) => {
    chosen(item)
    const [x, y] = point(b.lat0, b.lon)
    puff(x, y, 9, 1.2)
    if (!still()) {
      el.animate([{ transform: 'translateY(0)' }, { transform: 'translateY(3px)' }, { transform: 'translateY(0)' }],
        { duration: 260, easing: 'ease-out' })
    }
  }

  const blockEl = b => {
    const skill = skillAt.get(b)
    const t = shade(b.lat, b.lon)
    const d = patch(b.lat0, b.lat1, b.lon0, b.lon1)
    const body = path({ d, fill: snowColour(t, (Math.random() - 0.5) * 0.07), class: 'face' })
    const round = path({ d, class: 'round' })
    if (!skill) {
      const el = g({ class: 'block' }, body, round)
      blockEls.push({ el, b })
      return el
    }
    const [x, y] = point(b.lat, b.lon)
    const squeeze = Math.max(0.25, Math.cos(rad(b.lon)))
    const el = g({
      class: chosen.bindAttr(c => c && c.name === skill.name ? 'block skill chosen' : 'block skill'),
      tabindex: 0,
      role: 'button',
      'aria-label': `${skill.name}: ${skill.line}`,
      onclick: () => pick(skill, el, b),
      onkeydown: e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); pick(skill, el, b) } }
    },
    svgTitle(skill.name),
    body,
    round,
    path({ class: 'glyph-light', d: GLYPHS[skill.name], transform: `translate(${f1(x + 0.8)} ${f1(y + 0.9)}) scale(${f1(squeeze * 1.35)} 1.35)` }),
    path({ class: 'glyph', d: GLYPHS[skill.name], transform: `translate(${f1(x)} ${f1(y)}) scale(${f1(squeeze * 1.35)} 1.35)` })
    )
    blockEls.push({ el, b })
    return el
  }

  // The keystone at the top closes the spiral.
  const capTop = EDGES[EDGES.length - 1] + 0.5
  const capPts = []
  for (let j = 0; j <= 16; j++) capPts.push(point(capTop, -90 + 180 * j / 16))
  const cap = path({ class: 'block face', d: 'M' + capPts.map(([x, y]) => `${f1(x)} ${f1(y)}`).join('L') + `L${f1(CX)} ${f1(GROUND - R * SY)}Z`, fill: snowColour(shade(86, -10), 0) })

  const domeOutline = `M ${CX - R} ${GROUND} A ${R} ${f1(R * SY)} 0 0 1 ${CX + R} ${GROUND} Z`

  // Doorway: a short tunnel with lamplight inside, at the front right.
  const [dx] = point(0, DOOR_LON)
  const doorW = 112
  const doorH = 128
  const tunnel = g({ class: 'tunnel' },
    path({ class: 'tunnel-shell', d: `M ${f1(dx - doorW / 2 - 18)} ${GROUND} v ${-doorH + 56} a ${doorW / 2 + 18} ${doorW / 2 + 22} 0 0 1 ${doorW + 36} 0 v ${doorH - 56} Z` }),
    path({ class: 'tunnel-rim', d: `M ${f1(dx - doorW / 2 - 18)} ${GROUND - doorH + 56} a ${doorW / 2 + 18} ${doorW / 2 + 22} 0 0 1 ${doorW + 36} 0` }),
    path({ class: 'door', d: `M ${f1(dx - doorW / 2 + 6)} ${GROUND} v ${-doorH + 70} a ${doorW / 2 - 6} ${doorW / 2 - 4} 0 0 1 ${doorW - 12} 0 v ${doorH - 70} Z` }),
    ellipse({ class: 'lamp', cx: f1(dx), cy: GROUND - 34, rx: 38, ry: 30 })
  )

  // The base ring: three rule slabs the dome stands on.
  const slabTop = GROUND - 2
  const slabW = 2 * R + 120
  const slabX = CX - slabW / 2
  const third = slabW / 3
  const base = g({ class: 'base' },
    ...rules.map((r, i) => {
      const x = slabX + i * third
      const el = g({
        class: chosen.bindAttr(c => c && c.name === r.name ? 'slab chosen' : 'slab'),
        tabindex: 0,
        role: 'button',
        'aria-label': `${r.name}: ${r.line}`,
        onclick: () => { chosen(r); puff(x + third / 2, slabTop + 8, 10, 1.3) },
        onkeydown: e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); chosen(r); puff(x + third / 2, slabTop + 8, 10, 1.3) } }
      },
      svgTitle(r.name),
      path({ class: 'slab-top', d: `M ${f1(x + 4)} ${slabTop} h ${f1(third - 8)} l ${i === 2 ? -14 : 0} 16 h ${f1(-(third - 8) + (i === 0 ? 14 : 0) + (i === 2 ? 14 : 0))} Z` }),
      rect({ class: 'slab-face', x: f1(x + 4 + (i === 0 ? 14 : 0)), y: slabTop + 16, width: f1(third - 8 - (i === 0 ? 14 : 0) - (i === 2 ? 14 : 0)), height: 46, rx: 3 }),
      text({ class: 'slab-label', x: f1(x + third / 2), y: slabTop + 45, 'text-anchor': 'middle' }, r.name)
      )
      return el
    })
  )

  // Drifts banked against the walls, and a cap of fresh snow on top.
  const drift = g({ class: 'drift' },
    path({ d: `M ${CX - R - 70} ${GROUND + 2} C ${CX - R - 30} ${GROUND - 70} ${CX - R + 70} ${GROUND - 64} ${CX - R + 150} ${GROUND + 2} Z` }),
    path({ d: `M ${CX + R - 60} ${GROUND + 2} C ${CX + R - 20} ${GROUND - 44} ${CX + R + 60} ${GROUND - 56} ${CX + R + 120} ${GROUND + 2} Z` })
  )
  const snowCap = path({ class: 'cap-snow', d: `M ${CX - 92} ${f1(GROUND - R * SY + 26)} C ${CX - 60} ${f1(GROUND - R * SY - 6)} ${CX + 50} ${f1(GROUND - R * SY - 8)} ${CX + 96} ${f1(GROUND - R * SY + 24)} C ${CX + 60} ${f1(GROUND - R * SY + 14)} ${CX + 20} ${f1(GROUND - R * SY + 22)} ${CX - 10} ${f1(GROUND - R * SY + 16)} C ${CX - 40} ${f1(GROUND - R * SY + 22)} ${CX - 70} ${f1(GROUND - R * SY + 18)} ${CX - 92} ${f1(GROUND - R * SY + 26)} Z` })

  const glint = ellipse({ class: 'glint', cx: CX - R * 0.4, cy: GROUND - R * 0.72, rx: 70, ry: 150 })

  const el = svg({ class: 'igloo', viewBox: `0 0 ${VW} ${VH}`, role: 'group', 'aria-label': 'An igloo of snow blocks. The marked blocks are skills and the three slabs underneath are rules: pick one to read about it.' },
    defs(
      clipPath({ id: 'dome-clip' }, path({ d: domeOutline })),
      filter({ id: 'grain', x: 0, y: 0, width: '100%', height: '100%' },
        feTurbulence({ type: 'fractalNoise', baseFrequency: 0.85, numOctaves: 2, seed: 7 }),
        feColorMatrix({ type: 'matrix', values: '0 0 0 0 1  0 0 0 0 1  0 0 0 0 1  0 0 0 0.55 -0.18' })
      ),
      filter({ id: 'soft', x: '-20%', y: '-20%', width: '140%', height: '140%' }, feGaussianBlur({ stdDeviation: 14 })),
      radialGradient({ id: 'lampglow', cx: '50%', cy: '55%', r: '60%' },
        stop({ offset: '0', 'stop-color': '#ffe2a8', 'stop-opacity': '0.95' }),
        stop({ offset: '0.55', 'stop-color': '#ffb466', 'stop-opacity': '0.45' }),
        stop({ offset: '1', 'stop-color': '#ff9a3d', 'stop-opacity': '0' })
      ),
      linearGradient({ id: 'roundfill', x1: 0, y1: 0, x2: 0, y2: 1 },
        stop({ offset: '0', 'stop-color': '#ffffff', 'stop-opacity': '0.55' }),
        stop({ offset: '0.22', 'stop-color': '#ffffff', 'stop-opacity': '0' }),
        stop({ offset: '0.7', 'stop-color': '#0b3a5c', 'stop-opacity': '0' }),
        stop({ offset: '1', 'stop-color': '#0b3a5c', 'stop-opacity': '0.28' })
      ),
      radialGradient({ id: 'form', cx: '36%', cy: '22%', r: '78%' },
        stop({ offset: '0', 'stop-color': '#ffffff', 'stop-opacity': '0.16' }),
        stop({ offset: '0.55', 'stop-color': '#0b3a5c', 'stop-opacity': '0' }),
        stop({ offset: '0.92', 'stop-color': '#082a45', 'stop-opacity': '0.42' }),
        stop({ offset: '1', 'stop-color': '#061f35', 'stop-opacity': '0.6' })
      ),
      linearGradient({ id: 'occlude', x1: 0, y1: 0, x2: 0, y2: 1 },
        stop({ offset: '0.78', 'stop-color': '#0b3a5c', 'stop-opacity': '0' }),
        stop({ offset: '1', 'stop-color': '#0b3a5c', 'stop-opacity': '0.35' })
      ),
      radialGradient({ id: 'snowfield', cx: '50%', cy: '0%', r: '70%' },
        stop({ offset: '0', 'stop-color': '#f3fbff', 'stop-opacity': '0.95' }),
        stop({ offset: '0.45', 'stop-color': '#bfe0f1', 'stop-opacity': '0.5' }),
        stop({ offset: '1', 'stop-color': '#7fb6d6', 'stop-opacity': '0' })
      ),
      radialGradient({ id: 'glintfill' },
        stop({ offset: '0', 'stop-color': '#ffffff', 'stop-opacity': '0.55' }),
        stop({ offset: '1', 'stop-color': '#ffffff', 'stop-opacity': '0' })
      ),
      linearGradient({ id: 'drift', x1: 0, y1: 0, x2: 0, y2: 1 },
        stop({ offset: '0', 'stop-color': '#ffffff' }),
        stop({ offset: '1', 'stop-color': '#b9dcef' })
      ),
      linearGradient({ id: 'ground', x1: 0, y1: 0, x2: 0, y2: 1 },
        stop({ offset: '0', 'stop-color': '#dff1fb', 'stop-opacity': '0.9' }),
        stop({ offset: '1', 'stop-color': '#dff1fb', 'stop-opacity': '0' })
      )
    ),
    ellipse({ class: 'ground-shadow', cx: CX, cy: GROUND + 24, rx: R + 150, ry: 40, filter: 'url(#soft)' }),
    ellipse({ class: 'ground', cx: CX, cy: GROUND + 4, rx: VW * 0.62, ry: 120, fill: 'url(#snowfield)' }),
    base,
    g({ 'clip-path': 'url(#dome-clip)' },
      path({ class: 'mortar', d: domeOutline }),
      ...blocks.map(blockEl),
      cap,
      rect({ class: 'grain', x: CX - R, y: GROUND - R * SY, width: 2 * R, height: R * SY, filter: 'url(#grain)' }),
      rect({ class: 'form', x: CX - R, y: GROUND - R * SY, width: 2 * R, height: R * SY, fill: 'url(#form)' }),
      rect({ class: 'form', x: CX - R, y: GROUND - R * SY, width: 2 * R, height: R * SY, fill: 'url(#occlude)' }),
      glint
    ),
    snowCap,
    drift,
    tunnel,
    layer
  )

  // The build: blocks laid course by course in a spiral, powder puffing
  // where they land, then the lamp is lit.
  const build = () => {
    if (still()) return
    const order = [...blockEls].sort((p, q) => p.b.k - q.b.k || p.b.a - q.b.a)
    const per = 2600 / order.length
    order.forEach(({ el: blk, b }, i) => {
      const anim = blk.animate([
        { transform: 'translateY(-46px)', opacity: 0 },
        { transform: 'translateY(2px)', opacity: 1, offset: 0.8 },
        { transform: 'translateY(0)', opacity: 1 }
      ], { duration: 460, delay: 200 + i * per, easing: 'cubic-bezier(.3,.7,.35,1)', fill: 'backwards' })
      if (i % 3 === 0) anim.finished.then(() => { const [x, y] = point(b.lat0, b.lon); puff(x, y, 4, 0.7) })
    })
    const end = 200 + order.length * per
    cap.animate([{ transform: 'translateY(-60px)', opacity: 0 }, { transform: 'none', opacity: 1 }],
      { duration: 520, delay: end, easing: 'cubic-bezier(.3,.7,.35,1.15)', fill: 'backwards' })
      .finished.then(() => puff(CX, GROUND - R * SY + 30, 14, 1.6))
    snowCap.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 600, delay: end + 450, fill: 'backwards' })
    tunnel.animate([{ opacity: 0, transform: 'translateY(16px)' }, { opacity: 1, transform: 'none' }],
      { duration: 600, delay: end - 300, easing: 'ease-out', fill: 'backwards' })
    base.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 700, delay: 80, fill: 'backwards' })
    // Until the last block is in, the gaps show a faint ghost of the dome,
    // not a solid one.
    el.querySelector('.mortar').animate([{ opacity: 0.12 }, { opacity: 0.12, offset: 0.7 }, { opacity: 1 }],
      { duration: end + 300, fill: 'backwards' })
  }

  // The lamp inside flickers, a little.
  const lamp = tunnel.querySelector('.lamp')
  const flicker = () => {
    if (still()) return
    lamp.animate([
      { opacity: 0.75 }, { opacity: 0.92, offset: 0.2 }, { opacity: 0.7, offset: 0.45 },
      { opacity: 0.88, offset: 0.7 }, { opacity: 0.78 }
    ], { duration: 3200, iterations: Infinity, delay: 3400 })
  }

  // Now and then light slides across the ice, and wind lifts powder off
  // the top of the dome.
  const glintLoop = () => {
    if (still()) return
    glint.animate([
      { transform: 'translateX(-260px) skewX(-12deg)', opacity: 0 },
      { opacity: 1, offset: 0.35 },
      { opacity: 1, offset: 0.65 },
      { transform: `translateX(${R * 1.3}px) skewX(-12deg)`, opacity: 0 }
    ], { duration: 3600, delay: 4200, iterations: Infinity, iterationStart: 0, endDelay: 0, easing: 'ease-in-out' })
  }

  const spindrift = () => {
    if (still() || document.hidden) return
    const n = 22
    for (let i = 0; i < n; i++) {
      const lat = 64 + Math.random() * 20
      const lon = -40 + Math.random() * 50
      const [x, y] = point(lat, lon)
      const c = circle({ cx: f1(x), cy: f1(y), r: f1(0.8 + Math.random() * 1.8), class: 'powder' })
      layer.append(c)
      const run = 160 + Math.random() * 260
      const drop = 30 + Math.random() * 120
      c.animate([
        { transform: 'translate(0,0)', opacity: 0 },
        { transform: `translate(${f1(run * 0.25)}px,${f1(-6 - Math.random() * 14)}px)`, opacity: 0.9, offset: 0.2 },
        { transform: `translate(${f1(run * 0.7)}px,${f1(drop * 0.3)}px)`, opacity: 0.6, offset: 0.65 },
        { transform: `translate(${f1(run)}px,${f1(drop)}px)`, opacity: 0 }
      ], { duration: 1800 + Math.random() * 1400, delay: i * 45, easing: 'cubic-bezier(.3,.1,.6,1)' }).finished.then(() => c.remove())
    }
  }

  let gust = 0
  const start = () => {
    build()
    flicker()
    glintLoop()
    const loop = () => { spindrift(); gust = setTimeout(loop, 6500 + Math.random() * 5500) }
    gust = setTimeout(loop, 4800)
  }

  return { el, start, stop: () => clearTimeout(gust) }
}

export const noneChosen = () => fnstate(null)
