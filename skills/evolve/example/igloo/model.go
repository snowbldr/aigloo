package main

import (
	"math"
)

// ------------------------------------------------------------ the case
// One night for four people. Every number here is a placeholder, chosen,
// not measured; the rules sheet says so.

const (
	people     = 4
	bodyHeat   = 80.0  // W a person, asleep
	outside    = -25.0 // air, C
	ground     = -10.0 // snow under the floor, C
	wind       = 10.0  // m/s, from any direction
	directions = 16    // wind directions tried, evenly spaced
	builders   = 2

	snowK     = 0.18  // W/m K, wind-packed snow near 350 kg/m3
	snowRho   = 350.0 // kg/m3
	wall      = 0.2   // m, block thickness
	hIn, hOut = 8.0, 25.0
	floorSnow = 0.5 // m of snow between floor and the colder ground below

	airRho = 1.42 // kg/m3 at -25 C
	airCp  = 1005.0
	// fresh air needed: 1.5 litres a second a person keeps CO2 below
	// about 5000 ppm (the workplace limit) with people at rest
	freshAir = 0.0015 * people

	crawlW, crawlH = 0.7, 0.8 // m, a crawl tunnel or door
	lieL, lieW     = 2.0, 0.6 // m, a sleeping place
	lieHead        = 0.45     // m of headroom over a sleeping place, a person under blankets
	sitHead        = 1.0      // m of headroom to sit up

	tensionAllow = 1000.0 // Pa of hoop tension a frozen joint may carry
	reachMax     = 2.4    // m: the crown must be within a standing builder's reach
	bankMax      = 0.3    // m of snow packed over a dome, at most: a choice, not a fact

	// effort, person-minutes
	minBlock     = 4.0  // cut and place one wall block, wall steep
	minTunnel    = 3.0  // one tunnel block
	minDig       = 30.0 // a cubic metre dug
	minBank      = 3.0  // a square metre of shell packed over 0.1 m deep: 0.1 m3 shovelled, at digging pace
	minSeal      = 1.0  // a square metre of tunnel chinked and packed over
	minJoin      = 30.0 // a passage between two domes
	minBend      = 10.0 // a bend in the tunnel
	minEntry     = 15.0 // the tunnel's joint with its dome
	blockFace    = 0.6 * 0.4
	shelterReach = 4.0  // m upwind within which the structure shelters the door
	doorRoom     = 1.0  // m clear in front of the outer door, to crawl out
	bendMax      = 90.0 // degrees: the sharpest bend a crawling adult can turn in a crawl tunnel
	segMin       = 1.0  // m: the shortest straight a crawling adult can fit between bends
)

var (
	wallU  = 1 / (1/hIn + wall/snowK + 1/hOut) // W/m2 K through the wall
	floorU = 1 / (1/hIn + floorSnow/snowK)
	q      = snowRho * 9.81 * wall // Pa, the wall's weight per square metre
	// the warmest the inside air can be before the inside surface reaches 0 C
	warmCap = capFor(wallU)
)

// uFor is the heat flow through a snow wall of thickness t, per m2 and K.
func uFor(t float64) float64 { return 1 / (1/hIn + t/snowK + 1/hOut) }

// capFor is the inside air temperature at which the inside surface of a
// wall with heat flow u reaches 0 C and drips: a better-insulated wall
// drips at a lower air temperature, because its inside surface runs warmer.
func capFor(u float64) float64 { return -u * outside / hIn / (1 - u/hIn) }

// ------------------------------------------------------------ genome

type Seg struct {
	Len  float64 // m
	Turn float64 // degrees, from the direction of the segment before
}

type Genome struct {
	Domes  []Dome
	Door   int     // the dome the tunnel leaves from
	Angle  float64 // degrees: where on that dome's wall the tunnel starts
	Sunk   float64 // m: how deep the tunnel floor is dug below the snow surface
	Tunnel []Seg   // none: the door is a hole in the dome's wall
	Seal   bool    // the tunnel's joints chinked and packed over with snow
}

type pt struct{ x, y float64 }

