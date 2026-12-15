// Small snow scenes, one beside each part of the story. Each is a function
// that returns { el, play }: el is an SVG, and play starts its animation the
// first time it scrolls into view. Every motion is the Web Animations API,
// and with reduced motion each scene simply shows its last pose.
//
// To give a new skill its own scene, add a function here and name it in the
// skill's `scene` field in data.mjs. A skill without one gets `snowflake`.

import {
  circle, ellipse, g, path, polygon, rect, svg
} from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/svgelements.mjs'

const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches
const W = 260
const H = 170
const GROUND = 140

const box = el => { el.style.transformBox = 'fill-box'; el.style.transformOrigin = 'center'; return el }
const pivot = (el, origin) => { el.style.transformBox = 'view-box'; el.style.transformOrigin = origin; return el }
const run = (el, frames, opts) => still() ? null : el.animate(frames, opts)
const wait = ms => new Promise(resolve => setTimeout(resolve, ms))

const frame = (label, ...children) => svg({ class: 'critter', viewBox: `0 0 ${W} ${H}`, role: 'img', 'aria-label': label },
  path({ class: 'horizon', d: `M0 ${GROUND + 1} C 50 ${GROUND - 3} 110 ${GROUND - 1} 150 ${GROUND} S 230 ${GROUND - 3} ${W} ${GROUND + 1}` }),
  ...children
)

const puff = (layer, x, y, count = 7, spread = 1) => {
  if (still()) return
  for (let i = 0; i < count; i++) {
    const c = circle({ class: 'powder', cx: x, cy: y, r: 1.5 + Math.random() * 2.5 })
    layer.append(c)
    const dx = (Math.random() - 0.5) * 40 * spread
    const dy = -(4 + Math.random() * 16) * spread
    c.animate([
      { transform: 'translate(0,0)', opacity: 1 },
      { transform: `translate(${dx * 0.6}px,${dy}px)`, opacity: 0.8, offset: 0.5 },
      { transform: `translate(${dx}px,${dy * 0.3 + 6}px)`, opacity: 0 }
    ], { duration: 700 + Math.random() * 400, easing: 'cubic-bezier(.15,.7,.3,1)' }).finished.then(() => c.remove())
  }
}

// ------------------------------------------------------------------ a snowman

export const snowman = () => {
  const fx = g()
  const balls = [
    box(g(circle({ class: 'snow', cx: 130, cy: 112, r: 28 }), path({ class: 'snow-shade', d: 'M104 118a28 28 0 0 0 52 0a30 26 0 0 1 -52 0Z' }))),
    box(g(circle({ class: 'snow', cx: 130, cy: 72, r: 20 }), path({ class: 'snow-shade', d: 'M111 77a20 20 0 0 0 38 0a22 18 0 0 1 -38 0Z' }))),
    box(g(circle({ class: 'snow', cx: 130, cy: 42, r: 14 }),
      circle({ class: 'ink', cx: 125, cy: 39, r: 1.3 }), circle({ class: 'ink', cx: 135, cy: 39, r: 1.3 }),
      polygon({ class: 'carrot', points: '130,43 146,46 130,48' })))
  ]
  const arms = g({ class: 'stick' }, path({ d: 'M112 70l-26 -14m10 5l-4 -9' }), path({ d: 'M148 70l26 -16m-10 6l5 -9' }))
  const scarf = path({ class: 'scarf', d: 'M117 55q13 6 26 0l1 6q-14 6 -28 0Z M138 59l5 16l-6 1l-3 -15Z' })
  const el = frame('A snowman being built, one ball at a time', ...balls, scarf, arms, fx)
  const play = async () => {
    for (const [i, b] of balls.entries()) {
      await run(b, [
        { transform: 'translateY(-90px)', opacity: 0 },
        { transform: 'translateY(4px) scale(1.06, 0.92)', opacity: 1, offset: 0.75 },
        { transform: 'translateY(0) scale(1)', opacity: 1 }
      ], { duration: 520, delay: i ? 120 : 200, easing: 'cubic-bezier(.5,0,.6,1)', fill: 'backwards' })?.finished
      puff(fx, 130, [140, 92, 56][i], 6, 0.8)
    }
    run(scarf, [{ opacity: 0 }, { opacity: 1 }], { duration: 300, fill: 'backwards' })
    await run(arms, [{ opacity: 0, transform: 'scale(0.6)' }, { opacity: 1, transform: 'scale(1)' }], { duration: 350, easing: 'ease-out', fill: 'backwards' })?.finished
    box(arms)
    run(arms, [{ transform: 'rotate(0)' }, { transform: 'rotate(-3deg)' }, { transform: 'rotate(3deg)' }, { transform: 'rotate(0)' }],
      { duration: 2400, iterations: Infinity, delay: 1500 })
  }
  return { el, play }
}

