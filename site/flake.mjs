// Evolving snowflakes, and a field of them that drifts behind the story.
//
// snowflake(n) returns { el, play }. The number picks the flake's
// character: how many branches an arm carries, whether it is slender or
// broad, whether it has a plate, short arms between the long ones, forked
// tips, how fast it turns and how often it changes. Within that character
// every generation is random, so no two sections show the same flake and
// no flake repeats itself.
//
// A flake is a short list of numbers, each on its own spring. A new
// generation only moves the targets, so the shape grows out of the last
// one, from the centre outward. It runs only while it is on screen, and
// with reduced motion it shows one finished flake.

import { g, path, polygon, svg } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/svgelements.mjs'

const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches
const SIZE = 200
const C = SIZE / 2
const RAD = Math.PI / 180
const n = v => Math.round(v * 100) / 100
const rand = (a, b, r = Math.random) => a + r() * (b - a)

// The same number always gives the same character.
const dice = seed => () => {
  seed = (seed + 0x6D2B79F5) | 0
  let t = Math.imul(seed ^ (seed >>> 15), 1 | seed)
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296
}

const character = seed => {
  const r = dice(seed * 7919 + 13)
  const broad = r()
  return {
    pairs: 2 + Math.floor(r() * 3),
    len: [rand(46, 58, r), rand(66, 84, r)],
    size: [4 + broad * 4, 11 + broad * 15],
    angle: [26 + broad * 22, 46 + broad * 26],
    // Where an arm is fullest: near the centre, in the middle, or at the tip.
    full: Math.floor(r() * 3),
    plate: r() < 0.45,
    between: r() < 0.45,
    forked: r() < 0.5,
    stroke: rand(1.5, 2.3, r),
    core: rand(3, 8, r),
    turn: (r() < 0.5 ? -1 : 1) * rand(2.5, 7, r),
    rest: rand(1.8, 3.6, r),
    soft: rand(50, 105, r)
  }
}

// One generation: [length, then (place, size, angle) for each pair of
// branches, plate, short arm, its barb, fork].
const generation = k => {
  const len = rand(k.len[0], k.len[1])
  const out = [len]
  for (let i = 0; i < k.pairs; i++) {
    const along = k.pairs === 1 ? 0.5 : i / (k.pairs - 1)
    const fullness = [1 - 0.6 * along, 0.55 + 0.45 * Math.sin(Math.PI * (i + 0.5) / k.pairs), 0.45 + 0.55 * along][k.full]
    out.push(
      0.24 + (0.9 - 0.24) * (i + 0.5) / k.pairs + rand(-0.05, 0.05),
      rand(k.size[0], k.size[1]) * fullness,
      rand(k.angle[0], k.angle[1]) * RAD
    )
  }
  out.push(len * rand(0.22, 0.55), len * rand(0.32, 0.6), rand(3, 8), rand(4, 10))
  return out
}

// The seed every flake grows from: a dot with the first generation's angles.
const speck = (k, first) => first.map((v, i) => i === 0 ? 4 : (i <= k.pairs * 3 && i % 3 === 0) ? v : 0.4)

// One arm, drawn upward from the centre. The other five are this one turned.
const arm = (k, v) => {
  const len = Math.max(1, v[0])
  const d = [`M${C} ${C}V${n(C - len)}`]
  const fork = (y, size, angle) => {
    const dx = n(Math.max(0, size) * Math.sin(angle))
    const dy = n(Math.max(0, size) * Math.cos(angle))
    d.push(`M${C} ${n(y)}l${-dx} ${-dy}M${C} ${n(y)}l${dx} ${-dy}`)
  }
  for (let i = 0; i < k.pairs; i++) fork(C - len * v[1 + i * 3], v[2 + i * 3], v[3 + i * 3])
  const [plate, short, barb, tip] = v.slice(1 + k.pairs * 3)
  if (k.forked) fork(C - len, tip, 125 * RAD)
  if (k.plate) d.push(`M${C} ${n(C - plate)}L${n(C + plate * Math.sin(60 * RAD))} ${n(C - plate * Math.cos(60 * RAD))}`)
  if (k.between) {
    const at = (r, a) => `${n(C + r * Math.sin(a * RAD))} ${n(C - r * Math.cos(a * RAD))}`
    const knee = [C + short * 0.62 * Math.sin(30 * RAD), C - short * 0.62 * Math.cos(30 * RAD)]
    const end = a => `${n(knee[0] + barb * Math.sin(a * RAD))} ${n(knee[1] - barb * Math.cos(a * RAD))}`
    d.push(`M${C} ${C}L${at(Math.max(1, short), 30)}M${n(knee[0])} ${n(knee[1])}L${end(-20)}M${n(knee[0])} ${n(knee[1])}L${end(80)}`)
  }
  return d.join('')
}

const spring = (stiff, x) => {
  const damp = 1.15 * Math.sqrt(stiff)
  const s = { x, v: 0, to: x, step (dt) { s.v += (-stiff * (s.x - s.to) - damp * s.v) * dt; s.x += s.v * dt; return s.x } }
  return s
}

