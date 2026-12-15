// Small snow scenes, one beside each part of the story. Each is a function
// that returns { el, play }: el is an SVG, and play starts its motion the
// first time it scrolls into view.
//
// Nothing here is a keyframe. Each scene keeps a little state (positions,
// angles, springs) and redraws it every frame, so things fall under
// gravity, land with weight, overshoot and settle, and never snap back to
// a start pose. A scene only runs while it is on screen, and with reduced
// motion it simply shows its resting pose.
//
// To give a new skill its own scene, add a function here and name it in the
// skill's `scene` field in data.mjs. A skill without one gets `snowflake`.

import {
  circle, clipPath, ellipse, g, path, polygon, rect, svg
} from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/svgelements.mjs'

const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches
const W = 260
const H = 170
const GROUND = 140
const TAU = Math.PI * 2
const DEG = 180 / Math.PI

// ------------------------------------------------------------------ the engine

const n = v => Math.round(v * 100) / 100
const rand = (a, b) => a + Math.random() * (b - a)
const smooth = u => u * u * (3 - 2 * u)
const linear = u => u
const fall = u => u * u
const backOut = u => 1 + 2.4 * (u - 1) ** 3 + 1.4 * (u - 1) ** 2

// A slow, never-repeating sway between -1 and 1, for wind and breath.
const wind = (t, seed = 0) =>
  (Math.sin(t * 0.6 + seed) + 0.5 * Math.sin(t * 1.7 + seed * 2.3) + 0.25 * Math.sin(t * 3.9 + seed * 4.1)) / 1.75

// A value that chases `to` like a weight on a spring: low damping wobbles,
// high damping glides.
const spring = (stiff = 170, damp = 14, x = 0) => {
  const s = {
    x,
    v: 0,
    to: x,
    step (dt) {
      s.v += (-stiff * (s.x - s.to) - damp * s.v) * dt
      s.x += s.v * dt
      return s.x
    }
  }
  return s
}

// Transform pieces, as SVG attribute text.
const move = (x, y) => `translate(${n(x)} ${n(y)})`
const turn = (deg, cx, cy) => `rotate(${n(deg)} ${cx} ${cy})`
const scale = (sx, sy, cx, cy) => `translate(${cx} ${cy}) scale(${n(sx)} ${n(sy)}) translate(${-cx} ${-cy})`
const put = (el, ...parts) => el.setAttribute('transform', parts.join(' '))
const fade = (el, o) => el.setAttribute('opacity', n(o))

const FLAT = `M0 ${GROUND + 1} C 50 ${GROUND - 3} 110 ${GROUND - 1} 150 ${GROUND} S 230 ${GROUND - 3} ${W} ${GROUND + 1}`

// A stage is the picture plus its clock. Jobs run every frame while the
// picture is on screen; `wait` and `tween` are measured on that clock, so a
// scene that scrolls away pauses mid-step and picks up where it left off.
const stage = (label, horizon, ...children) => {
  const el = svg({ class: 'critter', viewBox: `0 0 ${W} ${H}`, role: 'img', 'aria-label': label },
    path({ class: 'horizon', d: horizon }),
    ...children
  )
  const jobs = new Set()
  let t = 0
  let last = 0
  let raf = 0
  let seen = typeof IntersectionObserver === 'undefined'
  const kick = () => { if (seen && jobs.size && !raf) raf = requestAnimationFrame(tick) }
  const tick = now => {
    raf = 0
    const dt = Math.min(1 / 30, Math.max(0, (now - last) / 1000))
    last = now
    t += dt
    for (const job of [...jobs]) job(dt, t)
    kick()
  }
  if (!seen) new IntersectionObserver(entries => { seen = entries[entries.length - 1].isIntersecting; kick() }).observe(el)
  const s = {
    el,
    always: job => { jobs.add(job); kick(); return job },
    stop: job => jobs.delete(job),
    wait: sec => new Promise(resolve => {
      const job = s.always(dt => { if ((sec -= dt) <= 0) { jobs.delete(job); resolve() } })
    }),
    tween: (sec, draw, ease = smooth) => new Promise(resolve => {
      let u = 0
      const job = s.always(dt => {
        u = Math.min(1, u + dt / sec)
        draw(ease(u), u)
        if (u >= 1) { jobs.delete(job); resolve() }
      })
    })
  }
  return s
}

// Loose snow thrown from a point: each bit flies, slows in the air and falls.
const puff = (s, layer, x, y, count = 8, power = 1, aim = -90, spread = 70) => {
  const bits = []
  for (let i = 0; i < count; i++) {
    const a = (aim + rand(-spread, spread)) / DEG
    const v = rand(25, 70) * power
    const c = circle({ class: 'powder', r: n(rand(0.9, 2.6)), transform: move(x, y) })
    layer.append(c)
    bits.push({ c, x, y, vx: Math.cos(a) * v, vy: Math.sin(a) * v, age: 0, life: rand(0.45, 0.95) })
  }
  const job = s.always(dt => {
    let alive = 0
    for (const b of bits) {
      if (!b.c) continue
      b.age += dt
      if (b.age >= b.life) { b.c.remove(); b.c = null; continue }
      alive++
      b.vy += 170 * dt
      b.vx *= 1 - 1.6 * dt
      b.x += b.vx * dt
      b.y += b.vy * dt
      put(b.c, move(b.x, b.y))
      fade(b.c, 1 - (b.age / b.life) ** 2)
    }
    if (!alive) s.stop(job)
  })
}