func (a pt) add(b pt) pt            { return pt{a.x + b.x, a.y + b.y} }
func (a pt) sub(b pt) pt            { return pt{a.x - b.x, a.y - b.y} }
func (a pt) mul(k float64) pt       { return pt{a.x * k, a.y * k} }
func (a pt) dot(b pt) float64       { return a.x*b.x + a.y*b.y }
func (a pt) dist(b pt) float64      { return math.Hypot(a.x-b.x, a.y-b.y) }
func dir(deg float64) pt            { r := deg * math.Pi / 180; return pt{math.Cos(r), math.Sin(r)} }
func centre(d Dome) pt              { return pt{d.X, d.Y} }
func inBase(d Dome, p pt) bool      { return centre(d).dist(p) < d.A }
func heightAt(d Dome, p pt) float64 { return d.height(centre(d).dist(p)) }

// path is the tunnel's centre line, from the dome wall to the door, and
// the direction the door faces (outward).
func (g Genome) path() ([]pt, pt) {
	d := g.Domes[g.Door]
	heading := g.Angle
	p := centre(d).add(dir(heading).mul(d.A))
	pts := []pt{p}
	for _, s := range g.Tunnel {
		heading += s.Turn
		p = p.add(dir(heading).mul(s.Len))
		pts = append(pts, p)
	}
	return pts, dir(heading)
}

// segDist is the distance from p to the segment a-b.
func segDist(p, a, b pt) float64 {
	ab := b.sub(a)
	t := 0.0
	if l := ab.dot(ab); l > 0 {
		t = math.Max(0, math.Min(1, p.sub(a).dot(ab)/l))
	}
	return p.dist(a.add(ab.mul(t)))
}

// ------------------------------------------------------------ the model

// Model is everything the score and the picture read about one design.
type Model struct {
	Path      []pt
	Facing    pt
	Exposed   float64 // m2 of dome shell open to the outside air
	UA        float64 // W/K through that shell, banked snow included
	Cap       float64 // C: inside air at which the best-insulated inside surface reaches 0 C
	TunnelM2  float64 // m2 of tunnel wall and roof above the snow
	Plan      float64 // m2 of floor
	Blocks    float64
	Hours     float64 // hours for the builders, working together
	Tension   float64 // kPa m2 of hoop tension beyond what joints carry
	TensionM2 float64 // m2 of shell in hoop tension beyond what joints carry
	TensionAt []float64
	Places    int // sleeping places people can reach
	SitUp     bool
	OverDoor  float64 // m of wall missing over a door cut in a dome, 0 when fine
	Clash     float64 // m of tunnel inside a dome, plus crossings
	Blocked   float64 // m of the metre in front of the door taken by the structure
	Reached   []bool  // each dome reachable from the door
	Inside    []float64
	Sheltered []bool
	Lintel    bool
}

