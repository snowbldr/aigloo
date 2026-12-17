package main

import (
	"math"
	"testing"
)

// Membrane statics reproduce the textbook case: a hemisphere under its own
// weight goes into hoop tension at 51.8 degrees from the crown. A cone and
// a paraboloid stay in compression.
func TestStatics(t *testing.T) {
	if a := tensionBelow(Dome{A: 2, H: 2, P: 2, M: 2}.rings(q)); math.Abs(a-51.8) > 1 {
		t.Errorf("hemisphere: tension from %.1f degrees, want 51.8", a)
	}
	for _, d := range []Dome{{A: 1.6, H: 2, P: 1, M: 1}, {A: 1.6, H: 2, P: 2, M: 1}} {
		if a := tensionBelow(d.rings(q)); a < 90 {
			t.Errorf("%+v: tension from %.1f degrees, want none", d, a)
		}
	}
}

// The cap on warmth is where the inside surface reaches 0 C.
func TestWarmCap(t *testing.T) {
	surface := warmCap - wallU*(warmCap-outside)/hIn
	if math.Abs(surface) > 1e-9 {
		t.Errorf("inside surface at the cap is %.3f C, want 0", surface)
	}
}

// With no cold trap (the floor level with the door's top), a door facing
// the wind is colder inside than the same door with the wind behind it,
// and a door tucked behind its own dome is sheltered.
func TestWind(t *testing.T) {
	g := Genome{Domes: []Dome{{A: 1.8, H: 2.1, P: 2, M: 1}}, Sunk: crawlH, Tunnel: []Seg{{Len: 2.5}}}
	m := g.model()
	// the door faces east (0 degrees): wind from the east is k = 0
	into, behind := m.Inside[0], m.Inside[directions/2]
	if into >= behind {
		t.Errorf("wind into the door %.2f C, from behind %.2f C: facing the wind should be colder", into, behind)
	}
	if !m.Sheltered[directions/2] {
		t.Error("wind from behind the dome: the door should be in its wake")
	}
	if m.Sheltered[0] {
		t.Error("wind straight into the door: nothing stands upwind of it")
	}
}

// Every reference design keeps its known place: the hemisphere fails on
// statics, the too-small dome on space, and the classic igloo is valid.
func TestReferences(t *testing.T) {
	got := map[string]map[string]bool{}
	for _, r := range references() {
		got[r.Name] = evaluate(legal(r.Genome)).Checks
	}
	if got["hemisphere"]["shells in compression"] {
		t.Error("the hemisphere passes the compression check")
	}
	if got["too small"]["everyone fits"] {
		t.Error("the too-small dome fits everyone")
	}
	for k, v := range got["classic: one dome, sunk straight tunnel"] {
		if !v {
			t.Errorf("the classic igloo fails %q", k)
		}
	}
}

// A ring vault's inner slope leans in on the pillar: straight, it is in
// hoop tension; rounded near the ridge, it is in compression.
func TestRingVault(t *testing.T) {
	inner := func(d Dome) int {
		n := 0
		for _, b := range d.rings(q) {
			if b.inner && b.hoop < 0 {
				n++
			}
		}
		return n
	}
	straight := Dome{A: 2.2, H: 1.8, P: 1, M: 1, Pillar: 0.3, Ridge: 0.5, Head: 0.5}
	round := Dome{A: 2.2, H: 1.8, P: 2, M: 1, Pillar: 0.3, Ridge: 0.5, Head: 0.5}
	if inner(straight) == 0 {
		t.Error("a straight inner slope shows no hoop tension")
	}
	if n := inner(round); n > 0 {
		t.Errorf("a rounded inner slope shows hoop tension in %d bands", n)
	}
}

// Nobody lies across the pillar: a pillar takes floor, never adds it.
func TestPillarTakesFloor(t *testing.T) {
	for _, r := range []float64{1.6, 2.0, 2.6} {
		if with, without := places(r, 0.4), places(r, 0); with > without {
			t.Errorf("radius %.1f: %d places with a pillar, %d without", r, with, without)
		}
	}
	if places(1.6, 0) < 4 {
		t.Errorf("a 3.2 m floor holds %d places, want at least 4", places(1.6, 0))
	}
}

// A sleeping floor raised above the door's top keeps gusts in the
// entrance: warmer inside.
func TestColdTrap(t *testing.T) {
	level := Genome{Domes: []Dome{{A: 1.8, H: 2.1, P: 2, M: 1}}, Sunk: crawlH, Tunnel: []Seg{{Len: 2.5}}}
	raised := level
	raised.Sunk = crawlH + 0.5
	a, b := level.model(), raised.model()
	if mean(b.Inside) <= mean(a.Inside) {
		t.Errorf("raised floor %.1f C, level floor %.1f C: the trap should be warmer", mean(b.Inside), mean(a.Inside))
	}
}
