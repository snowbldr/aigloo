package evolve

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

const usage = `A small driver for evolutionary search. The problem is the Go program
that calls evolve.Run; run it with the command and its flags:

  go run . <command> [flags]

Commands
  probe   [-o DIR]               check the problem before any run: starts,
                                 mutation, repeatable scores, speed, how results show
  run     -o DIR                 one search. --minutes 1 (or --gens N), --resume,
                                 --seed-from DIR... to start from other runs' best
  sprints -o DIR                 --n 10 short runs with different seeds; their
                                 winners seed a long run through --seed-from
  refs    -o DIR                 rescore the reference designs and compare with
                                 the last time; run before and after a rule change
  rescore DIR...                 rescore the best of each run, and the references,
                                 with EvaluateFine; shows where the cheap score lies
  refine  RUN -o DIR2            the second pass: clean a run's best. Nothing the
                                 input passed may fail, nothing kept may fall
                                 below the input. --fine cleans under EvaluateFine.
                                 'run --refine MINUTES' does both passes in one go
  rules   -o DIR                 write the rules sheet (goal, every rule and check,
                                 the fact behind each) and mark what changed since
                                 the last one. Show it before the first run and
                                 after every change
  show    RUN                    summary of a run: best, terms, checklist, stall
                                 breakers and whether each one helped, lineage

Search flags (run, sprints, refine)
  --seed N          1         --minutes M   wall-clock budget (default 1)
  --gens N          stop after N generations (repeatable to the bit, unlike --minutes)
  --pop N           64        --children N  per generation, default --pop
  --cross P         0.3 share of children crossed
  --wild P          0.05 share of children that are fresh starts
  --rut N           30 length of the stall ladder in generations without a gain:
                    long jumps from a third, a sprinkle at two thirds, the stall
                    rule at the end, then it repeats
  --gain X          0 how much the best must rise over its value at the last gain
  --on-stall S      repeat, stop or restart (around the best)
  --no-breakers     control run: no stall breakers
  --workers N       goroutines scoring at once, default the number of cores
  --save-every S    30 seconds between checkpoints
  --resume          continue the run in -o
  --fine            score with EvaluateFine
  run: --seed-from DIR... --seed-top 3 --refine MINUTES
  sprints: --n 10    refs, rules: --note TEXT    rescore: --top 1
`

type cmdArgs struct {
	opts
	cmd      string
	pos      []string
	out      string
	note     string
	seedFrom []string
	seedTop  int
	refine   float64
	n        int
	top      int
}

var boolFlags = map[string]bool{"no-breakers": true, "resume": true, "fine": true, "help": true, "h": true}

