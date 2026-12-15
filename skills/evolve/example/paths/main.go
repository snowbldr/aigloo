// Toy problem for evolve: paths for a small park.
//
// A square lawn has five gates on its edge and a pond. Lay paving tiles so
// people can walk between every pair of gates without long detours, and
// keep as much lawn as possible. Nothing says what the network should look
// like.
//
//	smallest unit   one tile on a 24 x 24 grid
//	hard limits     no tile on the pond, a tile at every gate (both built into
//	                the genome, so no candidate can break them)
//	rewards         gates linked, short walks, lawn kept
//	checklist       every gate linked, one piece, no dead ends
//	cheap model     walking in four directions, distance counted in steps
//	finer model     walking in eight directions, true distance
//
// Try it, from the evolve folder:
//
//	go run ./example/paths probe -o out
//	go run ./example/paths refs -o out/refs
//	go run ./example/paths run --minutes 1 -o out/run1
package main

import (
	"container/heap"
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/snowbldr/aigloo/skills/evolve"
)

const N = 24

type cell struct{ r, c int }

var (
	gates = []cell{{0, 5}, {0, 19}, {11, 23}, {23, 14}, {17, 0}}
	pond  = map[cell]bool{}
	free  []cell
	pairs [][2]int
	step4 = []cell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	step8 = append(append([]cell{}, step4...), cell{1, 1}, cell{1, -1}, cell{-1, 1}, cell{-1, -1})
)

const wLink, wDirect, wLawn = 60.0, 40.0, 0.12

func init() {
	for r := range N {
		for c := range N {
			a, b := (float64(r)-15.5)/4.2, (float64(c)-8.5)/3.2
			if a*a+b*b <= 1 {
				pond[cell{r, c}] = true
			} else {
				free = append(free, cell{r, c})
			}
		}
	}
	for i := range gates {
		for j := i + 1; j < len(gates); j++ {
			pairs = append(pairs, [2]int{i, j})
		}
	}
}

func isGate(t cell) bool {
	for _, g := range gates {
		if g == t {
			return true
		}
	}
	return false
}

func in(t cell) bool { return t.r >= 0 && t.r < N && t.c >= 0 && t.c < N }

// ------------------------------------------------------------ genome
// A genome is N*N bytes, 1 where a tile lies. Every genome passes through
// legal, which is where the hard limits live.

type Genome []byte

func legal(cells []byte) Genome {
	for t := range pond {
		cells[t.r*N+t.c] = 0
	}
	for _, g := range gates {
		cells[g.r*N+g.c] = 1
	}
	return cells
}

// tiles is the set of tiled cells, and the same cells in row order.
type tiles struct {
	on   [N * N]bool
	list []cell
}

func tilesOf(g Genome) *tiles {
	t := &tiles{}
	for i, v := range g {
		if v != 0 {
			t.on[i] = true
			t.list = append(t.list, cell{i / N, i % N})
		}
	}
	return t
}

func (t *tiles) has(c cell) bool { return in(c) && t.on[c.r*N+c.c] }

func (t *tiles) neighbours(c cell) int {
	n := 0
	for _, d := range step4 {
		if t.has(cell{c.r + d.r, c.c + d.c}) {
			n++
		}
	}
	return n
}

func noise(l *evolve.Laws, density float64) Genome {
	cells := make([]byte, N*N)
	for i := range cells {
		if l.Chance(density) {
			cells[i] = 1
		}
	}
	return legal(cells)
}

var starts = []evolve.Start[Genome]{
	{Name: "noise_sparse", Make: func(l *evolve.Laws) Genome { return noise(l, math.Min(0.5, l.Lognormal(0.2, 0.4))) }},
	{Name: "noise_dense", Make: func(l *evolve.Laws) Genome {
		return noise(l, math.Min(0.9, math.Max(0.5, l.Normal(0.66, 0.08))))
	}},
}

// ------------------------------------------------------------ moves

// deadEnds are tiles with at most one tiled neighbour that are not gates.
func deadEnds(t *tiles) []cell {
	var out []cell
	for _, c := range t.list {
		if !isGate(c) && t.neighbours(c) <= 1 {
			out = append(out, c)
		}
	}
	return out
}