func (g Genome) model() Model {
	m := Model{}
	m.Path, m.Facing = g.path()
	nd := len(g.Domes)

	// which domes open into which: an overlap a person can crawl through
	m.Reached = make([]bool, nd)
	nested := make([]bool, nd)
	for i, a := range g.Domes {
		for j, b := range g.Domes {
			if i != j && inBase(b, centre(a)) && (b.A > a.A || (b.A == a.A && j < i)) {
				nested[i] = true
			}
		}
	}
	m.Reached[g.Door] = true
	for changed := true; changed; {
		changed = false
		for i, a := range g.Domes {
			for j, b := range g.Domes {
				if m.Reached[i] && !m.Reached[j] && centre(a).dist(centre(b)) <= a.A+b.A-crawlW {
					m.Reached[j], changed = true, true
				}
			}
		}
	}
	joins := 0
	for i := range nd {
		for j := i + 1; j < nd; j++ {
			if centre(g.Domes[i]).dist(centre(g.Domes[j])) <= g.Domes[i].A+g.Domes[j].A-crawlW {
				joins++
			}
		}
	}

	// shells: exposed area, blocks and their effort, statics
	minutes := 0.0
	m.Cap = warmCap
	for i, d := range g.Domes {
		// banked snow is weight on the blocks before it sinters
		rs := d.rings(q * (wall + d.Bank) / wall)
		u := uFor(wall + d.Bank)
		m.Cap = math.Min(m.Cap, capFor(u))
		const around = 48
		for _, b := range rs {
			stress := math.Max(0, -b.hoop/wall-tensionAllow) / 1000
			area := 2 * math.Pi * b.r * b.ds
			m.Tension += stress * area
			if stress > 0 {
				m.TensionM2 += area
			}
			// how much of this band is open air, not inside another dome
			open := 0
			for k := range around {
				p := centre(d).add(dir(360 * (float64(k) + 0.5) / around).mul(b.r))
				inside := false
				for j, o := range g.Domes {
					if j != i && inBase(o, p) && b.z < heightAt(o, p) {
						inside = true
						break
					}
				}
				if !inside {
					open++
				}
			}
			a := area * float64(open) / around
			m.Exposed += a
			m.UA += u * a
			minutes += a * d.Bank / 0.1 * minBank
			blocks := a / blockFace
			m.Blocks += blocks
			// blocks that lean far inward, near the crown, are slow to set
			lean := math.Max(0, (math.Pi/3-b.psi)/(math.Pi/3))
			minutes += blocks * minBlock * (1 + 2*lean*lean)
		}
		m.TensionAt = append(m.TensionAt, tensionBelow(rs))
		if !nested[i] && m.Reached[i] {
			outer, inner := d.reachAbove(lieHead)
			m.Places += places(outer, inner)
		}
		if d.Pillar > 0 { // stacked straight up: tunnel-block pace
			_, head := d.ridge()
			pillar := math.Pi * d.Pillar * d.Pillar * head / (blockFace * wall)
			m.Blocks += pillar
			minutes += pillar * minTunnel
		}
		if m.Reached[i] && d.H >= sitHead {
			m.SitUp = true
		}
	}
	minutes += float64(joins) * minJoin

	// the floor, on a 10 cm grid
	lo, hi := pt{math.Inf(1), math.Inf(1)}, pt{math.Inf(-1), math.Inf(-1)}
	for _, d := range g.Domes {
		lo = pt{math.Min(lo.x, d.X-d.A), math.Min(lo.y, d.Y-d.A)}
		hi = pt{math.Max(hi.x, d.X+d.A), math.Max(hi.y, d.Y+d.A)}
	}
	const cell = 0.1
	for x := lo.x + cell/2; x < hi.x; x += cell {
		for y := lo.y + cell/2; y < hi.y; y += cell {
			for _, d := range g.Domes {
				if inBase(d, pt{x, y}) {
					m.Plan += cell * cell
					break
				}
			}
		}
	}

	// the door: a tunnel dug Sunk deep, roofed with blocks
	length := 0.0
	for _, s := range g.Tunnel {
		length += s.Len
	}
	wallAbove := math.Max(0, crawlH-g.Sunk)
	tunnelBlocks := length * (2*wallAbove + crawlW + 2*wall) / blockFace
	m.Blocks += tunnelBlocks
	m.TunnelM2 = length * (2*wallAbove + crawlW + 2*wall)
	if g.Seal {
		minutes += m.TunnelM2 * minSeal
	}
	// the trench, a step-down pit a metre long inside the door, and a ramp
	// or steps outside from the snow surface down to the door: as long as
	// the door is deep, at about 45 degrees
	dug := (length+1)*crawlW*g.Sunk + g.Sunk*crawlW*g.Sunk/2
	minutes += tunnelBlocks*minTunnel + dug*minDig + float64(len(g.Tunnel))*minBend
	if len(g.Tunnel) > 0 {
		minutes += minEntry
	}
	// a hole in the dome wall needs a course of blocks over it
	if hole := crawlH - g.Sunk; hole > 0 {
		d := g.Domes[g.Door]
		m.OverDoor = math.Max(0, hole+wall-d.height(d.A-wall))
	}
	// tunnel inside a dome, or crossing itself
	for i := 0; i+1 < len(m.Path); i++ {
		a, b := m.Path[i], m.Path[i+1]
		n := int(a.dist(b)/0.1) + 1
		for k := range n {
			p := a.add(b.sub(a).mul((float64(k) + 0.5) / float64(n)))
			if p.dist(m.Path[0]) < 0.3 {
				continue
			}
			for _, d := range g.Domes {
				if centre(d).dist(p) < d.A-0.05 {
					m.Clash += a.dist(b) / float64(n)
					break
				}
			}
		}
		for j := i + 2; j+1 < len(m.Path); j++ {
			if segDist(m.Path[j], a, b) < crawlW || segDist(m.Path[j+1], a, b) < crawlW {
				m.Clash++
			}
		}
	}
	m.Hours = minutes / 60 / builders
	m.Blocked = g.blockedFront(m)

	m.Inside, m.Sheltered = g.warmth(m)
	return m
}

