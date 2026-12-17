package main

// The picture people see: the scored design itself, rendered in 3D on a
// winter night. Domes are drawn with their block courses, the tunnel as a
// snow-covered mound, the dug ramp in front of the door, warm light
// spilling from the doorway. A small plan in the corner keeps the honest
// diagram: the wind ring (blue cold inside, orange warm, hollow where the
// door is sheltered) and anything that fails a check in red.
//
// Everything comes from the same model the score reads: what is shown is
// what is scored.

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/inconsolata"
	"golang.org/x/image/math/fixed"
)

const (
	renderW, renderH = 720, 450
	gridStep         = 0.03 // m, the heightfield's cell
)

// scene is the snow surface as a heightfield, with which dome (or the
// tunnel) each cell belongs to, for the block pattern.
type scene struct {
	g          Genome
	m          Model
	x0, y0     float64
	nx, ny     int
	h          []float64
	owner      []int8 // -1 snow, -2 tunnel, else a dome
	top        float64
	doorP      [3]float64
	doorFacing pt
}

func newScene(g Genome, m Model) *scene {
	lo, hi := pt{math.Inf(1), math.Inf(1)}, pt{math.Inf(-1), math.Inf(-1)}
	grow := func(p pt, r float64) {
		lo = pt{math.Min(lo.x, p.x-r), math.Min(lo.y, p.y-r)}
		hi = pt{math.Max(hi.x, p.x+r), math.Max(hi.y, p.y+r)}
	}
	for _, d := range g.Domes {
		grow(centre(d), d.A+0.5)
	}
	for _, p := range m.Path {
		grow(p, 2.5)
	}
	s := &scene{g: g, m: m, x0: lo.x, y0: lo.y}
	s.nx, s.ny = int((hi.x-lo.x)/gridStep)+1, int((hi.y-lo.y)/gridStep)+1
	s.h = make([]float64, s.nx*s.ny)
	s.owner = make([]int8, s.nx*s.ny)
	roof := math.Max(0.12, crawlH-g.Sunk+wall) // the tunnel's roof above the snow
	door := m.Path[len(m.Path)-1]
	for j := range s.ny {
		for i := range s.nx {
			p := pt{s.x0 + float64(i)*gridStep, s.y0 + float64(j)*gridStep}
			z, who := 0.0, int8(-1)
			// the ramp dug down to the door, as long as the door is deep
			if g.Sunk > 0 {
				along := p.sub(door).dot(m.Facing)
				side := math.Abs(p.sub(door).dot(pt{-m.Facing.y, m.Facing.x}))
				if along > 0 && along < g.Sunk+0.3 && side < crawlW/2+0.1 {
					z = -g.Sunk * (1 - along/(g.Sunk+0.3))
				}
			}
			for k := 0; k+1 < len(m.Path); k++ {
				dd := segDist(p, m.Path[k], m.Path[k+1])
				if half := crawlW/2 + wall; dd < half+0.15 {
					// a rounded mound over the tunnel
					t := math.Max(0, 1-math.Pow(dd/(half+0.15), 2))
					if hz := roof * math.Sqrt(t); hz > z {
						z, who = hz, -2
					}
				}
			}
			for k, d := range g.Domes {
				r := centre(d).dist(p)
				if r < d.A+wall {
					hz := d.height(math.Min(r, d.A-1e-9)) + wall
					if r >= d.A {
						hz = wall * (d.A + wall - r) / wall
					}
					if d.Pillar > 0 && r <= d.Pillar {
						_, hp := d.ridge()
						hz = hp + wall
					}
					if hz > z {
						z, who = hz, int8(k)
					}
				}
			}
			if who == -1 { // wind-carved ripples in the snow
				z += 0.015 * (math.Sin(p.x*3.1+math.Sin(p.y*1.7)) + math.Sin(p.y*2.3+p.x*0.6))
			}
			s.h[j*s.nx+i], s.owner[j*s.nx+i] = z, who
			s.top = math.Max(s.top, z)
		}
	}
	s.doorP = [3]float64{door.x, door.y, -g.Sunk + crawlH/2}
	s.doorFacing = m.Facing
	return s
}

func (s *scene) height(x, y float64) float64 {
	fx, fy := (x-s.x0)/gridStep, (y-s.y0)/gridStep
	i, j := int(math.Floor(fx)), int(math.Floor(fy))
	if i < 0 || j < 0 || i+1 >= s.nx || j+1 >= s.ny {
		return 0.015 * (math.Sin(x*3.1+math.Sin(y*1.7)) + math.Sin(y*2.3+x*0.6))
	}
	a, b := fx-float64(i), fy-float64(j)
	h := s.h
	n := s.nx
	return (1-a)*(1-b)*h[j*n+i] + a*(1-b)*h[j*n+i+1] + (1-a)*b*h[(j+1)*n+i] + a*b*h[(j+1)*n+i+1]
}