// ------------------------------------------------------------------ a snowman

export const snowman = () => {
  const fx = g()
  const spec = [[112, 28], [72, 20], [42, 14]]
  const balls = [
    g(circle({ class: 'snow', cx: 130, cy: 112, r: 28 })),
    g(circle({ class: 'snow', cx: 130, cy: 72, r: 20 })),
    g(circle({ class: 'snow', cx: 130, cy: 42, r: 14 }),
      circle({ class: 'ink', cx: 125, cy: 39, r: 1.3 }), circle({ class: 'ink', cx: 135, cy: 39, r: 1.3 }),
      polygon({ class: 'carrot', points: '130,43 146,46 130,48' }))
  ]
  const armL = g({ class: 'stick' }, path({ d: 'M112 70l-26 -14m10 5l-4 -9' }))
  const armR = g({ class: 'stick' }, path({ d: 'M148 70l26 -16m-10 6l5 -9' }))
  const wrap = path({ class: 'scarf', d: 'M117 55q13 6 26 0l1 6q-14 6 -28 0Z' })
  const tail = path({ class: 'scarf', d: 'M138 59l5 16l-6 1l-3 -15Z' })
  const s = stage('A snowman being built, one ball at a time', FLAT, ...balls, wrap, tail, armL, armR, fx)

  const built = still() ? 1 : 0
  const drop = [0, 0, 0]
  const squash = spec.map(() => spring(300, 11))
  const dress = spring(210, 13, built)
  const reach = [spring(190, 11, built), spring(190, 11, built)]
  if (!built) balls.forEach(b => fade(b, 0))

  const draw = (dt, t) => {
    let sink = 0
    const sunk = []
    balls.forEach((b, i) => {
      const q = squash[i].step(dt)
      const [cy, r] = spec[i]
      put(b, move(0, drop[i] + sink), scale(1 + q * 0.55, 1 - q, 130, cy + r))
      sink += q * r * 2
      sunk.push(sink)
    })
    const d = dress.step(dt)
    const gust = wind(t * 1.5, 2)
    put(wrap, move(0, sunk[1]), scale(d, d, 130, 58))
    put(tail, move(0, sunk[1]), scale(d, d, 139, 60), turn(-4 + 13 * gust * d, 139, 60))
    const a = reach.map(r => r.step(dt))
    put(armL, move(0, sunk[0]), scale(a[0], a[0], 112, 70), turn(3.5 * wind(t, 5), 112, 70))
    put(armR, move(0, sunk[0]), scale(a[1], a[1], 148, 70), turn(3.5 * wind(t, 9), 148, 70))
  }

  draw(0, 0)

  const play = async () => {
    if (still()) return
    s.always(draw)
    for (let i = 0; i < 3; i++) {
      await s.wait(i ? 0.14 : 0.3)
      const height = 120 + i * 12
      // Each ball comes down out of the dark above the picture.
      await s.tween(0.34 + i * 0.03, (e, u) => { drop[i] = -height * (1 - e); fade(balls[i], Math.min(1, u * 2.5)) }, fall)
      squash[i].v = 4.2 - i * 0.6
      for (let j = 0; j < i; j++) squash[j].v += 1.6
      puff(s, fx, 130, spec[i][0] + spec[i][1], 7 - i, 0.9 - i * 0.15, -90, 85)
    }
    await s.wait(0.25)
    dress.to = 1
    await s.wait(0.18)
    reach[0].to = 1
    await s.wait(0.12)
    reach[1].to = 1
    squash[2].v -= 0.8
  }
  return { el: s.el, play }
}

// ------------------------------------------------------------------ someone waving

export const waver = () => {
  const arm = g(
    path({ class: 'parka', d: 'M146 82 l18 -26 l8 5 l-16 27 Z' }),
    circle({ class: 'mitt', cx: 169, cy: 55, r: 6.5 })
  )
  // The pair takes the eye colour from its place beside the face, so the
  // two circles inside carry no class of their own.
  const eyes = g({ class: 'ink' }, circle({ cx: 127, cy: 58, r: 1.5 }), circle({ cx: 135, cy: 58, r: 1.5 }))
  const head = g(
    circle({ class: 'fur', cx: 131, cy: 58, r: 22 }),
    circle({ class: 'parka', cx: 131, cy: 58, r: 17 }),
    ellipse({ class: 'face', cx: 131, cy: 60, rx: 11, ry: 12 }),
    eyes
  )
  const whole = g(
    path({ class: 'parka', d: 'M110 126 C 104 100 108 82 118 74 L 144 74 C 154 82 158 100 152 126 Z' }),
    path({ class: 'parka-trim', d: 'M108 122 h46 v6 h-46 Z' }),
    path({ class: 'parka', d: 'M114 82 l-12 28 l7 3 l12 -26 Z' }),
    circle({ class: 'mitt', cx: 105, cy: 112, r: 6 }),
    arm,
    head
  )
  const s = stage('Someone in a fur-trimmed parka, waving hello', FLAT,
    path({ class: 'boot', d: 'M112 138h16v-12h-14q-4 0 -4 6Z M134 138h16q0 -6 -4 -12h-12Z' }),
    whole
  )

  // The arm is drawn raised. At rest it hangs at the side, 132 degrees round.
  const DOWN = 132
  const armA = spring(240, 15, still() ? 0 : DOWN)
  const lean = spring(120, 12)
  const tilt = spring(110, 10)
  const hop = spring(260, 12)
  let lid = 1

  const draw = (dt, t) => {
    put(whole, turn(lean.step(dt), 131, 138), move(0, hop.step(dt)), scale(1, 1 + 0.012 * Math.sin(t * 1.9), 131, 138))
    put(arm, turn(armA.step(dt), 150, 84))
    put(head, turn(tilt.step(dt), 131, 78))
    put(eyes, scale(1, lid, 131, 58))
  }
  const blink = async () => {
    await s.tween(0.07, e => { lid = 1 - 0.9 * e })
    await s.tween(0.11, e => { lid = 0.1 + 0.9 * e })
  }
  draw(0, 0)

  const play = async () => {
    if (still()) return
    s.always(draw)
    await s.wait(0.5)
    for (;;) {
      // A small dip first, then the arm swings up past its mark and settles.
      armA.to = DOWN + 8
      await s.wait(0.14)
      armA.to = -6
      lean.to = 2.5
      tilt.to = 7
      hop.v = -38
      await s.wait(0.42)
      const beats = 3 + Math.round(Math.random())
      await s.tween(beats * 0.42, (e, u) => {
        armA.to = -8 + 21 * Math.sin(u * beats * TAU) * (1 - 0.35 * u)
      }, linear)
      armA.to = 0
      await s.wait(0.25)
      await blink()
      armA.to = DOWN
      lean.to = 0
      tilt.to = 0
      await s.wait(rand(1.6, 2.6))
      await blink()
      await s.wait(rand(1.6, 3))
    }
  }
  return { el: s.el, play }
}