export const snowflake = (seed = 0, weight = 1) => {
  const k = character(seed)
  const first = generation(k)
  const values = (still() ? first : speck(k, first)).map(v => spring(k.soft, v))
  const pulse = spring(260, 1)
  const nudge = spring(36, 0)
  let angle = dice(seed)() * 60

  const arms = [0, 1, 2, 3, 4, 5].map(i => path({ class: 'crystal', transform: `rotate(${i * 60} ${C} ${C})` }))
  const core = polygon({ class: 'crystal-core', points: [0, 1, 2, 3, 4, 5].map(i => `${n(C + k.core * Math.sin(i * 60 * RAD))},${n(C - k.core * Math.cos(i * 60 * RAD))}`).join(' ') })
  const spin = g(...arms, core)
  const el = svg({ class: 'flake', viewBox: `0 0 ${SIZE} ${SIZE}`, role: 'img', 'aria-label': 'A snowflake that keeps changing shape, one generation after another' }, spin)
  el.style.strokeWidth = n(k.stroke * weight)

  const draw = dt => {
    const d = arm(k, values.map(v => v.step(dt)))
    for (const a of arms) a.setAttribute('d', d)
    angle += k.turn * dt
    spin.setAttribute('transform', `rotate(${n(angle + nudge.step(dt))} ${C} ${C})`)
    const p = n(pulse.step(dt))
    core.setAttribute('transform', `translate(${C} ${C}) scale(${p}) translate(${-C} ${-C})`)
  }
  draw(0)

  // The clock only runs while the flake is on screen. Things waiting on it
  // (the next branch, the next generation) wait with it.
  const waiting = []
  let last = 0
  let raf = 0
  let seen = typeof IntersectionObserver === 'undefined'
  let playing = false
  const kick = () => { if (seen && playing && !raf) raf = requestAnimationFrame(tick) }
  const tick = now => {
    raf = 0
    const dt = Math.min(1 / 30, Math.max(0, (now - last) / 1000))
    last = now
    draw(dt)
    for (const w of [...waiting]) if ((w.left -= dt) <= 0) { waiting.splice(waiting.indexOf(w), 1); w.done() }
    kick()
  }
  if (!seen) new IntersectionObserver(entries => { seen = entries[entries.length - 1].isIntersecting; kick() }).observe(el)
  const wait = sec => new Promise(done => waiting.push({ left: sec, done }))

  const play = async () => {
    if (still() || playing) return
    playing = true
    kick()
    let next = first
    for (;;) {
      pulse.v = 5
      nudge.to += Math.sign(k.turn) * rand(15, 40)
      values[0].to = next[0]
      for (let i = 0; i < k.pairs; i++) {
        for (let j = 1; j <= 3; j++) values[i * 3 + j].to = next[i * 3 + j]
        await wait(0.15)
      }
      for (let i = 1 + k.pairs * 3; i < next.length; i++) values[i].to = next[i]
      await wait(k.rest + rand(0, 1.4))
      next = generation(k)
    }
  }
  return { el, play }
}

// A field of flakes to lay behind a page `height` pixels tall: many small
// ones, about one for every 170 pixels, spread so they never bunch up, and
// now and then a big faint one. Each has a depth: near ones are larger and
// pass faster than the page scrolls, far ones are small and lag behind it.
export const flakeField = height => {
  const r = dice(4242)
  const field = document.createElement('div')
  field.className = 'flake-field'
  field.setAttribute('aria-hidden', 'true')
  const count = Math.max(6, Math.round(height / 170))
  const drifters = []
  for (let i = 0; i < count; i++) {
    const big = i % 9 === 4
    const depth = big ? rand(0.75, 1, r) : rand(0.05, 0.45, r)
    const size = big ? rand(13, 20, r) : 3.6 + depth * 7
    // Each flake takes the next step of the golden ratio across the page,
    // which keeps neighbours apart without lining anything up.
    const across = (i * 0.618034 + 0.13) % 1
    const down = (i + rand(0.1, 0.9, r)) / count
    const flake = snowflake(i, big ? 0.5 : 1.25 - depth)
    const el = document.createElement('div')
    el.className = 'drifter'
    el.style.cssText = `left:calc(${n(3 + across * 94)}% - ${n(size / 2)}rem);top:${n(down * 100)}%;width:${n(size)}rem;opacity:${n(big ? rand(0.2, 0.3, r) : 0.42 + depth * 0.8)}`
    el.append(flake.el)
    field.append(el)
    flake.play()
    // How much faster (or, below zero, slower) than the page a flake
    // passes. Big ones hang far back and move at about half speed; small
    // ones run from nearly half speed to well ahead of the page.
    drifters.push({ el, speed: big ? rand(-0.55, -0.4, r) : -0.45 + (depth - 0.05) / 0.4 * 1.15 })
  }
  if (!still()) {
    // Runs straight from the scroll event, which browsers already send
    // once a frame.
    const place = () => {
      const mid = innerHeight / 2
      for (const d of drifters) {
        const box = d.el.getBoundingClientRect()
        // Only flakes near the screen need moving.
        if (box.bottom < -innerHeight || box.top > innerHeight * 2) continue
        const base = box.top - (d.shift || 0) + box.height / 2
        d.shift = (base - mid) * d.speed
        d.el.style.transform = `translate3d(0, ${n(d.shift)}px, 0)`
      }
    }
    addEventListener('scroll', place, { passive: true })
    addEventListener('resize', place)
    setTimeout(place, 0)
  }
  return field
}