// edgeCell is a cell next to the existing paving: most useful changes
// happen there.
func edgeCell(t *tiles, l *evolve.Laws) cell {
	c := evolve.Pick(l, t.list)
	d := evolve.Pick(l, step4)
	return cell{min(N-1, max(0, c.r+d.r)), min(N-1, max(0, c.c+d.c))}
}

// prune takes up a dead end, tile by tile, back to the junction it hangs from.
func prune(cells []byte, t *tiles, l *evolve.Laws, limit int) bool {
	ends := deadEnds(t)
	if len(ends) == 0 {
		return false
	}
	c := evolve.Pick(l, ends)
	for range limit {
		cells[c.r*N+c.c] = 0
		t.on[c.r*N+c.c] = false
		var next []cell
		for _, d := range step4 {
			if n := (cell{c.r + d.r, c.c + d.c}); t.has(n) {
				next = append(next, n)
			}
		}
		if len(next) != 1 || isGate(next[0]) || t.neighbours(next[0]) > 1 {
			break
		}
		c = next[0]
	}
	return true
}

func mutate(g Genome, l *evolve.Laws) Genome {
	cells := append([]byte(nil), g...)
	t := tilesOf(g)
	move := evolve.Pick(l, []string{"dot", "dot", "dot", "patch", "line", "prune", "prune"})
	if move == "prune" && !prune(cells, t, l, l.Count(3, N)) {
		move = "dot"
	}
	switch move {
	case "dot":
		for range l.Count(1, 30) {
			var c cell
			if l.Chance(0.7) {
				c = edgeCell(t, l)
			} else {
				c = evolve.Pick(l, free)
			}
			cells[c.r*N+c.c] ^= 1
		}
	case "patch":
		size := l.Count(2, 10)
		c0 := evolve.Pick(l, free)
		var v byte
		if l.Chance(0.4) {
			v = 1
		}
		for r := c0.r; r < min(N, c0.r+size); r++ {
			for c := c0.c; c < min(N, c0.c+size); c++ {
				cells[r*N+c] = v
			}
		}
	case "line":
		c := edgeCell(t, l)
		d := evolve.Pick(l, step4)
		var v byte
		if l.Chance(0.6) {
			v = 1
		}
		for range l.Count(4, N) {
			if !in(c) {
				break
			}
			cells[c.r*N+c.c] = v
			c = cell{c.r + d.r, c.c + d.c}
		}
	}
	l.Move = move
	return legal(cells)
}

// crossover carries a rectangle of b into a.
func crossover(a, b Genome, l *evolve.Laws) Genome {
	cells := append([]byte(nil), a...)
	h, w := l.Count(8, N), l.Count(8, N)
	r0, c0 := l.RandInt(0, N-1), l.RandInt(0, N-1)
	for r := r0; r < min(N, r0+h); r++ {
		copy(cells[r*N+c0:r*N+min(N, c0+w)], b[r*N+c0:r*N+min(N, c0+w)])
	}
	return legal(cells)
}

// ------------------------------------------------------------ score

// walk4 is the steps from one gate to every tile it can reach, four
// directions; -1 where it cannot reach.
func walk4(t *tiles, from cell) []float64 {
	dist := unreached()
	dist[from.r*N+from.c] = 0
	queue := []cell{from}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range step4 {
			n := cell{c.r + d.r, c.c + d.c}
			if t.has(n) && dist[n.r*N+n.c] < 0 {
				dist[n.r*N+n.c] = dist[c.r*N+c.c] + 1
				queue = append(queue, n)
			}
		}
	}
	return dist
}

type item struct {
	d float64
	c cell
}
type queue []item

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].d < q[j].d }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)        { *q = append(*q, x.(item)) }
func (q *queue) Pop() any          { o := *q; x := o[len(o)-1]; *q = o[:len(o)-1]; return x }

// walk8 is true walking distance: diagonal steps allowed, at their real
// length.
func walk8(t *tiles, from cell) []float64 {
	dist := unreached()
	dist[from.r*N+from.c] = 0
	q := &queue{{0, from}}
	for q.Len() > 0 {
		it := heap.Pop(q).(item)
		if it.d > dist[it.c.r*N+it.c.c] {
			continue
		}
		for _, d := range step8 {
			n := cell{it.c.r + d.r, it.c.c + d.c}
			cost := 1.0
			if d.r != 0 && d.c != 0 {
				cost = math.Sqrt2
			}
			nd := it.d + cost
			if t.has(n) && (dist[n.r*N+n.c] < 0 || nd < dist[n.r*N+n.c]) {
				dist[n.r*N+n.c] = nd
				heap.Push(q, item{nd, n})
			}
		}
	}
	return dist
}