// ------------------------------------------------------------------ a snowflake that keeps evolving

// One arm of a flake, drawn upward from the centre: a spine and three pairs
// of side branches. The flake is ten numbers, each on its own spring, so a
// new generation grows out of the last one, the inner branches first.
const CX = 130
const CY = 78
const armPath = (len, branches) => {
  const parts = [`M${CX} ${CY}V${n(CY - len)}`]
  for (const [at, size, angle] of branches) {
    const y = n(CY - len * at)
    const dx = n(size * Math.sin(angle))
    const dy = n(size * Math.cos(angle))
    parts.push(`M${CX} ${y}l${-dx} ${-dy}M${CX} ${y}l${dx} ${-dy}`)
  }
  return parts.join('')
}

const randomFlake = () => ({
  len: rand(34, 56),
  branches: [0, 1, 2].map(i => [
    [rand(0.28, 0.43), rand(0.5, 0.65), rand(0.74, 0.88)][i],
    rand(4, 20) * (1 - i * 0.22),
    rand(35, 70) / DEG
  ])
})

export const snowflake = () => {
  const first = randomFlake()
  const seed = still() ? first : { len: 5, branches: first.branches.map(([at, , angle]) => [at, 0.5, angle]) }
  const len = spring(70, 9, seed.len)
  const branches = seed.branches.map(b => b.map(v => spring(80, 9, v)))
  const pulse = spring(260, 10, 1)
  const kick = spring(40, 7)
  let angle = 0

  const arms = []
  for (let i = 0; i < 6; i++) arms.push(path({ class: 'crystal', transform: `rotate(${i * 60} ${CX} ${CY})` }))
  const core = polygon({ class: 'crystal-core', points: [0, 1, 2, 3, 4, 5].map(k => `${n(CX + 6 * Math.sin(k * Math.PI / 3))},${n(CY - 6 * Math.cos(k * Math.PI / 3))}`).join(' ') })
  const spin = g(...arms, core)
  const s = stage('A snowflake that keeps changing shape, one generation after another', FLAT, spin)

  const draw = dt => {
    const d = armPath(Math.max(1, len.step(dt)), branches.map(b => b.map(v => v.step(dt))))
    for (const a of arms) a.setAttribute('d', d)
    angle += 5 * dt
    put(spin, turn(angle + kick.step(dt), CX, CY))
    const p = pulse.step(dt)
    put(core, scale(p, p, CX, CY))
  }
  draw(0)

  const play = async () => {
    if (still()) return
    s.always(draw)
    for (;;) {
      const next = randomFlake()
      pulse.v = 5
      kick.to += 30
      len.to = next.len
      for (let i = 0; i < 3; i++) {
        next.branches[i].forEach((v, k) => { branches[i][k].to = v })
        await s.wait(0.16)
      }
      await s.wait(rand(2.2, 3))
    }
  }
  return { el: s.el, play }
}

// ------------------------------------------------------------------ a husky on guard, barking now and then

