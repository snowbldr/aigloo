// Igloos for evolve: the snow shelter that keeps four people warmest for
// the least building.
//
// A design is one or more domes of snow blocks, each of any profile from a
// cone to a flat crown, joined where they overlap, with a door: a tunnel
// of crawl size dug into the snow and roofed with blocks, of any length and
// any bends, or a plain hole in a dome's wall. Nothing says what the
// shelter should look like.
//
//	smallest unit   a dome or a tunnel segment, each a few numbers
//	hard limits     every setting in its range; the crown within reach
//	                (built into the genome)
//	rewards         warm inside, averaged over winds from sixteen directions
//	costs           hours of building; floors: everyone fits, the shells stay
//	                in compression, a course of blocks over a door cut in a
//	                wall, the tunnel clear of the domes
//	cheap model     membrane statics, steady heat flow, wind pressure on the door
//
// Try it, from this folder:
//
//	go run . probe -o out/probe
//	go run . refs -o out/refs
//	go run . run --minutes 1 -o out/run1
package main

import (
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/snowbldr/aigloo/skills/evolve"
)

const (
	wWarm    = 2.0  // points per degree warmer inside, on average over the winds
	wBuild   = 10.0 // points per hour the two builders spend
	wFit     = 30.0 // points per sleeping place missing
	wTension = 5.0  // points per kPa m2 of hoop tension beyond what joints carry
	wDoor    = 40.0 // points per metre of wall missing over a door hole
	wClash   = 20.0 // points per metre of tunnel inside a dome, or crossing
	wRoom    = 40.0 // points per metre of the way out in front of the door that is blocked
	wTensM2  = 20.0 // points per square metre of shell in hoop tension beyond the joints
)

// ------------------------------------------------------------ genome limits

func clamp(x, lo, hi float64) float64 { return math.Min(hi, math.Max(lo, x)) }

// legal puts every setting back inside its range: the hard limits live here.
func legal(g Genome) Genome {
	out := Genome{Angle: math.Mod(g.Angle+360, 360), Sunk: clamp(g.Sunk, 0, 1.5), Seal: g.Seal}
	for _, d := range g.Domes[:min(4, len(g.Domes))] {
		out.Domes = append(out.Domes, Dome{
			X: clamp(d.X, -6, 6), Y: clamp(d.Y, -6, 6),
			A: clamp(d.A, 0.8, 3), H: clamp(d.H, 0.8, reachMax),
			P: clamp(d.P, 1, 3), M: clamp(d.M, 1, 3),
		})
		if d.Bank >= 0.02 { // a dusting is no banking
			out.Domes[len(out.Domes)-1].Bank = clamp(d.Bank, 0.05, bankMax)
		}
		if d.Pillar >= 0.15 { // a pillar thinner than a block is no pillar
			e := &out.Domes[len(out.Domes)-1]
			e.Pillar = clamp(d.Pillar, 0.2, math.Min(0.6, e.A/2))
			e.Ridge, e.Head = clamp(d.Ridge, 0.2, 0.8), clamp(d.Head, 0.3, 0.9)
		}
	}
	if len(out.Domes) == 0 {
		out.Domes = []Dome{{A: 1.5, H: 1.8, P: 2, M: 1}}
	}
	out.Door = min(max(0, g.Door), len(out.Domes)-1)
	for _, s := range g.Tunnel[:min(5, len(g.Tunnel))] {
		out.Tunnel = append(out.Tunnel, Seg{Len: clamp(s.Len, segMin, 3), Turn: clamp(s.Turn, -bendMax, bendMax)})
	}
	return out
}

func clone(g Genome) Genome {
	c := g
	c.Domes = append([]Dome(nil), g.Domes...)
	c.Tunnel = append([]Seg(nil), g.Tunnel...)
	return c
}

// ------------------------------------------------------------ starts

func randomDome(l *evolve.Laws, near *Dome) Dome {
	d := Dome{A: l.Uniform(0.8, 2.8), H: l.Uniform(0.8, reachMax), P: l.Uniform(1, 3), M: l.Uniform(1, 3)}
	if l.Chance(0.3) {
		d.Pillar, d.Ridge, d.Head = l.Uniform(0.2, 0.6), l.Uniform(0.2, 0.8), l.Uniform(0.3, 0.9)
	}
	if near != nil { // overlapping a neighbour, so it could open into it
		at := dir(l.Uniform(0, 360)).mul(near.A + d.A*l.Uniform(0.3, 0.9))
		d.X, d.Y = near.X+at.x, near.Y+at.y
	}
	return d
}