// blockedFront is how much of the metre in front of the outer door the
// structure takes: a person crawling out needs that room, the door's
// width across. 0 when the way out is clear.
func (g Genome) blockedFront(m Model) float64 {
	door := m.Path[len(m.Path)-1]
	across := pt{-m.Facing.y, m.Facing.x}
	for s := 0.05; s <= doorRoom; s += 0.05 {
		for _, off := range []float64{-crawlW / 2, 0, crawlW / 2} {
			p := door.add(m.Facing.mul(s)).add(across.mul(off))
			hit := false
			for i, d := range g.Domes {
				if len(g.Tunnel) == 0 && i == g.Door && s < wall {
					continue // the door's own wall, around the hole
				}
				if inBase(d, p) {
					hit = true
				}
			}
			for i := 0; i+2 < len(m.Path); i++ {
				if segDist(p, m.Path[i], m.Path[i+1]) < crawlW/2+wall {
					hit = true
				}
			}
			if hit {
				return doorRoom - s + 0.05
			}
		}
	}
	return 0
}

// places is how many people can lie down, each on a 2 m by 0.6 m place,
// in a ring of floor with headroom from radius inner out to radius outer:
// side by side in strips, never across the pillar. It tries four offsets
// of the strips against the centre and keeps the best.
func places(outer, inner float64) int {
	best := 0
	for _, off := range []float64{0, lieW / 4, lieW / 2, 3 * lieW / 4} {
		n := 0
		for y0 := off - math.Ceil(outer/lieW)*lieW; y0+lieW <= outer; y0 += lieW {
			y1 := y0 + lieW
			far := math.Max(math.Abs(y0), math.Abs(y1))
			near := math.Min(math.Abs(y0), math.Abs(y1))
			if y0 < 0 && y1 > 0 {
				near = 0
			}
			half := math.Sqrt(math.Max(0, outer*outer-far*far))
			if inner > 0 && near < inner+0.05 {
				gap := math.Sqrt(math.Max(0, (inner+0.05)*(inner+0.05)-near*near))
				n += 2 * int(math.Max(0, half-gap)/lieL)
			} else {
				n += int(2 * half / lieL)
			}
		}
		best = max(best, n)
	}
	return best
}

// ------------------------------------------------------------ heat and wind

// Wind pressure on a wall facing the wind at angle beta, as a share of the
// wind's dynamic pressure: typical values for low buildings.
var cpTable = []float64{0.7, 0.55, 0.1, -0.5, -0.45, -0.35, -0.3} // 0, 30, ... 180 degrees

func cpWall(beta float64) float64 {
	beta = math.Abs(math.Mod(beta+540, 360) - 180)
	i := min(5, int(beta/30))
	f := (beta - float64(i)*30) / 30
	return cpTable[i] + f*(cpTable[i+1]-cpTable[i])
}

const (
	cpVent = -0.6 // suction on the crown, where the vent is
	cpWake = -0.3 // behind a solid shape
	kVent  = 1.5  // loss coefficient of the vent hole
)

// sheltered says whether the structure stands within shelterReach upwind
// of the whole door: rays from the door's centre and from both its edges
// must each meet something, so a stub narrower than the door is no
// windbreak. The tunnel's last segment is left out: the door's own wall is
// in cpWall.
func (g Genome) sheltered(m Model, from pt) bool {
	door := m.Path[len(m.Path)-1].add(m.Facing.mul(0.05))
	across := pt{-from.y, from.x}
	for _, off := range []float64{-crawlW/2 - wall, 0, crawlW/2 + wall} {
		if !g.blocked(m, door.add(across.mul(off)), from) {
			return false
		}
	}
	return true
}

// blocked says whether a ray from p toward where the wind comes from meets
// the structure within shelterReach.
func (g Genome) blocked(m Model, p, from pt) bool {
	for s := 0.1; s <= shelterReach; s += 0.1 {
		at := p.add(from.mul(s))
		for i, d := range g.Domes {
			if len(g.Tunnel) == 0 && i == g.Door {
				continue
			}
			if inBase(d, at) {
				return true
			}
		}
		for i := 0; i+2 < len(m.Path); i++ {
			if segDist(at, m.Path[i], m.Path[i+1]) < crawlW/2+wall {
				return true
			}
		}
	}
	return false
}