export const husky = () => {
  const tail = path({ class: 'fox', d: 'M92 104 C 74 102 70 84 82 78 C 88 76 92 82 88 88 C 86 92 90 96 96 96 Z' })
  const head = g(
    path({ class: 'fox', d: 'M134 96 C 134 80 146 72 158 76 L 172 84 C 174 88 170 92 164 92 L 158 94 C 152 102 140 104 134 100 Z' }),
    polygon({ class: 'fox', points: '142,80 144,64 152,76' }), polygon({ class: 'fox', points: '150,77 156,63 160,79' }),
    circle({ class: 'ink', cx: 156, cy: 82, r: 1.5 })
  )
  const body = g(
    tail,
    path({ class: 'fox', d: 'M90 112 C 86 96 100 90 120 90 C 134 90 142 96 144 106 L 140 118 Z' }),
    head,
    ...[[94, 110], [106, 112], [126, 110], [136, 108]].map(([x, y]) => rect({ class: 'fox', x: x - 1, y: y - 4, width: 10, height: 140 - y, rx: 4 }))
  )
  const sound = g()
  const s = stage('A husky standing guard, barking now and then', FLAT, body, sound)

  const headA = spring(340, 15)
  const lift = spring(300, 15)
  const crouch = spring(300, 20)
  const tailA = spring(130, 7)
  let wag = 0

  const draw = (dt, t) => {
    wag = Math.max(0, wag - dt * 0.7)
    tailA.to = 5 * wind(t, 3) + 16 * wag * Math.sin(t * 15)
    put(body, turn(lift.step(dt), 100, 140), move(0, crouch.step(dt)), scale(1, 1 + 0.012 * Math.sin(t * 2.3), 117, 140))
    put(head, turn(headA.step(dt), 138, 98))
    put(tail, turn(tailA.step(dt), 94, 100))
  }

  // The bark leaves the muzzle as three arcs that travel, widen and thin out.
  const woof = () => [0, 1, 2].forEach(i => {
    const arc = path({ class: 'crystal', d: 'M0 -5q4 5 0 10' })
    fade(arc, 0)
    sound.append(arc)
    s.wait(i * 0.05).then(() => s.tween(0.7, e => {
      const d = 4 + i * 8 + 24 * e
      put(arc, move(178 + d, 78 - d * 0.36), turn(-20, 0, 0), scale(1 + d / 13, 1 + d / 13, 0, 0))
      fade(arc, (1 - e) * (1 - e))
    }, u => 1 - (1 - u) ** 2)).then(() => arc.remove())
  })

  const play = async () => {
    if (still()) return
    s.always(draw)
    for (;;) {
      await s.wait(rand(1.8, 3.2))
      const barks = 2 + (Math.random() < 0.3 ? 1 : 0)
      for (let i = 0; i < barks; i++) {
        headA.to = 6
        crouch.to = 1.6
        await s.wait(0.11)
        headA.to = -19
        lift.to = -5
        crouch.to = 0
        woof()
        await s.wait(0.15)
        headA.to = 0
        lift.to = 0
        await s.wait(i === barks - 1 ? 0.3 : 0.2)
      }
      wag = 1
    }
  }
  return { el: s.el, play }
}

// ------------------------------------------------------------------ an arctic fox, hunting under the snow

let clips = 0
const aboveGround = (...children) => {
  const id = `above-ground-${++clips}`
  return [
    clipPath({ id }, rect({ x: -200, y: -200, width: W + 400, height: 200 + GROUND + 0.5 })),
    g({ 'clip-path': `url(#${id})` }, ...children)
  ]
}

export const fox = () => {
  const fx = g()
  const tail = path({ class: 'fox', d: 'M86 112 C 64 118 54 104 62 94 C 70 104 80 104 90 100 Z' })
  const head = g(
    path({ class: 'fox', d: 'M132 98 C 136 84 148 80 156 86 L 166 92 L 156 98 C 150 104 140 106 134 104 Z' }),
    polygon({ class: 'fox', points: '146,84 148,72 154,83' }), polygon({ class: 'fox', points: '152,85 157,75 159,87' }),
    circle({ class: 'ink', cx: 154, cy: 89, r: 1.4 }), circle({ class: 'ink', cx: 166, cy: 92, r: 1.6 })
  )
  const body = g(
    tail,
    path({ class: 'fox', d: 'M86 114 C 82 96 98 88 118 90 C 132 90 138 96 140 104 L 136 116 Z' }),
    head,
    ...[[92, 110], [103, 112], [124, 110], [133, 108]].map(([x, y]) => rect({ class: 'fox', x: x - 1, y: y - 4, width: 9, height: 140 - y, rx: 4 }))
  )
  const s = stage('An arctic fox listening to the snow, then diving in after what it hears', FLAT, ...aboveGround(body), fx)

  // The fox is drawn facing right, standing at x 0. `face` mirrors it, and
  // the pitch is applied before the mirror, so a leap reads the same way
  // in both directions.
  const HOME = -38
  const LEAP = 64
  const AIR = 0.78
  const G = 700
  const UP = (14 - 0.5 * G * AIR * AIR) / AIR
  let x = HOME
  let y = 0
  let pitch = 0
  let face = 1
  const shake = spring(420, 9)
  const headA = spring(150, 12)
  const tailA = spring(90, 7)

  const draw = (dt, t) => {
    tailA.to = tailA.hold ?? 6 * wind(t, 1)
    put(body, move(x, y), scale(face, 1, 115, 0), turn(pitch + shake.step(dt), 115, 110), scale(1, 1 + 0.012 * Math.sin(t * 2.6), 115, 140))
    put(head, turn(headA.step(dt), 134, 102))
    put(tail, turn(tailA.step(dt), 88, 104))
  }
  draw(0, 0)
  const nose = reach => 115 + x + face * reach

  const hunt = async () => {
    const dir = face
    // Listen: cock the head one way, then the other.
    headA.to = 15
    await s.wait(rand(0.7, 1.1))
    headA.to = -9
    await s.wait(rand(0.5, 0.8))
    headA.to = 8
    // Gather: sink onto the haunches and shuffle, tail still.
    tailA.hold = 0
    await s.tween(0.4, e => { y = 5 * e; pitch = -5 * e })
    const x0 = x
    await s.tween(0.5, (e, u) => { x = x0 - dir * 1.6 * Math.sin(u * TAU * 3) * (1 - u) }, linear)
    x = x0
    // Leap: straight up and over on one arc, body following the path.
    tailA.hold = -28
    headA.to = 0
    let wet = false
    await s.tween(AIR, (e, u) => {
      const t = u * AIR
      x = x0 + dir * LEAP * u
      y = 5 + UP * t + 0.5 * G * t * t
      const along = Math.atan2(UP + G * t, LEAP / AIR) * DEG * 0.8
      pitch = -5 + (along + 5) * Math.min(1, u / 0.14)
      if (!wet && y > -6 && u > 0.5) { wet = true; puff(s, fx, nose(40), GROUND - 1, 14, 1.3, -90 - dir * 20, 55) }
    }, linear)
    // In to the shoulders: hind legs kick, the tail whips.
    tailA.hold = 20
    await s.tween(0.14, e => { y = 19 + 4 * e }, u => 1 - (1 - u) ** 2)
    tailA.hold = -6
    const deep = pitch
    for (let k = 0; k < 2; k++) {
      await s.wait(rand(0.25, 0.4))
      shake.v = (k ? -1 : 1) * 110
      puff(s, fx, nose(34), GROUND - 1, 5, 0.8, -90 - dir * 25, 40)
    }
    await s.wait(0.45)
    // Out: haul back onto all fours, then shake the snow off.
    const x1 = x
    const y1 = y
    await s.tween(0.5, e => { x = x1 - dir * 6 * e; y = y1 * (1 - e); pitch = deep * (1 - e) }, backOut)
    y = 0
    pitch = 0
    tailA.hold = undefined
    await s.wait(0.12)
    shake.v = 170
    headA.to = -10
    puff(s, fx, nose(40), 92, 9, 0.9, -90, 110)
    await s.wait(0.7)
    headA.to = 0
    await s.wait(rand(0.9, 1.6))
    // Turn round for the next one.
    await s.tween(0.3, e => { face = dir * (1 - 2 * e) }, linear)
    face = -dir
  }

  const play = async () => {
    if (still()) return
    s.always(draw)
    for (;;) {
      await s.wait(rand(0.8, 1.4))
      await hunt()
    }
  }
  return { el: s.el, play }
}

