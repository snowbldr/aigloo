// Snowfall behind the page. Light, slow, and off for anyone who asks for
// less motion. startSnow(canvas) is the whole interface.

export const startSnow = canvas => {
  const still = window.matchMedia('(prefers-reduced-motion: reduce)')
  const ctx = canvas.getContext('2d')
  let flakes = []
  let raf = 0

  const size = () => {
    const dpr = Math.min(window.devicePixelRatio || 1, 2)
    canvas.width = innerWidth * dpr
    canvas.height = innerHeight * dpr
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    const count = Math.round(Math.min(140, innerWidth / 9))
    flakes = Array.from({ length: count }, () => ({
      x: Math.random() * innerWidth,
      y: Math.random() * innerHeight,
      r: 0.6 + Math.random() * 1.9,
      v: 0.25 + Math.random() * 0.7,
      w: Math.random() * Math.PI * 2
    }))
  }

  const frame = () => {
    ctx.clearRect(0, 0, innerWidth, innerHeight)
    for (const f of flakes) {
      f.y += f.v
      f.w += 0.01
      f.x += Math.sin(f.w) * 0.35
      if (f.y > innerHeight + 4) { f.y = -4; f.x = Math.random() * innerWidth }
      ctx.globalAlpha = 0.35 + f.r / 4
      ctx.beginPath()
      ctx.arc(f.x, f.y, f.r, 0, Math.PI * 2)
      ctx.fillStyle = '#eaf7ff'
      ctx.fill()
    }
    raf = requestAnimationFrame(frame)
  }

  const start = () => {
    cancelAnimationFrame(raf)
    size()
    if (!still.matches) frame()
    else ctx.clearRect(0, 0, innerWidth, innerHeight)
  }

  addEventListener('resize', start)
  still.addEventListener('change', start)
  start()
}
