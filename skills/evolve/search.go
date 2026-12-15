package evolve

import (
	"bytes"
	"crypto/sha1"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// ------------------------------------------------------------ evaluation

// evaluator scores genomes on many goroutines. With a base it scores a
// refinement: under refineRules, against that input.
type evaluator struct {
	e       *prob
	sp      *space
	fine    bool
	base    *Result
	workers int
}

func (v *evaluator) one(g any) (res Result) {
	defer func() { // a crash is a broken member, not a broken run
		if r := recover(); r != nil {
			res = normalise(Result{Broken: true, Error: fmt.Sprint(r)})
		}
	}()
	res = v.e.eval(v.sp.toRough(g), v.fine)
	if v.base != nil && res.OK() {
		res = v.refineRules(g, res)
	}
	return res
}

// refineRules: refinement may not undo the rough search. Every check the
// input passed must still pass, and nothing kept may fall below the input.
// A member that breaks this ranks below every member that does not, graded
// by how much, so a start that breaks it is led back inside.
func (v *evaluator) refineRules(g any, res Result) Result {
	base := *v.base
	var lost []string
	for _, k := range sortedKeys(base.Checks) {
		if base.Checks[k] && !res.Checks[k] {
			lost = append(lost, k)
		}
	}
	now, was := allValues(res), allValues(base)
	var fell []string
	drop := 0.0
	for _, k := range v.e.refineKeep {
		if now[k] < was[k]-1e-9 {
			fell = append(fell, k)
			drop += was[k] - now[k]
		}
	}
	if len(lost)+len(fell) > 0 {
		res.Broken = true
		res.Score = -float64(len(lost)) - drop
		res.Broke = append(lost, fell...)
	} else if v.sp.score != nil {
		res.Rough, res.HasRough = res.Score, true
		res.Score = v.sp.score(g, res, base)
	}
	return res
}

func (v *evaluator) all(gs []any) []Result {
	out := make([]Result, len(gs))
	if v.workers <= 1 {
		for i, g := range gs {
			out[i] = v.one(g)
		}
		return out
	}
	next := make(chan int)
	var wg sync.WaitGroup
	for range min(v.workers, len(gs)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				out[i] = v.one(gs[i])
			}
		}()
	}
	for i := range gs {
		next <- i
	}
	close(next)
	wg.Wait()
	return out
}

// ------------------------------------------------------------ members

type member struct {
	ID      int
	G       []byte // the genome, encoded
	Op      string
	Parents []int
	Kind    string
	Born    int
	Res     Result
	g       any
}

func keyOf(b []byte) string {
	h := sha1.Sum(b)
	return hex.EncodeToString(h[:])
}

// better: members inside the hard rules first, then by score.
func better(a, b Result) bool {
	if a.OK() != b.OK() {
		return a.OK()
	}
	return a.Score > b.Score
}

func sortPop(pop []*member) {
	sort.SliceStable(pop, func(i, j int) bool { return better(pop[i].Res, pop[j].Res) })
}

func valid(r Result) bool {
	if !r.OK() {
		return false
	}
	for _, v := range r.Checks {
		if !v {
			return false
		}
	}
	return true
}

func failedChecks(r Result) []string {
	var out []string
	for _, k := range sortedKeys(r.Checks) {
		if !r.Checks[k] {
			out = append(out, k)
		}
	}
	return append(out, r.Broke...)
}

func allValues(r Result) map[string]float64 {
	out := map[string]float64{}
	for k, v := range r.Terms {
		out[k] = v
	}
	for k, v := range r.Measures {
		out[k] = v
	}
	return out
}

// ------------------------------------------------------------ state

type event struct {
	Gen        int
	Kind       string
	Rut        int
	BestBefore float64
	JudgeAt    int
	Gain       float64
	BestAfter  float64
	Judged     bool
	Improved   bool
}

type frame struct {
	Gen   int
	Score float64
	G     []byte
}

type traceRec struct {
	ID     int
	Gen    int
	T      float64
	Score  float64
	Terms  map[string]float64
	Checks map[string]bool
}