// warmth is the inside air temperature with the wind from each direction,
// and whether the door was sheltered each time.
//
// Air moves through three kinds of opening: the door, the vent at the
// crown, and the joints between blocks all over the shell. Each outside
// opening sits at the wind pressure on it; warm air rising (the stack)
// adds to the pressure at the low door. The inside pressure is whatever
// balances what flows in with what flows out. The door is by far the
// largest opening, so it sets the inside pressure: a door facing the wind
// pressurises the shelter and air rushes out through every joint, and cold
// air in at the door to replace it; a door in the wake does the opposite,
// far more gently. The vent is sized so the stack alone gives the fresh
// air four people need on a calm night.
//
// The cold trap: when the sleeping floor is above the top of the door,
// air that comes in at the door is colder and heavier than the air inside
// and must be pushed up over that step. It takes a pressure of
// rho g (dT/T) h to lift it h metres. A steady wind pressure on the door is
// tens of pascals and lifts it easily; the swirl of a gust, by the time it
// is down a tunnel, has a tiny share of that and mostly stays in the trap.
// The share that gets over is exp(-lift / push), a smooth stand-in for
// "only when the push beats the lift". Turner et al. (1988) measured a
// Denali snow cave whose entrance was below its sleeping floor: its air
// change followed the vent hole alone, the entrance adding little.
func (g Genome) warmth(m Model) ([]float64, []bool) {
	top := 0.0
	for _, d := range g.Domes {
		top = math.Max(top, d.H)
	}
	doorMid := -g.Sunk + crawlH/2
	stack := airRho * 9.81 * (top - doorMid) * 20 / 263 // Pa, at a 20 C difference
	vent := freshAir / math.Sqrt(2*stack/(airRho*kVent))
	// loss coefficient along the tunnel: entry, exit, friction, bends
	kTunnel := 1.5
	length := 0.0
	for _, s := range g.Tunnel {
		length += s.Len
		b := math.Min(180, math.Abs(s.Turn)) / 90
		kTunnel += 1.1 * math.Pow(b, 1.5)
	}
	kTunnel += 0.05 * length / 0.75
	// how much of the swirl at the door reaches the dome: less with every
	// metre of tunnel and every bend
	damp := math.Exp(-length / gustFade)
	for _, s := range g.Tunnel {
		damp *= math.Pow(gustBend, math.Min(180, math.Abs(s.Turn))/90)
	}
	trap := math.Max(0, g.Sunk-crawlH) // sleeping floor above the door's top
	dyn := airRho * wind * wind / 2

	kDoor := crawlW * crawlH * math.Sqrt(2/(airRho*kTunnel))
	kV := vent * math.Sqrt(2/(airRho*kVent))
	kJoint := jointLeak * m.Exposed / 2 // each half of the shell
	kTun := jointFresh * m.TunnelM2 / 2
	if g.Seal {
		kTun = jointSealed * m.TunnelM2 / 2
	}

	heat := bodyHeat * people
	ua := m.UA
	uf := floorU * m.Plan
	var temps []float64
	var shelter []bool
	for k := range directions {
		t := -10.0 // a first guess of the inside; the lift depends on it
		var s bool
		for range 12 { // halfway each time: the lift and the inside feed each other
			n, sh := g.warmthIn(m, k, t, trap, kDoor, kV, kJoint, kTun, damp, stack, dyn, heat, ua, uf)
			t, s = (t+n)/2, sh
		}
		temps = append(temps, t)
		shelter = append(shelter, s)
	}
	return temps, shelter
}

