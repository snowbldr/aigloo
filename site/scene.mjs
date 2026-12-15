// The scene the story builds: a snowfield, then a block cut from it, then an
// igloo rising course by course, one crack found and mended, and at last the
// lamp lit inside. The snow's texture and light come from SVG lighting
// filters; every motion is the browser's Web Animations API.

import {
  circle, clipPath, defs, ellipse, feColorMatrix, feComponentTransfer, feComposite, feFuncB, feFuncG, feFuncR, feDiffuseLighting, feDisplacementMap,
  feDistantLight, feGaussianBlur, feSpecularLighting, feTurbulence, filter, g, linearGradient, mask,
  path, radialGradient, rect, stop, svg, text
} from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/svgelements.mjs'

const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches
const rad = d => d * Math.PI / 180
const f1 = n => Math.round(n * 10) / 10

// A seeded random, so the blocks are the same shape on every visit.
const seeded = seed => () => { seed = (seed * 16807) % 2147483647; return (seed - 1) / 2147483646 }

// The filter that turns flat shapes into packed snow: brightness of the
// shape is its height, softened into a bevel, roughened with noise, lit from
// the upper left, with a glitter of tiny facets on top.
const snowFilter = (id, { bevel = 2.4, rough = 0.22, depth = 7, light = '#eef8ff', seed = 3 } = {}) =>
  filter({ id, x: '-5%', y: '-5%', width: '110%', height: '110%', 'color-interpolation-filters': 'sRGB' },
    feColorMatrix({ in: 'SourceGraphic', type: 'matrix', values: '0 0 0 0 0  0 0 0 0 0  0 0 0 0 0  0.33 0.33 0.33 0 0', result: 'lum' }),
    feGaussianBlur({ in: 'lum', stdDeviation: bevel, result: 'bevel' }),
    feTurbulence({ type: 'fractalNoise', baseFrequency: 0.045, numOctaves: 4, seed, result: 'noise' }),
    feComposite({ in: 'bevel', in2: 'noise', operator: 'arithmetic', k2: 1, k3: rough, k4: -rough / 2, result: 'height' }),
    feDiffuseLighting({ in: 'height', surfaceScale: depth, diffuseConstant: 1.08, 'lighting-color': light, result: 'diffuse' },
      feDistantLight({ azimuth: 225, elevation: 42 })
    ),
    feTurbulence({ type: 'fractalNoise', baseFrequency: 0.9, numOctaves: 1, seed: seed + 6, result: 'fine' }),
    feSpecularLighting({ in: 'fine', surfaceScale: 2.2, specularConstant: 0.75, specularExponent: 28, 'lighting-color': '#ffffff', result: 'spec' },
      feDistantLight({ azimuth: 225, elevation: 55 })
    ),
    feComposite({ in: 'diffuse', in2: 'spec', operator: 'arithmetic', k2: 1, k3: 0.32, result: 'lit' }),
    // Grey light into snow: shadows go glacier blue, highlights stay white.
    feComponentTransfer({ in: 'lit', result: 'snow' },
      feFuncR({ type: 'table', tableValues: '0.05 0.32 0.78 1' }),
      feFuncG({ type: 'table', tableValues: '0.16 0.5 0.88 1' }),
      feFuncB({ type: 'table', tableValues: '0.3 0.68 0.95 1' })
    ),
    feComposite({ in: 'snow', in2: 'SourceAlpha', operator: 'in' })
  )

// ------------------------------------------------------------------ geometry

const VW = 800
const VH = 640
const CX = 430
const GROUND = 520
const R = 232
const SY = 1.02
const EDGES = [0, 11, 21.5, 32, 42, 51.5, 60.5, 69, 77]
const point = (lat, lon) => [CX + R * Math.cos(rad(lat)) * Math.sin(rad(lon)), GROUND - R * SY * Math.sin(rad(lat))]

