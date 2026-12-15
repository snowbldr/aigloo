package evolve

import (
	"encoding/json"
	"fmt"
	"image"
	"maps"
	"math"
)

// Result is what Evaluate says about one genome.
type Result struct {
	// Score: higher is better.
	Score float64
	// Broken is true when a hard rule is broken. A score that is not a
	// finite number also counts as broken.
	Broken bool
	// Terms are the parts of the score.
	Terms map[string]float64
	// Checks are the validity checklist: reported, never added to the score.
	Checks map[string]bool
	// Measures are reported with the terms but are not part of the score
	// (the thinnest section, the weakest member).
	Measures map[string]float64

	// Set by the driver.
	Error    string
	Broke    []string // what a refinement member lost against its input
	Rough    float64  // in refinement: the rough search's own score
	HasRough bool
}

// OK is true when no hard rule is broken.
func (r Result) OK() bool { return !r.Broken }

// Rule is one entry of the rules sheet.
type Rule struct {
	Name string
	// Kind is hard, reward, cost, floor, check or measure.
	Kind  string
	Fact  string
	Value string
	Basis string
	// Measure and Limit, both optional, let the review see a result parked
	// on a limit: Measure names a term or measure, Limit is its edge.
	Measure string
	Limit   *float64
}

// Start is one kind of fresh start.
type Start[G any] struct {
	Name string
	Make func(*Laws) G
}

// Ref is a known design: a yardstick, never a start.
type Ref[G any] struct {
	Name   string
	Genome G
}

// Problem is everything the driver needs to search. G is the genome: any
// value that encodes to JSON and back. Avoid maps inside it, or keep their
// keys sortable, so the same genome always encodes the same way.
//
// Evaluate, EvaluateFine, Mutate and Crossover run on many goroutines at
// once: they must not write to anything shared.
type Problem[G any] struct {
	// Starts: one per kind of fresh start. Required.
	Starts []Start[G]
	// Mutate returns a changed copy. Required; never change the input.
	Mutate func(G, *Laws) G
	// Evaluate scores a genome. Required. It must give the same answer for
	// the same genome, and must not call a model or an outside service.
	Evaluate func(G) Result

	Crossover    func(a, b G, l *Laws) G // optional
	EvaluateFine func(G) Result          // optional, a slower and truer Evaluate
	// Draw makes a picture of a result, for problems a person judges by eye.
	Draw func(G) image.Image
	// Review gives plain sentences about a result for the review packet:
	// the numbers and facts a person judges it by. A problem needs Draw,
	// Review or both, so the user has something to judge.
	Review     func(G, Result) []string
	References []Ref[G]

	// The rules sheet: the goal in a sentence, what the search is free to
	// do, one entry per rule, and what was left out as not a real limit.
	Goal        string
	Freedom     string
	Rules       []Rule
	Assumptions []string

	// Refine is the optional second pass. Build it with RefineSame or
	// RefineIn.
	Refine *Refinement[G]
}

// Refinement is the second pass: clean a run's best. Nothing the input
// passed may fail, and nothing in Keep may fall below the input.
type Refinement[G any] struct {
	keep    []string
	changes bool // works on another description
	defined []string
	build   func(p Problem[G], input G) *space
}

// RefineSame refines in the genome itself. mutate is a gentler move than
// the rough search uses (nil: the rough Mutate). score is the pass's score
// (nil: the rough score): usually the rough score, a modest reward for
// tidiness, and a charge for every term that fell below the input (base).
// keep names terms or measures that may never fall below the input's.
func RefineSame[G any](mutate func(G, *Laws) G, score func(g G, res, base Result) float64, keep ...string) *Refinement[G] {
	defined := []string{"RefineSame"}
	if mutate != nil {
		defined = append(defined, "refine mutate")
	}
	if score != nil {
		defined = append(defined, "refine score")
	}
	return &Refinement[G]{keep: keep, defined: defined, build: func(p Problem[G], input G) *space {
		m := mutate
		if m == nil {
			m = p.Mutate
		}
		sp := roughSpace(p)
		sp.name = "refine"
		sp.starts = []start{{"input", func(*Laws) any { return input }}}
		sp.mutate = func(g any, l *Laws) any { return m(g.(G), l) }
		if score != nil {
			sp.score = func(g any, res, base Result) float64 { return score(g.(G), res, base) }
		}
		return sp
	}}
}

// RefineIn refines in another description D of the same design (curves
// fitted to what the raw units formed, say). start turns a rough result
// into D, mutate works on D, and express turns D back into a genome, so
// Evaluate and Draw stay the one home of every rule.
func RefineIn[G, D any](begin func(G) D, express func(D) G, mutate func(D, *Laws) D,
	score func(d D, res, base Result) float64, keep ...string) *Refinement[G] {
	defined := []string{"RefineIn"}
	if score != nil {
		defined = append(defined, "refine score")
	}
	return &Refinement[G]{keep: keep, changes: true, defined: defined, build: func(p Problem[G], input G) *space {
		rough := roughSpace(p)
		first := begin(input)
		sp := &space{
			name:    "refine",
			starts:  []start{{"input", func(*Laws) any { return first }}},
			mutate:  func(d any, l *Laws) any { return mutate(d.(D), l) },
			express: func(d any) any { return express(d.(D)) },
			enc:     encoder[D](),
			dec:     decoder[D](),
		}
		if rough.draw != nil {
			sp.draw = func(d any) image.Image { return rough.draw(express(d.(D))) }
		}
		if score != nil {
			sp.score = func(d any, res, base Result) float64 { return score(d.(D), res, base) }
		}
		return sp
	}}
}