// ------------------------------------------------------------------ a seal, peeking out

export const seal = () => {
  const eyes = g(
    circle({ class: 'ink', cx: 124, cy: 106, r: 3 }), circle({ class: 'ink', cx: 138, cy: 106, r: 3 })
  )
  const whiskers = [
    path({ class: 'whisker', d: 'M124 117l-12 -2 M124 119l-12 2' }),
    path({ class: 'whisker', d: 'M138 117l12 -2 M138 119l12 2' })
  ]
  const look = g(
    path({ class: 'seal', d: 'M108 150 C 106 112 116 92 130 92 C 144 92 154 112 152 150 Z' }),
    eyes,
    ellipse({ class: 'ink', cx: 131, cy: 114, rx: 3, ry: 2 }),
    ...whiskers
  )
  const rings = g()
  const s = stage('A seal peeking out of a hole in the ice and looking around', FLAT,
    ellipse({ class: 'hole', cx: 130, cy: 140, rx: 34, ry: 8 }),
    rings,
    ...aboveGround(look),
    path({ class: 'ice-rim', d: 'M96 140 a34 8 0 0 0 68 0' })
  )

  const UNDER = 62
  const rise = spring(120, 10, still() ? 0 : UNDER)
  const headA = spring(55, 9)
  const gaze = spring(260, 22)
  const twitch = spring(500, 9)
  let lid = 1

  const draw = (dt, t) => {
    put(look, move(0, rise.step(dt) + 1.2 * Math.sin(t * 1.7)), turn(headA.step(dt), 130, 150))
    put(eyes, move(gaze.step(dt), 0), scale(1, lid, 131, 106))
    const w = twitch.step(dt)
    put(whiskers[0], turn(w, 124, 118))
    put(whiskers[1], turn(-w, 138, 118))
  }
  draw(0, 0)

  // The water answers every time the seal breaks it.
  const ripple = (size = 1) => {
    const ring = ellipse({ class: 'ice-rim', cx: 130, cy: 140 })
    rings.append(ring)
    s.tween(1.1, e => {
      ring.setAttribute('rx', n(30 + 26 * size * e))
      ring.setAttribute('ry', n(7 + 6 * size * e))
      ring.style.opacity = n(0.7 * (1 - e))
    }, u => 1 - (1 - u) ** 2).then(() => ring.remove())
  }
  const blink = async () => {
    await s.tween(0.07, e => { lid = 1 - 0.9 * e })
    await s.tween(0.12, e => { lid = 0.1 + 0.9 * e })
  }
  // The eyes go first and the head follows them.
  const lookTo = async deg => {
    gaze.to = deg / 6
    await s.wait(0.2)
    headA.to = deg
  }

  const play = async () => {
    if (still()) return
    s.always(draw)
    for (;;) {
      await s.wait(rand(0.6, 1.2))
      rise.to = 0
      ripple(1)
      await s.wait(0.25)
      ripple(0.6)
      await s.wait(0.8)
      await blink()
      await lookTo(-13)
      await s.wait(rand(1, 1.5))
      twitch.v = 150
      await s.wait(0.4)
      await lookTo(13)
      await s.wait(rand(1.1, 1.6))
      await blink()
      await lookTo(0)
      await s.wait(0.8)
      twitch.v = -150
      await s.wait(0.5)
      rise.to = UNDER
      await s.wait(0.22)
      ripple(1)
      await s.wait(rand(1.8, 2.8))
    }
  }
  return { el: s.el, play }
}