// ------------------------------------------------------------------ someone waving

export const waver = () => {
  const arm = pivot(g(
    path({ class: 'parka', d: 'M146 82 l18 -26 l8 5 l-16 27 Z' }),
    circle({ class: 'mitt', cx: 169, cy: 55, r: 6.5 })
  ), '150px 84px')
  const el = frame('Someone in a fur-trimmed parka, waving hello',
    path({ class: 'boot', d: 'M112 138h16v-12h-14q-4 0 -4 6Z M134 138h16q0 -6 -4 -12h-12Z' }),
    path({ class: 'parka', d: 'M110 126 C 104 100 108 82 118 74 L 144 74 C 154 82 158 100 152 126 Z' }),
    path({ class: 'parka-trim', d: 'M108 122 h46 v6 h-46 Z' }),
    path({ class: 'parka', d: 'M114 82 l-12 28 l7 3 l12 -26 Z' }),
    circle({ class: 'mitt', cx: 105, cy: 112, r: 6 }),
    arm,
    circle({ class: 'fur', cx: 131, cy: 58, r: 22 }),
    circle({ class: 'parka', cx: 131, cy: 58, r: 17 }),
    ellipse({ class: 'face', cx: 131, cy: 60, rx: 11, ry: 12 }),
    circle({ class: 'ink', cx: 127, cy: 58, r: 1.5 }), circle({ class: 'ink', cx: 135, cy: 58, r: 1.5 }),
    circle({ class: 'cheek', cx: 124, cy: 63, r: 2.3 }), circle({ class: 'cheek', cx: 138, cy: 63, r: 2.3 })
  )
  const wave = () => run(arm, [
    { transform: 'rotate(0)' }, { transform: 'rotate(-28deg)' }, { transform: 'rotate(6deg)' },
    { transform: 'rotate(-28deg)' }, { transform: 'rotate(6deg)' }, { transform: 'rotate(0)' }
  ], { duration: 1500, easing: 'ease-in-out' })
  const play = async () => {
    if (still()) return
    for (;;) { await wave()?.finished; await wait(3500 + Math.random() * 2000) }
  }
  return { el, play }
}

// ------------------------------------------------------------------ a snowflake that keeps evolving

// One arm of a flake, drawn upward from the centre: a spine and three pairs
// of side branches. Every shape uses the same commands, so the browser can
// morph one into the next.
const CX = 130
const CY = 78
const armPath = f => {
  const parts = [`M${CX} ${CY}V${(CY - f.len).toFixed(1)}`]
  for (const b of f.branches) {
    const y = CY - f.len * b.at
    const dx = b.size * Math.sin(b.angle)
    const dy = b.size * Math.cos(b.angle)
    parts.push(`M${CX} ${y.toFixed(1)}l${(-dx).toFixed(1)} ${(-dy).toFixed(1)}M${CX} ${y.toFixed(1)}l${dx.toFixed(1)} ${(-dy).toFixed(1)}`)
  }
  return parts.join('')
}

const randomFlake = () => {
  const at = [0.28 + Math.random() * 0.15, 0.5 + Math.random() * 0.15, 0.74 + Math.random() * 0.14]
  return {
    len: 34 + Math.random() * 22,
    branches: at.map((a, i) => ({
      at: a,
      size: (4 + Math.random() * 16) * (1 - i * 0.22),
      angle: (35 + Math.random() * 35) * Math.PI / 180
    }))
  }
}

const seedFlake = { len: 6, branches: [0.3, 0.6, 0.85].map(at => ({ at, size: 1, angle: 0.8 })) }