func parseArgs(argv []string) cmdArgs {
	if len(argv) == 0 || argv[0] == "-h" || argv[0] == "--help" || argv[0] == "help" {
		fmt.Print(usage)
		os.Exit(0)
	}
	a := cmdArgs{cmd: argv[0], seedTop: 3, n: 10, top: 1}
	a.seed, a.gens, a.pop, a.cross, a.wild, a.rut = 1, -1, 64, 0.3, 0.05, 30
	a.onStall, a.workers, a.saveEvery = "repeat", runtime.NumCPU(), 30
	set := map[string]bool{}
	rest := argv[1:]
	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			a.pos = append(a.pos, arg)
			continue
		}
		name, val, hasVal := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		set[name] = true
		if boolFlags[name] {
			switch name {
			case "no-breakers":
				a.noBreakers = true
			case "resume":
				a.resume = true
			case "fine":
				a.fine = true
			default:
				fmt.Print(usage)
				os.Exit(0)
			}
			continue
		}
		if name == "seed-from" { // takes every value up to the next flag
			for i+1 < len(rest) && !strings.HasPrefix(rest[i+1], "-") {
				i++
				a.seedFrom = append(a.seedFrom, rest[i])
			}
			if hasVal {
				a.seedFrom = append(a.seedFrom, val)
			}
			continue
		}
		if !hasVal {
			if i+1 >= len(rest) {
				fail("--%s needs a value", name)
			}
			i++
			val = rest[i]
		}
		f := func() float64 {
			x, err := strconv.ParseFloat(val, 64)
			if err != nil {
				fail("--%s: %q is not a number", name, val)
			}
			return x
		}
		n := func() int {
			x, err := strconv.Atoi(val)
			if err != nil {
				fail("--%s: %q is not a whole number", name, val)
			}
			return x
		}
		switch name {
		case "o", "out":
			a.out = val
		case "note":
			a.note = val
		case "seed":
			a.seed = uint64(n())
		case "minutes":
			a.minutes = f()
		case "gens":
			a.gens = n()
		case "pop":
			a.pop = n()
		case "children":
			a.children = n()
		case "cross":
			a.cross = f()
		case "wild":
			a.wild = f()
		case "rut":
			a.rut = n()
		case "gain":
			a.gain = f()
		case "on-stall":
			if !slices.Contains([]string{"repeat", "stop", "restart"}, val) {
				fail("--on-stall is repeat, stop or restart")
			}
			a.onStall = val
		case "workers":
			a.workers = n()
		case "save-every":
			a.saveEvery = f()
		case "seed-top":
			a.seedTop = n()
		case "refine":
			a.refine = f()
		case "n":
			a.n = n()
		case "top":
			a.top = n()
		default:
			fail("unknown flag --%s (see --help)", name)
		}
	}
	if slices.Contains([]string{"run", "sprints", "refine"}, a.cmd) && !set["minutes"] && !set["gens"] {
		a.minutes = 1
	}
	needOut := map[string]bool{"run": true, "sprints": true, "refs": true, "refine": true, "rules": true}
	if needOut[a.cmd] && a.out == "" {
		fail("%s needs -o DIR", a.cmd)
	}
	return a
}

// Run is the whole command line for a problem: call it from main.
func Run[G any](p Problem[G]) {
	a := parseArgs(os.Args[1:])
	e := erase(p)
	cmds := map[string]func(*prob, cmdArgs) int{
		"probe": cmdProbe, "run": cmdRun, "sprints": cmdSprints, "refs": cmdRefs,
		"rescore": cmdRescore, "refine": cmdRefine, "rules": cmdRules, "show": cmdShow,
	}
	c, ok := cmds[a.cmd]
	if !ok {
		fail("unknown command %q (see --help)", a.cmd)
	}
	os.Exit(c(e, a))
}

func (e *prob) eval1(g any, fine bool) Result {
	return (&evaluator{e: e, sp: e.rough, fine: fine, workers: 1}).one(g)
}

// ------------------------------------------------------------ commands