// ------------------------------------------------------------------ a polar bear and two cubs

const BEAR = 'M-46 -22C-48 -37 -30 -45 -10 -43C8 -45 22 -41 30 -33C35 -31 39 -31 43 -30C49 -30 55 -27 58 -23C60 -20 57 -17 52 -17C46 -17 41 -16 37 -14C31 -10 26 -12 20 -12L-30 -12C-40 -12 -46 -15 -46 -22Z'

// A bear walks by the distance it has covered, not by the clock: a foot on
// the ground stays where it was put while the body passes over it, then
// lifts and swings forward. Four feet, each a quarter of a stride apart.
const LEG = 16
const SWEEP = 6
const DUTY = 0.62
const STRIDE = 2 * SWEEP / DUTY
const GAIT = [0, 0.5, 0.25, 0.75]

const bear = size => {
  const legs = [-37, -27, 14, 24].map(lx => ({
    lx,
    el: path({ class: 'bear', d: `M${lx - 4.5} -16h9v13.5q0 2.5 -2.5 2.5h-4q-2.5 0 -2.5 -2.5Z` })
  }))
  const body = g(
    path({ class: 'bear', d: BEAR }),
    circle({ class: 'bear-ear', cx: 39, cy: -31, r: 2.6 }),
    circle({ class: 'ink', cx: 49, cy: -25.5, r: 1.2 }),
    circle({ class: 'ink', cx: 57.4, cy: -21.5, r: 1.6 })
  )
  const el = g(...legs.map(l => l.el), body)
  let x = 0
  let walked = 0
  const b = {
    el,
    get x () { return x },
    // Placed on the snow, and faded at the edges of the picture so a bear
    // walks in out of the haze and off into it.
    place (at) {
      x = at
      put(el, move(x, GROUND - 2), `scale(${size})`)
      fade(el, Math.min(1, Math.max(0, (x + 58 * size) / 36)) * Math.min(1, Math.max(0, (W - x + 46 * size) / 36)))
    },
    walkTo (at) {
      walked += Math.abs(at - x) / size
      b.place(at)
      const stride = walked / STRIDE
      legs.forEach((leg, i) => {
        const p = (stride + GAIT[i]) % 1
        let foot = SWEEP - 2 * SWEEP * p / DUTY
        let lifted = 0
        if (p >= DUTY) {
          const u = (p - DUTY) / (1 - DUTY)
          foot = -SWEEP + 2 * SWEEP * smooth(u)
          lifted = Math.sin(u * Math.PI)
        }
        const a = Math.asin(foot / LEG)
        put(leg.el, move(leg.lx, -16), `rotate(${n(-a * DEG)})`, `scale(1 ${n((1 - 0.2 * lifted) / Math.cos(a))})`, move(-leg.lx, 16))
      })
      put(body, move(0, -0.5 - 0.5 * Math.sin(stride * TAU * 2)), turn(0.9 * Math.sin(stride * TAU), 0, -28))
    }
  }
  return b
}

export const bears = () => {
  const mother = bear(0.95)
  const cubs = [bear(0.5), bear(0.44)]
  const s = stage('A polar bear walking with her two cubs', FLAT, cubs[1].el, cubs[0].el, mother.el)
  const START = -58
  const END = W + 165
  const follow = [78, 122]
  let lead = still() ? 180 : START
  const set = (how, t) => {
    mother[how](lead)
    // The cubs keep falling behind and hurrying to catch up.
    cubs.forEach((c, i) => c[how](lead - follow[i] + 9 * wind(t * 0.8, 3 + i * 4)))
  }
  set('place', 0)
  const play = () => {
    if (still()) return
    set('walkTo', 0)
    s.always((dt, t) => {
      lead += 19 * dt
      if (lead > END) { lead = START; set('place', t) }
      set('walkTo', t)
    })
  }
  return { el: s.el, play }
}

// ------------------------------------------------------------------ a snowball rolling downhill

// The hill is one curve. It is measured once, so the ball can be placed by
// the distance it has rolled and turned by exactly that much.
const HILL = [[0, 40], [60, 46], [150, 110], [W, 128]]
const hill = (() => {
  const at = u => [0, 1].map(k =>
    (1 - u) ** 3 * HILL[0][k] + 3 * (1 - u) ** 2 * u * HILL[1][k] + 3 * (1 - u) * u * u * HILL[2][k] + u ** 3 * HILL[3][k])
  const pts = [{ p: at(0), d: 0 }]
  for (let i = 1; i <= 160; i++) {
    const p = at(i / 160)
    const q = pts[i - 1]
    pts.push({ p, d: q.d + Math.hypot(p[0] - q.p[0], p[1] - q.p[1]) })
  }
  const length = pts[pts.length - 1].d
  // The point a distance d along the hill, and the slope there.
  const point = d => {
    let i = 1
    while (i < pts.length - 1 && pts[i].d < d) i++
    const a = pts[i - 1]
    const b = pts[i]
    const u = Math.min(1, Math.max(0, (d - a.d) / (b.d - a.d)))
    return { x: a.p[0] + (b.p[0] - a.p[0]) * u, y: a.p[1] + (b.p[1] - a.p[1]) * u, slope: Math.atan2(b.p[1] - a.p[1], b.p[0] - a.p[0]) }
  }
  return { length, point, d: `M${HILL[0]} C ${HILL[1]} ${HILL[2]} ${HILL[3]}` }
})()