// ------------------------------------------------------------ the search space

// space is a problem with its genome type erased, so the rough search and
// a refinement in another description run through the same loop.
type space struct {
	name    string
	starts  []start
	mutate  func(any, *Laws) any
	cross   func(a, b any, l *Laws) any
	express func(any) any // to a rough genome; nil means it already is one
	score   func(g any, res, base Result) float64
	draw    func(any) image.Image
	enc     func(any) []byte
	dec     func([]byte) (any, error)
}

type start struct {
	name string
	make func(*Laws) any
}

func encoder[T any]() func(any) []byte {
	return func(g any) []byte {
		b, err := json.Marshal(g.(T))
		if err != nil {
			panic(fmt.Sprintf("a genome does not encode to JSON: %v", err))
		}
		return b
	}
}

func decoder[T any]() func([]byte) (any, error) {
	return func(b []byte) (any, error) {
		var g T
		err := json.Unmarshal(b, &g)
		return g, err
	}
}

func roughSpace[G any](p Problem[G]) *space {
	sp := &space{
		name:   "rough",
		mutate: func(g any, l *Laws) any { return p.Mutate(g.(G), l) },
		enc:    encoder[G](),
		dec:    decoder[G](),
	}
	for _, s := range p.Starts {
		sp.starts = append(sp.starts, start{s.Name, func(l *Laws) any { return s.Make(l) }})
	}
	if p.Crossover != nil {
		sp.cross = func(a, b any, l *Laws) any { return p.Crossover(a.(G), b.(G), l) }
	}
	if p.Draw != nil {
		sp.draw = func(g any) image.Image { return p.Draw(g.(G)) }
	}
	return sp
}

func (sp *space) toRough(g any) any {
	if sp.express == nil {
		return g
	}
	return sp.express(g)
}

// prob is the problem with its genome type erased.
type prob struct {
	rough       *space
	evaluate    func(any) Result
	fine        func(any) Result // nil without EvaluateFine
	review      func(any, Result) []string
	refs        []namedGenome
	goal        string
	freedom     string
	rules       []Rule
	assumptions []string
	defined     []string
	refineKeep  []string
	refineIn    bool
	refine      func(input any) *space // nil without Refine
}

type namedGenome struct {
	name string
	g    any
}

func erase[G any](p Problem[G]) *prob {
	if len(p.Starts) == 0 || p.Mutate == nil || p.Evaluate == nil {
		fail("a problem needs Starts, Mutate and Evaluate")
	}
	e := &prob{
		rough:       roughSpace(p),
		evaluate:    func(g any) Result { return p.Evaluate(g.(G)) },
		goal:        p.Goal,
		freedom:     p.Freedom,
		rules:       p.Rules,
		assumptions: p.Assumptions,
	}
	add := func(set bool, name string) {
		if set {
			e.defined = append(e.defined, name)
		}
	}
	add(true, "Starts")
	add(true, "Mutate")
	add(p.Crossover != nil, "Crossover")
	add(true, "Evaluate")
	add(p.EvaluateFine != nil, "EvaluateFine")
	add(p.Draw != nil, "Draw")
	add(p.References != nil, "References")
	add(p.Goal != "", "Goal")
	add(p.Rules != nil, "Rules")
	add(p.Assumptions != nil, "Assumptions")
	add(p.Review != nil, "Review")
	if p.EvaluateFine != nil {
		e.fine = func(g any) Result { return p.EvaluateFine(g.(G)) }
	}
	if p.Review != nil {
		e.review = func(g any, r Result) []string { return p.Review(g.(G), r) }
	}
	for _, r := range p.References {
		e.refs = append(e.refs, namedGenome{r.Name, r.Genome})
	}
	if p.Refine != nil {
		e.defined = append(e.defined, p.Refine.defined...)
		e.refineKeep = p.Refine.keep
		e.refineIn = p.Refine.changes
		build := p.Refine.build
		e.refine = func(input any) *space { return build(p, input.(G)) }
	}
	return e
}

// normalise makes an Evaluate result regular: maps present, and a score
// that is not a finite number breaks a hard rule.
func normalise(r Result) Result {
	out := Result{Score: r.Score, Broken: r.Broken || math.IsNaN(r.Score) || math.IsInf(r.Score, 0),
		Terms: map[string]float64{}, Checks: map[string]bool{}, Measures: map[string]float64{},
		Error: r.Error}
	maps.Copy(out.Terms, r.Terms)
	maps.Copy(out.Checks, r.Checks)
	maps.Copy(out.Measures, r.Measures)
	if out.Broken {
		out.Score = math.Inf(-1)
	}
	return out
}

func (e *prob) eval(g any, fine bool) Result {
	if fine {
		return normalise(e.fine(g))
	}
	return normalise(e.evaluate(g))
}