func unreached() []float64 {
	d := make([]float64, N*N)
	for i := range d {
		d[i] = -1
	}
	return d
}

func crow(a, b cell, fine bool) float64 {
	dr, dc := float64(a.r-b.r), float64(a.c-b.c)
	if fine {
		return math.Sqrt(dr*dr + dc*dc)
	}
	return math.Abs(dr) + math.Abs(dc)
}

func score(g Genome, fine bool) evolve.Result {
	t := tilesOf(g)
	walk := walk4
	if fine {
		walk = walk8
	}
	reach := make([][]float64, len(gates))
	for i, gate := range gates {
		reach[i] = walk(t, gate)
	}
	linked, direct, worst := 0, 0.0, 0.0
	for _, p := range pairs {
		a, b := gates[p[0]], gates[p[1]]
		if d := reach[p[0]][b.r*N+b.c]; d >= 0 {
			linked++
			direct += crow(a, b, fine) / d
			worst = math.Max(worst, d/crow(a, b, fine))
		}
	}
	onePiece := true
	for _, c := range t.list {
		reached := false
		for i := range gates {
			if reach[i][c.r*N+c.c] >= 0 {
				reached = true
				break
			}
		}
		onePiece = onePiece && reached
	}
	terms := map[string]float64{
		"links":  wLink * float64(linked) / float64(len(pairs)),
		"direct": wDirect * direct / float64(len(pairs)),
		"lawn":   wLawn * float64(len(free)-len(t.list)),
	}
	return evolve.Result{
		Score: terms["links"] + terms["direct"] + terms["lawn"],
		Terms: terms,
		Checks: map[string]bool{
			"every gate linked": linked == len(pairs),
			"one piece":         onePiece,
			"no dead ends":      len(deadEnds(t)) == 0,
		},
		Measures: map[string]float64{"tiles": float64(len(t.list)), "longest detour": worst},
	}
}

// review gives plain sentences for the review packet: what a person would
// see in the picture.
func review(g Genome, _ evolve.Result) []string {
	t := tilesOf(g)
	walked := map[cell]bool{}
	for _, gate := range gates {
		for i, d := range walk4(t, gate) {
			if d >= 0 {
				walked[cell{i / N, i % N}] = true
			}
		}
	}
	fat := 0
	for _, c := range t.list {
		if t.has(cell{c.r, c.c + 1}) && t.has(cell{c.r + 1, c.c}) && t.has(cell{c.r + 1, c.c + 1}) {
			fat++
		}
	}
	return []string{
		fmt.Sprintf("%d dead ends (orange in the picture), %d loose tiles (magenta)", len(deadEnds(t)), len(t.list)-len(walked)),
		fmt.Sprintf("%d places where the path is two tiles wide; ask whether that is wanted", fat),
		fmt.Sprintf("the network has %d straight runs; many short runs means a ragged path", len(runsOf(g))),
	}
}

// ------------------------------------------------------------ refinement
// The second pass works on another description of the same design:
// straight runs of tiles fitted to what the search formed. Moving a whole
// run is one step here and many steps tile by tile. Tidying is a
// preference, so it lives in this pass and not in the search's score.

type Run struct{ R, C, DR, DC, N int }

// runsOf is the tiles as straight runs: rows first, then columns for what
// the rows left as single tiles.
func runsOf(g Genome) []Run {
	t := tilesOf(g)
	used := map[cell]bool{}
	free := func(c cell) bool { return t.has(c) && !used[c] }
	var runs []Run
	for _, d := range []cell{{0, 1}, {1, 0}} {
		for _, c := range t.list {
			if used[c] || free(cell{c.r - d.r, c.c - d.c}) {
				continue
			}
			n := 1
			for free(cell{c.r + n*d.r, c.c + n*d.c}) {
				n++
			}
			if n > 1 || d.r != 0 {
				runs = append(runs, Run{c.r, c.c, d.r, d.c, n})
				for i := range n {
					used[cell{c.r + i*d.r, c.c + i*d.c}] = true
				}
			}
		}
	}
	return runs
}

