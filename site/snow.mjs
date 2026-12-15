// Snowfall in front of the page, drawn on one fixed canvas.
//
// The split: anime.js moves the weather (a slow prevailing breeze and gusts
// that build, hold and die away), fntags holds the one piece of state the
// rest reacts to (is the snow moving), and a plain requestAnimationFrame
// loop moves the flakes, since a few hundred particles are cheaper as plain
// numbers than as anime.js targets.
//
// Flakes live at four depths: far (small, slow, dim, blurred), mid, near
// (large, soft, irregular, tumbling) and a few out-of-focus flakes passing
// close to the lens. Light flakes feel the wind more than heavy ones, gusts
// travel down the screen as a wave, and new flakes are seeded from a slowly
// drifting density field so the fall comes in patches.
//
// prefers-reduced-motion: reduce shows a still, sparse layer and runs no
// loop and no wind; it follows the setting live. Nothing runs while the tab
// is hidden. startSnow(canvas) is the whole interface.

import { fnstate } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fntags.mjs'
import { animate, createTimeline, utils } from 'https://cdn.jsdelivr.net/npm/animejs@5.0.1/dist/bundles/anime.esm.min.js'

const TAU = Math.PI * 2
const rand = (a, b) => a + Math.random() * (b - a)

// share: part of the flakes; r: radius in css px; fall: px/s; alpha;
// soft: 0 crisp edge .. 1 all blur; push: how much the wind moves the layer
// (parallax); sway: side drift amplitude in px/s.
const LAYERS = [
  { name: 'far', share: 0.52, r: [1.1, 2], fall: [16, 28], alpha: [0.3, 0.5], soft: 0.85, push: 0.45, sway: [3, 8] },
  { name: 'mid', share: 0.33, r: [2, 3.4], fall: [30, 52], alpha: [0.55, 0.85], soft: 0.6, push: 0.75, sway: [6, 16] },
  { name: 'near', share: 0.13, r: [3.6, 6], fall: [58, 95], alpha: [0.75, 0.95], soft: 0.45, push: 1, sway: [12, 30], clump: true },
  { name: 'lens', share: 0.02, r: [14, 26], fall: [110, 170], alpha: [0.08, 0.16], soft: 1, push: 1.3, sway: [20, 40] }
]

const SPRITE = 64 // device px per sprite; flakes are drawn scaled down from it

// A soft round flake: a radial gradient whose solid core shrinks as soft grows.
const blob = (g, x, y, r, soft, a = 1) => {
  const grad = g.createRadialGradient(x, y, 0, x, y, r)
  grad.addColorStop(0, `rgba(244,251,255,${a})`)
  grad.addColorStop(Math.max(0.05, 1 - soft) * 0.6, `rgba(236,247,255,${a * 0.9})`)
  grad.addColorStop(1, 'rgba(225,242,255,0)')
  g.fillStyle = grad
  g.beginPath()
  g.arc(x, y, r, 0, TAU)
  g.fill()
}

// Sprites per layer: a few round ones, and for near flakes a few clumps of
// overlapping blobs, since a wet flake up close is an aggregate, not a dot.
const makeSprites = layer => {
  const out = []
  const variants = layer.clump ? 5 : 2
  for (let i = 0; i < variants; i++) {
    const c = document.createElement('canvas')
    c.width = c.height = SPRITE
    const g = c.getContext('2d')
    const m = SPRITE / 2
    if (layer.clump && i > 0) {
      const parts = 3 + Math.floor(Math.random() * 3)
      for (let k = 0; k < parts; k++) {
        const ang = Math.random() * TAU
        const d = rand(0, m * 0.32)
        blob(g, m + Math.cos(ang) * d, m + Math.sin(ang) * d, m * rand(0.45, 0.62), layer.soft, rand(0.55, 0.9))
      }
    } else {
      blob(g, m, m, m * 0.96, layer.soft)
    }
    out.push(c)
  }
  return out
}