type lineRec struct {
	ID      int
	Op      string
	Parents []int
	Kind    string
	Born    int
	Score   float64
}

type gen0Line struct {
	Kind      string
	N, OK     int
	Valid     int
	HasScores bool
	Best      float64
	Median    float64
	Terms     map[string]float64
}

type state struct {
	Space     string
	Problem   string
	Seed      uint64
	RNG       []byte
	Gen       int
	Elapsed   float64
	Pop       []*member
	NextID    int
	Rut       int
	BestScore float64
	RutRef    float64
	HasGain   bool
	GainGen   int
	GainT     float64
	Events    []*event
	Film      []frame
	Credit    map[string]int
	Moves     map[string][2]int
	Trace     []traceRec
	Gone      map[string]int
	Lineage   map[int]lineRec
	Gen0      []gen0Line
}

func newState(seed uint64, spaceName string) *state {
	return &state{Space: spaceName, Seed: seed, BestScore: math.Inf(-1), RutRef: math.Inf(-1),
		Credit: map[string]int{}, Moves: map[string][2]int{}, Gone: map[string]int{},
		Lineage: map[int]lineRec{}}
}

func (st *state) newMember(sp *space, g any, op string, parents []int, kind string) *member {
	m := &member{ID: st.NextID, G: sp.enc(g), g: g, Op: op, Parents: parents, Kind: kind, Born: st.Gen}
	st.NextID++
	return m
}

func saveState(st *state, out string, l *Laws) {
	st.RNG = l.save()
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(st); err != nil {
		fail("cannot save the checkpoint: %v", err)
	}
	tmp := filepath.Join(out, "checkpoint.tmp")
	must(os.WriteFile(tmp, buf.Bytes(), 0o644))
	must(os.Rename(tmp, filepath.Join(out, "checkpoint.gob")))
	var ev, ln strings.Builder
	for _, e := range st.Events {
		rec := map[string]any{"gen": e.Gen, "kind": e.Kind, "rut": e.Rut, "best_before": jnum(e.BestBefore),
			"judge_at": e.JudgeAt, "gain": e.Gain, "best_after": nil, "improved": nil}
		if e.Judged {
			rec["best_after"], rec["improved"] = jnum(e.BestAfter), e.Improved
		}
		ev.WriteString(jsonLine(rec))
	}
	for _, id := range sortedKeys(st.Lineage) {
		r := st.Lineage[id]
		ln.WriteString(jsonLine(map[string]any{"id": r.ID, "op": r.Op, "parents": orEmpty(r.Parents),
			"kind": r.Kind, "born": r.Born, "score": jnum(r.Score)}))
	}
	must(os.WriteFile(filepath.Join(out, "events.jsonl"), []byte(ev.String()), 0o644))
	must(os.WriteFile(filepath.Join(out, "lineage.jsonl"), []byte(ln.String()), 0o644))
}

func loadState(path string, sp *space) *state {
	b, err := os.ReadFile(path)
	if err != nil {
		fail("%v", err)
	}
	var st state
	if err := gob.NewDecoder(bytes.NewReader(b)).Decode(&st); err != nil {
		fail("cannot read %s: %v", path, err)
	}
	if sp != nil {
		if st.Space != sp.name {
			fail("%s holds a %s search, not a %s one", path, st.Space, sp.name)
		}
		for _, m := range st.Pop {
			g, err := sp.dec(m.G)
			if err != nil {
				fail("%s: a genome no longer decodes (did the genome type change?): %v", path, err)
			}
			m.g = g
		}
	}
	return &st
}

