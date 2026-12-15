// Snowfall in front of the page, built with fntags and moved by the Web
// Animations API built into the browser (element.animate). No other
// animation library, no per-frame script: every flake runs on compositor
// animations of transform only, and script wakes up once per flake per fall.
//
// startSnow(el) is the whole interface. It is handed the page's
// <canvas id="snow">; a canvas cannot hold elements, so it is swapped for a
// <div> that keeps its id and attributes (and so the #snow CSS: fixed, full
// screen, pointer-events none). A non-canvas element is used as it is.
//
// Each flake is three nested elements, each with one job:
//   fall:   the path down the screen, a keyframe path worked out at birth
//           from the wind it will meet on the way
//   sway:   a slow side to side drift, alternating
//   flake:  the soft body; near flakes also turn and rock edge-on (tumble)
// Flakes live at four depths: far (small, slow, dim, blurred), mid, near
// (large, soft, irregular clumps) and a few out-of-focus flakes passing close
// to the lens.
//
// Wind is a timetable, not a force applied every frame: a breeze that wanders
// slowly plus gusts that build, hold and die, planned about a minute ahead.
// When a flake is born its whole path is integrated through that timetable,
// so gusts that arrive mid-fall still bend it, and light flakes (push and
// light below) bend more. New flakes come from a slowly drifting density
// field, so the fall comes in patches.
//
// prefers-reduced-motion: reduce shows a still, sparse layer with no
// animations at all, and follows the setting live. All animations pause
// while the tab is hidden, on the snow's own clock, so the wind timetable
// and the flakes stay in step after a pause.

import { fnstate } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fntags.mjs'
import { div } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fnelements.mjs'

const TAU = Math.PI * 2
const rand = (a, b) => a + Math.random() * (b - a)
const smooth = u => (u <= 0 ? 0 : u >= 1 ? 1 : u * u * (3 - 2 * u))

// share: part of the flakes; r: radius in css px; fall: px/s; alpha;
// core: how much of the radius is solid before the soft edge (low = blurred);
// push: how much the wind moves the layer (parallax); sway: drift in px.
const LAYERS = [
  { share: 0.5, r: [1.2, 2.1], fall: [16, 28], alpha: [0.3, 0.5], core: 0.08, push: 0.45, sway: [4, 10] },
  { share: 0.33, r: [2.1, 3.4], fall: [30, 52], alpha: [0.55, 0.85], core: 0.22, push: 0.75, sway: [8, 22] },
  { share: 0.14, r: [3.6, 6], fall: [58, 95], alpha: [0.75, 0.95], core: 0.32, push: 1, sway: [14, 36], clump: true },
  { share: 0.03, r: [14, 26], fall: [110, 170], alpha: [0.08, 0.16], core: 0, push: 1.3, sway: [24, 50] }
]

const gradient = (core, at = 'center', size = 'closest-side') =>
  `radial-gradient(${size} at ${at}, rgba(244,251,255,1) 0%, rgba(236,247,255,.9) ${Math.round(core * 100)}%, rgba(225,242,255,0) 100%)`

// A near flake up close is an aggregate, not a dot: a few overlapping soft
// blobs in one background.
const clumpBackground = core => {
  const parts = 3 + Math.floor(Math.random() * 3)
  const out = []
  for (let k = 0; k < parts; k++) {
    const ang = Math.random() * TAU
    const d = rand(0, 16)
    const s = Math.round(rand(46, 62))
    out.push(gradient(core, `${Math.round(50 + Math.cos(ang) * d)}% ${Math.round(50 + Math.sin(ang) * d)}%`, `${s}% ${s}%`))
  }
  return out.join(',')
}

