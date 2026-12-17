package main

// A dome is a shell of revolution standing on the snow. Its profile is
//
//	z = H (1 - (r/A)^P)^(1/M)
//
// P shapes the crown (1 pointed, 2 round, more is flatter) and M the foot
// (1 meets the snow at a slant, larger M stands up steeper, vertical for
// any M above 1). P = M = 1 is a cone, P = 2, M = 1 a paraboloid, P = M = 2
// an ellipse (a hemisphere when H = A). One family holds cones,
// catenary-like domes and hemispheres, so the search picks the shape and
// the statics judge it.
//
// Statics: membrane theory for a shell of revolution under its own weight
// (any textbook on shells; Heyman, "The Stone Skeleton", for masonry
// domes). With compression counted positive, along the meridian
//
//	C_phi   = W / (2 pi r sin psi)
//	C_theta = R2 (q cos psi - C_phi / R1)
//
// where psi is the slope of the wall below horizontal, W the weight of the
// cap above radius r, q the weight per square metre of wall, R1 the radius
// of curvature of the meridian and R2 = r / sin psi. A negative C_theta is
// hoop tension: the courses pull apart. A hemisphere is in hoop tension
// below 51.8 degrees from its crown; snow takes almost none.
//
// A dome may stand on a pillar of blocks at its centre. Then the roof is a
// ring vault: it rises from the pillar's head to a ring-shaped ridge and
// comes down to the snow on the far side. A pillar under an ordinary crown
// would carry only the small cap over it (the shell slopes away from it on
// every side), so the ring vault is the shape in which a pillar does work:
// it carries everything inside the ridge. Each slope keeps the same crown
// and foot exponents, measured from the ridge. The inner slope descends
// toward the axis, so its second radius of curvature has the other sign:
// a straight inner slope is in hoop tension, and only enough curvature
// puts it in compression.

import (
	"math"
	"sort"
)

type Dome struct {
	X, Y float64 // centre, m
	A    float64 // base radius, m
	H    float64 // height of the crown above the floor, m
	P    float64 // crown: 1 pointed, 2 round, more flatter
	M    float64 // foot: 1 slanted, more stands up steeper

	Pillar float64 // radius of a centre pillar, m; 0 for none
	Ridge  float64 // with a pillar: where the ridge runs, 0 at the pillar to 1 at the foot
	Head   float64 // with a pillar: its height, as a share of H

	Bank float64 // m of snow packed over the outside, 0 for none
}

// ridge is the radius of the ridge (0 without a pillar) and the height of
// the pillar's head.
func (d Dome) ridge() (float64, float64) {
	if d.Pillar == 0 {
		return 0, d.H
	}
	return d.Pillar + d.Ridge*(d.A-d.Pillar), d.Head * d.H
}

// height is the clear height inside at distance r from the centre: 0 where
// the pillar stands.
func (d Dome) height(r float64) float64 {
	rr, hp := d.ridge()
	switch {
	case r >= d.A || (d.Pillar > 0 && r <= d.Pillar):
		return 0
	case r >= rr:
		return d.H * math.Pow(1-math.Pow((r-rr)/(d.A-rr), d.P), 1/d.M)
	default:
		v := (rr - r) / (rr - d.Pillar)
		return hp + (d.H-hp)*math.Pow(1-math.Pow(v, d.P), 1/d.M)
	}
}

// reachAbove is the farthest radius, and the nearest beyond any pillar,
// with at least h of headroom.
func (d Dome) reachAbove(h float64) (outer, inner float64) {
	if d.H <= h {
		return 0, 0
	}
	rr, hp := d.ridge()
	outer = rr + (d.A-rr)*math.Pow(1-math.Pow(h/d.H, d.M), 1/d.P)
	if d.Pillar > 0 {
		inner = d.Pillar
		if hp < h {
			v := math.Pow(1-math.Pow((h-hp)/(d.H-hp), d.M), 1/d.P)
			inner = rr - v*(rr-d.Pillar)
		}
	}
	return outer, inner
}