func cmdProbe(e *prob, a cmdArgs) int {
	laws := NewLaws(a.seed, 0)
	var problems []string
	fmt.Println("defines: " + strings.Join(e.defined, ", "))
	sp := e.rough
	for _, s := range sp.starts {
		gs := make([]any, 20)
		for i := range gs {
			gs[i] = s.make(laws)
		}
		if _, err := sp.dec(sp.enc(gs[0])); err != nil {
			problems = append(problems, fmt.Sprintf("start '%s': the genome does not decode from its own encoding: %v", s.name, err))
		}
		t := time.Now()
		rs := make([]Result, len(gs))
		for i, g := range gs {
			rs[i] = e.eval1(g, false)
		}
		dt := time.Since(t).Seconds() / float64(len(gs))
		keys := map[string]bool{}
		for _, g := range gs {
			keys[keyOf(sp.enc(g))] = true
		}
		if len(keys) < 15 {
			problems = append(problems, fmt.Sprintf("start '%s' makes the same genome again and again", s.name))
		}
		for _, r := range rs {
			if r.Error != "" {
				problems = append(problems, fmt.Sprintf("start '%s': evaluate panicked: %s", s.name, r.Error))
				break
			}
		}
		if !reflect.DeepEqual(e.eval1(gs[0], false), rs[0]) {
			problems = append(problems, fmt.Sprintf("start '%s': evaluate gave two answers for one genome", s.name))
		}
		var oks []Result
		scores := map[float64]bool{}
		lo, hi := math.Inf(1), math.Inf(-1)
		nValid := 0
		for _, r := range rs {
			if r.OK() {
				oks = append(oks, r)
				scores[r.Score] = true
				lo, hi = min(lo, r.Score), max(hi, r.Score)
			}
			if valid(r) {
				nValid++
			}
		}
		if len(scores) <= 1 {
			problems = append(problems, fmt.Sprintf("start '%s': every start scores the same, so the search has no slope to climb from here", s.name))
		}
		if len(oks) > 0 {
			for _, k := range sortedKeys(oks[0].Terms) {
				vals := map[float64]bool{}
				finite := true
				for _, r := range oks {
					v := r.Terms[k]
					finite = finite && !math.IsInf(v, 0) && !math.IsNaN(v)
					vals[v] = true
				}
				if !finite {
					problems = append(problems, fmt.Sprintf("start '%s': term '%s' is not a finite number on some starts", s.name, k))
				} else if len(vals) == 1 && len(oks) > 1 {
					fmt.Printf("  note: term '%s' is %s on every '%s' start. If it never varies, it steers nothing: "+
						"a cap, a threshold or a worst-case-only measure.\n", k, num(oks[0].Terms[k]), s.name)
				}
			}
		}
		before := make([]string, len(gs))
		for i, g := range gs {
			before[i] = keyOf(sp.enc(g))
		}
		same, inPlace := 0, false
		for i, g := range gs {
			kid := sp.mutate(g, laws)
			if keyOf(sp.enc(g)) != before[i] {
				inPlace = true
			}
			if keyOf(sp.enc(kid)) == before[i] {
				same++
			}
		}
		if inPlace {
			problems = append(problems, "Mutate changed its input in place; it must return a changed copy")
		}
		if same > 10 {
			problems = append(problems, fmt.Sprintf("Mutate returned an unchanged genome %d times in 20", same))
		}
		if len(oks) == 0 {
			lo, hi = math.NaN(), math.NaN()
		}
		fmt.Printf("start '%s': 20 made, %d inside hard rules, %d valid, scores %s to %s, %.3f ms per evaluate\n",
			s.name, len(oks), nValid, num(lo), num(hi), dt*1000)
		fmt.Printf("  about %d evaluations per minute on %d cores\n", int(60/max(dt, 1e-9)*float64(runtime.NumCPU())), runtime.NumCPU())
		if sp.cross != nil {
			sp.cross(gs[0], gs[1], laws)
		}
	}
	first := sp.starts[0].make(laws)
	if sp.draw != nil {
		out := a.out
		if out == "" {
			out = "."
		}
		must(os.MkdirAll(out, 0o755))
		savePNG(sp.draw(first), filepath.Join(out, "probe_start.png"))
		fmt.Printf("picture of one start: %s (look at it)\n", filepath.Join(out, "probe_start.png"))
	} else if e.review != nil {
		fmt.Println("no Draw: results are shown through their numbers and Review lines")
	} else {
		problems = append(problems, "no Draw and no Review: the user has nothing to judge a result by beyond the score")
	}
	problems = append(problems, rulesProblems(e, e.eval1(first, false))...)
	if len(e.refs) == 0 {
		fmt.Println("note: no References. With none, a rule change cannot be checked against known designs.")
	}
	for _, p := range problems {
		fmt.Println("PROBLEM: " + p)
	}
	if len(problems) == 0 {
		fmt.Println("probe: ok")
		return 0
	}
	fmt.Printf("probe: %d problems\n", len(problems))
	return 1
}