export const snowball = () => {
  const ball = g(
    circle({ class: 'snow', cx: 0, cy: 0, r: 10 }),
    path({ class: 'ink-line', d: 'M-6 3a7 7 0 0 1 3 -9' })
  )
  const track = path({ class: 'horizon', d: hill.d, 'stroke-dasharray': '0 999' })
  track.style.strokeWidth = 2.6
  track.style.opacity = 0.9
  const fx = g()
  const s = stage('A snowball rolling downhill and growing', hill.d, track, ball, fx)

  const TOP = 12
  const REST = hill.length * 0.83
  const squash = spring(280, 11)
  let d = still() ? REST : TOP
  let v = 0
  let spin = 0
  let grown = 1
  let dust = 0
  let at = hill.point(d)
  let r = 4.5

  const draw = dt => {
    const q = squash.step(dt)
    r = (4.5 + 16 * (Math.max(0, d - TOP) / (REST - TOP)) ** 0.85) * grown
    at = hill.point(d)
    const cx = at.x + Math.sin(at.slope) * r
    const cy = at.y - Math.cos(at.slope) * r
    put(ball, move(cx, cy + q * r), `scale(${n(r / 10 * (1 + q * 0.5))} ${n(r / 10 * (1 - q))})`, `rotate(${n(spin * DEG)})`)
    track.setAttribute('stroke-dasharray', `${n(Math.max(0, d - TOP))} 999`)
    track.setAttribute('stroke-dashoffset', n(-TOP))
  }
  draw(0)

  const roll = () => new Promise(resolve => {
    const job = s.always(dt => {
      // Pulled by the slope, held back by the snow it gathers, and braked
      // over the last stretch so it comes to rest where the hill runs out.
      v += (300 * Math.sin(at.slope) - 0.3 * v) * dt
      const left = REST - d
      if (left < 46) v = Math.min(v, Math.sqrt(2 * 26 * Math.max(0, left)) + 1.5)
      const step = v * dt
      d += step
      spin += step / r
      dust -= dt
      if (dust < 0 && v > 35) {
        dust = 0.09
        puff(s, fx, at.x - 2, at.y - 1, 2, v / 110, -150, 30)
      }
      if (left < 0.6) {
        s.stop(job)
        squash.v = 1.6
        puff(s, fx, at.x + r * 0.7, at.y, 9, 1, -60, 50)
        resolve()
      }
    })
  })

  const play = async () => {
    if (still()) return
    s.always(draw)
    for (;;) {
      d = TOP
      v = 16
      await s.tween(0.3, e => { grown = e; fade(ball, e) }, backOut)
      grown = 1
      await roll()
      await s.wait(2.2)
      await s.tween(0.7, e => { fade(ball, 1 - e); fade(track, 1 - e) })
      track.setAttribute('stroke-dasharray', '0 999')
      d = TOP
      fade(track, 1)
      await s.wait(0.3)
    }
  }
  return { el: s.el, play }
}

// ------------------------------------------------------------------ a snowy owl, reading closely

export const owl = () => {
  const EYES = [118, 142]
  const lids = EYES.map(cx => ellipse({ class: 'lid', cx, cy: 74, rx: 10, ry: 10 }))
  const pupils = g(...EYES.map(cx => circle({ class: 'ink', cx, cy: 74, r: 4.5 })))
  const face = g(
    circle({ class: 'owl', cx: 130, cy: 76, r: 30 }),
    ...EYES.map(cx => circle({ class: 'owl-eye', cx, cy: 74, r: 9 })),
    pupils,
    ...lids,
    polygon({ class: 'beak', points: '126,84 134,84 130,92' }),
    path({ class: 'speckle', d: 'M112 60h4 M140 58h5 M126 54h3' })
  )
  const chest = g(
    path({ class: 'owl', d: 'M104 100 C 98 128 108 140 130 140 C 152 140 162 128 156 100 Z' }),
    path({ class: 'speckle', d: 'M114 112h5 M136 116h6 M122 126h5 M144 128h4 M112 130h3' })
  )
  const leaf = path({ class: 'stick' })
  fade(leaf, 0)
  const s = stage('A snowy owl reading closely, then tilting its head', FLAT,
    chest,
    face,
    path({ class: 'book', d: 'M100 132 l30 -6 l30 6 v8 l-30 -6 l-30 6 Z' }),
    path({ class: 'page-line', d: 'M130 126 v14' }),
    leaf
  )

  const gazeX = spring(520, 34)
  const gazeY = spring(200, 22)
  const lid = spring(300, 26)
  const tilt = spring(85, 9)
  const sway = spring(120, 14)
  const ruffle = spring(380, 9)

  const draw = (dt, t) => {
    const x = gazeX.step(dt)
    put(pupils, move(x, gazeY.step(dt)))
    const l = Math.min(1, Math.max(0, lid.step(dt)))
    lids.forEach((el, i) => put(el, scale(1, l, EYES[i], 64)))
    put(face, move(sway.step(dt), 0), turn(tilt.step(dt) + x * 0.5, 130, 100))
    const r = ruffle.step(dt)
    put(chest, scale(1 + r + 0.008 * Math.sin(t * 2), 1 - r * 0.5 + 0.012 * Math.sin(t * 2), 130, 140))
  }
  draw(0, 0)

  const blink = async () => {
    const open = lid.to
    lid.to = 1
    await s.wait(0.13)
    lid.to = open
    await s.wait(0.14)
  }
  // A page lifts at the spine and falls over to the other side.
  const turnPage = async () => {
    fade(leaf, 1)
    await s.tween(0.55, e => {
      const a = e * Math.PI
      leaf.setAttribute('d', `M130 127 Q ${n(130 + 17 * Math.cos(a))} ${n(128 - 16 * Math.sin(a))} ${n(130 + 30 * Math.cos(a))} ${n(132 - 20 * Math.sin(a))}`)
    })
    fade(leaf, 0)
  }
  // Read a line the way eyes do: short hops with a rest between.
  const readLine = async () => {
    for (const x of [-3.2, -1.2, 0.9, 3.2]) {
      gazeX.to = x
      await s.wait(rand(0.2, 0.36))
    }
  }

  const play = async () => {
    if (still()) return
    s.always(draw)
    for (;;) {
      // Head down, lids half closed, reading.
      lid.to = 0.34
      gazeY.to = 3.2
      const lines = 2 + Math.round(Math.random() * 2)
      for (let i = 0; i < lines; i++) await readLine()
      await turnPage()
      await readLine()
      // Something on the page. Look up, shift for a better view, tilt.
      gazeX.to = 0
      gazeY.to = 0
      lid.to = 0
      await s.wait(0.5)
      await blink()
      sway.to = -5
      await s.wait(0.4)
      sway.to = 5
      await s.wait(0.45)
      sway.to = 0
      await s.wait(0.3)
      tilt.to = Math.random() < 0.5 ? 20 : -20
      await s.wait(rand(1.3, 1.9))
      await blink()
      tilt.to = 0
      await s.wait(0.5)
      ruffle.v = 0.9
      await s.wait(0.9)
    }
  }
  return { el: s.el, play }
}