// ring is one band of the shell, from the crown (or ridge) down.
type ring struct {
	r, z  float64 // middle of the band
	ds    float64 // its length along the meridian, m
	psi   float64 // slope below horizontal, radians: 0 at the crown, 90 degrees at the base
	hoop  float64 // C_theta, N/m, compression positive
	merid float64 // C_phi, N/m
	inner bool    // on a ring vault's inner slope
}

const meridianBands = 120

// rings cuts the shell into bands along its meridian and works out the
// membrane forces in each. q is the wall's weight per square metre.
func (d Dome) rings(q float64) []ring {
	if d.Pillar == 0 {
		return d.slope(q, 0, d.A, false)
	}
	rr, _ := d.ridge()
	return append(d.slope(q, rr, d.A, false), d.slope(q, rr, d.Pillar, true)...)
}

// slope is one sloping part of the shell, from its top at radius from down
// to radius to, its weight carried down along it.
func (d Dome) slope(q, from, to float64, inner bool) []ring {
	// the meridian as a fine polyline, points crowded toward the low end
	// where the wall can turn steep, then cut into bands of equal length
	const fine = 4000
	px, pz, arc := make([]float64, fine+1), make([]float64, fine+1), make([]float64, fine+1)
	for i := range fine + 1 {
		px[i] = from + (to-from)*math.Sin(float64(i)/fine*math.Pi/2)
		r := px[i]
		if inner { // keep off the pillar's edge, where height reads 0
			r = math.Max(r, d.Pillar+1e-9)
		}
		pz[i] = d.height(math.Min(r, d.A-1e-12))
		if i > 0 {
			arc[i] = arc[i-1] + math.Hypot(px[i]-px[i-1], pz[i]-pz[i-1])
		}
	}
	at := func(s float64) (float64, float64) {
		j := sort.SearchFloat64s(arc, s)
		if j <= 0 {
			return px[0], pz[0]
		}
		if j > fine {
			return px[fine], pz[fine]
		}
		f := (s - arc[j-1]) / math.Max(arc[j]-arc[j-1], 1e-12)
		return px[j-1] + f*(px[j]-px[j-1]), pz[j-1] + f*(pz[j]-pz[j-1])
	}
	n := meridianBands
	rs := make([]ring, n)
	w := 0.0 // weight of the shell above, N
	for i := range n {
		r0, z0 := at(arc[fine] * float64(i) / float64(n))
		r1, z1 := at(arc[fine] * float64(i+1) / float64(n))
		dr, dz := math.Abs(r1-r0), z0-z1
		ds := math.Hypot(dr, dz)
		psi := math.Atan2(dz, dr)
		rm, zm := (r0+r1)/2, (z0+z1)/2
		band := q * 2 * math.Pi * rm * ds
		rs[i] = ring{r: rm, z: zm, ds: ds, psi: psi, inner: inner}
		// meridional force at the band's middle, from the weight above it
		upper := q * 2 * math.Pi * (r0 + rm) / 2 * ds / 2 // the band's top half
		rs[i].merid = (w + upper) / (2 * math.Pi * rm * math.Max(math.Sin(psi), 1e-6))
		w += band
	}
	for i := range rs {
		// curvature of the meridian from the change of slope between neighbours
		a, b := max(0, i-1), min(n-1, i+1)
		dpsi := rs[b].psi - rs[a].psi
		arc := 0.0
		for k := a; k < b; k++ {
			arc += (rs[k].ds + rs[k+1].ds) / 2
		}
		k1 := 0.0
		if arc > 0 {
			k1 = dpsi / arc
		}
		r2 := rs[i].r / math.Max(math.Sin(rs[i].psi), 1e-6)
		if inner { // the second radius points away from the axis here
			r2 = -r2
		}
		rs[i].hoop = r2 * (q*math.Cos(rs[i].psi) - rs[i].merid*k1)
	}
	return rs
}

// tensionBelow is the angle from the crown, in degrees, where hoop tension
// first appears, or 90 when there is none.
func tensionBelow(rs []ring) float64 {
	for _, b := range rs {
		if b.hoop < 0 {
			return b.psi * 180 / math.Pi
		}
	}
	return 90
}