export const snowflake = () => {
  let shape = seedFlake
  const arms = []
  for (let i = 0; i < 6; i++) arms.push(path({ class: 'crystal', d: armPath(shape), transform: `rotate(${i * 60} ${CX} ${CY})` }))
  const core = box(polygon({ class: 'crystal-core', points: [0, 1, 2, 3, 4, 5].map(k => `${(CX + 6 * Math.sin(k * Math.PI / 3)).toFixed(1)},${(CY - 6 * Math.cos(k * Math.PI / 3)).toFixed(1)}`).join(' ') }))
  const spin = pivot(g(...arms, core), `${CX}px ${CY}px`)
  const el = frame('A snowflake that keeps changing shape, one generation after another', spin)
  const morphTo = next => Promise.all(arms.map(a => {
    const anim = a.animate([{ d: `path("${armPath(shape)}")` }, { d: `path("${armPath(next)}")` }],
      { duration: 1500, easing: 'cubic-bezier(.5,0,.3,1)', fill: 'forwards' })
    return anim.finished.then(() => { a.setAttribute('d', armPath(next)); anim.cancel() })
  })).then(() => { shape = next })
  const play = async () => {
    if (still()) { const f = randomFlake(); arms.forEach(a => a.setAttribute('d', armPath(f))); return }
    run(spin, [{ transform: 'rotate(0)' }, { transform: 'rotate(360deg)' }], { duration: 60000, iterations: Infinity })
    for (;;) {
      await morphTo(randomFlake())
      await wait(1400)
    }
  }
  return { el, play }
}

// ------------------------------------------------------------------ a husky on guard, barking now and then

export const husky = () => {
  const tail = box(path({ class: 'fox', d: 'M92 104 C 74 102 70 84 82 78 C 88 76 92 82 88 88 C 86 92 90 96 96 96 Z' }))
  const head = box(g(
    path({ class: 'fox', d: 'M134 96 C 134 80 146 72 158 76 L 172 84 C 174 88 170 92 164 92 L 158 94 C 152 102 140 104 134 100 Z' }),
    polygon({ class: 'fox', points: '142,80 144,64 152,76' }), polygon({ class: 'fox', points: '150,77 156,63 160,79' }),
    circle({ class: 'ink', cx: 156, cy: 82, r: 1.5 })
  ))
  const body = g(
    tail,
    path({ class: 'fox', d: 'M90 112 C 86 96 100 90 120 90 C 134 90 142 96 144 106 L 140 118 Z' }),
    head,
    ...[[94, 110], [106, 112], [126, 110], [136, 108]].map(([x, y]) => rect({ class: 'fox', x: x - 1, y: y - 4, width: 10, height: 140 - y, rx: 4 }))
  )
  const bark = [0, 1, 2].map(i => path({ class: 'crystal', d: `M${180 + i * 9} ${78 - i * 3}q5 6 0 12`, opacity: 0 }))
  const el = frame('A husky standing guard, barking now and then', body, ...bark)
  const play = async () => {
    if (still()) return
    for (;;) {
      run(tail, [{ transform: 'rotate(0)' }, { transform: 'rotate(-10deg)' }, { transform: 'rotate(6deg)' }, { transform: 'rotate(0)' }], { duration: 1400 })
      await wait(1800)
      for (let n = 0; n < 2; n++) {
        run(head, [{ transform: 'rotate(0)' }, { transform: 'rotate(-7deg)' }, { transform: 'rotate(0)' }], { duration: 320 })
        await Promise.all(bark.map((b, i) => b.animate([{ opacity: 0 }, { opacity: 1 }, { opacity: 0 }], { duration: 520, delay: i * 70 }).finished))
      }
      await wait(2600)
    }
  }
  return { el, play }
}

// ------------------------------------------------------------------ an arctic fox, testing the snow