func (e *prob) roughEvaluator(a cmdArgs) *evaluator {
	return &evaluator{e: e, sp: e.rough, fine: a.fine, workers: a.workers}
}

func cmdRun(e *prob, a cmdArgs) int {
	var seeds []seed
	if len(a.seedFrom) > 0 {
		seeds = seedsFrom(a.seedFrom, a.seedTop, e.rough)
	}
	st := search(e, e.rough, a.opts, a.out, e.roughEvaluator(a), seeds, false)
	fmt.Println()
	fmt.Println(summary(st, e, e.rough, a.out, "run", false))
	if a.refine > 0 {
		fmt.Printf("\nsecond pass: refining the best for %g minutes\n", a.refine)
		a.minutes, a.gens = a.refine, -1
		refinePass(e, a, st.Pop[0].g, filepath.Join(a.out, "refined"))
	}
	return 0
}

func cmdSprints(e *prob, a cmdArgs) int {
	type row struct {
		i  int
		st *state
	}
	var rows []row
	for i := range a.n {
		o := a.opts
		o.seed = a.seed + uint64(i)
		o.quiet = true
		dir := filepath.Join(a.out, fmt.Sprintf("s%02d", i))
		st := search(e, e.rough, o, dir, e.roughEvaluator(a), nil, false)
		summary(st, e, e.rough, dir, "sprint", false)
		b := st.Pop[0].Res
		fmt.Printf("sprint %02d seed %d: best %s %s gens %d | %s\n", i, o.seed, num(b.Score), validText(b), st.Gen, termsText(b))
		rows = append(rows, row{i, st})
	}
	sort.SliceStable(rows, func(x, y int) bool { return rows[x].st.Pop[0].Res.Score > rows[y].st.Pop[0].Res.Score })
	var items []caption
	ok := 0
	for _, r := range rows {
		b := r.st.Pop[0]
		v := "not valid"
		if valid(b.Res) {
			v = "valid"
			ok++
		}
		items = append(items, caption{fmt.Sprintf("s%02d score %s\n%s", r.i, num(b.Res.Score), v), b.g})
	}
	pic := sheet(e.rough, items, filepath.Join(a.out, "sprints.png"))
	head := fmt.Sprintf("%d sprints from different seeds; %d winners pass every check.", a.n, ok)
	if pic {
		head += " Picture of every winner: sprints.png. Open it before showing it."
	}
	packet := []string{"# Review packet: sprints, " + filepath.Base(a.out), "",
		"For the user. All figures are model numbers, not measurements.", "", head, ""}
	for _, r := range rows {
		b := r.st.Pop[0].Res
		v := "valid"
		if !valid(b) {
			v = "fails " + strings.Join(failedChecks(b), ", ")
		}
		packet = append(packet, fmt.Sprintf("- s%02d: score %s, %s; %s. Its own packet: s%02d/review.md", r.i, num(b.Score), v, termsText(b), r.i))
	}
	packet = append(packet, "", "## Questions for the user", "",
		"1. Did the winners find the same arrangement or different ones? Which would you keep?",
		"2. Does any winner show something nobody asked for?",
		"3. Go for a long run from these, or change a rule first?", "")
	writeText(filepath.Join(a.out, "review.md"), strings.Join(packet, "\n"))
	fmt.Printf("\n%d sprints: best %s, worst %s. If the winners agree the answer is robust; if they differ the problem has several.\n",
		a.n, num(rows[0].st.Pop[0].Res.Score), num(rows[len(rows)-1].st.Pop[0].Res.Score))
	if pic {
		fmt.Println("picture of every winner: " + filepath.Join(a.out, "sprints.png"))
	}
	fmt.Println("review packet: " + filepath.Join(a.out, "review.md"))
	fmt.Printf("next: run --seed-from %s --minutes N -o LONG\n", a.out)
	return 0
}