func express(runs []Run) Genome {
	cells := make([]byte, N*N)
	for _, u := range runs {
		for i := range u.N {
			if c := (cell{u.R + i*u.DR, u.C + i*u.DC}); in(c) {
				cells[c.r*N+c.c] = 1
			}
		}
	}
	return legal(cells)
}

func refineMutate(runs []Run, l *evolve.Laws) []Run {
	runs = append([]Run(nil), runs...)
	i := l.RandInt(0, len(runs)-1)
	u := runs[i]
	move := evolve.Pick(l, []string{"shift", "stretch", "stretch", "drop"})
	switch {
	case move == "drop" && len(runs) > 1:
		runs = append(runs[:i], runs[i+1:]...)
	case move == "shift": // sideways by one
		side := evolve.Pick(l, []int{-1, 1})
		runs[i] = Run{u.R + side*u.DC, u.C + side*u.DR, u.DR, u.DC, u.N}
	default: // longer or shorter at one end
		d := evolve.Pick(l, []int{-1, 1}) * l.Count(1, 6)
		if l.Chance(0.5) {
			u.R, u.C = u.R-d*u.DR, u.C-d*u.DC
		}
		u.N = max(1, u.N+d)
		runs[i] = u
		move = "stretch"
	}
	l.Move = move
	return runs
}

// refineScore is the search's score, a modest reward for tidiness (few,
// long, straight runs and no dead ends), and every term that fell below the
// input's charged a second time.
func refineScore(runs []Run, res, base evolve.Result) float64 {
	g := express(runs)
	tidy := -0.4*float64(len(runsOf(g))) - 2*float64(len(deadEnds(tilesOf(g))))
	lost := 0.0
	for k, v := range res.Terms {
		lost += math.Max(0, base.Terms[k]-v)
	}
	return res.Score + tidy - lost
}

// ------------------------------------------------------------ references
// Designs a person would draw. They are yardsticks, never starts.

// trace lays tiles along straight runs between the given corner points.
func trace(points ...cell) []byte {
	cells := make([]byte, N*N)
	for i := 0; i+1 < len(points); i++ {
		c, to := points[i], points[i+1]
		for c != to {
			cells[c.r*N+c.c] = 1
			if c.c == to.c {
				c.r += sign(to.r - c.r)
			} else {
				c.c += sign(to.c - c.c)
			}
		}
		cells[c.r*N+c.c] = 1
	}
	return cells
}

func sign(x int) int {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	}
	return 0
}

func union(layers ...[]byte) Genome {
	cells := make([]byte, N*N)
	for _, l := range layers {
		for i, v := range l {
			cells[i] = max(cells[i], v)
		}
	}
	return legal(cells)
}

func references() []evolve.Ref[Genome] {
	hub := cell{8, 14}
	var spokes [][]byte
	for _, g := range gates[:4] {
		spokes = append(spokes, trace(g, cell{g.r, hub.c}, hub))
	}
	spokes = append(spokes, trace(gates[4], cell{17, 3}, cell{8, 3}, hub))
	all := make([]byte, N*N)
	for i := range all {
		all[i] = 1
	}
	return []evolve.Ref[Genome]{
		{Name: "hub", Genome: union(spokes...)},
		{Name: "ring", Genome: union(trace(cell{0, 0}, cell{0, N - 1}, cell{N - 1, N - 1}, cell{N - 1, 0}, cell{0, 0}))},
		{Name: "spine", Genome: union(trace(cell{0, 5}, cell{0, 19}), trace(cell{0, 14}, cell{23, 14}),
			trace(cell{11, 14}, cell{11, 23}), trace(cell{17, 0}, cell{17, 3}, cell{5, 3}, cell{5, 5}, cell{0, 5}))},
		{Name: "everything", Genome: legal(all)},
		{Name: "gates only", Genome: legal(make([]byte, N*N))},
	}
}

// ------------------------------------------------------------ picture