func (s *scene) ownerAt(x, y float64) int8 {
	i, j := int(math.Round((x-s.x0)/gridStep)), int(math.Round((y-s.y0)/gridStep))
	if i < 0 || j < 0 || i >= s.nx || j >= s.ny {
		return -1
	}
	return s.owner[j*s.nx+i]
}

type vec [3]float64

func (a vec) add(b vec) vec     { return vec{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a vec) sub(b vec) vec     { return vec{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func (a vec) mul(k float64) vec { return vec{a[0] * k, a[1] * k, a[2] * k} }
func (a vec) dot(b vec) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func (a vec) norm() vec         { return a.mul(1 / math.Sqrt(a.dot(a))) }
func (a vec) cross(b vec) vec {
	return vec{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// march finds where a ray meets the snow, or false for the sky.
func (s *scene) march(o, d vec, far float64) (vec, bool) {
	t := 0.0
	prev := o
	for t < far {
		p := o.add(d.mul(t))
		h := s.height(p[0], p[1])
		if p[2] <= h {
			// bisect between the last point above and this one
			a, b := prev, p
			for range 12 {
				mid := a.add(b).mul(0.5)
				if mid[2] <= s.height(mid[0], mid[1]) {
					b = mid
				} else {
					a = mid
				}
			}
			return b, true
		}
		if p[2] > s.top+0.5 && d[2] >= 0 {
			return p, false
		}
		prev = p
		t += math.Max(0.015, (p[2]-h)*0.4)
	}
	return o, false
}

func (s *scene) normal(x, y float64) vec {
	const e = 0.03
	dx := s.height(x+e, y) - s.height(x-e, y)
	dy := s.height(x, y+e) - s.height(x, y-e)
	return vec{-dx, -dy, 2 * e}.norm()
}

// blockLine darkens the joints between blocks on a dome: courses every
// 0.35 m of height, joints every 0.6 m round, staggered course to course.
func (s *scene) blockLine(p vec, k int) float64 {
	d := s.g.Domes[k]
	r := math.Hypot(p[0]-d.X, p[1]-d.Y)
	if p[2] < 0.05 || r < 0.3 {
		return 1
	}
	course := p[2] / 0.35
	ci := math.Floor(course)
	fr := course - ci
	theta := math.Atan2(p[1]-d.Y, p[0]-d.X)
	n := math.Max(3, math.Round(2*math.Pi*r/0.6))
	u := theta/(2*math.Pi)*n + 0.5*math.Mod(ci, 2)
	fu := u - math.Floor(u)
	line := 1.0
	if fr < 0.06 || fr > 0.97 {
		line = 0.72
	}
	if fu < 0.05*n/(2*math.Pi*r/0.6) || fu > 0.98 {
		line = math.Min(line, 0.8)
	}
	return line
}

var (
	moonDir  = vec{-0.6, 0.4, 0.45}.norm()
	snowBase = vec{0.93, 0.96, 1.0}
)

func (s *scene) shade(p vec, view vec) vec {
	n := s.normal(p[0], p[1])
	lambert := math.Max(0, n.dot(moonDir))
	// shadow: is the moon hidden?
	shadow := 1.0
	if _, hit := s.march(p.add(n.mul(0.03)), moonDir, 12); hit {
		shadow = 0.25
	}
	sky := 0.10 + 0.08*n[2]
	c := vec{snowBase[0] * sky * 0.5, snowBase[1] * sky * 0.75, snowBase[2] * sky * 1.2}
	c = c.add(vec{0.62, 0.7, 0.85}.mul(0.75 * lambert * shadow))
	// a sheen toward the viewer, as packed snow has
	h := moonDir.sub(view).norm()
	c = c.add(vec{0.25, 0.27, 0.3}.mul(math.Pow(math.Max(0, n.dot(h)), 30) * shadow))
	// warm light from the doorway
	dp := vec{s.doorP[0], s.doorP[1], s.doorP[2]}
	to := dp.sub(p)
	dist2 := to.dot(to)
	front := vec{s.doorFacing.x, s.doorFacing.y, 0}
	if facing := -to.norm().dot(front); facing > -0.2 {
		k := 1.3 * math.Max(0, n.dot(to.norm())*0.6+0.4) / (0.4 + dist2) * (0.4 + 0.6*facing)
		c = c.add(vec{1.0, 0.55, 0.2}.mul(k))
	}
	if k := s.ownerAt(p[0], p[1]); k >= 0 {
		if s.g.Domes[k].Bank > 0 { // packed snow hides the blocks: a soft drift
			c = c.mul(0.97 + 0.03*math.Sin(p[0]*7+math.Sin(p[1]*5)*2))
		} else {
			c = c.mul(s.blockLine(p, int(k)))
		}
	}
	return c
}

func hash(x, y int) float64 {
	h := uint32(x*374761393 + y*668265263)
	h = (h ^ (h >> 13)) * 1274126177
	return float64(h^(h>>16)) / float64(1<<32)
}

// sky is the night: deep blue above, teal at the horizon, stars, and an
// aurora.
func sky(d vec, px, py int) vec {
	e := math.Max(0, d[2])
	c := vec{0.02, 0.05, 0.13}.mul(1 - e).add(vec{0.01, 0.02, 0.06}.mul(e))
	c = c.add(vec{0.05, 0.16, 0.2}.mul(math.Pow(1-e, 6)))
	az := math.Atan2(d[1], d[0])
	band := math.Exp(-math.Pow((e-0.2-0.06*math.Sin(az*3.0))/0.08, 2))
	curtain := 0.5 + 0.5*math.Sin(az*23+4*math.Sin(az*5))
	c = c.add(vec{0.1, 0.9, 0.5}.mul(0.35 * band * (0.5 + 0.5*curtain) * (1 - e)))
	if hash(px, py) > 0.9975 && e > 0.05 {
		b := 0.5 + 0.5*hash(py, px)
		c = c.add(vec{b, b, b})
	}
	return c
}

func tone(c vec) color.RGBA {
	f := func(x float64) uint8 {
		x = x / (1 + x*0.35)
		return uint8(255 * math.Pow(clamp(x, 0, 1), 1/2.2))
	}
	return color.RGBA{f(c[0]), f(c[1]), f(c[2]), 255}
}

// draw is the problem's picture: the render, a plan inset and the key
// numbers.
func draw(g Genome) image.Image { return render(g, "") }

// render is the picture with a name before the headline number.
func render(g Genome, name string) image.Image {
	m := g.model()
	s := newScene(g, m)
	// the camera: off to one side of the door, looking down a little
	var cx, cy float64
	for _, d := range g.Domes {
		cx, cy = cx+d.X/float64(len(g.Domes)), cy+d.Y/float64(len(g.Domes))
	}
	span := 0.0
	for _, d := range g.Domes {
		span = math.Max(span, math.Hypot(d.X-cx, d.Y-cy)+d.A)
	}
	for _, p := range m.Path {
		span = math.Max(span, math.Hypot(p.x-cx, p.y-cy)+0.6)
	}
	// frame the whole build, tunnel included, seen three-quarters from the door side
	// look from the tunnel's side, a little round from it and from above,
	// so the whole way in shows
	var mid pt
	for _, p := range m.Path {
		mid = mid.add(p.mul(1 / float64(len(m.Path))))
	}
	side := mid.sub(pt{cx, cy})
	az := math.Atan2(side.y, side.x) + 0.6
	if side.dist(pt{}) < 0.1 {
		az = math.Atan2(m.Facing.y, m.Facing.x) + 0.6
	}
	cx, cy = (2*cx+mid.x)/3, (2*cy+mid.y)/3
	dist := span*2.3 + 2
	eye := vec{cx + dist*math.Cos(az), cy + dist*math.Sin(az), dist * 0.3}
	look := vec{cx, cy, 0.9}
	fwd := look.sub(eye).norm()
	right := fwd.cross(vec{0, 0, 1}).norm()
	up := right.cross(fwd)
	fov := math.Tan(18 * math.Pi / 180)

	im := image.NewRGBA(image.Rect(0, 0, renderW, renderH))
	var wg sync.WaitGroup
	rows := make(chan int, renderH)
	for y := range renderH {
		rows <- y
	}
	close(rows)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				for x := range renderW {
					var c vec
					// two samples a pixel, for smoother edges
					for _, j := range [][2]float64{{0.25, 0.3}, {0.75, 0.7}} {
						u := (2*(float64(x)+j[0])/renderW - 1) * fov * renderW / renderH
						v := (1 - 2*(float64(y)+j[1])/renderH) * fov
						d := fwd.add(right.mul(u)).add(up.mul(v)).norm()
						p, hit := s.march(eye, d, dist*4)
						if hit {
							col := s.shade(p, d)
							// distant snow fades into the night
							fog := math.Exp(-math.Max(0, p.sub(eye).dot(d)-dist) * 0.06)
							c = c.add(col.mul(fog).add(sky(vec{d[0], d[1], 0}, x, y).mul(1 - fog)))
						} else {
							c = c.add(sky(d, x, y))
						}
					}
					im.SetRGBA(x, y, tone(c.mul(0.5)))
				}
			}
		}()
	}
	wg.Wait()

	// the doorway glows
	door := vec{s.doorP[0], s.doorP[1], s.doorP[2]}
	if dx, dy, ok := project(door, eye, fwd, right, up, fov); ok {
		// only where nothing stands between the eye and the door
		to := door.sub(eye)
		p, hit := s.march(eye, to.norm(), dist*4)
		if !hit || p.sub(eye).dot(p.sub(eye)) > to.dot(to)-0.5 {
			glow(im, dx, dy, 14)
		}
	}

	inset(im, g, m)
	caption(im, g, m, name)
	return im
}

func project(p, eye, fwd, right, up vec, fov float64) (float64, float64, bool) {
	q := p.sub(eye)
	z := q.dot(fwd)
	if z <= 0 {
		return 0, 0, false
	}
	u, v := q.dot(right)/z/fov, q.dot(up)/z/fov
	return (u*renderH/renderW + 1) / 2 * renderW, (1 - v) / 2 * renderH, true
}

func glow(im *image.RGBA, x, y, r float64) {
	for yy := int(y - 3*r); yy <= int(y+3*r); yy++ {
		for xx := int(x - 3*r); xx <= int(x+3*r); xx++ {
			if !(image.Point{xx, yy}.In(im.Bounds())) {
				continue
			}
			d := math.Hypot(float64(xx)-x, (float64(yy)-y)*1.3) / r
			k := math.Exp(-d * d)
			c := im.RGBAAt(xx, yy)
			add := func(a uint8, b float64) uint8 { return uint8(math.Min(255, float64(a)+b*k)) }
			im.SetRGBA(xx, yy, color.RGBA{add(c.R, 255), add(c.G, 170), add(c.B, 70), 255})
		}
	}
}

// inset lays the plan diagram, wind ring and all, in the top right.
func inset(im *image.RGBA, g Genome, m Model) {
	plan := diagram(g).(canvas).SubImage(image.Rect(0, 0, 320, 320))
	const size, pad = 150, 12
	at := image.Rect(renderW-size-pad, pad, renderW-pad, pad+size)
	xdraw.CatmullRom.Scale(im, at, plan, plan.Bounds(), xdraw.Over, &xdraw.Options{})
}

// text draws a line in a bitmap face, scaled up by k.
func text(im *image.RGBA, x, y int, k float64, face font.Face, col color.RGBA, line string) {
	w := font.MeasureString(face, line).Ceil()
	tmp := image.NewRGBA(image.Rect(0, 0, w, 20))
	d := font.Drawer{Dst: tmp, Src: image.NewUniform(col), Face: face, Dot: fixed.P(0, 14)}
	d.DrawString(line)
	at := image.Rect(x, y, x+int(float64(w)*k), y+int(20*k))
	xdraw.CatmullRom.Scale(im, at, tmp, tmp.Bounds(), xdraw.Over, nil)
}

// caption writes the key numbers along the bottom, on a dark band.
func caption(im *image.RGBA, g Genome, m Model, name string) {
	for y := renderH - 62; y < renderH; y++ {
		for x := range renderW {
			c := im.RGBAAt(x, y)
			im.SetRGBA(x, y, color.RGBA{c.R / 3, c.G / 3, c.B / 3, 255})
		}
	}
	shape := "one dome"
	if n := len(g.Domes); n > 1 {
		shape = fmt.Sprintf("%d domes", n)
	}
	for _, d := range g.Domes {
		if d.Pillar > 0 {
			shape += " on a pillar"
			break
		}
	}
	sheltered := 0
	for _, s := range m.Sheltered {
		if s {
			sheltered++
		}
	}
	title := fmt.Sprintf("%.1f C inside, %d people, %g C out", mean(m.Inside), people, outside)
	if name != "" {
		title = name + ": " + title
	}
	for _, d := range g.Domes {
		if d.Bank > 0 {
			shape += fmt.Sprintf(", banked %.0fcm", 100*d.Bank)
			break
		}
	}
	if g.Seal && len(g.Tunnel) > 0 {
		shape += ", chinked"
	}
	sub := fmt.Sprintf("%s  |  %.0f blocks, %.1f h for two  |  door sheltered %d/16",
		shape, m.Blocks, m.Hours, sheltered)
	var fails []string
	for name, ok := range evaluate(g).Checks {
		if !ok {
			fails = append(fails, name)
		}
	}
	if len(fails) > 0 {
		sort.Strings(fails)
		sub = "fails: " + strings.Join(fails, ", ") + "  |  " + sub
	}
	text(im, 14, renderH-62, 1.5, inconsolata.Bold8x16, color.RGBA{255, 214, 150, 255}, title)
	text(im, 14, renderH-26, 1, inconsolata.Regular8x16, color.RGBA{210, 225, 245, 255}, sub)
}