// One hand-cut block on the dome: its corners wander a little and its
// edges are not quite straight.
const blockPath = (b, rnd) => {
  const j = () => (rnd() - 0.5) * 0.9
  const lat0 = b.lat0 + j() * 0.6
  const lat1 = b.lat1 + j() * 0.6
  const lon0 = b.lon0 + j()
  const lon1 = b.lon1 + j()
  const steps = 7
  const pts = []
  for (let i = 0; i <= steps; i++) pts.push(point(lat1 + j() * 0.25, lon0 + (lon1 - lon0) * i / steps))
  for (let i = steps; i >= 0; i--) pts.push(point(lat0 + j() * 0.25, lon0 + (lon1 - lon0) * i / steps))
  return 'M' + pts.map(([x, y]) => `${f1(x)} ${f1(y)}`).join('L') + 'Z'
}

const domeBlocks = () => {
  const out = []
  for (let k = 0; k < EDGES.length - 1; k++) {
    const lat0 = EDGES[k]
    const lat1 = EDGES[k + 1]
    const mid = (lat0 + lat1) / 2
    const n = Math.max(6, Math.round(24 * Math.cos(rad(mid))))
    const step = 360 / n
    const offset = ((k * 0.43) % 1) * step
    const gLat = 0.85
    const gLon = 1.25 / Math.cos(rad(mid))
    for (let i = 0; i < n; i++) {
      const a = -180 + offset + i * step
      const b = a + step
      if (b <= -92 || a >= 92) continue
      const lon0 = Math.max(-92, a + gLon)
      const lon1 = Math.min(92, b - gLon)
      if (lon1 - lon0 < 1.5) continue
      out.push({ k, lat0: lat0 + gLat, lat1: lat1 - gLat, lon0, lon1, lon: (lon0 + lon1) / 2 })
    }
  }
  // Laid as a spiral: course by course, left to right.
  return out.sort((p, q) => p.k - q.k || p.lon - q.lon)
}

// ------------------------------------------------------------------ the bears

// A polar bear seen from the side, facing right, standing on y = 0. The
// legs are separate so they can walk.
const BODY = 'M-46 -22C-48 -37 -30 -45 -10 -43C8 -45 22 -41 30 -33C35 -31 39 -31 43 -30C49 -30 55 -27 58 -23C60 -20 57 -17 52 -17C46 -17 41 -16 37 -14C31 -10 26 -12 20 -12L-30 -12C-40 -12 -46 -15 -46 -22Z'
const LEGS = [-37, -27, 14, 24]

const makeBear = (scale, stride) => {
  const legs = LEGS.map((x, i) => {
    const leg = path({ class: 'bear-leg', d: `M${x - 4.5} -16h9v13.5q0 2.5 -2.5 2.5h-4q-2.5 0 -2.5 -2.5Z` })
    leg.style.transformBox = 'fill-box'
    leg.style.transformOrigin = '50% 0'
    leg.dataset.phase = (i % 2) ^ (i > 1 ? 1 : 0)
    return leg
  })
  const body = g({ class: 'bear-body' },
    path({ class: 'bear-fur', d: BODY }),
    path({ class: 'bear-shade', d: 'M-44 -20C-40 -14 -30 -12 -20 -12L20 -12C26 -12 30 -11 34 -14C24 -18 -20 -16 -44 -20Z' }),
    circle({ class: 'bear-ear', cx: 39, cy: -31, r: 2.6 }),
    circle({ class: 'bear-eye', cx: 49, cy: -25.5, r: 1.1 }),
    circle({ class: 'bear-nose', cx: 57.4, cy: -21.5, r: 1.5 })
  )
  const flip = g({ class: 'bear-flip' }, ...legs, body)
  flip.style.transformBox = 'fill-box'
  flip.style.transformOrigin = 'center'
  const sized = g({ transform: `scale(${scale})` }, flip)
  const walk = () => {
    if (still()) return
    legs.forEach(leg => {
      const a = leg.dataset.phase === '1' ? 1 : -1
      leg.animate([{ transform: `rotate(${18 * a}deg)` }, { transform: `rotate(${-18 * a}deg)` }, { transform: `rotate(${18 * a}deg)` }],
        { duration: stride, iterations: Infinity, easing: 'ease-in-out' })
    })
    body.animate([{ transform: 'translateY(0)' }, { transform: 'translateY(-0.8px)' }, { transform: 'translateY(0)' }],
      { duration: stride / 2, iterations: Infinity, easing: 'ease-in-out' })
  }
  return { sized, flip, walk }
}