export const startSnow = canvas => {
  const ctx = canvas.getContext('2d', { alpha: true })
  const still = matchMedia('(prefers-reduced-motion: reduce)')
  const moving = fnstate(!still.matches && !document.hidden)
  const sprites = LAYERS.map(makeSprites)

  let w = 0
  let h = 0
  let dpr = 1
  let flakes = []
  let raf = 0
  let last = 0
  let t = 0
  const seed = [rand(0, TAU), rand(0, TAU), rand(0, TAU)]

  // Weather, in px/s at the near layer. anime.js eases these numbers; the
  // flake loop only reads them.
  const wind = { breeze: rand(-6, 14), gust: 0 }
  let weather = []

  // Where new flakes come from: two slow waves across the width, so the
  // snow falls in thicker and thinner bands that wander over time.
  const density = x =>
    0.5 + 0.28 * Math.sin(x * 0.0042 + t * 0.045 + seed[0]) + 0.22 * Math.sin(x * 0.0113 - t * 0.031 + seed[1])
  const pickX = () => {
    for (let i = 0; i < 6; i++) {
      const x = rand(-40, w + 40)
      if (Math.random() < density(x)) return x
    }
    return rand(-40, w + 40)
  }

  const makeFlake = (layerIndex, y) => {
    const L = LAYERS[layerIndex]
    const set = sprites[layerIndex]
    return {
      L: layerIndex,
      img: set[Math.floor(Math.random() * set.length)],
      x: pickX(),
      y,
      r: rand(L.r[0], L.r[1]),
      vy: rand(L.fall[0], L.fall[1]),
      a: rand(L.alpha[0], L.alpha[1]),
      // lighter flakes (small for their layer) feel the wind more
      light: rand(0.6, 1.35),
      sway: rand(L.sway[0], L.sway[1]),
      ph: rand(0, TAU),
      fq: rand(0.35, 1.1),
      spin: L.clump ? rand(-1.4, 1.4) : 0,
      rot: rand(0, TAU),
      vx: 0
    }
  }

  // Count scales with screen area and is capped; small screens get fewer.
  const populate = sparse => {
    const area = w * h
    let n = Math.round(Math.min(320, Math.max(70, area / 3600)))
    if (sparse) n = Math.round(n * 0.35)
    flakes = []
    LAYERS.forEach((L, i) => {
      const count = Math.max(i === 3 ? (sparse ? 0 : 2) : 1, Math.round(n * L.share))
      for (let k = 0; k < count; k++) flakes.push(makeFlake(i, rand(-20, h)))
    })
    // draw far to near so near flakes sit on top
    flakes.sort((p, q) => p.L - q.L)
  }

  const resize = () => {
    dpr = Math.min(devicePixelRatio || 1, 2)
    w = innerWidth
    h = innerHeight
    canvas.width = Math.round(w * dpr)
    canvas.height = Math.round(h * dpr)
  }

  const draw = () => {
    ctx.setTransform(1, 0, 0, 1, 0, 0)
    ctx.clearRect(0, 0, canvas.width, canvas.height)
    for (const f of flakes) {
      const s = f.r * 2 * dpr
      ctx.globalAlpha = f.a
      if (f.spin) {
        // tumble: turn, and squash one axis as the flake rocks edge-on
        const sq = 0.72 + 0.28 * Math.abs(Math.cos(f.rot * 0.7))
        const c = Math.cos(f.rot) * dpr
        const sn = Math.sin(f.rot) * dpr
        ctx.setTransform(c, sn, -sn * sq, c * sq, f.x * dpr, f.y * dpr)
        ctx.drawImage(f.img, -f.r, -f.r, f.r * 2, f.r * 2)
        ctx.setTransform(1, 0, 0, 1, 0, 0)
      } else {
        ctx.drawImage(f.img, f.x * dpr - s / 2, f.y * dpr - s / 2, s, s)
      }
    }
    ctx.globalAlpha = 1
  }

  const step = dt => {
    t += dt
    const pad = 30
    for (const f of flakes) {
      const L = LAYERS[f.L]
      // a gust reaches the top of the screen first and rolls downward
      const wave = 0.65 + 0.35 * Math.sin(f.y * 0.006 - t * 1.1 + seed[2])
      const target = (wind.breeze + wind.gust * wave) * L.push * f.light
      // flakes have a little inertia, heavy ones more
      f.vx += (target - f.vx) * Math.min(1, dt * (1.2 + f.light))
      f.ph += f.fq * dt
      const flutter = 1 + 0.16 * Math.sin(f.ph * 1.7)
      f.x += (f.vx + Math.cos(f.ph) * f.sway) * dt
      f.y += f.vy * flutter * dt
      if (f.spin) f.rot += (f.spin + f.vx * 0.004) * dt
      if (f.y > h + pad + f.r) {
        Object.assign(f, makeFlake(f.L, -pad - rand(0, 40)))
      } else if (f.x > w + pad + f.r) {
        f.x -= w + 2 * pad
      } else if (f.x < -pad - f.r) {
        f.x += w + 2 * pad
      }
    }
  }

  const frame = now => {
    const dt = Math.min(0.05, (now - last) / 1000 || 0)
    last = now
    step(dt)
    draw()
    raf = requestAnimationFrame(frame)
  }

  // Gusts: build, hold, die, then a lull. Each cycle picks fresh numbers,
  // mostly with the breeze and now and then against it.
  const gustCycle = () => {
    const along = Math.sign(wind.breeze || 1)
    const peak = rand(35, 150) * (Math.random() < 0.8 ? along : -along * 0.6)
    const tl = createTimeline({ onComplete: () => moving() && gustCycle() })
    tl.add(wind, { gust: peak, duration: rand(1800, 4200), ease: 'inOutSine' })
      .add(wind, { gust: peak * rand(0.6, 0.95), duration: rand(600, 2600), ease: 'inOutQuad' })
      .add(wind, { gust: rand(-6, 6), duration: rand(2500, 6000), ease: 'outQuad' })
      .add(wind, { gust: 0, duration: rand(2000, 9000), ease: 'linear' })
    weather.push(tl)
  }
  // The prevailing breeze wanders slowly and now and then changes side.
  const breezeCycle = () => {
    weather.push(animate(wind, {
      breeze: utils.clamp(wind.breeze + rand(-22, 22), -24, 34),
      duration: rand(9000, 20000),
      ease: 'inOutSine',
      onComplete: () => moving() && breezeCycle()
    }))
  }

  const stopWeather = () => {
    for (const a of weather) a.pause()
    weather = []
  }

  const run = () => {
    cancelAnimationFrame(raf)
    stopWeather()
    if (moving()) {
      gustCycle()
      breezeCycle()
      last = performance.now()
      raf = requestAnimationFrame(frame)
    } else {
      wind.gust = 0
    }
  }

  // Still mode: a sparse scatter, drawn once, no loop.
  const rebuild = () => {
    resize()
    populate(still.matches)
    draw()
  }

  moving.subscribe(run)
  still.addEventListener('change', () => {
    rebuild()
    moving(!still.matches && !document.hidden)
  })
  document.addEventListener('visibilitychange', () => moving(!still.matches && !document.hidden))

  let resizeTimer = 0
  addEventListener('resize', () => {
    clearTimeout(resizeTimer)
    resizeTimer = setTimeout(() => {
      const ow = w
      const oh = h
      resize()
      // keep the flakes in flight when the screen only changes a little
      // (a phone's address bar), start over when it changes a lot
      if (Math.abs(w * h - ow * oh) > 0.25 * ow * oh || still.matches) populate(still.matches)
      draw()
    }, 120)
  })

  rebuild()
  run()
}