export const fox = () => {
  const fx = g()
  const tail = box(path({ class: 'fox', d: 'M86 112 C 64 118 54 104 62 94 C 70 104 80 104 90 100 Z' }))
  const body = g(
    tail,
    path({ class: 'fox', d: 'M86 114 C 82 96 98 88 118 90 C 132 90 138 96 140 104 L 136 116 Z' }),
    path({ class: 'fox', d: 'M132 98 C 136 84 148 80 156 86 L 166 92 L 156 98 C 150 104 140 106 134 104 Z' }),
    polygon({ class: 'fox', points: '146,84 148,72 154,83' }), polygon({ class: 'fox', points: '152,85 157,75 159,87' }),
    circle({ class: 'ink', cx: 154, cy: 89, r: 1.4 }), circle({ class: 'ink', cx: 166, cy: 92, r: 1.6 }),
    ...[[92, 110], [103, 112], [124, 110], [133, 108]].map(([x, y]) => rect({ class: 'fox', x: x - 1, y: y - 4, width: 9, height: 140 - y, rx: 4 }))
  )
  const leaper = g(body)
  const hole = ellipse({ class: 'hole', cx: 196, cy: 140, rx: 16, ry: 4 })
  hole.style.opacity = 0
  const el = frame('An arctic fox listening to the snow, then pouncing', hole, leaper, fx)
  const play = async () => {
    if (still()) return
    for (;;) {
      leaper.style.opacity = 1
      run(tail, [{ transform: 'rotate(0)' }, { transform: 'rotate(8deg)' }, { transform: 'rotate(-4deg)' }, { transform: 'rotate(0)' }], { duration: 900 })
      await run(leaper, [{ transform: 'none' }, { transform: 'translate(0, 6px) rotate(0)' }], { duration: 900, delay: 600, fill: 'forwards', easing: 'ease-in' }).finished
      await run(leaper, [
        { transform: 'translate(0, 6px) rotate(0)' },
        { transform: 'translate(40px, -46px) rotate(-12deg)', offset: 0.45 },
        { transform: 'translate(86px, 26px) rotate(55deg)' }
      ], { duration: 820, easing: 'cubic-bezier(.3,.1,.5,1)', fill: 'forwards' }).finished
      leaper.style.opacity = 0
      hole.style.opacity = 1
      puff(fx, 196, 136, 12, 1.4)
      await wait(1800)
      hole.animate([{ opacity: 1 }, { opacity: 0 }], { duration: 500, fill: 'forwards' })
      leaper.getAnimations().forEach(a => a.cancel())
      await run(leaper, [{ opacity: 0 }, { opacity: 1 }], { duration: 600, fill: 'backwards' }).finished
      hole.style.opacity = 0
      await wait(2500)
    }
  }
  return { el, play }
}

// ------------------------------------------------------------------ a seal, peeking out

export const seal = () => {
  const head = g(
    path({ class: 'seal', d: 'M108 150 C 106 112 116 92 130 92 C 144 92 154 112 152 150 Z' }),
    circle({ class: 'ink', cx: 124, cy: 106, r: 3 }), circle({ class: 'ink', cx: 138, cy: 106, r: 3 }),
    circle({ class: 'shine', cx: 125, cy: 105, r: 1 }), circle({ class: 'shine', cx: 139, cy: 105, r: 1 }),
    ellipse({ class: 'ink', cx: 131, cy: 114, rx: 3, ry: 2 }),
    path({ class: 'whisker', d: 'M124 117l-12 -2 M124 119l-12 2 M138 117l12 -2 M138 119l12 2' })
  )
  const look = pivot(g(head), '130px 150px')
  const peek = g({ 'clip-path': 'inset(0 0 30px 0)' }, look)
  peek.style.clipPath = `polygon(0 0, ${W}px 0, ${W}px 140px, 0 140px)`
  const el = frame('A seal peeking out of a hole in the ice and looking around',
    ellipse({ class: 'hole', cx: 130, cy: 140, rx: 34, ry: 8 }),
    peek,
    path({ class: 'ice-rim', d: 'M96 140 a34 8 0 0 0 68 0' })
  )
  const play = async () => {
    if (still()) return
    for (;;) {
      await run(look, [{ transform: 'translateY(60px)' }, { transform: 'translateY(-4px)', offset: 0.7 }, { transform: 'translateY(0)' }],
        { duration: 700, easing: 'ease-out', fill: 'both' }).finished
      await run(look, [
        { transform: 'rotate(0)' }, { transform: 'rotate(-14deg)', offset: 0.25 }, { transform: 'rotate(-14deg)', offset: 0.4 },
        { transform: 'rotate(14deg)', offset: 0.65 }, { transform: 'rotate(14deg)', offset: 0.8 }, { transform: 'rotate(0)' }
      ], { duration: 2600, easing: 'ease-in-out' }).finished
      await wait(600)
      await run(look, [{ transform: 'translateY(0)' }, { transform: 'translateY(60px)' }], { duration: 500, easing: 'ease-in', fill: 'forwards' }).finished
      await wait(2200)
    }
  }
  return { el, play }
}

// ------------------------------------------------------------------ a polar bear and two cubs