func draw(g Genome) image.Image {
	const s = 14
	t := tilesOf(g)
	ends := map[cell]bool{}
	for _, c := range deadEnds(t) {
		ends[c] = true
	}
	walked := walk4(t, gates[0])
	im := image.NewRGBA(image.Rect(0, 0, N*s+1, N*s+1))
	fill := func(x0, y0, x1, y1 int, col color.RGBA) {
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				im.SetRGBA(x, y, col)
			}
		}
	}
	fill(0, 0, N*s, N*s, color.RGBA{120, 170, 90, 255})
	for r := range N {
		for c := range N {
			x, y := c*s, r*s
			switch {
			case pond[cell{r, c}]:
				fill(x, y, x+s, y+s, color.RGBA{70, 130, 200, 255})
			case t.has(cell{r, c}):
				// what fails a check is drawn loud: dead ends orange, loose tiles magenta
				col := color.RGBA{230, 0, 200, 255}
				if ends[cell{r, c}] {
					col = color.RGBA{255, 140, 0, 255}
				} else if walked[r*N+c] >= 0 {
					col = color.RGBA{225, 215, 190, 255}
				}
				fill(x, y, x+s, y+s, color.RGBA{150, 140, 120, 255})
				fill(x+1, y+1, x+s-1, y+s-1, col)
			}
		}
	}
	for _, gt := range gates {
		cx, cy, rad := float64(gt.c*s)+s/2.0, float64(gt.r*s)+s/2.0, s/2.0-2
		for y := gt.r * s; y <= gt.r*s+s; y++ {
			for x := gt.c * s; x <= gt.c*s+s; x++ {
				if dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy; dx*dx+dy*dy <= rad*rad {
					im.SetRGBA(x, y, color.RGBA{200, 30, 30, 255})
				}
			}
		}
	}
	return im
}

// ------------------------------------------------------------ the problem

func main() {
	evolve.Run(evolve.Problem[Genome]{
		Starts:       starts,
		Mutate:       mutate,
		Crossover:    crossover,
		Evaluate:     func(g Genome) evolve.Result { return score(g, false) },
		EvaluateFine: func(g Genome) evolve.Result { return score(g, true) },
		Draw:         draw,
		Review:       review,
		References:   references(),

		Goal: "Paths that let people walk between every pair of gates without long detours, " +
			"while keeping as much lawn as possible.",
		Freedom: "put a tile on any cell that is not pond, in any arrangement; no shape is asked for",
		Rules: []evolve.Rule{
			{Name: "no tile on the pond", Kind: "hard", Fact: "Paving cannot be laid on water.", Value: "built into the genome", Basis: "fact"},
			{Name: "a tile at every gate", Kind: "hard", Fact: "A gate opens onto paving.", Value: "built into the genome", Basis: "fact"},
			{Name: "links", Kind: "reward", Fact: "People must be able to get from each gate to each other gate.",
				Value: fmt.Sprintf("%g points times the share of gate pairs linked", wLink), Basis: "weight chosen, not measured"},
			{Name: "direct", Kind: "reward", Fact: "A walk close to the straight line is a good walk.",
				Value: fmt.Sprintf("%g points times the mean of straight distance over walked distance", wDirect),
				Basis: "weight chosen; the cheap model counts steps in four directions"},
			{Name: "lawn", Kind: "reward", Fact: "Every tile not laid is lawn kept and money saved.",
				Value: fmt.Sprintf("%g points per cell left as lawn", wLawn), Basis: "weight chosen, not a real price"},
			{Name: "every gate linked", Kind: "check", Fact: "No gate may be cut off.", Value: "all ten pairs linked", Basis: "fact"},
			{Name: "one piece", Kind: "check", Fact: "A tile nobody can reach is wasted.", Value: "every tile reachable from a gate", Basis: "fact"},
			{Name: "no dead ends", Kind: "check", Fact: "A path that leads nowhere confuses people.",
				Value: "no tile with fewer than two tiled neighbours, gates apart", Basis: "preference of the park's owner"},
			{Name: "tiles", Kind: "measure", Fact: "How much paving the design uses.", Value: "count", Basis: "counted"},
			{Name: "longest detour", Kind: "measure", Fact: "The worst walk between two gates, as a multiple of the straight line.",
				Value: "ratio", Basis: "model"},
		},
		Assumptions: []string{"the paths meet at a hub in the middle", "the paths are straight", "the network is a tree with no loops"},

		// Refinement may never unlink a gate pair.
		Refine: evolve.RefineIn(runsOf, express, refineMutate, refineScore, "links"),
	})
}
