package main

import (
	"image"
	"image/color"
	"math"
)

// The picture: the plan on the left with a ring of dots for the sixteen
// winds (blue cold inside, orange warm), the domes' profiles on the right.
// What fails a check is drawn loud: hoop tension red, a tunnel through a
// dome red, a dome nobody can reach magenta.

var (
	snow    = color.RGBA{232, 238, 244, 255}
	shell   = color.RGBA{196, 222, 244, 255}
	rim     = color.RGBA{90, 120, 160, 255}
	tunnelC = color.RGBA{150, 168, 190, 255}
	doorC   = color.RGBA{240, 140, 30, 255}
	bad     = color.RGBA{220, 30, 40, 255}
	lost    = color.RGBA{220, 0, 200, 255}
	ink     = color.RGBA{40, 50, 70, 255}
)

type canvas struct{ *image.RGBA }

func (c canvas) dot(x, y, r float64, col color.RGBA) {
	for yy := int(y - r - 1); yy <= int(y+r+1); yy++ {
		for xx := int(x - r - 1); xx <= int(x+r+1); xx++ {
			if dx, dy := float64(xx)+0.5-x, float64(yy)+0.5-y; dx*dx+dy*dy <= r*r {
				c.SetRGBA(xx, yy, col)
			}
		}
	}
}

func (c canvas) line(x0, y0, x1, y1, w float64, col color.RGBA) {
	n := int(math.Hypot(x1-x0, y1-y0)) + 1
	for i := 0; i <= n; i++ {
		f := float64(i) / float64(n)
		c.dot(x0+f*(x1-x0), y0+f*(y1-y0), w/2, col)
	}
}

func (c canvas) fill(x0, y0, x1, y1 int, col color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c.SetRGBA(x, y, col)
		}
	}
}

func warmColour(t float64) color.RGBA {
	f := clamp((t-outside)/(warmCap-outside), 0, 1)
	return color.RGBA{uint8(40 + 210*f), uint8(90 + 60*f), uint8(220 - 190*f), 255}
}

// diagram is the plan and section: the honest drawing, shown small in the
// corner of the render.
func diagram(g Genome) image.Image {
	const planW, sectW, h = 320, 240, 320
	c := canvas{image.NewRGBA(image.Rect(0, 0, planW+sectW, h))}
	c.fill(0, 0, planW+sectW, h, snow)
	m := g.model()

	// plan: a fixed scale, centred on the domes
	const s = 20.0 // px per metre
	var cx, cy float64
	for _, d := range g.Domes {
		cx, cy = cx+d.X/float64(len(g.Domes)), cy+d.Y/float64(len(g.Domes))
	}
	at := func(p pt) (float64, float64) { return planW/2 + (p.x-cx)*s, h/2 - (p.y-cy)*s }
	for i, d := range g.Domes {
		x, y := at(centre(d))
		col := rim
		if !m.Reached[i] {
			col = lost
		}
		c.dot(x, y, d.A*s+1.5, col)
	}
	for _, d := range g.Domes {
		x, y := at(centre(d))
		c.dot(x, y, d.A*s-0.5, shell)
	}
	for _, d := range g.Domes {
		if d.Pillar > 0 {
			x, y := at(centre(d))
			c.dot(x, y, d.Pillar*s, rim)
		}
	}
	for i, d := range g.Domes { // where hoop tension starts, as a red ring
		if m.TensionAt[i] < 90 {
			for _, b := range d.rings(q) {
				if b.hoop < 0 {
					x, y := at(centre(d))
					for k := range 180 {
						a := float64(k) * math.Pi / 90
						c.dot(x+b.r*s*math.Cos(a), y-b.r*s*math.Sin(a), 1, bad)
					}
					break
				}
			}
		}
	}
	for i := 0; i+1 < len(m.Path); i++ {
		x0, y0 := at(m.Path[i])
		x1, y1 := at(m.Path[i+1])
		c.line(x0, y0, x1, y1, (crawlW+2*wall)*s, tunnelC)
	}
	for i := 0; i+1 < len(m.Path); i++ { // tunnel through a dome, red
		a, b := m.Path[i], m.Path[i+1]
		for k := range 40 {
			p := a.add(b.sub(a).mul((float64(k) + 0.5) / 40))
			if p.dist(m.Path[0]) < 0.3 {
				continue
			}
			for _, d := range g.Domes {
				if centre(d).dist(p) < d.A-0.05 {
					x, y := at(p)
					c.dot(x, y, 3, bad)
				}
			}
		}
	}
	dx, dy := at(m.Path[len(m.Path)-1])
	c.dot(dx, dy, 5, doorC)
	c.line(dx, dy, dx+m.Facing.x*12, dy-m.Facing.y*12, 2, doorC)
	for k, t := range m.Inside {
		d := dir(360 * float64(k) / directions)
		x, y := planW/2+d.x*(planW/2-10), h/2-d.y*(h/2-10)
		c.dot(x, y, 6, warmColour(t))
		if m.Sheltered[k] {
			c.dot(x, y, 2, snow)
		}
	}

	// section: every dome's profile on one centre line, the snow surface,
	// and the tunnel floor dug below it
	const ss = 34.0
	ox, gy := planW+sectW/2.0, 230.0
	c.line(planW+4, gy, planW+sectW-4, gy, 1, ink)
	tf := gy + g.Sunk*ss
	c.line(planW+4, tf, planW+40, tf, 2, tunnelC)
	c.line(planW+4, tf-crawlH*ss, planW+40, tf-crawlH*ss, 1, tunnelC)
	for _, d := range g.Domes {
		rs := d.rings(q)
		if d.Pillar > 0 {
			_, hp := d.ridge()
			for side := -1.0; side <= 1; side += 2 {
				c.line(ox+side*d.Pillar*ss, gy, ox+side*d.Pillar*ss, gy-hp*ss, 2, rim)
			}
		}
		for side := -1.0; side <= 1; side += 2 {
			for _, b := range rs {
				col := rim
				if b.hoop < 0 && -b.hoop/wall > tensionAllow {
					col = bad
				}
				c.dot(ox+side*b.r*ss, gy-b.z*ss, 1.5, col)
			}
		}
	}
	c.line(ox-lieL/2*ss, gy-2, ox+lieL/2*ss, gy-2, 3, doorC) // a person lying down, for scale
	return c
}