export const startSnow = given => {
  let root = given
  if (given instanceof HTMLCanvasElement) {
    root = div()
    for (const { name, value } of given.attributes) root.setAttribute(name, value)
    given.replaceWith(root)
  }
  root.setAttribute('aria-hidden', 'true')
  Object.assign(root.style, { overflow: 'hidden', contain: 'strict' })

  const still = matchMedia('(prefers-reduced-motion: reduce)')
  const moving = fnstate(!still.matches && !document.hidden)

  // The snow's own clock, in seconds: stops while the tab is hidden.
  let pausedAt = 0
  let pausedTotal = 0
  const clock = () => ((pausedAt || performance.now()) - pausedTotal) / 1000

  const seed = [rand(0, TAU), rand(0, TAU), rand(0, TAU), rand(0, TAU)]
  let w = innerWidth
  let h = innerHeight

  // ------------------------------------------------------------ the wind
  // Breeze: two slow waves, mostly one way, now and then turning.
  const breeze = t => 6 + 10 * Math.sin(t / 23 + seed[0]) + 5 * Math.sin(t / 9.7 + seed[1])
  let gusts = []
  let planned = -Infinity
  const plan = until => {
    if (planned === -Infinity) planned = clock() - 90
    while (planned < until) {
      const along = Math.sign(breeze(planned)) || 1
      const g = {
        at: planned + rand(5, 15),
        rise: rand(1.8, 4.2),
        hold: rand(0.6, 2.6),
        fade: rand(2.5, 6),
        peak: rand(25, 110) * (Math.random() < 0.8 ? along : -along * 0.6)
      }
      gusts.push(g)
      planned = g.at + g.rise + g.hold + g.fade
    }
    const old = clock() - 120
    gusts = gusts.filter(g => g.at + g.rise + g.hold + g.fade > old)
  }
  const gust = t => {
    let v = 0
    for (const g of gusts) {
      const u = t - g.at
      if (u < 0 || u > g.rise + g.hold + g.fade) continue
      if (u < g.rise) v += g.peak * smooth(u / g.rise)
      else if (u < g.rise + g.hold) v += g.peak * (1 - 0.25 * (u - g.rise) / g.hold)
      else v += g.peak * 0.75 * (1 - smooth((u - g.rise - g.hold) / g.fade))
    }
    return v
  }
  const wind = t => breeze(t) + gust(t)

  // Where flakes are: two slow waves across the width.
  const density = (x, t) =>
    0.5 + 0.28 * Math.sin(x * 0.0042 + t * 0.045 + seed[2]) + 0.22 * Math.sin(x * 0.0113 - t * 0.031 + seed[3])
  const pickX = t => {
    for (let i = 0; i < 6; i++) {
      const x = rand(-30, w + 30)
      if (Math.random() < density(x, t)) return x
    }
    return rand(-30, w + 30)
  }

  // ------------------------------------------------------------ the flakes
  const KEYS = 14
  let flakes = []

  const makeFlake = (li, sparse) => {
    const L = LAYERS[li]
    const r = rand(L.r[0], L.r[1])
    const body = div({
      style: {
        position: 'absolute',
        left: `${-r}px`,
        top: `${-r}px`,
        width: `${2 * r}px`,
        height: `${2 * r}px`,
        opacity: rand(L.alpha[0], L.alpha[1]).toFixed(2),
        background: L.clump && Math.random() < 0.8 ? clumpBackground(L.core) : gradient(L.core)
      }
    })
    const sway = div({ style: { position: 'absolute' } }, body)
    const fall = div({ style: { position: 'absolute', left: 0, top: 0 } }, sway)
    const f = {
      L, li, r, fall, sway, body,
      vy: rand(L.fall[0], L.fall[1]),
      light: rand(0.6, 1.35),
      anims: []
    }
    if (!sparse) {
      const amp = rand(L.sway[0], L.sway[1])
      f.anims.push(sway.animate(
        [{ transform: `translateX(${-amp}px)` }, { transform: `translateX(${amp}px)` }],
        { duration: rand(2200, 6000), iterations: Infinity, direction: 'alternate', easing: 'ease-in-out', delay: -rand(0, 6000) }
      ))
      if (L.clump) {
        const turn = rand(120, 360) * (Math.random() < 0.5 ? -1 : 1)
        f.anims.push(body.animate(
          [
            { transform: 'rotate(0deg) scaleY(1)' },
            { transform: `rotate(${turn / 2}deg) scaleY(0.72)` },
            { transform: `rotate(${turn}deg) scaleY(1)` }
          ],
          { duration: rand(2500, 7000), iterations: Infinity, delay: -rand(0, 7000) }
        ))
      }
    }
    return f
  }

  // One fall: worked out from birth time t0 through the wind timetable,
  // started already `into` seconds along (for the first screenful).
  const launch = (f, t0, into = 0) => {
    const pad = f.r + 40
    const life = (h + 2 * pad) / f.vy
    plan(t0 + life + 5)
    const k = f.L.push * f.light
    const xs = [0]
    const dt = life / (KEYS - 1)
    for (let i = 1; i < KEYS; i++) {
      // integrate the wind over this step, a few samples each
      let d = 0
      for (let s = 0; s < 4; s++) d += wind(t0 + (i - 1 + (s + 0.5) / 4) * dt) * k * dt / 4
      xs.push(xs[i - 1] + d)
    }
    // aim the middle of the path at a spot the density field picked
    const x0 = pickX(t0 + life / 2) - xs[KEYS >> 1]
    const frames = xs.map((x, i) => ({
      transform: `translate3d(${(x0 + x).toFixed(1)}px, ${(-pad + (h + 2 * pad) * i / (KEYS - 1)).toFixed(1)}px, 0)`
    }))
    const a = f.fall.animate(frames, { duration: life * 1000, easing: 'linear' })
    a.currentTime = into * 1000
    if (!moving()) a.pause()
    a.onfinish = () => {
      f.anims = f.anims.filter(x => x !== a)
      launch(f, clock())
    }
    f.anims.push(a)
  }

  // Still scatter for reduced motion: no animations, just placed flakes.
  const place = f => {
    f.fall.style.transform = `translate3d(${pickX(0).toFixed(1)}px, ${rand(0, h).toFixed(1)}px, 0)`
  }

  const clear = () => {
    for (const f of flakes) for (const a of f.anims) { a.onfinish = null; a.cancel() }
    flakes = []
    root.replaceChildren()
  }

  // Count scales with screen area and is capped; every flake is three small
  // compositor layers, so the cap is lower than a canvas would take.
  const build = () => {
    clear()
    w = innerWidth
    h = innerHeight
    const sparse = still.matches
    let n = Math.round(Math.min(200, Math.max(50, (w * h) / 5200)))
    if (sparse) n = Math.round(n * 0.35)
    LAYERS.forEach((L, li) => {
      const count = Math.max(li === 3 ? (sparse ? 0 : 2) : 1, Math.round(n * L.share))
      for (let i = 0; i < count; i++) flakes.push(makeFlake(li, sparse))
    })
    // far first, so near flakes paint on top
    flakes.sort((p, q) => p.li - q.li)
    root.replaceChildren(...flakes.map(f => f.fall))
    const now = clock()
    for (const f of flakes) {
      if (sparse) { place(f); continue }
      const life = (h + 2 * (f.r + 40)) / f.vy
      const into = rand(0, life)
      launch(f, now - into, into)
    }
  }

  const all = () => flakes.flatMap(f => f.anims)

  moving.subscribe(go => {
    if (still.matches) return
    if (go) {
      if (pausedAt) { pausedTotal += performance.now() - pausedAt; pausedAt = 0 }
      for (const a of all()) a.play()
    } else {
      if (!pausedAt) pausedAt = performance.now()
      for (const a of all()) a.pause()
    }
  })
  const update = () => moving(!still.matches && !document.hidden)
  document.addEventListener('visibilitychange', update)
  still.addEventListener('change', () => {
    build()
    update()
  })

  let resizeTimer = 0
  addEventListener('resize', () => {
    clearTimeout(resizeTimer)
    resizeTimer = setTimeout(() => {
      // keep the flakes in flight when the screen only changes a little
      // (a phone's address bar), start over when it changes a lot
      const change = Math.abs(innerWidth * innerHeight - w * h) / (w * h)
      if (change > 0.25 || Math.abs(innerWidth - w) > 40) build()
      else { w = innerWidth; h = innerHeight }
    }, 150)
  })

  if (document.hidden) pausedAt = performance.now()
  build()
}
