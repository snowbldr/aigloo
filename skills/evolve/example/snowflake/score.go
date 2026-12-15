package main

// The comparison between a grown flake and a target. Both are masks on the
// hex grid. A flake turned by a sixth of a turn, or seen from the other
// side, is the same flake, so the target is tried in all twelve of those
// positions (six turns, each with and without a mirror) and the best one
// counts.

// turn is one of the twelve symmetries of the hexagon, applied to a cell.
func turn(h hex, k int) hex {
	if k >= 6 { // mirror first: swapping q and r is a reflection
		h = hex{h.r, h.q}
		k -= 6
	}
	for range k { // a sixth of a turn
		h = hex{-h.r, h.q + h.r}
	}
	return h
}

// blur spreads a mask a little, twice: each cell keeps half and takes half
// the mean of its six neighbours. A flake one cell off the target then
// still overlaps it in part, so the score feels small changes instead of
// dropping to zero.
func blur(m []bool) []float64 {
	a := make([]float64, W*W)
	for _, i := range inner {
		if m[i] {
			a[i] = 1
		}
	}
	b := make([]float64, W*W)
	for range 2 {
		for _, i := range inner {
			s := 0.0
			for _, o := range nbOff {
				s += a[i+o]
			}
			b[i] = 0.5*a[i] + s/12
		}
		a, b = b, a
	}
	return a
}

// facing is a target prepared for comparison: its twelve positions, each
// as a mask and blurred.
type facing struct {
	masks  [12][]bool
	blurry [12][]float64
}

func prepare(m []bool) *facing {
	f := &facing{}
	for k := range 12 {
		t := make([]bool, W*W)
		for _, i := range inner {
			if m[i] {
				h := turn(cellOf(i), k)
				if dist(h) < R {
					t[index(h)] = true
				}
			}
		}
		f.masks[k] = t
		f.blurry[k] = blur(t)
	}
	return f
}

// match is how close a grown flake comes to a target.
type match struct {
	Soft  float64 // overlap of the blurred masks, 0 to 1: the score
	Exact float64 // overlap of the cells themselves, 0 to 1
	Turn  int     // which of the twelve positions matched best
	Extra int     // cells grown that the target lacks
	Miss  int     // target cells that did not grow
}

// overlap is the shared amount over the total amount (intersection over
// union), on blurred values.
func overlap(a, b []float64) float64 {
	both, either := 0.0, 0.0
	for _, i := range inner {
		both += min(a[i], b[i])
		either += max(a[i], b[i])
	}
	if either == 0 {
		return 0
	}
	return both / either
}

func compare(grown []bool, f *facing) match {
	g := blur(grown)
	best := match{Soft: -1}
	for k := range 12 {
		if s := overlap(g, f.blurry[k]); s > best.Soft {
			best = match{Soft: s, Turn: k}
		}
	}
	t := f.masks[best.Turn]
	both, either := 0, 0
	for _, i := range inner {
		switch {
		case grown[i] && t[i]:
			both++
			either++
		case grown[i]:
			best.Extra++
			either++
		case t[i]:
			best.Miss++
			either++
		}
	}
	if either > 0 {
		best.Exact = float64(both) / float64(either)
	}
	return best
}