// checkpoints are the checkpoint files under a folder, or the file itself.
func checkpoints(p string) []string {
	if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
		return []string{p}
	}
	var out []string
	filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == "checkpoint.gob" {
			out = append(out, path)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// ------------------------------------------------------------ the search

type opts struct {
	seed       uint64
	minutes    float64
	gens       int
	pop        int
	children   int
	cross      float64
	wild       float64
	rut        int
	gain       float64
	onStall    string
	noBreakers bool
	workers    int
	saveEvery  float64
	resume     bool
	fine       bool
	quiet      bool
}

type seed struct {
	name string
	g    any
}

// seedsFrom is the best few members of every checkpoint under the folders.
func seedsFrom(paths []string, top int, sp *space) []seed {
	var out []seed
	for _, p := range paths {
		files := checkpoints(p)
		if len(files) == 0 {
			fail("no checkpoint.gob under %s", p)
		}
		for _, f := range files {
			st := loadState(f, sp)
			for _, m := range st.Pop[:min(top, len(st.Pop))] {
				out = append(out, seed{filepath.Base(filepath.Dir(f)), m.g})
			}
		}
	}
	return out
}

type searcher struct {
	sp   *space
	o    opts
	st   *state
	laws *Laws
}

func (s *searcher) mutated(g any, l *Laws) (any, string) {
	l.Move = ""
	c := s.sp.mutate(g, l)
	if l.Move != "" {
		return c, "mutate:" + l.Move
	}
	return c, "mutate"
}

func (s *searcher) firstPopulation(seeds []seed) []*member {
	var pop []*member
	seen := map[string]bool{}
	add := func(m *member) {
		k := keyOf(m.G)
		if !seen[k] {
			seen[k] = true
			pop = append(pop, m)
		}
	}
	for _, sd := range seeds {
		add(s.st.newMember(s.sp, sd.g, "seed", nil, "seed:"+sd.name))
	}
	given := slices.Clone(pop)
	for tries := 0; len(pop) < s.o.pop && tries < s.o.pop*20; tries++ {
		if len(given) > 0 && tries%2 == 0 { // with seeds, half the rest are their mutants
			a := given[(tries/2)%len(given)]
			g, op := s.mutated(a.g, s.laws)
			add(s.st.newMember(s.sp, g, op, []int{a.ID}, a.Kind))
		} else {
			k := s.sp.starts[tries%len(s.sp.starts)]
			add(s.st.newMember(s.sp, k.make(s.laws), "start", nil, k.name))
		}
	}
	return pop
}

func (s *searcher) tournament(k int) *member {
	best := Pick(s.laws, s.st.Pop)
	for range k - 1 {
		if c := Pick(s.laws, s.st.Pop); better(c.Res, best.Res) {
			best = c
		}
	}
	return best
}

// breed makes n children: mostly mutated copies of good members, some
// crossed first, and a few wildcards that owe nothing to the population.
func (s *searcher) breed(n int) []*member {
	seen := map[string]bool{}
	for _, m := range s.st.Pop {
		seen[keyOf(m.G)] = true
	}
	var children []*member
	for tries := 0; len(children) < n && tries < n*10; tries++ {
		var child *member
		if s.laws.Chance(s.o.wild) {
			k := Pick(s.laws, s.sp.starts)
			child = s.st.newMember(s.sp, k.make(s.laws), "wildcard", nil, k.name)
		} else {
			a := s.tournament(3)
			if s.sp.cross != nil && s.laws.Chance(s.o.cross) {
				b := s.tournament(3)
				g, _ := s.mutated(s.sp.cross(a.g, b.g, s.laws), s.laws)
				child = s.st.newMember(s.sp, g, "cross", []int{a.ID, b.ID}, a.Kind)
			} else {
				g, op := s.mutated(a.g, s.laws)
				child = s.st.newMember(s.sp, g, op, []int{a.ID}, a.Kind)
			}
		}
		if k := keyOf(child.G); !seen[k] {
			seen[k] = true
			children = append(children, child)
		}
	}
	return children
}

// sprinkle is a stall breaker: the best quarter stays clean; the rest is
// replaced by hot mutants of the keepers and by fresh starts, half and half.
func (s *searcher) sprinkle() (keep, fresh []*member) {
	pop := slices.Clone(s.st.Pop)
	sortPop(pop)
	keep = pop[:max(2, len(pop)/4)]
	hot := NewLaws(s.laws.rng.Uint64(), 1)
	for len(keep)+len(fresh) < len(pop) {
		if len(fresh)%2 == 0 {
			a := Pick(s.laws, keep)
			g := a.g
			for range 3 {
				g = s.sp.mutate(g, hot)
			}
			fresh = append(fresh, s.st.newMember(s.sp, g, "sprinkle", []int{a.ID}, a.Kind))
		} else {
			k := Pick(s.laws, s.sp.starts)
			fresh = append(fresh, s.st.newMember(s.sp, k.make(s.laws), "sprinkle", nil, k.name))
		}
	}
	return keep, fresh
}

// restart is the last breaker, the stall rule: the population has
// converged and the softer breakers did not help. Keep the single best,
// start the rest over.
func (s *searcher) restart() (keep, fresh []*member) {
	best := s.st.Pop[0]
	for _, m := range s.st.Pop {
		if better(m.Res, best.Res) {
			best = m
		}
	}
	for 1+len(fresh) < len(s.st.Pop) {
		k := s.sp.starts[len(fresh)%len(s.sp.starts)]
		fresh = append(fresh, s.st.newMember(s.sp, k.make(s.laws), "restart", nil, k.name))
	}
	return []*member{best}, fresh
}

func (s *searcher) noteEvent(kind string) {
	s.st.Events = append(s.st.Events, &event{Gen: s.st.Gen, Kind: kind, Rut: s.st.Rut,
		BestBefore: s.st.BestScore, JudgeAt: s.st.Gen + s.o.rut, Gain: s.o.gain})
}

// judgeEvents: every breaker is judged by whether the best gained within
// one rut length. "Followed by a gain" is not proof the breaker caused it;
// --no-breakers on the same seed is the control run that would show that.
func (st *state) judgeEvents(final bool) {
	for _, e := range st.Events {
		if !e.Judged && (final || st.Gen >= e.JudgeAt) {
			e.Judged = true
			e.BestAfter = st.BestScore
			e.Improved = st.BestScore > e.BestBefore+e.Gain
		}
	}
}

func (st *state) record(m *member) {
	st.Lineage[m.ID] = lineRec{ID: m.ID, Op: m.Op, Parents: m.Parents, Kind: m.Kind, Born: m.Born, Score: m.Res.Score}
}

// gen0Report puts the start kinds side by side. A kind that never scores is
// more often a bug in how that start is built than a bad idea.
func (st *state) gen0Report(log func(string)) {
	by := map[string][]*member{}
	for _, m := range st.Pop {
		by[m.Kind] = append(by[m.Kind], m)
	}
	for _, kind := range sortedKeys(by) {
		ms := by[kind]
		var scores []float64
		line := gen0Line{Kind: kind, N: len(ms), Terms: map[string]float64{}}
		for _, m := range ms {
			if m.Res.OK() {
				scores = append(scores, m.Res.Score)
			}
			if valid(m.Res) {
				line.Valid++
			}
		}
		sort.Float64s(scores)
		line.OK = len(scores)
		best, median := "none", "none"
		if len(scores) > 0 {
			line.HasScores = true
			line.Best, line.Median = scores[len(scores)-1], scores[len(scores)/2]
			best, median = num(line.Best), num(line.Median)
		}
		for k := range ms[0].Res.Terms {
			total := 0.0
			for _, m := range ms {
				total += m.Res.Terms[k]
			}
			line.Terms[k] = total / float64(len(ms))
		}
		st.Gen0 = append(st.Gen0, line)
		log(fmt.Sprintf("gen0 kind %s: n %d inside hard rules %d valid %d best %s median %s",
			kind, line.N, line.OK, line.Valid, best, median))
	}
	var errs []string
	for _, m := range st.Pop {
		if m.Res.Error != "" {
			errs = append(errs, m.Res.Error)
		}
	}
	if len(errs) > 0 {
		log(fmt.Sprintf("gen0 WARNING: evaluate raised on %d members, first: %s", len(errs), errs[0]))
	}
}

// search is the loop. It returns the final state; everything is also on
// disk in out.
func search(e *prob, sp *space, o opts, out string, ev *evaluator, seeds []seed, refining bool) *state {
	must(os.MkdirAll(out, 0o755))
	ckpt := filepath.Join(out, "checkpoint.gob")
	_, err := os.Stat(ckpt)
	exists := err == nil
	s := &searcher{sp: sp, o: o}
	var logf *os.File
	if o.resume && exists {
		s.st = loadState(ckpt, sp)
		if s.st.Problem != problemHash() {
			fmt.Println("WARNING: the problem program changed since this run began. Its earlier scores were " +
				"made under other rules; start a new run to compare like with like.")
		}
		s.laws = NewLaws(s.st.Seed, 0)
		must(s.laws.load(s.st.RNG))
		logf, err = os.OpenFile(filepath.Join(out, "log.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	} else {
		if exists {
			fail("%s already holds a run. Use --resume or another -o.", out)
		}
		s.st = newState(o.seed, sp.name)
		s.st.Problem = problemHash()
		s.laws = NewLaws(o.seed, 0)
		logf, err = os.Create(filepath.Join(out, "log.txt"))
	}
	must(err)
	defer logf.Close()
	st := s.st
	log := func(line string) {
		fmt.Fprintln(logf, line)
		if !o.quiet {
			fmt.Println(line)
		}
	}

	t0 := time.Now().Add(-time.Duration(st.Elapsed * float64(time.Second)))
	since := func() float64 { return time.Since(t0).Seconds() }
	lastSave := time.Now()
	score := func(ms []*member) {
		gs := make([]any, len(ms))
		for i, m := range ms {
			gs[i] = m.g
		}
		for i, r := range ev.all(gs) {
			ms[i].Res = r
		}
	}

	if len(st.Pop) == 0 {
		pop := s.firstPopulation(seeds)
		score(pop)
		sortPop(pop)
		st.Pop = pop
		st.gen0Report(log)
		for _, m := range st.Pop {
			st.record(m)
		}
	}

loop:
	for {
		pop := st.Pop
		best := pop[0]
		if best.Res.Score > st.BestScore+1e-12 {
			st.BestScore = best.Res.Score
			st.Credit[best.Op]++
			st.Film = append(st.Film, frame{st.Gen, best.Res.Score, best.G})
			if len(st.Film) > 400 {
				st.Film = spread(st.Film, 200)
			}
		}
		alive := map[string]bool{}
		for _, m := range pop {
			alive[m.Kind] = true
		}
		for _, line := range st.Gen0 { // census: when did each kind of start die out?
			if _, gone := st.Gone[line.Kind]; !alive[line.Kind] && !gone {
				st.Gone[line.Kind] = st.Gen
			}
		}
		if len(st.Trace) == 0 || st.Trace[len(st.Trace)-1].ID != best.ID {
			st.Trace = append(st.Trace, traceRec{best.ID, st.Gen, since(), best.Res.Score, best.Res.Terms, best.Res.Checks})
			if len(st.Trace) > 2000 {
				st.Trace = spread(st.Trace, 1000)
			}
		}
		// A gain is --gain over the best at the last gain, so a slow creep
		// of tiny steps still counts once it adds up.
		if st.BestScore > st.RutRef+o.gain {
			st.RutRef = st.BestScore
			st.Rut = 0
			st.HasGain, st.GainGen, st.GainT = true, st.Gen, since()
		} else {
			st.Rut++
		}
		st.judgeEvents(false)
		// Position in the stall ladder, which repeats every --rut
		// generations of an unbroken rut: calm for a third, then heat
		// rises to 1.
		r := o.rut
		at := 0
		if st.Rut > 0 {
			at = st.Rut % r
		}
		s.laws.Heat = 0
		if !o.noBreakers {
			s.laws.Heat = min(1, max(0, (float64(at)-float64(r)/3)/(float64(r)*2/3)))
			if st.Rut > 0 && at == 0 {
				s.laws.Heat = 1
			}
		}
		st.Elapsed = since()

		var scores []float64
		nValid := 0
		for _, m := range pop {
			if m.Res.OK() {
				scores = append(scores, m.Res.Score)
			}
			if valid(m.Res) {
				nValid++
			}
		}
		sort.Float64s(scores)
		med := "none"
		if len(scores) > 0 {
			med = num(scores[len(scores)/2])
		}
		line := fmt.Sprintf("gen %d t %.0fs best %s median %s valid %d/%d rut %d heat %.2f by %s | %s",
			st.Gen, st.Elapsed, num(best.Res.Score), med, nValid, len(pop), st.Rut, s.laws.Heat, best.Op, termsText(best.Res))
		if f := failedChecks(best.Res); len(f) > 0 {
			line += " | fails " + strings.Join(f, ",")
		}
		log(line)

		if time.Since(lastSave).Seconds() > o.saveEvery {
			saveState(st, out, s.laws)
			lastSave = time.Now()
		}
		if o.minutes > 0 && st.Elapsed >= o.minutes*60 {
			break
		}
		if o.gens >= 0 && st.Gen >= o.gens {
			break
		}

		// Stall breakers, mildest first: long jumps from a third of the way
		// in (heat, above), one sprinkle at two thirds, the stall rule at
		// the end.
		keep, fresh := pop, []*member(nil)
		if !refining && st.Rut > 0 && !o.noBreakers {
			switch {
			case at == int(math.Ceil(float64(r)/3)):
				s.noteEvent("long_jumps")
				log(fmt.Sprintf("stall: %d generations without a gain, long jumps now likelier", st.Rut))
			case at == int(math.Ceil(2*float64(r)/3)):
				s.noteEvent("sprinkle")
				log(fmt.Sprintf("stall: %d generations without a gain, sprinkling noise; the best quarter is kept clean", st.Rut))
				keep, fresh = s.sprinkle()
			case at == 0 && o.onStall == "stop":
				log(fmt.Sprintf("stall: %d generations without a gain, stopping (stall rule)", st.Rut))
				break loop
			case at == 0 && o.onStall == "restart":
				s.noteEvent("restart")
				log(fmt.Sprintf("stall: %d generations without a gain, restart around the best", st.Rut))
				keep, fresh = s.restart()
			}
		}

		st.Gen++
		if fresh == nil {
			n := o.children
			if n <= 0 {
				n = len(pop)
			}
			fresh = s.breed(n)
		}
		for _, m := range fresh {
			m.Born = st.Gen
		}
		score(fresh)
		for _, m := range fresh {
			if len(m.Parents) > 0 { // how often does each kind of move beat its parent?
				t := st.Moves[m.Op]
				t[0]++
				if m.Res.Score > st.Lineage[m.Parents[0]].Score {
					t[1]++
				}
				st.Moves[m.Op] = t
			}
		}
		size := len(pop)
		next := append(slices.Clone(keep), fresh...)
		sortPop(next)
		st.Pop = next[:min(size, len(next))]
		for _, m := range st.Pop {
			if _, ok := st.Lineage[m.ID]; !ok {
				st.record(m)
			}
		}
	}
	st.judgeEvents(true)
	st.Elapsed = since()
	saveState(st, out, s.laws)
	return st
}

// spread keeps at most n items, evenly spaced, always the first and last.
func spread[T any](seq []T, n int) []T {
	if len(seq) <= n {
		return slices.Clone(seq)
	}
	out := make([]T, n)
	for i := range n {
		out[i] = seq[int(math.Round(float64(i)*float64(len(seq)-1)/float64(n-1)))]
	}
	return out
}

// problemHash identifies the problem program, so a resumed run can say
// when the rules changed under it.
func problemHash() string {
	if exe, err := os.Executable(); err == nil {
		if b, err := os.ReadFile(exe); err == nil {
			return keyOf(b)
		}
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		return bi.Main.Sum
	}
	return ""
}