// A mother and two cubs crossing the far ridge and coming back, now and
// then pausing.
const makeBears = (y) => {
  const CROSS = 110000
  const family = [
    { scale: 0.95, stride: 1150, lag: 0, dy: 0 },
    { scale: 0.5, stride: 640, lag: 3400, dy: 3 },
    { scale: 0.44, stride: 600, lag: 5600, dy: -2 }
  ].map(m => ({ ...m, ...makeBear(m.scale, m.stride) }))
  const groups = family.map(m => g({ class: 'bear', transform: `translate(-120 ${y + m.dy})` }, m.sized))
  const start = () => {
    if (still()) {
      groups.forEach((gr, i) => gr.setAttribute('transform', `translate(${110 - i * 34} ${y + family[i].dy})`))
      return
    }
    family.forEach((m, i) => {
      m.walk()
      const at = x => `translate(${x}px, ${y + m.dy}px)`
      groups[i].removeAttribute('transform')
      groups[i].animate([
        { transform: at(120), opacity: 0 }, { opacity: 1, offset: 0.03 }, { opacity: 1, offset: 0.44 },
        { transform: at(920), opacity: 0, offset: 0.47 }, { transform: at(920), opacity: 0, offset: 0.5 },
        { opacity: 1, offset: 0.53 }, { opacity: 1, offset: 0.94 },
        { transform: at(120), opacity: 0, offset: 0.97 }, { transform: at(120), opacity: 0 }
      ], { duration: CROSS, delay: m.lag, iterations: Infinity, fill: 'backwards' })
      m.flip.animate([
        { transform: 'scaleX(1)' }, { transform: 'scaleX(1)', offset: 0.475 }, { transform: 'scaleX(-1)', offset: 0.49 },
        { transform: 'scaleX(-1)', offset: 0.975 }, { transform: 'scaleX(1)', offset: 0.99 }, { transform: 'scaleX(1)' }
      ], { duration: CROSS, delay: m.lag, iterations: Infinity })
    })
  }
  return { el: g({ class: 'bears' }, ...groups), start }
}

// ------------------------------------------------------------------ the scene

// What each step of the story shows.
const STAGES = [
  { courses: 8, cut: false, done: true },
  { courses: 0, cut: false },
  { courses: 0, cut: true },
  { courses: 2, cut: true },
  { courses: 6, cut: false },
  { courses: 8, cut: false, crack: true },
  { courses: 8, cut: false, done: true }
]

