package evolve

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// ------------------------------------------------------------ small helpers

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", a...)
	os.Exit(2)
}

func must(err error) {
	if err != nil {
		fail("%v", err)
	}
}

// num writes a number the way people read it: four significant figures.
func num(x float64) string {
	switch {
	case math.IsInf(x, -1):
		return "-inf"
	case math.IsInf(x, 1):
		return "inf"
	case math.IsNaN(x):
		return "nan"
	}
	return fmt.Sprintf("%.4g", x)
}

func signed(x float64) string { return fmt.Sprintf("%+.4g", x) }

// jnum is a number for JSON, which has no infinities: those become null.
func jnum(x float64) any {
	if math.IsInf(x, 0) || math.IsNaN(x) {
		return nil
	}
	return x
}

func jsonLine(v any) string {
	b, err := json.Marshal(v)
	must(err)
	return string(b) + "\n"
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func sortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func termsText(r Result) string {
	var parts []string
	for _, k := range sortedKeys(r.Terms) {
		parts = append(parts, k+"="+num(r.Terms[k]))
	}
	for _, k := range sortedKeys(r.Measures) {
		parts = append(parts, k+"="+num(r.Measures[k]))
	}
	return strings.Join(parts, " ")
}

func validText(r Result) string {
	if valid(r) {
		return "valid"
	}
	if f := failedChecks(r); len(f) > 0 {
		return "fails " + strings.Join(f, ",")
	}
	return "breaks a hard rule"
}

func writeText(path, text string) { must(os.WriteFile(path, []byte(text), 0o644)) }

// ------------------------------------------------------------ summary

// ancestry is the chain of first parents from a member back to its start.
func (st *state) ancestry(id int) []lineRec {
	var chain []lineRec
	for {
		rec, ok := st.Lineage[id]
		if !ok {
			break
		}
		chain = append(chain, rec)
		if len(rec.Parents) == 0 {
			break
		}
		id = rec.Parents[0]
	}
	slices.Reverse(chain)
	return chain
}

// summary describes a run. With a problem and a folder it also draws the
// pictures and writes best.json, summary.txt and the review packet.
func summary(st *state, e *prob, sp *space, out, stage string, refining bool) string {
	best := st.Pop[0]
	res := best.Res
	lines := []string{
		fmt.Sprintf("best score %s after %d generations, %.0fs (a model score, not a measurement)", num(res.Score), st.Gen, st.Elapsed),
		"terms: " + cmp.Or(termsText(res), "none reported"),
	}
	if st.Gen > 0 && st.Elapsed-st.GainT > 0.5*st.Elapsed {
		lines = append(lines, fmt.Sprintf("last gain at generation %d, %.0fs in: the rest of the budget bought "+
			"nothing. More time will not help; more seeds or a better score might.", st.GainGen, st.GainT))
	}
	if !res.OK() {
		l := "HARD RULE BROKEN by the best member: no member got inside the hard rules"
		if len(res.Broke) > 0 {
			l += " (" + strings.Join(res.Broke, ", ") + " fell below the input)"
		}
		lines = append(lines, l)
	}
	if len(res.Checks) > 0 {
		var parts []string
		for _, k := range sortedKeys(res.Checks) {
			parts = append(parts, k+" "+map[bool]string{true: "pass", false: "FAIL"}[res.Checks[k]])
		}
		lines = append(lines, "checklist: "+strings.Join(parts, ", "))
	}
	kinds := map[string]int{}
	for _, m := range st.Pop {
		kinds[m.Kind]++
	}
	names := sortedKeys(kinds)
	sort.SliceStable(names, func(i, j int) bool { return kinds[names[i]] > kinds[names[j]] })
	var parts []string
	for _, k := range names {
		parts = append(parts, fmt.Sprintf("%s %d", k, kinds[k]))
	}
	lines = append(lines, "final population by start kind: "+strings.Join(parts, ", "))
	parts = nil
	for _, k := range sortedKeys(st.Credit) {
		parts = append(parts, fmt.Sprintf("%s %d", k, st.Credit[k]))
	}
	lines = append(lines, "best improved by: "+strings.Join(parts, ", "))
	parts = nil
	for _, k := range sortedKeys(st.Moves) {
		t := st.Moves[k]
		parts = append(parts, fmt.Sprintf("%s %d %.0f%%", k, t[0], 100*float64(t[1])/float64(t[0])))
	}
	lines = append(lines, "moves (children made, share that beat their parent): "+strings.Join(parts, ", "))
	fired := map[string][2]int{}
	var order []string
	for _, ev := range st.Events {
		if _, ok := fired[ev.Kind]; !ok {
			order = append(order, ev.Kind)
		}
		f := fired[ev.Kind]
		f[0]++
		if ev.Improved {
			f[1]++
		}
		fired[ev.Kind] = f
	}
	for _, k := range order {
		lines = append(lines, fmt.Sprintf("stall breaker %s: fired %d, followed by a gain %d "+
			"(not proof of cause without a --no-breakers control)", k, fired[k][0], fired[k][1]))
	}
	if len(order) == 0 {
		lines = append(lines, "stall breakers: none fired")
	}
	if chain := st.ancestry(best.ID); len(chain) > 0 {
		ops := map[string]int{}
		for _, rec := range chain {
			ops[rec.Op]++
		}
		parts = nil
		for _, k := range sortedKeys(ops) {
			parts = append(parts, fmt.Sprintf("%s %d", k, ops[k]))
		}
		lines = append(lines, fmt.Sprintf("lineage of the best: %d steps from a '%s' start (%s)", len(chain), chain[0].Kind, strings.Join(parts, ", ")))
	}
	if e != nil && out != "" && sp.draw != nil {
		savePNG(sp.draw(best.g), filepath.Join(out, "best.png"))
		var film []caption
		for _, f := range spread(st.Film, 8) {
			g, err := sp.dec(f.G)
			must(err)
			film = append(film, caption{fmt.Sprintf("gen %d\nscore %s", f.Gen, num(f.Score)), g})
		}
		sheet(sp, film, filepath.Join(out, "filmstrip.png"))
		var top []caption
		for i, m := range st.Pop[:min(10, len(st.Pop))] {
			top = append(top, caption{fmt.Sprintf("#%d score %s\n%s", i+1, num(m.Res.Score), validText(m.Res)), m.g})
		}
		sheet(sp, top, filepath.Join(out, "top.png"))
		lines = append(lines, "pictures: "+strings.Join([]string{
			filepath.Join(out, "best.png"), filepath.Join(out, "filmstrip.png"), filepath.Join(out, "top.png")}, ", "))
	}
	if out != "" {
		b, err := json.MarshalIndent(map[string]any{"score": jnum(res.Score), "ok": res.OK(), "terms": res.Terms,
			"measures": res.Measures, "checks": res.Checks, "generations": st.Gen,
			"seconds": math.Round(st.Elapsed*10) / 10, "seed": st.Seed}, "", "  ")
		must(err)
		writeText(filepath.Join(out, "best.json"), string(b)+"\n")
		writeText(filepath.Join(out, "summary.txt"), strings.Join(lines, "\n")+"\n")
		if e != nil {
			flags := writeReview(e, st, out, stage, strings.Join(lines, "\n"), refining)
			l := fmt.Sprintf("review packet: %s (%d flags)", filepath.Join(out, "review.md"), len(flags))
			for _, f := range flags {
				l += "\n  FLAG: " + f.title
			}
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}

// ------------------------------------------------------------ rules sheet

var sections = []struct{ kind, head, note string }{
	{"hard", "Hard limits", "No candidate can break these."},
	{"reward", "Rewards", "Each pays along its whole range. The score is the sum of rewards, costs and floors."},
	{"cost", "Costs", "Graded: the more of it, the more it costs."},
	{"floor", "Floors", "Nothing is earned above the floor; falling below it costs."},
	{"check", "Validity checklist", "Yes or no. Reported beside the score, never added to it."},
	{"measure", "Measures", "Reported with every result. Not part of the score."},
}

// rulesProblems: does the declared sheet match what Evaluate really returns?
func rulesProblems(e *prob, res Result) []string {
	if len(e.rules) == 0 {
		return []string{"no Rules: the user cannot read a result against the rules that made it"}
	}
	var out []string
	known := map[string]bool{}
	for _, s := range sections {
		known[s.kind] = true
	}
	for _, r := range e.rules {
		if r.Name == "" || r.Kind == "" || r.Fact == "" || r.Value == "" {
			out = append(out, fmt.Sprintf("Rules entry %q needs Name, Kind, Fact and Value", cmp.Or(r.Name, "?")))
		}
		if !known[r.Kind] {
			out = append(out, fmt.Sprintf("Rules entry %q has unknown kind %q", r.Name, r.Kind))
		}
	}
	named := func(kinds ...string) map[string]bool {
		m := map[string]bool{}
		for _, r := range e.rules {
			if slices.Contains(kinds, r.Kind) {
				m[r.Name] = true
			}
		}
		return m
	}
	set := func(keys []string) map[string]bool {
		m := map[string]bool{}
		for _, k := range keys {
			m[k] = true
		}
		return m
	}
	for _, c := range []struct {
		what      string
		got, want map[string]bool
	}{
		{"score term", set(sortedKeys(res.Terms)), named("reward", "cost", "floor")},
		{"check", set(sortedKeys(res.Checks)), named("check")},
		{"measure", set(sortedKeys(res.Measures)), named("measure")},
	} {
		for _, n := range sortedKeys(c.got) {
			if !c.want[n] {
				out = append(out, fmt.Sprintf("%s '%s' is returned by Evaluate but is not on the rules sheet", c.what, n))
			}
		}
		for _, n := range sortedKeys(c.want) {
			if !c.got[n] {
				out = append(out, fmt.Sprintf("%s '%s' is on the rules sheet but Evaluate does not return it", c.what, n))
			}
		}
	}
	if e.goal == "" {
		out = append(out, "no Goal: say in one sentence what the search is for")
	}
	return out
}

// rulesSheet is the sheet as markdown. With the previous sheet's rules,
// changes are marked.
func rulesSheet(e *prob, title string, prev []Rule, hasPrev bool) string {
	old := map[string]Rule{}
	for _, r := range prev {
		old[r.Name] = r
	}
	lines := []string{"# Rules sheet: " + title, "",
		"Goal: " + cmp.Or(e.goal, "not stated"), "",
		"The search is free to: " + cmp.Or(e.freedom, "do anything the rules below do not forbid"), "",
		"Every score is a model number, not a measurement.", ""}
	for _, s := range sections {
		var mine []Rule
		for _, r := range e.rules {
			if r.Kind == s.kind {
				mine = append(mine, r)
			}
		}
		if len(mine) == 0 {
			continue
		}
		lines = append(lines, "## "+s.head, "", s.note, "")
		for _, r := range mine {
			mark := ""
			if o, ok := old[r.Name]; hasPrev && !ok {
				mark = "[NEW] "
			} else if hasPrev && (o.Kind != r.Kind || o.Fact != r.Fact || o.Value != r.Value || o.Basis != r.Basis) {
				mark = fmt.Sprintf("[CHANGED, was: %s] ", o.Value)
			}
			lines = append(lines, fmt.Sprintf("- %s%s: %s Value: %s. Basis: %s.", mark, r.Name, r.Fact, r.Value, cmp.Or(r.Basis, "not stated")))
		}
		lines = append(lines, "")
	}
	now := map[string]bool{}
	for _, r := range e.rules {
		now[r.Name] = true
	}
	var gone []string
	for _, r := range prev {
		if !now[r.Name] {
			gone = append(gone, fmt.Sprintf("- [REMOVED] %s: %s", r.Name, r.Fact))
		}
	}
	if len(gone) > 0 {
		lines = append(append(lines, "## Removed since the last sheet", ""), append(gone, "")...)
	}
	if len(e.assumptions) > 0 {
		lines = append(lines, "## Left out on purpose", "", "Pictures of the answer, not real limits. The search may break them.", "")
		for _, a := range e.assumptions {
			lines = append(lines, "- "+a)
		}
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

// ------------------------------------------------------------ review packet

type flag struct{ title, why string }

// flagsOf finds things a person usually catches only by looking, without
// being asked.
func flagsOf(e *prob, st *state, refining bool) (flags []flag, notes, asks []string) {
	pop := st.Pop
	best := pop[0]
	res := best.Res
	trace := st.Trace
	gens := max(1, st.Gen)

	// a kind of start that dies at once
	for _, line := range st.Gen0 {
		var others []gen0Line
		for _, o := range st.Gen0 {
			if o.Kind != line.Kind && o.HasScores {
				others = append(others, o)
			}
		}
		if strings.HasPrefix(line.Kind, "seed:") || len(others) == 0 {
			continue
		}
		died, gone := st.Gone[line.Kind]
		if line.OK == 0 || (gone && died <= max(5, gens/50)) {
			ref := slices.MaxFunc(others, func(a, b gen0Line) int { return cmp.Compare(a.Best, b.Best) })
			worst, gap := "", math.Inf(1)
			for _, k := range sortedKeys(line.Terms) {
				if d := line.Terms[k] - ref.Terms[k]; d < gap {
					worst, gap = k, d
				}
			}
			bestText := "none"
			if line.HasScores {
				bestText = num(line.Best)
			}
			why := fmt.Sprintf("at generation 0 its best score was %s against %s for '%s'", bestText, num(ref.Best), ref.Kind)
			if worst != "" {
				why += fmt.Sprintf("; the term that sinks it is '%s' (%s against %s)", worst, num(line.Terms[worst]), num(ref.Terms[worst]))
			}
			flags = append(flags, flag{fmt.Sprintf("start kind '%s' died out by generation %d", line.Kind, died),
				why + ". Check how that start is built before deciding the idea is bad."})
		}
	}
	var errs []string
	for _, m := range pop {
		if m.Res.Error != "" {
			errs = append(errs, m.Res.Error)
		}
	}
	if len(errs) > 0 {
		flags = append(flags, flag{fmt.Sprintf("evaluate raised on %d members of the final population", len(errs)), errs[0]})
	}

	// a check that stays failed while the score climbs
	for _, name := range sortedKeys(res.Checks) {
		if res.Checks[name] || len(trace) == 0 {
			continue
		}
		since := &trace[0]
		for i := range trace {
			if trace[i].Checks[name] {
				since = nil
			} else if since == nil {
				since = &trace[i]
			}
		}
		if since == nil {
			since = &trace[len(trace)-1]
		}
		span, rise := st.Gen-since.Gen, res.Score-since.Score
		if span >= max(20, gens/4) && rise > 0 {
			top, gain := "", math.Inf(-1)
			for _, k := range sortedKeys(res.Terms) {
				if d := res.Terms[k] - since.Terms[k]; d > gain {
					top, gain = k, d
				}
			}
			why := "Something pays more than this failure costs, so more time will not fix it."
			payer := "the score"
			if top != "" {
				why = fmt.Sprintf("over that stretch '%s' gained %s. ", top, num(gain)) + why
				payer = fmt.Sprintf("the '%s' term", top)
			}
			flags = append(flags, flag{fmt.Sprintf("check '%s' has failed for %d generations while the score rose %s", name, span, num(rise)), why})
			asks = append(asks, fmt.Sprintf("Is '%s' a real limit? If it is, failing it has to cost more than %s can pay.", name, payer))
		}
	}
	if !valid(res) {
		for i, m := range pop[:min(20, len(pop))] {
			if valid(m.Res) {
				flags = append(flags, flag{fmt.Sprintf("the top score fails the checklist but member #%d passes every check", i+1),
					fmt.Sprintf("#1 scores %s and fails %s; #%d scores %s. Show both.", num(res.Score), strings.Join(failedChecks(res), ", "), i+1, num(m.Res.Score))})
				break
			}
		}
	}

	// against the references, cheap and fine
	if !refining && len(e.refs) > 0 {
		rr := make([]Result, len(e.refs))
		top := 0
		for i, r := range e.refs {
			rr[i] = e.eval(r.g, false)
			if better(rr[i], rr[top]) {
				top = i
			}
		}
		notes = append(notes, fmt.Sprintf("against the references: the result scores %s, the best reference ('%s') %s",
			num(res.Score), e.refs[top].name, num(rr[top].Score)))
		var sane []int
		for i := range rr {
			if valid(rr[i]) {
				sane = append(sane, i)
			}
		}
		if len(sane) == 0 {
			for i := range rr {
				sane = append(sane, i)
			}
		}
		for _, k := range sortedKeys(res.Terms) {
			lead := sane[0]
			for _, i := range sane {
				if termOr(rr[i], k) > termOr(rr[lead], k) {
					lead = i
				}
			}
			if res.Terms[k] > rr[lead].Terms[k]+1e-9 && res.Score > rr[top].Score {
				flags = append(flags, flag{fmt.Sprintf("term '%s' is above every valid reference", k),
					fmt.Sprintf("%s against %s for '%s'. A real gain, or a gap in how this term is modelled: ask how the result earns it.",
						num(res.Terms[k]), num(rr[lead].Terms[k]), e.refs[lead].name)})
				asks = append(asks, fmt.Sprintf("The result beats every known design on '%s'. Does the result show a real reason for that?", k))
			}
		}
		if e.fine != nil {
			fine := e.eval(best.g, true)
			drop := res.Score - fine.Score
			var changes []string
			worstRef := math.Inf(-1)
			for _, i := range sane {
				d := rr[i].Score - e.eval(e.refs[i].g, true).Score
				worstRef = max(worstRef, d)
				changes = append(changes, e.refs[i].name+" "+signed(-d))
			}
			var flips []string
			for _, k := range sortedKeys(fine.Checks) {
				if res.Checks[k] != fine.Checks[k] {
					flips = append(flips, k)
				}
			}
			notes = append(notes, fmt.Sprintf("finer model: the result goes from %s to %s (%s); the references change by %s",
				num(res.Score), num(fine.Score), signed(-drop), strings.Join(changes, ", ")))
			if len(flips) > 0 || (len(changes) > 0 && drop > worstRef+1e-9) {
				title := "the result loses more under the finer model than any reference does"
				if len(flips) > 0 {
					title = "the finer model changes the checklist: " + strings.Join(flips, ", ")
				}
				flags = append(flags, flag{title, "The search is leaning on the cheap model's coarseness. Fix the cheap " +
					"model or search with --fine before a long run."})
			}
		}
	} else if !refining {
		flags = append(flags, flag{"no reference designs", "nothing known to compare the result or a rule change against"})
	}

	// parked on a limit
	values := allValues(res)
	for _, r := range e.rules {
		if v, ok := values[r.Measure]; ok && r.Limit != nil {
			lim := *r.Limit
			if math.Abs(v-lim) <= 0.02*max(math.Abs(lim), 1e-9) {
				flags = append(flags, flag{fmt.Sprintf("the result sits on the limit of '%s'", r.Name),
					fmt.Sprintf("'%s' is %s and the limit is %s. A search parks on any edge the model has; rescore finer and keep a margin.", r.Measure, num(v), num(lim))})
			}
		}
	}

	// moves that never help
	for _, op := range sortedKeys(st.Moves) {
		if t := st.Moves[op]; t[0] >= 200 && t[1] == 0 {
			flags = append(flags, flag{fmt.Sprintf("move '%s' never beat its parent in %d tries", op, t[0]), "it is wasted effort, or it is built wrongly"})
		}
	}

	// timing: how early the arrangement settles, and what the tail bought
	if len(trace) > 1 && trace[len(trace)-1].Score > trace[0].Score {
		goal := trace[0].Score + 0.9*(trace[len(trace)-1].Score-trace[0].Score)
		for _, t := range trace {
			if t.Score >= goal {
				notes = append(notes, fmt.Sprintf("settling: 90%% of the gain was in by generation %d (%.0fs) of %d (%.0fs). "+
					"Test runs need to be about that long; check the filmstrip to see when the arrangement stopped changing in kind.",
					t.Gen, t.T, st.Gen, st.Elapsed))
				break
			}
		}
	}
	if st.Gen > 0 && st.Elapsed-st.GainT > 0.5*st.Elapsed {
		notes = append(notes, fmt.Sprintf("last gain at generation %d (%.0fs): the rest of the run bought nothing", st.GainGen, st.GainT))
	}
	if e.review != nil && !refining {
		for _, l := range e.review(best.g, res) {
			notes = append(notes, "from the problem: "+l)
		}
	}

	asks = append([]string{"Does the best result look right to you? Say what looks wrong in your own words.",
		"Could it be built, carried out or used exactly as it stands?"}, asks...)
	if valid(res) && !refining {
		asks = append(asks, "It passes every check. Is it tidy enough to use, or should a refinement pass clean it?")
	}
	return flags, notes, asks[:min(4, len(asks))]
}

func termOr(r Result, k string) float64 {
	if v, ok := r.Terms[k]; ok {
		return v
	}
	return math.Inf(-1)
}

func writeReview(e *prob, st *state, out, stage, text string, refining bool) []flag {
	flags, notes, asks := flagsOf(e, st, refining)
	lines := []string{fmt.Sprintf("# Review packet: %s, %s", stage, filepath.Base(out)), "",
		"For the user. All figures are model numbers, not measurements.", "", "## Result", ""}
	for _, l := range strings.Split(text, "\n") {
		lines = append(lines, "- "+l)
	}
	lines = append(lines, "", "## Pictures", "", "Open each one and check its labels against the numbers above before showing it.", "")
	pics, _ := filepath.Glob(filepath.Join(out, "*.png"))
	sort.Strings(pics)
	for _, p := range pics {
		lines = append(lines, "- "+filepath.Base(p))
	}
	if len(pics) == 0 {
		lines = append(lines, "- none: the problem has no Draw, so the result is shown by the numbers above and the notes below")
	}
	lines = append(lines, "", "## Flags", "", "Found without being asked. Show every one, with its evidence.", "")
	for i, f := range flags {
		lines = append(lines, fmt.Sprintf("%d. %s. %s", i+1, f.title, f.why))
	}
	if len(flags) == 0 {
		lines = append(lines, "None raised by the driver. Look at the result all the same.")
	}
	lines = append(lines, "", "## Notes", "")
	for _, n := range notes {
		lines = append(lines, "- "+n)
	}
	lines = append(lines, "", "## Questions for the user", "")
	for i, q := range asks {
		lines = append(lines, fmt.Sprintf("%d. %s", i+1, q))
	}
	lines = append(lines, "", strings.Replace(rulesSheet(e, "the rules this result was made under", nil, false), "# Rules sheet", "## Rules in force", 1))
	writeText(filepath.Join(out, "review.md"), strings.Join(lines, "\n")+"\n")
	return flags
}
