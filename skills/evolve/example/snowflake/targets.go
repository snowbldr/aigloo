package main

import "math"

// The targets are drawn by hand in code, on the same hex grid the crystal
// grows on, so what is compared is what is shown. Each is a picture of a
// kind of snow crystal, not the output of the model: the search has to find
// how close the model can come.

type target struct {
	Name string
	What string
	Mask []bool
}

var targets = []target{
	{"plate", "a hexagonal plate, 26 cells from centre to corner", plate(26)},
	{"star", "a six-arm star: thin straight arms 30 cells long round a small hexagon", star()},
	{"fern", "a fern-like dendrite: six arms with side branches that shorten toward the tip", fern()},
}

func targetNamed(name string) (target, bool) {
	for _, t := range targets {
		if t.Name == name {
			return t, true
		}
	}
	return target{}, false
}

func plate(radius int) []bool {
	m := make([]bool, W*W)
	for _, i := range inner {
		m[i] = dist(cellOf(i)) <= radius
	}
	return m
}

// stroke marks every cell whose centre lies within width of the segment
// from (x0, y0) to (x1, y1), in cell units.
func stroke(m []bool, x0, y0, x1, y1, width float64) {
	dx, dy := x1-x0, y1-y0
	ll := dx*dx + dy*dy
	for _, i := range inner {
		px, py := cellXY[i][0], cellXY[i][1]
		t := 0.0
		if ll > 0 {
			t = math.Max(0, math.Min(1, ((px-x0)*dx+(py-y0)*dy)/ll))
		}
		ex, ey := px-(x0+t*dx), py-(y0+t*dy)
		if ex*ex+ey*ey <= width*width {
			m[i] = true
		}
	}
}

// arm points along one of the six directions from the centre to a
// neighbour, the directions a hexagon's corners point in.
func arm(k int) (float64, float64) {
	a := float64(k) * math.Pi / 3
	return math.Cos(a), math.Sin(a)
}

func star() []bool {
	m := plate(3)
	for k := range 6 {
		ux, uy := arm(k)
		stroke(m, 0, 0, 30*ux, 30*uy, 1.0)
	}
	return m
}

func fern() []bool {
	m := plate(2)
	for k := range 6 {
		ux, uy := arm(k)
		stroke(m, 0, 0, 31*ux, 31*uy, 1.0)
		for t := 6.0; t <= 27; t += 3 {
			n := 0.42 * (32 - t) // branches shorten toward the tip
			for _, side := range []int{-1, 1} {
				vx, vy := arm(k + side)
				bx, by := t*ux, t*uy
				stroke(m, bx, by, bx+n*vx, by+n*vy, 0.6)
			}
		}
	}
	return m
}
