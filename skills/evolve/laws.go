package evolve

import (
	"math"
	"math/rand/v2"
)

// Laws hands out random draws shaped the way natural variation is shaped.
//
// Most changes are small and a few are large. Heat runs from 0 (the best is
// still improving) to 1 (deep in a rut); long jumps get likelier and longer
// as it rises, so the search widens only when it is stuck.
type Laws struct {
	pcg  *rand.PCG
	rng  *rand.Rand
	Heat float64
	// Move is the name of the move Mutate made, if it sets one, for the
	// statistics of which moves pay.
	Move string
}

// NewLaws makes a source of draws from a seed.
func NewLaws(seed uint64, heat float64) *Laws {
	p := rand.NewPCG(seed, 0x9e3779b97f4a7c15)
	return &Laws{pcg: p, rng: rand.New(p), Heat: heat}
}

// Normal is a draw from a bell curve.
func (l *Laws) Normal(mean, sd float64) float64 { return mean + sd*l.rng.NormFloat64() }

// Lognormal is for sizes and counts: always positive, mostly near the median.
func (l *Laws) Lognormal(median, sigma float64) float64 {
	return median * math.Exp(sigma*l.rng.NormFloat64())
}

// Power is a long jump: P(x) ~ x^-alpha above xmin. Rare, sometimes huge.
func (l *Laws) Power(xmin, alpha float64) float64 {
	return xmin * math.Pow(1-l.rng.Float64(), -1/(alpha-1))
}

// LongJump says whether this move should be a long one.
func (l *Laws) LongJump() bool { return l.rng.Float64() < 0.05+0.45*l.Heat }

// Step is a step size: log-normal near typical, or now and then a
// power-law jump whose reach grows with heat. A cap of 0 means no cap.
func (l *Laws) Step(typical, cap float64) float64 {
	var x float64
	if l.LongJump() {
		x = l.Power(typical*(2+6*l.Heat), 2)
	} else {
		x = l.Lognormal(typical, 0.5)
	}
	if cap > 0 && x > cap {
		x = cap
	}
	return x
}

// Count is how many places to change: a whole number of at least one.
func (l *Laws) Count(typical, cap float64) int {
	return max(1, int(math.Round(l.Step(typical, cap))))
}

// Chance is true with probability p.
func (l *Laws) Chance(p float64) bool { return l.rng.Float64() < p }

// Float is a number in [0, 1).
func (l *Laws) Float() float64 { return l.rng.Float64() }

// Intn is a whole number in [0, n).
func (l *Laws) Intn(n int) int { return l.rng.IntN(n) }

// RandInt is a whole number from lo to hi, both included.
func (l *Laws) RandInt(lo, hi int) int { return lo + l.rng.IntN(hi-lo+1) }

// Uniform is a number in [lo, hi).
func (l *Laws) Uniform(lo, hi float64) float64 { return lo + (hi-lo)*l.rng.Float64() }

// Pick is one item of s, any of them equally likely.
func Pick[T any](l *Laws, s []T) T { return s[l.rng.IntN(len(s))] }

func (l *Laws) save() []byte {
	b, _ := l.pcg.MarshalBinary()
	return b
}

func (l *Laws) load(b []byte) error { return l.pcg.UnmarshalBinary(b) }