const BEAR = 'M-46 -22C-48 -37 -30 -45 -10 -43C8 -45 22 -41 30 -33C35 -31 39 -31 43 -30C49 -30 55 -27 58 -23C60 -20 57 -17 52 -17C46 -17 41 -16 37 -14C31 -10 26 -12 20 -12L-30 -12C-40 -12 -46 -15 -46 -22Z'

const bear = (x, scale, stride) => {
  const legs = [-37, -27, 14, 24].map((lx, i) => {
    const leg = path({ class: 'bear', d: `M${lx - 4.5} -16h9v13.5q0 2.5 -2.5 2.5h-4q-2.5 0 -2.5 -2.5Z` })
    leg.style.transformBox = 'fill-box'
    leg.style.transformOrigin = '50% 0'
    leg.dataset.phase = (i % 2) ^ (i > 1 ? 1 : 0)
    return leg
  })
  const body = g(
    path({ class: 'bear', d: BEAR }),
    path({ class: 'bear-shade', d: 'M-44 -20C-40 -14 -30 -12 -20 -12L20 -12C26 -12 30 -11 34 -14C24 -18 -20 -16 -44 -20Z' }),
    circle({ class: 'bear-ear', cx: 39, cy: -31, r: 2.6 }),
    circle({ class: 'ink', cx: 49, cy: -25.5, r: 1.2 }),
    circle({ class: 'ink', cx: 57.4, cy: -21.5, r: 1.6 })
  )
  const el = g({ transform: `translate(${x} ${GROUND - 2}) scale(${scale})` }, g(...legs, body))
  const walk = () => {
    legs.forEach(leg => {
      const a = leg.dataset.phase === '1' ? 1 : -1
      run(leg, [{ transform: `rotate(${18 * a}deg)` }, { transform: `rotate(${-18 * a}deg)` }, { transform: `rotate(${18 * a}deg)` }],
        { duration: stride, iterations: Infinity, easing: 'ease-in-out' })
    })
    run(body, [{ transform: 'translateY(0)' }, { transform: 'translateY(-1px)' }, { transform: 'translateY(0)' }],
      { duration: stride / 2, iterations: Infinity, easing: 'ease-in-out' })
  }
  return { el, walk }
}

export const bears = () => {
  const family = [bear(0, 0.95, 1150), bear(-78, 0.5, 640), bear(-122, 0.44, 600)]
  const troop = g(...family.map(b => b.el))
  const el = frame('A polar bear walking with her two cubs', troop)
  const play = () => {
    if (still()) { troop.setAttribute('transform', 'translate(180 0)'); return }
    family.forEach(b => b.walk())
    run(troop, [{ transform: 'translateX(-20px)' }, { transform: `translateX(${W + 150}px)` }],
      { duration: 16000, iterations: Infinity })
  }
  return { el, play }
}

// ------------------------------------------------------------------ a snowball rolling downhill

export const snowball = () => {
  const ball = g(
    circle({ class: 'snow', cx: 0, cy: 0, r: 10 }),
    path({ class: 'snow-shade', d: 'M-9 3a10 10 0 0 0 18 0a10 8 0 0 1 -18 0Z' }),
    path({ class: 'ink-line', d: 'M-6 3a7 7 0 0 1 3 -9' })
  )
  const roller = g(ball)
  const fx = g()
  const el = svg({ class: 'critter', viewBox: `0 0 ${W} ${H}`, role: 'img', 'aria-label': 'A snowball rolling downhill and growing' },
    path({ class: 'horizon', d: `M0 40 C 60 46 150 110 ${W} 128` }),
    roller, fx
  )
  const play = async () => {
    if (still()) { roller.setAttribute('transform', 'translate(200 104) scale(2.1)'); return }
    for (;;) {
      const roll = roller.animate([
        { transform: 'translate(20px, 30px) scale(0.6) rotate(0)' },
        { transform: 'translate(90px, 52px) scale(1.1) rotate(300deg)', offset: 0.4 },
        { transform: 'translate(160px, 88px) scale(1.6) rotate(560deg)', offset: 0.75 },
        { transform: 'translate(210px, 104px) scale(2.1) rotate(760deg)' }
      ], { duration: 2600, easing: 'cubic-bezier(.45,0,.8,.6)', fill: 'forwards' })
      await roll.finished
      puff(fx, 220, 120, 10, 1.3)
      await wait(2200)
      await roller.animate([{ opacity: 1 }, { opacity: 0 }], { duration: 400, fill: 'forwards' }).finished
      roll.cancel()
      roller.getAnimations().forEach(a => a.cancel())
    }
  }
  return { el, play }
}

