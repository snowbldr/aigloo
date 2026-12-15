package main

// Reiter's hexagonal cellular automaton for snow crystal growth:
//
//	C. A. Reiter, "A local cellular model for snow crystal growth",
//	Chaos, Solitons & Fractals 23 (2005) 1111-1119.
//
// Every cell of a hexagonal grid holds an amount of water s. A cell with
// s >= 1 is frozen (ice). A cell is receptive when it is frozen or touches a
// frozen cell. One step:
//
//  1. Split s into two parts. Receptive cells: v = s, u = 0. Others: v = 0,
//     u = s.
//  2. Receptive cells gain the constant addition gamma: v += gamma.
//  3. The u part diffuses: u(z) += alpha/12 * (sum of the six neighbours'
//     u - 6 u(z)), which is alpha/2 times the gap between u and the mean of
//     its neighbours. Receptive cells take part with u = 0, so they soak up
//     vapour from around them.
//  4. s = u + v. Cells now at 1 or more are frozen.
//
// The grid starts at the background level beta everywhere, with the seed
// cells at 1. Cells on the edge of the grid are held at beta: the air far
// away. Water held by a receptive cell stays there; it never diffuses back
// out, so ice never melts.
//
// beta, gamma and alpha are Reiter's names. In plain words: beta is how
// humid the air is, gamma is how much vapour freezes onto the surface each
// step, alpha is how fast vapour spreads through the air.

import "math"

// R is the grid's radius in cells: the crystal grows inside a hexagon of
// this radius, and growth stops when ice comes within rim cells of its edge.
const (
	R   = 40
	W   = 2*R + 1
	rim = 3
)

// hex is a cell in axial coordinates.
type hex struct{ q, r int }

// the six neighbours, in turn round the cell
var around = []hex{{1, 0}, {0, 1}, {-1, 1}, {-1, 0}, {0, -1}, {1, -1}}

func dist(h hex) int {
	return max(abs(h.q), abs(h.r), abs(h.q+h.r))
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func index(h hex) int { return (h.r+R)*W + h.q + R }

func cellOf(i int) hex { return hex{i%W - R, i/W - R} }

// The grid is a W x W parallelogram in axial coordinates; the cells inside
// the hexagon of radius R-1 change, the ring at R is held at beta, and the
// corners outside are never read.
var (
	inner  = innerCells() // cells that change, in index order
	nbOff  = neighbourOffsets()
	cellXY = centres() // each cell's centre, neighbours one unit apart
)

// These are variable initialisers, not init, so the targets (package
// variables too) can use them.
func innerCells() []int {
	var in []int
	for i := range W * W {
		if dist(cellOf(i)) < R {
			in = append(in, i)
		}
	}
	return in
}

func neighbourOffsets() (o [6]int) {
	for i, d := range around {
		o[i] = index(d) - index(hex{})
	}
	return o
}

func centres() (xy [W * W][2]float64) {
	for i := range W * W {
		h := cellOf(i)
		xy[i] = [2]float64{float64(h.q) + float64(h.r)/2, float64(h.r) * math.Sqrt(3) / 2}
	}
	return xy
}

// Settings are the knobs of one growth.
type Settings struct {
	Beta  float64 `json:"beta"`  // humidity: background vapour level
	Gamma float64 `json:"gamma"` // vapour added to the surface each step
	Alpha float64 `json:"alpha"` // how fast vapour diffuses
	Steps int     `json:"steps"` // growth time
	Seed  string  `json:"seed"`  // the shape of the speck the crystal grows on
}

// seeds are the shapes of the first speck of ice.
var seeds = map[string][]hex{
	"dot":      {{0, 0}},
	"pair":     {{0, 0}, {1, 0}},
	"bar":      {{-1, 0}, {0, 0}, {1, 0}},
	"triangle": {{0, 0}, {1, 0}, {0, 1}},
	"hexagon":  {{0, 0}, {1, 0}, {0, 1}, {-1, 1}, {-1, 0}, {0, -1}, {1, -1}},
}

// seedNames in a fixed order, for moves and pictures.
var seedNames = []string{"dot", "pair", "bar", "triangle", "hexagon"}

// Crystal is a grown flake: which cells are ice, and how the growth ended.
type Crystal struct {
	Ice    []bool // W*W
	Steps  int    // steps actually run
	AtEdge bool   // growth stopped because ice reached the rim
	Cells  int    // ice cells
	Reach  int    // the farthest ice cell from the centre, in cells
}

// Grow runs Reiter's automaton for s.Steps steps, or until ice comes
// within rim cells of the grid's edge.
func Grow(s Settings) Crystal { return grow(s, R-rim) }

// grow stops early once ice reaches stop cells from the centre.
func grow(s Settings, stop int) Crystal {
	n := W * W
	water := make([]float64, n)
	u := make([]float64, n)
	next := make([]float64, n)
	ice := make([]bool, n)
	rec := make([]bool, n)
	for i := range water {
		water[i] = s.Beta
	}
	for _, h := range seeds[s.Seed] {
		water[index(h)] = 1
		ice[index(h)] = true
	}
	c := Crystal{}
	done := false
	k := s.Alpha / 12
	for step := 1; step <= s.Steps; step++ {
		for _, i := range inner {
			r := ice[i]
			if !r {
				for _, o := range nbOff {
					if ice[i+o] {
						r = true
						break
					}
				}
			}
			rec[i] = r
		}
		// u: the part that diffuses. The ring outside inner keeps beta.
		for i := range u {
			u[i] = water[i]
		}
		for _, i := range inner {
			if rec[i] {
				u[i] = 0
			}
		}
		for _, i := range inner {
			sum := 0.0
			for _, o := range nbOff {
				sum += u[i+o]
			}
			d := u[i] + k*(sum-6*u[i])
			if rec[i] {
				next[i] = d + water[i] + s.Gamma
			} else {
				next[i] = d
			}
		}
		for _, i := range inner {
			water[i] = next[i]
			if !ice[i] && water[i] >= 1 {
				ice[i] = true
				if d := dist(cellOf(i)); d >= stop {
					c.AtEdge = d >= R-rim
					done = true
				}
			}
		}
		c.Steps = step
		if done {
			break
		}
	}
	c.Ice = ice
	for i, v := range ice {
		if v {
			c.Cells++
			c.Reach = max(c.Reach, dist(cellOf(i)))
		}
	}
	return c
}

// Fill is the share of the hexagon reaching the crystal's farthest cell that
// is ice: near 1 for a plate, low for a thin star or fern.
func (c Crystal) Fill() float64 {
	if c.Reach == 0 {
		return 1
	}
	in := 3*c.Reach*(c.Reach+1) + 1
	return float64(c.Cells) / float64(in)
}