func randomTunnel(l *evolve.Laws) []Seg {
	var t []Seg
	for range l.Intn(4) {
		t = append(t, Seg{Len: l.Uniform(0.4, 3), Turn: evolve.Pick(l, []float64{0, l.Uniform(-150, 150)})})
	}
	return t
}

var starts = []evolve.Start[Genome]{
	{Name: "one dome", Make: func(l *evolve.Laws) Genome {
		return legal(Genome{Domes: []Dome{randomDome(l, nil)}, Angle: l.Uniform(0, 360),
			Sunk: l.Uniform(0, 1.5), Tunnel: randomTunnel(l)})
	}},
	{Name: "several domes", Make: func(l *evolve.Laws) Genome {
		ds := []Dome{randomDome(l, nil)}
		for range l.RandInt(1, 3) {
			ds = append(ds, randomDome(l, &ds[l.Intn(len(ds))]))
		}
		return legal(Genome{Domes: ds, Door: l.Intn(len(ds)), Angle: l.Uniform(0, 360),
			Sunk: l.Uniform(0, 1.5), Tunnel: randomTunnel(l)})
	}},
}

// ------------------------------------------------------------ moves

func sign(l *evolve.Laws) float64 { return evolve.Pick(l, []float64{-1, 1}) }

func mutate(g Genome, l *evolve.Laws) Genome {
	g = clone(g)
	moves := []string{"dome size", "dome size", "dome shape", "dome shape", "move dome", "door angle",
		"sunk", "tunnel bend", "tunnel bend", "tunnel length", "add segment", "drop segment",
		"add dome", "drop dome", "door dome", "pillar", "pillar shape", "bank", "seal"}
	move := evolve.Pick(l, moves)
	i := l.Intn(len(g.Domes))
	d := &g.Domes[i]
	switch move {
	case "dome size":
		if l.Chance(0.5) {
			d.A += sign(l) * l.Step(0.1, 2)
		} else {
			d.H += sign(l) * l.Step(0.1, 2)
		}
	case "dome shape":
		if l.Chance(0.5) {
			d.P += sign(l) * l.Step(0.1, 2)
		} else {
			d.M += sign(l) * l.Step(0.1, 2)
		}
	case "move dome":
		at := dir(l.Uniform(0, 360)).mul(l.Step(0.15, 4))
		d.X, d.Y = d.X+at.x, d.Y+at.y
	case "door angle":
		g.Angle += sign(l) * l.Step(15, 180)
	case "sunk":
		g.Sunk += sign(l) * l.Step(0.1, 1.5)
	case "tunnel bend", "tunnel length":
		if len(g.Tunnel) == 0 {
			g.Tunnel = []Seg{{Len: l.Uniform(0.5, 2)}}
			move = "add segment"
			break
		}
		s := &g.Tunnel[l.Intn(len(g.Tunnel))]
		if move == "tunnel bend" {
			s.Turn += sign(l) * l.Step(15, 180)
		} else {
			s.Len += sign(l) * l.Step(0.2, 2)
		}
	case "add segment":
		at := l.Intn(len(g.Tunnel) + 1)
		g.Tunnel = append(g.Tunnel[:at], append([]Seg{{Len: l.Uniform(0.4, 2), Turn: sign(l) * l.Uniform(0, 120)}}, g.Tunnel[at:]...)...)
	case "drop segment":
		if len(g.Tunnel) > 0 {
			at := l.Intn(len(g.Tunnel))
			g.Tunnel = append(g.Tunnel[:at], g.Tunnel[at+1:]...)
		}
	case "add dome":
		g.Domes = append(g.Domes, randomDome(l, d))
	case "drop dome":
		if len(g.Domes) > 1 {
			g.Domes = append(g.Domes[:i], g.Domes[i+1:]...)
			if g.Door >= i && g.Door > 0 {
				g.Door--
			}
		}
	case "door dome":
		g.Door = l.Intn(len(g.Domes))
	case "pillar": // put one in, take it out, or change its width
		switch {
		case d.Pillar == 0:
			d.Pillar, d.Ridge, d.Head = l.Uniform(0.2, 0.5), 0.5, 0.6
		case l.Chance(0.3):
			d.Pillar = 0
		default:
			d.Pillar += sign(l) * l.Step(0.05, 0.4)
		}
	case "bank": // pack snow over the dome, take it off, or change how deep
		switch {
		case d.Bank == 0:
			d.Bank = l.Uniform(0.05, bankMax)
		case l.Chance(0.3):
			d.Bank = 0
		default:
			d.Bank += sign(l) * l.Step(0.02, 0.3)
		}
	case "seal":
		g.Seal = !g.Seal
	case "pillar shape":
		if d.Pillar == 0 {
			d.Pillar, d.Ridge, d.Head = l.Uniform(0.2, 0.5), 0.5, 0.6
		} else if l.Chance(0.5) {
			d.Ridge += sign(l) * l.Step(0.05, 0.6)
		} else {
			d.Head += sign(l) * l.Step(0.05, 0.6)
		}
	}
	l.Move = move
	return legal(g)
}