// ------------------------------------------------------------------ a snowy owl, reading closely

export const owl = () => {
  const lids = [ellipse({ class: 'lid', cx: 118, cy: 74, rx: 10, ry: 10 }), ellipse({ class: 'lid', cx: 142, cy: 74, rx: 10, ry: 10 })]
  lids.forEach(l => { box(l); l.style.transform = 'scaleY(0)' })
  const face = pivot(g(
    circle({ class: 'owl', cx: 130, cy: 76, r: 30 }),
    circle({ class: 'owl-eye', cx: 118, cy: 74, r: 9 }), circle({ class: 'owl-eye', cx: 142, cy: 74, r: 9 }),
    circle({ class: 'ink', cx: 118, cy: 74, r: 4.5 }), circle({ class: 'ink', cx: 142, cy: 74, r: 4.5 }),
    ...lids,
    polygon({ class: 'beak', points: '126,84 134,84 130,92' }),
    path({ class: 'speckle', d: 'M112 60h4 M140 58h5 M126 54h3' })
  ), '130px 100px')
  const el = frame('A snowy owl reading closely, then tilting its head',
    path({ class: 'owl', d: 'M104 100 C 98 128 108 140 130 140 C 152 140 162 128 156 100 Z' }),
    path({ class: 'speckle', d: 'M114 112h5 M136 116h6 M122 126h5 M144 128h4 M112 130h3' }),
    face,
    path({ class: 'book', d: 'M100 132 l30 -6 l30 6 v8 l-30 -6 l-30 6 Z' }),
    path({ class: 'page-line', d: 'M130 126 v14' })
  )
  const blink = () => Promise.all(lids.map(l => l.animate([{ transform: 'scaleY(0)' }, { transform: 'scaleY(1)' }, { transform: 'scaleY(0)' }], { duration: 260 }).finished))
  const play = async () => {
    if (still()) return
    for (;;) {
      await wait(1200)
      await blink()
      await run(face, [{ transform: 'rotate(0)' }, { transform: 'rotate(18deg)', offset: 0.3 }, { transform: 'rotate(18deg)', offset: 0.7 }, { transform: 'rotate(0)' }],
        { duration: 2200, easing: 'ease-in-out' }).finished
      await wait(900)
      await blink()
      await wait(2600)
    }
  }
  return { el, play }
}

// ------------------------------------------------------------------ a snowball fight

export const snowfight = () => {
  const fx = g()
  const shot = circle({ class: 'snow', cx: 0, cy: 0, r: 6 })
  shot.style.opacity = 0
  const target = box(g(
    path({ class: 'snow', d: 'M188 140 C 184 116 192 104 204 104 C 216 104 224 116 220 140 Z' }),
    circle({ class: 'snow', cx: 204, cy: 96, r: 13 }),
    circle({ class: 'ink', cx: 200, cy: 94, r: 1.5 }), circle({ class: 'ink', cx: 208, cy: 94, r: 1.5 }),
    polygon({ class: 'carrot', points: '204,97 194,99 204,101' })
  ))
  const fort = path({ class: 'snow', d: 'M30 140v-26h12v6h10v-6h12v6h10v-6h12v26Z' })
  const el = frame('A snowball fight: a snowball arcs over a snow fort at a snowman', fort, target, shot, fx)
  const play = async () => {
    if (still()) return
    for (;;) {
      shot.style.opacity = 1
      await shot.animate([
        { transform: 'translate(70px, 108px)' },
        { transform: 'translate(138px, 40px)', offset: 0.5 },
        { transform: 'translate(202px, 92px)' }
      ], { duration: 900, easing: 'linear' }).finished
      shot.style.opacity = 0
      puff(fx, 202, 92, 12, 1.2)
      run(target, [{ transform: 'rotate(0)' }, { transform: 'rotate(8deg)' }, { transform: 'rotate(-4deg)' }, { transform: 'rotate(0)' }], { duration: 600 })
      await wait(2800)
    }
  }
  return { el, play }
}

export const SCENES = { snowman, waver, snowflake, fox, seal, bears, snowball, owl, snowfight, husky }