// ------------------------------------------------------------------ a snowball fight

export const snowfight = () => {
  const fx = g()
  const shot = circle({ class: 'snow', r: 5 })
  fade(shot, 0)
  const target = g(
    path({ class: 'snow', d: 'M188 140 C 184 116 192 104 204 104 C 216 104 224 116 220 140 Z' }),
    circle({ class: 'snow', cx: 204, cy: 96, r: 13 }),
    circle({ class: 'ink', cx: 200, cy: 94, r: 1.5 }), circle({ class: 'ink', cx: 208, cy: 94, r: 1.5 }),
    polygon({ class: 'carrot', points: '204,97 194,99 204,101' })
  )
  // Whoever is behind the fort: all we ever see is the throwing arm.
  const arm = g(
    path({ class: 'parka', d: 'M56 120 l3 -22 l7 1 l-3 22 Z' }),
    circle({ class: 'mitt', cx: 63, cy: 94, r: 6 })
  )
  const fort = path({ class: 'snow', d: 'M30 140v-26h12v6h10v-6h12v6h10v-6h12v26Z' })
  const s = stage('A snowball fight: a snowball arcs over a snow fort at a snowman', FLAT, ...aboveGround(arm), fort, target, shot, fx)

  const HAND = [72, 97]
  const G = 420
  const rock = spring(125, 7)
  const armUp = spring(260, 20, 32)
  const armA = spring(420, 22, -20)

  const draw = dt => {
    put(target, turn(rock.step(dt), 204, 140))
    put(arm, move(0, armUp.step(dt)), turn(armA.step(dt), 60, 120))
  }
  draw(0)

  // One throw on a true arc, aimed to land on (tx, ty) after `air` seconds.
  const fly = (tx, ty, air) => {
    const vx = (tx - HAND[0]) / air
    const vy = (ty - HAND[1] - 0.5 * G * air * air) / air
    put(shot, move(...HAND))
    fade(shot, 1)
    return s.tween(air, (e, u) => {
      const t = u * air
      put(shot, move(HAND[0] + vx * t, HAND[1] + vy * t + 0.5 * G * t * t))
    }, linear).then(() => { fade(shot, 0); return { vx, vy: vy + G * air } })
  }

  const play = async () => {
    if (still()) return
    s.always(draw)
    for (;;) {
      await s.wait(rand(1.3, 2.4))
      // Up from behind the wall and back, then the snap forward.
      armUp.to = 0
      armA.to = -48
      await s.wait(0.42)
      armA.to = 34
      await s.wait(0.07)
      const aim = Math.random()
      const throwing = aim < 0.45 ? fly(204, 96, 0.85) : aim < 0.8 ? fly(203, 121, 0.8) : fly(250, 138, 1.15)
      await s.wait(0.2)
      armUp.to = 32
      armA.to = -20
      const hit = await throwing
      if (aim < 0.8) {
        const high = aim < 0.45
        rock.v += (high ? 150 : 80)
        puff(s, fx, 198, high ? 96 : 121, 13, 1.2, Math.atan2(-Math.abs(hit.vy) * 0.6, -hit.vx * 0.4) * DEG, 65)
      } else {
        puff(s, fx, 250, 138, 7, 0.8, -70, 50)
      }
    }
  }
  return { el: s.el, play }
}

export const SCENES = { snowman, waver, snowflake, fox, seal, bears, snowball, owl, snowfight, husky }