// refRecord is what refs.jsonl keeps of one reference.
type refRecord struct {
	Score  *float64           `json:"score"`
	OK     bool               `json:"ok"`
	Terms  map[string]float64 `json:"terms"`
	Checks map[string]bool    `json:"checks"`
}

func cmdRefs(e *prob, a cmdArgs) int {
	if len(e.refs) == 0 {
		fail("the problem defines no References")
	}
	must(os.MkdirAll(a.out, 0o755))
	now := map[string]Result{}
	var order []string
	for _, r := range e.refs {
		now[r.name] = e.eval1(r.g, false)
		order = append(order, r.name)
	}
	sort.SliceStable(order, func(i, j int) bool { return better(now[order[i]], now[order[j]]) })
	hist := filepath.Join(a.out, "refs.jsonl")
	var prev map[string]refRecord
	if b, err := os.ReadFile(hist); err == nil {
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		var last struct{ Refs map[string]refRecord }
		must(json.Unmarshal([]byte(lines[len(lines)-1]), &last))
		prev = last.Refs
	}
	score := func(r refRecord) float64 {
		if r.Score == nil {
			return math.Inf(-1)
		}
		return *r.Score
	}
	for _, n := range order {
		r := now[n]
		was := ""
		if p, ok := prev[n]; ok {
			var flips []string
			for _, k := range sortedKeys(r.Checks) {
				if p.Checks[k] != r.Checks[k] {
					flips = append(flips, k)
				}
			}
			was = fmt.Sprintf(" (was %s, change %s", num(score(p)), signed(r.Score-score(p)))
			if len(flips) > 0 {
				was += ", checklist changed: " + strings.Join(flips, ",")
			}
			was += ")"
		}
		fmt.Printf("%s: score %s%s %s | %s\n", n, num(r.Score), was, validText(r), termsText(r))
	}
	if prev != nil {
		var old, nw []string
		for n := range prev {
			if _, ok := now[n]; ok {
				old = append(old, n)
			}
		}
		sort.Strings(old)
		sort.SliceStable(old, func(i, j int) bool {
			pi, pj := prev[old[i]], prev[old[j]]
			if pi.OK != pj.OK {
				return pi.OK
			}
			return score(pi) > score(pj)
		})
		for _, n := range order {
			if _, ok := prev[n]; ok {
				nw = append(nw, n)
			}
		}
		if slices.Equal(old, nw) {
			fmt.Println("ranking unchanged")
		} else {
			fmt.Printf("RANKING CHANGED: was %s, now %s\n", strings.Join(old, " > "), strings.Join(nw, " > "))
		}
	}
	recs := map[string]refRecord{}
	for n, r := range now {
		rec := refRecord{OK: r.OK(), Terms: r.Terms, Checks: r.Checks}
		if r.OK() {
			s := r.Score
			rec.Score = &s
		}
		recs[n] = rec
	}
	f, err := os.OpenFile(hist, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	must(err)
	fmt.Fprint(f, jsonLine(map[string]any{"time": time.Now().Format("2006-01-02 15:04:05"), "note": a.note, "refs": recs}))
	f.Close()
	var items []caption
	byName := map[string]any{}
	for _, r := range e.refs {
		byName[r.name] = r.g
	}
	for _, n := range order {
		items = append(items, caption{fmt.Sprintf("%s\nscore %s", n, num(now[n].Score)), byName[n]})
	}
	if sheet(e.rough, items, filepath.Join(a.out, "refs.png")) {
		fmt.Println("picture: " + filepath.Join(a.out, "refs.png"))
	}
	return 0
}

// cmdRescore scores the best of every run given, and the references,
// under both models.
func cmdRescore(e *prob, a cmdArgs) int {
	if e.fine == nil {
		fail("the problem defines no EvaluateFine")
	}
	if len(a.pos) == 0 {
		fail("rescore needs one or more run folders")
	}
	var items []namedGenome
	seen := map[string]bool{}
	for _, p := range a.pos {
		files := checkpoints(p)
		if len(files) == 0 {
			fail("no checkpoint.gob under %s", p)
		}
		for _, f := range files {
			st := loadState(f, e.rough)
			for i, m := range st.Pop[:min(a.top, len(st.Pop))] {
				if k := keyOf(m.G); !seen[k] {
					seen[k] = true
					name := filepath.Base(filepath.Dir(f))
					if a.top != 1 {
						name += fmt.Sprintf(" #%d", i+1)
					}
					items = append(items, namedGenome{name, m.g})
				}
			}
		}
	}
	for _, r := range e.refs {
		items = append(items, namedGenome{"ref " + r.name, r.g})
	}
	cheap := make([]Result, len(items))
	fine := make([]Result, len(items))
	for i, it := range items {
		cheap[i], fine[i] = e.eval1(it.g, false), e.eval1(it.g, true)
	}
	order := func(rs []Result) []int {
		idx := make([]int, len(rs))
		for i := range idx {
			idx[i] = i
		}
		sort.SliceStable(idx, func(x, y int) bool { return better(rs[idx[x]], rs[idx[y]]) })
		return idx
	}
	cPlace, fPlace := map[int]int{}, map[int]int{}
	for n, i := range order(cheap) {
		cPlace[i] = n
	}
	for n, i := range order(fine) {
		fPlace[i] = n
	}
	moved := 0
	for _, i := range order(cheap) {
		var flips []string
		for _, k := range sortedKeys(fine[i].Checks) {
			if cheap[i].Checks[k] != fine[i].Checks[k] {
				flips = append(flips, k)
			}
		}
		if cPlace[i] != fPlace[i] {
			moved++
		}
		line := fmt.Sprintf("%s: cheap #%d score %s -> fine #%d score %s (%s)", items[i].name, cPlace[i]+1, num(cheap[i].Score),
			fPlace[i]+1, num(fine[i].Score), signed(fine[i].Score-cheap[i].Score))
		if len(flips) > 0 {
			line += " CHECKLIST CHANGED: " + strings.Join(flips, ",")
		}
		fmt.Println(line)
	}
	fmt.Printf("%d of %d changed place under the finer evaluation. A searched design that falls further than the references do was leaning on the cheap model.\n", moved, len(items))
	return 0
}

// refinePass is the second pass: start from one rough result and clean it,
// scored against that input under refineRules.
func refinePass(e *prob, a cmdArgs, genome any, out string) *state {
	if e.refine == nil {
		fail("the problem defines no Refine")
	}
	base := e.eval1(genome, a.fine)
	sp := e.refine(genome)
	o := a.opts
	o.wild, o.resume = 0, false
	if e.refineIn {
		o.cross = 0 // crossover belongs to the rough description
	}
	first := sp.starts[0].make(nil)
	ev := &evaluator{e: e, sp: sp, fine: a.fine, base: &base, workers: a.workers}
	st := search(e, sp, o, out, ev, []seed{{"input", first}}, true)
	best := st.Pop[0]
	res := best.Res
	fmt.Println()
	fmt.Println(summary(st, e, sp, out, "refinement pass", true))
	if len(st.Gen0) > 0 && st.Gen0[0].OK == 0 {
		fmt.Println("note: the input, once turned into the refinement description, already broke a " +
			"floor or lost a check; the pass had to climb back before it could improve")
	}
	fmt.Println("against the input (a loss here is the price of tidiness; say it to the user):")
	if res.HasRough {
		fmt.Printf("  the rough search's score: %s -> %s (%s). The pass's own score, %s, adds "+
			"its tidiness reward and loss charges and is not comparable with a rough score.\n",
			num(base.Score), num(res.Rough), signed(res.Rough-base.Score), num(res.Score))
	}
	now, was := allValues(res), allValues(base)
	keys := map[string]bool{}
	for k := range now {
		keys[k] = true
	}
	for k := range was {
		keys[k] = true
	}
	for _, k := range sortedKeys(keys) {
		line := fmt.Sprintf("  %s: %s -> %s (%s)", k, num(was[k]), num(now[k]), signed(now[k]-was[k]))
		if slices.Contains(e.refineKeep, k) {
			line += " kept"
		}
		fmt.Println(line)
	}
	pf := map[bool]string{true: "pass", false: "FAIL"}
	for _, k := range sortedKeys(base.Checks) {
		if res.Checks[k] != base.Checks[k] {
			fmt.Printf("  check '%s': %s -> %s\n", k, pf[base.Checks[k]], pf[res.Checks[k]])
		}
	}
	refined := sp.toRough(best.g)
	writeText(filepath.Join(out, "refined_genome.json"), string(e.rough.enc(refined))+"\n")
	if sheet(e.rough, []caption{{"input", genome}, {"refined", refined}}, filepath.Join(out, "before_after.png")) {
		fmt.Println("picture: " + filepath.Join(out, "before_after.png"))
	}
	return st
}

func cmdRefine(e *prob, a cmdArgs) int {
	if len(a.pos) != 1 {
		fail("refine needs one run folder")
	}
	st := loadState(filepath.Join(a.pos[0], "checkpoint.gob"), e.rough)
	refinePass(e, a, st.Pop[0].g, a.out)
	return 0
}

func cmdRules(e *prob, a cmdArgs) int {
	must(os.MkdirAll(a.out, 0o755))
	res := e.eval1(e.rough.starts[0].make(NewLaws(a.seed, 0)), false)
	problems := rulesProblems(e, res)
	store := filepath.Join(a.out, "rules.json")
	var prev []Rule
	b, err := os.ReadFile(store)
	hasPrev := err == nil
	if hasPrev {
		must(json.Unmarshal(b, &prev))
	}
	text := rulesSheet(e, filepath.Base(os.Args[0]), prev, hasPrev)
	writeText(filepath.Join(a.out, "rules.md"), text)
	rb, err := json.MarshalIndent(orEmpty(e.rules), "", " ")
	must(err)
	writeText(store, string(rb))
	f, err := os.OpenFile(filepath.Join(a.out, "rules_history.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	must(err)
	fmt.Fprint(f, jsonLine(map[string]any{"time": time.Now().Format("2006-01-02 15:04:05"), "note": a.note, "rules": orEmpty(e.rules)}))
	f.Close()
	fmt.Println(text)
	for _, p := range problems {
		fmt.Println("PROBLEM: " + p)
	}
	written := "written: " + filepath.Join(a.out, "rules.md")
	if hasPrev {
		changed := strings.Count(text, "[NEW]") + strings.Count(text, "[CHANGED") + strings.Count(text, "[REMOVED]")
		written += fmt.Sprintf(" (%d changes marked)", changed)
	} else {
		written += " (first sheet)"
	}
	fmt.Println(written)
	if len(problems) > 0 {
		return 1
	}
	return 0
}

func cmdShow(e *prob, a cmdArgs) int {
	if len(a.pos) != 1 {
		fail("show needs one run folder")
	}
	st := loadState(filepath.Join(a.pos[0], "checkpoint.gob"), nil)
	fmt.Println(summary(st, nil, nil, "", "", false))
	for _, line := range st.Gen0 {
		b, _ := json.Marshal(map[string]any{"kind": line.Kind, "n": line.N, "ok": line.OK, "valid": line.Valid,
			"best": scoreOrNil(line.HasScores, line.Best), "median": scoreOrNil(line.HasScores, line.Median), "terms": line.Terms})
		fmt.Println("gen0 " + string(b))
	}
	return 0
}

func scoreOrNil(has bool, x float64) any {
	if !has {
		return nil
	}
	return jnum(x)
}