// warmthIn is the inside temperature with the wind from direction k, given
// a guess of it (for the cold trap's lift).
func (g Genome) warmthIn(m Model, k int, guess, trap, kDoor, kV, kJoint, kTun, damp, stack, dyn, heat, ua, uf float64) (float64, bool) {
	lift := airRho * 9.81 * math.Max(0, guess-outside) / (guess + 273.15) * trap
	{
		from := dir(360 * float64(k) / directions) // where the wind comes from
		beta := math.Acos(math.Max(-1, math.Min(1, m.Facing.dot(from)))) * 180 / math.Pi
		s := g.sheltered(m, from)
		cp := cpWall(beta)
		if s {
			cp = math.Min(cp, cpWake)
		}
		ops := []opening{
			{cp*dyn + stack, kDoor, 0.5, true},
			{cpVent * dyn, kV, 0.5, false},
			{cpWindward*dyn + stack/2, kJoint, jointExp, false},
			{cpLeeward*dyn + stack/2, kJoint, jointExp, false},
			// wind through the tunnel's joints: it never warms, so never
			// glazes, unless chinked and packed over; that air comes in at
			// the door, past the cold trap
			{cpWindward * dyn, kTun, jointExp, true},
			{cpLeeward * dyn, kTun, jointExp, true},
		}
		// gusts swirl air in and out of the door itself (BS 5925: 0.025 times
		// the opening's area times the wind speed); in the structure's wake
		// the wind is slower, and the tunnel damps the swirl
		u := wind
		if s {
			u = wind * wakeSpeed
		}
		gust := 0.025 * crawlW * crawlH * u * damp
		// the swirl pushes with its eddies' speed, a quarter of the wind's
		// near the ground, damped down the tunnel; the amount it carries is
		// BS 5925's, far less than eddy speed times the opening
		v := turbulence * u * damp
		flow := math.Max(freshAir, inflow(ops, lift)+gust*over(lift, airRho*v*v/2))
		ux := airRho * airCp * flow
		return (heat + (ua+ux)*outside + uf*ground) / (ua + ux + uf), s
	}
}

const (
	// Fresh joints between blocks pass about 1 litre a second per square
	// metre of shell at 10 Pa: that gives the classic igloo about 13 air
	// changes an hour, as Turner et al. (Alaska Medicine 30(3), 1988)
	// measured in a fresh-block igloo on Denali. Breath and warmth glaze the
	// inside within hours and seal most joints: glazed igloos measured 4 to
	// 5 changes an hour with a 45 cm2 vent, and a snow cave with a 20 cm2
	// vent 3.6. The night is spent glazed, so joints pass a tenth as much.
	jointExp   = 0.65
	jointFresh = 0.001 / 4.467 // m3/s per m2 per Pa^0.65; 10^0.65 = 4.467
	glazed     = 0.1           // share of the fresh leakage once the inside has glazed
	jointLeak  = jointFresh * glazed
	// Chinking the joints and packing snow over them seals them about as
	// well as glazing: a placeholder, chosen, not measured.
	jointSealed = jointLeak
	cpWindward  = 0.3  // wind pressure averaged over the windward half of a dome
	cpLeeward   = -0.5 // and over the leeward half
	wakeSpeed   = 0.3  // wind speed behind the structure, as a share of the open wind
	gustFade    = 2.0  // m of straight tunnel that damps the swirl to 37 percent
	gustBend    = 0.5  // share of the swirl that passes a right-angle bend
	turbulence  = 0.25 // gusts' speed as a share of the mean wind, near the ground in open country
)

// opening is one path for air: the outside pressure at it, how freely air
// passes (flow = k |dp|^n), and how much of the cold air coming in through
// it comes in through the cold trap.
type opening struct {
	p, k, n float64
	trapped bool
}

// inflow is the cold air that mixes in, at the inside pressure that
// balances all openings.
func inflow(ops []opening, lift float64) float64 {
	net := func(pi float64) float64 {
		s := 0.0
		for _, o := range ops {
			d := o.p - pi
			s += math.Copysign(o.k*math.Pow(math.Abs(d), o.n), d)
		}
		return s
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, o := range ops {
		lo, hi = math.Min(lo, o.p), math.Max(hi, o.p)
	}
	for range 60 { // net falls as the inside pressure rises
		mid := (lo + hi) / 2
		if net(mid) > 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	pi := (lo + hi) / 2
	in := 0.0
	for _, o := range ops {
		if d := o.p - pi; d > 0 {
			f := o.k * math.Pow(d, o.n)
			if o.trapped {
				f *= over(lift, d)
			}
			in += f
		}
	}
	return in
}

// over is the share of cold air pushed with pressure push that gets over a
// step that takes pressure lift to climb.
func over(lift, push float64) float64 {
	if lift <= 0 {
		return 1
	}
	if push <= 0 {
		return 0
	}
	return math.Exp(-lift / push)
}