// crossover takes the domes from one parent and the door from the other.
func crossover(a, b Genome, l *evolve.Laws) Genome {
	c := clone(a)
	c.Angle, c.Sunk, c.Tunnel = b.Angle, b.Sunk, append([]Seg(nil), b.Tunnel...)
	return legal(c)
}

// ------------------------------------------------------------ score

func mean(xs []float64) float64 {
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

func evaluate(g Genome) evolve.Result {
	m := g.model()
	var warm []float64
	worst, hottest, sheltered := math.Inf(1), math.Inf(-1), 0
	for k, t := range m.Inside {
		warm = append(warm, math.Min(t, m.Cap)-outside)
		worst, hottest = math.Min(worst, t), math.Max(hottest, t)
		if m.Sheltered[k] {
			sheltered++
		}
	}
	missing := math.Max(0, float64(people-m.Places))
	terms := map[string]float64{
		"warmth":    wWarm * mean(warm),
		"building":  -wBuild * m.Hours,
		"fit":       -wFit * missing,
		"tension":   -wTension*m.Tension - wTensM2*m.TensionM2,
		"way out":   -wRoom * m.Blocked,
		"over door": -wDoor * m.OverDoor,
		"clash":     -wClash * m.Clash,
	}
	score := 0.0 // in a fixed order, so the same design always scores the same
	for _, k := range []string{"warmth", "building", "fit", "tension", "over door", "clash", "way out"} {
		score += terms[k]
	}
	reached := true
	for _, r := range m.Reached {
		reached = reached && r
	}
	return evolve.Result{
		Score: score,
		Terms: terms,
		Checks: map[string]bool{
			"everyone fits":                    m.Places >= people,
			"can sit up":                       m.SitUp,
			"shells in compression":            m.Tension == 0,
			"a course of blocks over the door": m.OverDoor == 0,
			"tunnel clear":                     m.Clash == 0,
			"room to crawl out":                m.Blocked == 0,
			"every dome reachable":             reached,
			"inside surface stays frozen":      hottest <= m.Cap,
		},
		Measures: map[string]float64{
			"inside, mean C":                   mean(m.Inside),
			"inside, worst wind C":             worst,
			"hours":                            m.Hours,
			"blocks":                           m.Blocks,
			"shell m2":                         m.Exposed,
			"sleeping places":                  float64(m.Places),
			"winds the door is sheltered from": float64(sheltered),
		},
	}
}

func review(g Genome, _ evolve.Result) []string {
	m := g.model()
	var lines []string
	for i, d := range g.Domes {
		t := "no hoop tension"
		in, out := 0, 0
		for _, b := range d.rings(q) {
			if -b.hoop/wall > tensionAllow {
				if b.inner {
					in++
				} else {
					out++
				}
			}
		}
		if in+out > 0 {
			t = fmt.Sprintf("hoop tension beyond the joints in %d bands of the outer slope and %d of the inner", out, in)
		}
		kind := "dome"
		if d.Pillar > 0 {
			rr, hp := d.ridge()
			kind = fmt.Sprintf("ring vault on a pillar %.1f m wide and %.1f m high, ridge %.1f m from the centre", 2*d.Pillar, hp, rr)
		}
		lines = append(lines, fmt.Sprintf("dome %d: a %s, %.1f m across, %.1f m high, crown %.1f, foot %.1f; %s",
			i+1, kind, 2*d.A, d.H, d.P, d.M, t))
	}
	length := 0.0
	for _, s := range g.Tunnel {
		length += s.Len
	}
	door := "a hole in the wall"
	if len(g.Tunnel) > 0 {
		door = fmt.Sprintf("a tunnel %.1f m long with %d segments", length, len(g.Tunnel))
	}
	lines = append(lines,
		fmt.Sprintf("door: %s, floor dug %.2f m down; the sleeping floor is %.2f m above the door's top",
			door, g.Sunk, math.Max(0, g.Sunk-crawlH)),
		fmt.Sprintf("sealing: %s", sealing(g)),
		fmt.Sprintf("inside %.1f C on average over 16 winds, %.1f C in the worst; the inside surface melts above %.1f C",
			mean(m.Inside), slicesMin(m.Inside), m.Cap),
		fmt.Sprintf("%.0f blocks, %.1f hours for two builders, %d sleeping places", m.Blocks, m.Hours, m.Places))
	return lines
}

// sealing says which parts are packed over with snow.
func sealing(g Genome) string {
	var parts []string
	for i, d := range g.Domes {
		if d.Bank > 0 {
			parts = append(parts, fmt.Sprintf("dome %d banked %.2f m deep", i+1, d.Bank))
		}
	}
	if g.Seal && len(g.Tunnel) > 0 {
		parts = append(parts, "tunnel joints chinked and packed over")
	} else if len(g.Tunnel) > 0 {
		parts = append(parts, "tunnel joints left open")
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, "; ")
}

func slicesMin(xs []float64) float64 {
	m := math.Inf(1)
	for _, x := range xs {
		m = math.Min(m, x)
	}
	return m
}

// ------------------------------------------------------------ references
// Designs a person would draw. Yardsticks, never starts.

func references() []evolve.Ref[Genome] {
	classic := Dome{A: 1.8, H: 2.1, P: 2, M: 1}
	straight := []Seg{{Len: 2.5}}
	return []evolve.Ref[Genome]{
		{Name: "classic: one dome, sunk straight tunnel", Genome: Genome{Domes: []Dome{classic}, Sunk: 1.0, Tunnel: straight}},
		{Name: "classic with a bent tunnel", Genome: Genome{Domes: []Dome{classic}, Sunk: 1.0, Tunnel: []Seg{{Len: 1.5}, {Len: 1.5, Turn: 90}}}},
		{Name: "hemisphere", Genome: Genome{Domes: []Dome{{A: 1.8, H: 1.8, P: 2, M: 2}}, Sunk: 1.0, Tunnel: straight}},
		{Name: "door in the wall", Genome: Genome{Domes: []Dome{classic}}},
		{Name: "three small domes", Genome: Genome{Domes: []Dome{
			{X: 0, Y: 0, A: 1.3, H: 1.6, P: 2, M: 1}, {X: 1.8, Y: 0, A: 1.3, H: 1.6, P: 2, M: 1},
			{X: 0.9, Y: 1.55, A: 1.3, H: 1.6, P: 2, M: 1}}, Angle: 225, Sunk: 1.0, Tunnel: straight}},
		{Name: "classic, banked and sealed", Genome: Genome{Domes: []Dome{{A: 1.8, H: 2.1, P: 2, M: 1, Bank: 0.15}},
			Sunk: 1.0, Tunnel: straight, Seal: true}},
		{Name: "ring vault on a pillar", Genome: Genome{Domes: []Dome{{A: 2.2, H: 1.8, P: 2, M: 1, Pillar: 0.3, Ridge: 0.5, Head: 0.5}},
			Sunk: 1.0, Tunnel: straight}},
		{Name: "too small", Genome: Genome{Domes: []Dome{{A: 1.0, H: 1.1, P: 2, M: 1}}, Sunk: 1.0, Tunnel: straight}},
		{Name: "biggest allowed", Genome: Genome{Domes: []Dome{{A: 3, H: reachMax, P: 2, M: 1}}, Sunk: 1.0, Tunnel: straight}},
	}
}

// ------------------------------------------------------------ the problem

func main() {
	if len(os.Args) == 2 && os.Args[1] == "gallery" {
		gallery()
		return
	}
	evolve.Run(problem())
}

func problem() evolve.Problem[Genome] {
	assumed := "a placeholder, chosen, not measured"
	return evolve.Problem[Genome]{
		Starts:     starts,
		Mutate:     mutate,
		Crossover:  crossover,
		Evaluate:   evaluate,
		Draw:       draw,
		Review:     review,
		References: references(),

		Goal: fmt.Sprintf("A snow-block shelter that keeps %d people as warm as it can through a night at %g C "+
			"with a %g m/s wind from any side, for as little building as it can.", people, outside, wind),
		Freedom: fmt.Sprintf("one to four domes of any size and profile, each with or without a centre pillar under a ring vault, "+
			"anywhere, opening into each other where they overlap; "+
			"a door that is a hole in a wall or a dug tunnel of any length, depth and bends; "+
			"snow packed over any dome up to %g m deep, and the tunnel's joints chinked, or not", bankMax),
		Rules: []evolve.Rule{
			{Name: "settings in range", Kind: "hard",
				Fact:  "Blocks are laid by hand from the floor: a crown above reach cannot be closed.",
				Value: fmt.Sprintf("crown at most %g m; domes 1.6 to 6 m across; tunnel at most 5 segments of %g to 3 m, dug at most 1.5 m; built into the genome", reachMax, segMin),
				Basis: "reach is a fact of the builder; the other ranges are chosen"},
			{Name: "bends a crawler can turn", Kind: "hard",
				Fact:  "A crawling adult cannot turn sharper than a right angle in a crawl tunnel, nor fit between bends closer than a metre.",
				Value: fmt.Sprintf("bends at most %g degrees, segments at least %g m; built into the genome", bendMax, segMin),
				Basis: "assumed from body size; not measured"},
			{Name: "warmth", Kind: "reward",
				Fact: "Four sleeping people give off about 320 W; the walls, the floor and the air that blows through take it away.",
				Value: fmt.Sprintf("%g points per degree the inside air is above the outside, averaged over winds from 16 directions, "+
					"no credit above %.1f C, where the inside surface reaches 0 C and drips (lower under banked snow)", wWarm, warmCap),
				Basis: fmt.Sprintf("model: snow conducts %g W/m K, blocks %g m thick; air through the door, the vent and the block joints "+
					"(a lived-in dome glazes inside: a tenth of fresh joints, fitted to Turner et al. 1988, 13 air changes an hour fresh, 4 to 5 glazed; "+
					"a tunnel stays cold and never glazes, so its joints leak at the fresh rate unless chinked, which seals them as well as glazing, a placeholder; "+
					"snow packed over a dome adds insulation, and weight on the blocks) "+
					"cold air from the door must be pushed up over any step to the sleeping floor: steady wind pressure does it; a gust pushes with eddies at a quarter of the wind's speed, damped down the tunnel, so a deep step and a long tunnel stop most of it "+
					"(the Denali snow cave's air change followed its vent, not its low entrance) "+
					"by wind pressure, plus gusts at the door (BS 5925), less in the structure's wake and along the tunnel; %s", snowK, wall, assumed)},
			{Name: "building", Kind: "cost",
				Fact: "Every block is cut and set by hand, and blocks that lean far inward near the crown are slower to set.",
				Value: fmt.Sprintf("%g points per hour for two builders: %g minutes a wall block, up to three times that near the crown; tunnel blocks, pillar blocks, digging (with a ramp down to a dug door), bends and joins extra; "+
					"snow packed over a dome %g minutes a m2 per 0.1 m deep, chinking the tunnel %g minutes a m2", wBuild, minBlock, minBank, minSeal),
				Basis: assumed + "; the weight says one hour of building is worth 5 C of warmth"},
			{Name: "fit", Kind: "floor",
				Fact:  "Each person needs a place 2 m by 0.6 m with headroom to lie down.",
				Value: fmt.Sprintf("%g points per place missing, below %d", wFit, people), Basis: "fact; sizes typical of adults"},
			{Name: "tension", Kind: "floor",
				Fact:  "Snow blocks carry almost no tension: a shell whose courses pull apart cracks and sags.",
				Value: fmt.Sprintf("%g points per square metre of shell in hoop tension above %g kPa, plus %g per kPa m2 of it; membrane statics under the shell's own weight", wTensM2, tensionAllow/1000, wTension),
				Basis: "statics are textbook; the joints' allowance is assumed"},
			{Name: "over door", Kind: "floor",
				Fact:  "A door cut in a dome's wall needs a course of blocks above it to bridge it.",
				Value: fmt.Sprintf("%g points per metre of wall missing over the hole", wDoor), Basis: "fact"},
			{Name: "clash", Kind: "floor",
				Fact:  "A tunnel cannot run through a dome or through itself.",
				Value: fmt.Sprintf("%g points per metre inside a dome or crossing", wClash), Basis: "fact"},
			{Name: "way out", Kind: "floor",
				Fact:  "A person crawling out of the door needs a clear metre in front of it.",
				Value: fmt.Sprintf("%g points per metre of that metre the structure takes", wRoom), Basis: "fact; the metre is assumed from body size"},
			{Name: "room to crawl out", Kind: "check", Fact: "Nobody can leave through a door that opens onto a wall.", Value: fmt.Sprintf("%g m clear, the door's width across", doorRoom), Basis: "fact"},
			{Name: "everyone fits", Kind: "check", Fact: "No one sleeps outside.", Value: fmt.Sprintf("%d places", people), Basis: "fact"},
			{Name: "can sit up", Kind: "check", Fact: "People sit up to dress and eat.", Value: fmt.Sprintf("%g m of headroom somewhere", sitHead), Basis: "fact"},
			{Name: "shells in compression", Kind: "check", Fact: "The courses must not pull apart.", Value: "no hoop tension beyond the joints' allowance", Basis: "statics"},
			{Name: "a course of blocks over the door", Kind: "check", Fact: "A hole in a wall needs bridging.", Value: "wall high enough over the hole", Basis: "fact"},
			{Name: "tunnel clear", Kind: "check", Fact: "A tunnel through a dome is no tunnel.", Value: "no overlap", Basis: "fact"},
			{Name: "every dome reachable", Kind: "check", Fact: "A dome nobody can crawl into is wasted.", Value: "an overlap a person can crawl through", Basis: "fact"},
			{Name: "inside surface stays frozen", Kind: "check", Fact: "Above 0 C the inside surface melts and drips on the sleepers.", Value: fmt.Sprintf("inside air at most %.1f C in every wind for bare blocks, %.1f C under %g m of banked snow", warmCap, capFor(uFor(wall+bankMax)), bankMax), Basis: "model"},
			{Name: "inside, mean C", Kind: "measure", Fact: "Inside air temperature averaged over the winds.", Value: "C", Basis: "model"},
			{Name: "inside, worst wind C", Kind: "measure", Fact: "Inside air with the wind from the worst side.", Value: "C", Basis: "model"},
			{Name: "hours", Kind: "measure", Fact: "Time for two builders.", Value: "hours", Basis: "model"},
			{Name: "blocks", Kind: "measure", Fact: "Blocks cut, 60 by 40 by 20 cm.", Value: "count", Basis: "model"},
			{Name: "shell m2", Kind: "measure", Fact: "Dome surface open to the air.", Value: "m2", Basis: "model"},
			{Name: "sleeping places", Kind: "measure", Fact: "Places 2 m by 0.6 m with headroom, in domes people can reach.", Value: "count", Basis: "model"},
			{Name: "winds the door is sheltered from", Kind: "measure", Fact: "Directions of the 16 from which the structure itself stands upwind of the door.", Value: "count", Basis: "model"},
		},
		Assumptions: []string{
			"one round dome", "a hemisphere", "one door", "no pillars", "no banking or chinking", "a straight tunnel, or any tunnel at all",
			"the door facing away from the wind (the wind comes from every side in turn)",
		},
	}
}