export const makeScene = () => {
  const rnd = seeded(11)
  const blocks = domeBlocks()
  const layer = g({ class: 'fx' })
  const ghosts = g({ class: 'ghosts' })

  const puff = (x, y, count = 6, spread = 1) => {
    if (still()) return
    for (let i = 0; i < count; i++) {
      const c = circle({ cx: f1(x), cy: f1(y), r: f1(1.5 + Math.random() * 3), class: 'powder' })
      layer.append(c)
      const dx = (Math.random() - 0.5) * 50 * spread
      const dy = -(4 + Math.random() * 18) * spread
      c.animate([
        { transform: 'translate(0,0) scale(0.6)', opacity: 0.95 },
        { transform: `translate(${f1(dx * 0.6)}px,${f1(dy)}px) scale(1.4)`, opacity: 0.7, offset: 0.45 },
        { transform: `translate(${f1(dx)}px,${f1(dy * 0.4 + 6)}px) scale(1.9)`, opacity: 0 }
      ], { duration: 700 + Math.random() * 500, easing: 'cubic-bezier(.15,.7,.3,1)' }).finished.then(() => c.remove())
    }
  }

  const blockEls = blocks.map(b => {
    const shade = 0.88 + rnd() * 0.12
    const v = Math.round(255 * shade)
    const el = path({ d: blockPath(b, rnd), fill: `rgb(${v},${v},${v})`, class: 'blk' })
    el.style.opacity = 0
    return { el, b, shown: false }
  })

  const domeOutline = `M ${CX - R - 2} ${GROUND} A ${R + 2} ${f1((R + 2) * SY)} 0 0 1 ${CX + R + 2} ${GROUND} Z`
  // Chinking: packed snow between the blocks, lower than the blocks so the
  // light leaves it in shadow.
  const chinkTop = rect({ x: 0, y: GROUND, width: VW, height: 0 })
  const chink = path({ d: domeOutline, fill: '#5c5c5c', class: 'chink', 'clip-path': 'url(#laid)' })
  chink.style.opacity = 0

  const capR = EDGES[EDGES.length - 1]
  const capPts = []
  for (let j = 0; j <= 16; j++) capPts.push(point(capR - 0.8, -92 + 184 * j / 16))
  const cap = path({ class: 'blk', fill: '#f6f6f6', d: 'M' + capPts.map(([x, y]) => `${f1(x)} ${f1(y)}`).join('L') + `Q ${CX} ${f1(GROUND - R * SY - 14)} ${f1(capPts[0][0])} ${f1(capPts[0][1])}Z` })
  cap.style.opacity = 0

  // The doorway tunnel, built of its own small blocks, and the lamp.
  const [dx] = point(0, 50)
  const tunnel = g({ class: 'tunnel' },
    path({ fill: '#efefef', d: `M ${f1(dx - 78)} ${GROUND} v -70 a 78 74 0 0 1 156 0 v 70 Z` }),
    path({ fill: '#7a7a7a', d: `M ${f1(dx - 78)} ${GROUND - 70} a 78 74 0 0 1 156 0 l -10 0 a 68 64 0 0 0 -136 0 Z` }),
    path({ fill: '#7a7a7a', d: `M ${f1(dx - 56)} ${GROUND - 92} l 4 -10 M ${f1(dx + 52)} ${GROUND - 92} l -4 -10` })
  )
  const doorHole = path({ class: 'door', d: `M ${f1(dx - 48)} ${GROUND} v -52 a 48 50 0 0 1 96 0 v 52 Z` })
  const lamp = ellipse({ class: 'lamp', cx: f1(dx), cy: GROUND - 30, rx: 70, ry: 58 })
  const spill = ellipse({ class: 'spill', cx: f1(dx + 10), cy: GROUND + 30, rx: 150, ry: 34 })
  const doorGroup = g({ class: 'doorway' }, g({ filter: 'url(#snow-small)' }, tunnel), doorHole, lamp, spill)
  doorGroup.style.opacity = 0

  // The snowfield, with a gentle drift line.
  const field = path({ fill: '#e9e9e9', d: `M -320 ${GROUND - 2} C -100 ${GROUND - 26} 120 ${GROUND - 30} 260 ${GROUND - 8} S 560 ${GROUND - 2} 700 ${GROUND - 20} S 980 ${GROUND - 14} 1120 ${GROUND - 4} V ${VH + 20} H -320 Z` })

  // A block cut from the field and lifted out, with the hole it left.
  const CBX = 138
  const CBY = 556
  const hole = path({ class: 'hole', d: `M ${CBX + 70} ${CBY + 18} l 92 0 l 26 -16 l -92 0 Z` })
  const cutBlock = g({ class: 'cutblock' },
    g({ filter: 'url(#snow-small)' }, path({ fill: '#f2f2f2', d: `M ${CBX} ${CBY + 2} v -48 l 26 -16 h 92 v 48 l -26 16 Z` })),
    path({ class: 'cb-top', d: `M ${CBX} ${CBY - 46} l 92 0 l 26 -16 l -92 0 Z` }),
    path({ class: 'cb-side', d: `M ${CBX + 92} ${CBY - 46} l 26 -16 l 0 48 l -26 16 Z` }),
    path({ class: 'cb-edge', d: `M ${CBX} ${CBY - 46} h 92 l 26 -16 M ${CBX + 92} ${CBY - 46} v 48` })
  )
  const saw = path({ class: 'saw', d: `M ${CBX + 70} ${CBY + 18} l 92 0 l 26 -16 l -92 0 Z` })
  const cutGroup = g({}, hole, saw)
  cutGroup.style.opacity = 0
  cutBlock.style.opacity = 0

  // The crack that step five finds.
  const cracked = blockEls.find(x => x.b.k === 3 && x.b.lon > -20)
  const [kx, ky] = cracked ? point((cracked.b.lat0 + cracked.b.lat1) / 2, cracked.b.lon) : [CX, GROUND - 200]
  const crack = path({ class: 'crack', d: `M ${f1(kx - 22)} ${f1(ky - 12)} l 9 6 l 4 -3 l 8 9 l 6 -2 l 9 10` })
  crack.style.opacity = 0

  const RIDGE = GROUND - 62
  const bears = makeBears(RIDGE - 6)

  const glint = ellipse({ class: 'glint', cx: CX - 120, cy: GROUND - 170, rx: 50, ry: 120 })
  const domeFx = g({ 'clip-path': 'url(#dome)' }, rect({ class: 'form', x: CX - R, y: GROUND - R * SY - 20, width: 2 * R, height: R * SY + 20 }), glint)
  domeFx.style.opacity = 0

  const el = svg({ class: 'scene', viewBox: `0 0 ${VW} ${VH}`, role: 'img', 'aria-label': 'An igloo being built from snow blocks, a step at a time.' },
    defs(
      snowFilter('snow-blocks', { bevel: 2.2, rough: 0.2, depth: 8, seed: 3 }),
      snowFilter('snow-field', { bevel: 10, rough: 0.5, depth: 5, seed: 8 }),
      snowFilter('snow-small', { bevel: 1.4, rough: 0.18, depth: 5, seed: 5 }),
      clipPath({ id: 'dome' }, path({ d: domeOutline })),
      // Chinking only fills between courses that are laid.
      clipPath({ id: 'laid' }, chinkTop),
      // The ground melts into the night at its edges.
      radialGradient({ id: 'fadeG', cx: '0.52', cy: '0.5', r: '0.5' },
        stop({ offset: '0.45', 'stop-color': '#fff' }),
        stop({ offset: '1', 'stop-color': '#000' })
      ),
      mask({ id: 'fade', maskUnits: 'userSpaceOnUse', x: -400, y: RIDGE - 80, width: VW + 800, height: VH - RIDGE + 120 },
        ellipse({ cx: CX, cy: GROUND + 24, rx: 600, ry: 116, fill: 'url(#fadeG)' })
      ),
      mask({ id: 'fadeR', maskUnits: 'userSpaceOnUse', x: -400, y: RIDGE - 140, width: VW + 800, height: 300 },
        ellipse({ cx: CX, cy: RIDGE + 30, rx: 620, ry: 100, fill: 'url(#fadeG)' })
      ),
      radialGradient({ id: 'tint', cx: '30%', cy: '15%', r: '95%' },
        stop({ offset: '0', 'stop-color': '#f4fbff' }),
        stop({ offset: '0.55', 'stop-color': '#bcdff2' }),
        stop({ offset: '1', 'stop-color': '#4f8fbd' })
      ),
      linearGradient({ id: 'fieldtint', x1: 0, y1: 0, x2: 0, y2: 1 },
        stop({ offset: '0', 'stop-color': '#e3f3fc' }),
        stop({ offset: '1', 'stop-color': '#6fa6cc' })
      ),
      radialGradient({ id: 'lampglow', cx: '50%', cy: '60%', r: '55%' },
        stop({ offset: '0', 'stop-color': '#ffe7b0', 'stop-opacity': '1' }),
        stop({ offset: '0.5', 'stop-color': '#ffae5c', 'stop-opacity': '0.55' }),
        stop({ offset: '1', 'stop-color': '#ff8f3a', 'stop-opacity': '0' })
      ),
      radialGradient({ id: 'formG', cx: '0.3', cy: '0.18', r: '0.95' },
        stop({ offset: '0', 'stop-color': '#ffffff', 'stop-opacity': '0.12' }),
        stop({ offset: '0.5', 'stop-color': '#0b3a5c', 'stop-opacity': '0' }),
        stop({ offset: '0.88', 'stop-color': '#082a45', 'stop-opacity': '0.45' }),
        stop({ offset: '1', 'stop-color': '#061f35', 'stop-opacity': '0.6' })
      ),
      radialGradient({ id: 'glintfill' },
        stop({ offset: '0', 'stop-color': '#ffffff', 'stop-opacity': '0.5' }),
        stop({ offset: '1', 'stop-color': '#ffffff', 'stop-opacity': '0' })
      )
    ),
    g({ mask: 'url(#fadeR)' }, path({ class: 'ridge', d: `M -300 ${RIDGE + 6} C -150 ${RIDGE - 20} -60 ${RIDGE + 14} -20 ${RIDGE + 10} C 60 ${RIDGE - 4} 120 ${RIDGE - 30} 220 ${RIDGE - 22} S 380 ${RIDGE + 2} 470 ${RIDGE - 8} S 640 ${RIDGE - 40} 720 ${RIDGE - 26} S 820 ${RIDGE - 6} 860 ${RIDGE} S 1000 ${RIDGE - 24} 1100 ${RIDGE - 4} V ${GROUND + 10} H -300 Z` }),
    bears.el),
    ellipse({ class: 'shadow', cx: CX + 20, cy: GROUND + 10, rx: R + 60, ry: 26 }),
    g({ mask: 'url(#fade)' }, g({ filter: 'url(#snow-field)' }, field)),
    g({ class: 'tinted' }, g({ filter: 'url(#snow-small)' }, cutGroup)),
    g({ class: 'tinted' },
      g({ filter: 'url(#snow-blocks)' }, chink, ...blockEls.map(x => x.el), cap)
    ),
    ghosts,
    domeFx,
    crack,
    cutBlock,
    g({ class: 'tinted door-tint' }, doorGroup),
    layer
  )

  // ---------------------------------------------------------- moving between steps

  let stage = -1
  const fade = (node, on, ms = 500) => {
    const to = on ? 1 : 0
    if (+node.style.opacity === to) return
    if (still()) { node.style.opacity = to; return }
    node.animate([{ opacity: +node.style.opacity || 0 }, { opacity: to }], { duration: ms, easing: 'ease-out' })
    node.style.opacity = to
  }

  // A block drops in as a light stand-in outside the snow filter, and the
  // real, filtered block appears when its whole course has landed. The
  // filter then redraws once per course instead of on every frame.
  const lay = (course, delay) => {
    const landed = course.map((x, i) => {
      const gh = path({ class: 'ghost', d: x.el.getAttribute('d') })
      ghosts.append(gh)
      return gh.animate([
        { transform: 'translateY(-40px)', opacity: 0 },
        { transform: 'translateY(2px)', opacity: 1, offset: 0.8 },
        { transform: 'translateY(0)', opacity: 1 }
      ], { duration: 420, delay: delay + i * 45, easing: 'cubic-bezier(.3,.7,.35,1)', fill: 'both' }).finished
        .then(() => { if (i % 3 === 0) { const [px, py] = point(x.b.lat0, x.b.lon); puff(px, py, 4, 0.7) } return gh })
    })
    return Promise.all(landed).then(ghs => {
      course.forEach(x => { if (x.shown) x.el.style.opacity = 1 })
      requestAnimationFrame(() => ghs.forEach(gh => gh.remove()))
    })
  }

  const show = n => {
    if (n === stage) return
    const s = STAGES[Math.max(0, Math.min(STAGES.length - 1, n))]
    stage = n
    const target = blockEls.filter(x => x.b.k < s.courses)
    const adding = target.filter(x => !x.shown)
    adding.forEach(x => { x.shown = true })
    let per = 0
    if (still() || n === 0) {
      adding.forEach(x => { x.el.style.opacity = 1 })
    } else {
      let at = 0
      for (let k = 0; k < 8; k++) {
        const course = adding.filter(x => x.b.k === k)
        if (!course.length) continue
        lay(course, at)
        at += course.length * 45 + 120
      }
      per = at / Math.max(1, adding.length)
    }
    blockEls.filter(x => x.b.k >= s.courses && x.shown).forEach(x => { x.shown = false; x.el.style.opacity = 0 })
    fade(chink, s.courses > 0, 300)
    const top = s.courses >= 8 ? GROUND - R * SY - 10 : GROUND - R * SY * Math.sin(rad(EDGES[s.courses])) - 1
    chinkTop.setAttribute('y', f1(top))
    chinkTop.setAttribute('height', f1(GROUND - top + 4))
    fade(domeFx, s.courses >= 6, 600)
    fade(cutGroup, s.cut)
    fade(cutBlock, s.cut)
    if (s.cut && !still()) {
      cutBlock.animate([{ transform: 'translate(70px, 64px)' }, { transform: 'translate(70px, 64px)', offset: 0.3 }, { transform: 'none' }],
        { duration: 1300, easing: 'cubic-bezier(.4,.1,.3,1)' })
      saw.animate([{ strokeDashoffset: 260 }, { strokeDashoffset: 0 }], { duration: 700, easing: 'linear' })
    }

    const capOn = s.courses >= 8
    if (capOn && +cap.style.opacity !== 1) {
      cap.style.opacity = 1
      if (!still() && n !== 0) {
        cap.animate([{ transform: 'translateY(-50px)', opacity: 0 }, { transform: 'none', opacity: 1 }],
          { duration: 520, delay: adding.length * per, easing: 'cubic-bezier(.3,.7,.35,1.15)', fill: 'backwards' })
          .finished.then(() => puff(CX, GROUND - R * SY + 16, 12, 1.5))
      }
    } else if (!capOn) cap.style.opacity = 0

    if (s.crack && cracked) {
      crack.style.opacity = 1
      if (!still()) {
        crack.animate([{ strokeDashoffset: 80 }, { strokeDashoffset: 0 }], { duration: 600, delay: 500, easing: 'ease-in', fill: 'backwards' })
        crack.animate([{ opacity: 1 }, { opacity: 1, offset: 0.6 }, { opacity: 0 }], { duration: 2600, delay: 500, fill: 'forwards' })
          .finished.then(() => {
            crack.style.opacity = 0
            if (stage === n) {
              cracked.el.animate([{ transform: 'translateY(-30px)', opacity: 0 }, { transform: 'none', opacity: 1 }], { duration: 420, easing: 'cubic-bezier(.3,.7,.35,1)' })
              puff(kx, ky + 10, 8, 1)
            }
          })
      } else crack.style.opacity = 0
    } else crack.style.opacity = 0

    fade(doorGroup, !!s.done, 900)
    el.classList.toggle('night', !!s.done)
  }

  // Once finished, light slides across the ice now and then, and the lamp
  // flickers a little.
  const idle = () => {
    if (still()) return
    glint.animate([
      { transform: 'translateX(-160px) skewX(-12deg)', opacity: 0 },
      { opacity: 1, offset: 0.4 }, { opacity: 1, offset: 0.6 },
      { transform: `translateX(${R * 1.6}px) skewX(-12deg)`, opacity: 0 }
    ], { duration: 3400, delay: 2000, endDelay: 5000, iterations: Infinity, easing: 'ease-in-out' })
    lamp.animate([{ opacity: 0.82 }, { opacity: 0.96, offset: 0.25 }, { opacity: 0.76, offset: 0.5 }, { opacity: 0.92, offset: 0.75 }, { opacity: 0.84 }],
      { duration: 3000, iterations: Infinity })
  }

  return { el, show, idle: () => { idle(); bears.start() }, stages: STAGES.length }
}

// The wordmark: snow settles on the tops of the letters while you read.
// The cap is the word nudged up a few pixels with the word itself cut away,
// which leaves exactly the upward-facing edges, roughened into lumps.
export const makeWordmark = word => {
  const lift = 9
  const capped = text({ class: 'wm-cap', x: 300, y: 128, 'text-anchor': 'middle' }, word)
  const el = svg({ class: 'wordmark', viewBox: '0 0 600 160', role: 'img', 'aria-label': word },
    defs(
      mask({ id: 'not-word', maskUnits: 'userSpaceOnUse', x: 0, y: 0, width: 600, height: 160 },
        rect({ x: 0, y: 0, width: 600, height: 160, fill: '#fff' }),
        text({ class: 'wm-text', x: 300, y: 128, 'text-anchor': 'middle', fill: '#000' }, word)
      ),
      filter({ id: 'lumps', x: '-5%', y: '-20%', width: '110%', height: '140%' },
        feTurbulence({ type: 'fractalNoise', baseFrequency: 0.09, numOctaves: 2, seed: 4, result: 't' }),
        feDisplacementMap({ in: 'SourceGraphic', in2: 't', scale: 7, xChannelSelector: 'R', yChannelSelector: 'G' })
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
