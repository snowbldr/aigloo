// Snowflakes for evolve: find the growth settings that make a given flake.
//
// A snow crystal is grown by Reiter's hexagonal cellular automaton (see
// crystal.go). Its shape depends on a few numbers: how humid the air is
// (beta), how much vapour freezes onto the surface each step (gamma), how
// fast vapour spreads (alpha), how long it grows, and the shape of the
// first speck of ice. Given a picture of a flake, the search looks for the
// settings that grow the closest one.
//
//	smallest unit   one setting: beta, gamma, alpha, steps, seed shape
//	hard limits     each setting inside the range the model is meant for
//	                (built into the genome, so no candidate can break them)
//	reward          likeness to the target, best of twelve turns and mirrors
//	checklist       grew past its seed, stayed clear of the grid's edge
//
// With no arguments it runs a short search for every target and writes
// contact sheets and a results README to results/:
//
//	go run .
//	go run . --gens 40 --seeds 3
//
// With a target name first, it is the evolve command line for that target:
//
//	go run . star probe -o out/probe
//	go run . fern run --minutes 1 -o out/fern
package main

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/snowbldr/aigloo/skills/evolve"
)

// The ranges each setting may take. Alpha above 2 makes the diffusion step
// unstable (a cell would give away more than it has); beta at 1 or more is
// air so humid that every cell freezes at once.
const (
	betaLo, betaHi   = 0.25, 0.97
	gammaLo, gammaHi = 0.00001, 0.05
	alphaLo, alphaHi = 0.05, 2.0
	stepsLo, stepsHi = 20, 5000
	wLike            = 100.0
)

type Genome = Settings

// legal puts every setting back inside its range: the hard limits live here.
func legal(g Genome) Genome {
	g.Beta = math.Min(betaHi, math.Max(betaLo, g.Beta))
	g.Gamma = math.Min(gammaHi, math.Max(gammaLo, g.Gamma))
	g.Alpha = math.Min(alphaHi, math.Max(alphaLo, g.Alpha))
	g.Steps = min(stepsHi, max(stepsLo, g.Steps))
	if _, ok := seeds[g.Seed]; !ok {
		g.Seed = "dot"
	}
	return g
}

// ------------------------------------------------------------ starts

// logUniform is a number spread evenly on a log scale between lo and hi.
func logUniform(l *evolve.Laws, lo, hi float64) float64 {
	return math.Exp(l.Uniform(math.Log(lo), math.Log(hi)))
}

func fresh(l *evolve.Laws, beta float64) Genome {
	return legal(Genome{
		Beta:  beta,
		Gamma: logUniform(l, gammaLo, gammaHi),
		Alpha: l.Lognormal(0.8, 0.6),
		Steps: int(l.Lognormal(600, 0.9)),
		Seed:  evolve.Pick(l, seedNames),
	})
}

// Two kinds of start, dry air and humid air, since humidity is the knob
// that changes the crystal's kind the most.
var starts = []evolve.Start[Genome]{
	{Name: "dry air", Make: func(l *evolve.Laws) Genome { return fresh(l, l.Normal(0.4, 0.08)) }},
	{Name: "humid air", Make: func(l *evolve.Laws) Genome { return fresh(l, l.Normal(0.8, 0.08)) }},
}

// ------------------------------------------------------------ moves

func sign(l *evolve.Laws) float64 { return evolve.Pick(l, []float64{-1, 1}) }

func mutate(g Genome, l *evolve.Laws) Genome {
	move := evolve.Pick(l, []string{"beta", "beta", "gamma", "gamma", "alpha", "steps", "steps", "seed", "all"})
	nudge := func(name string, scale float64) {
		switch name {
		case "beta":
			g.Beta += sign(l) * l.Step(0.015*scale, 0.5)
		case "gamma": // on a log scale: gamma spans four orders of size
			g.Gamma *= math.Exp(sign(l) * l.Step(0.25*scale, 6))
		case "alpha":
			g.Alpha *= math.Exp(sign(l) * l.Step(0.12*scale, 2))
		case "steps":
			g.Steps = int(math.Round(float64(g.Steps) * math.Exp(sign(l)*l.Step(0.1*scale, 3))))
		}
	}
	switch move {
	case "seed":
		g.Seed = evolve.Pick(l, seedNames)
	case "all":
		for _, k := range []string{"beta", "gamma", "alpha", "steps"} {
			nudge(k, 0.4)
		}
	default:
		nudge(move, 1)
	}
	l.Move = move
	return legal(g)
}

// crossover takes each setting from one parent or the other.
func crossover(a, b Genome, l *evolve.Laws) Genome {
	c := a
	if l.Chance(0.5) {
		c.Beta = b.Beta
	}
	if l.Chance(0.5) {
		c.Gamma = b.Gamma
	}
	if l.Chance(0.5) {
		c.Alpha = b.Alpha
	}
	if l.Chance(0.5) {
		c.Steps = b.Steps
	}
	if l.Chance(0.5) {
		c.Seed = b.Seed
	}
	return legal(c)
}

// ------------------------------------------------------------ score

func evaluate(f *facing) func(Genome) evolve.Result {
	return func(g Genome) evolve.Result {
		c := Grow(g)
		m := compare(c.Ice, f)
		like := wLike * m.Soft
		return evolve.Result{
			Score: like,
			Terms: map[string]float64{"likeness": like},
			Checks: map[string]bool{
				"grew":              c.Cells > len(seeds[g.Seed])+6,
				"clear of the edge": !c.AtEdge,
			},
			Measures: map[string]float64{
				"exact overlap": m.Exact,
				"ice cells":     float64(c.Cells),
				"reach":         float64(c.Reach),
				"fill":          c.Fill(),
				"steps run":     float64(c.Steps),
			},
		}
	}
}

// kind names the crystal by how much of its hexagon it fills.
func kind(c Crystal) string {
	switch f := c.Fill(); {
	case f >= 0.8:
		return "plate"
	case f >= 0.45:
		return "broad star (sectored plate)"
	default:
		return "thin star or dendrite"
	}
}

var turnNames = []string{"as drawn", "turned 60 degrees", "turned 120", "turned 180", "turned 240", "turned 300"}

func turnName(k int) string {
	if k >= 6 {
		return "mirrored, " + turnNames[k-6]
	}
	return turnNames[k]
}

func plain(g Genome) string {
	return fmt.Sprintf("humidity beta %.3f, surface vapour gamma %.5f, diffusion alpha %.2f, %d steps, %s seed",
		g.Beta, g.Gamma, g.Alpha, g.Steps, g.Seed)
}

func jsonOf(g Genome) string {
	b, err := json.Marshal(g)
	must(err)
	return string(b)
}

func review(f *facing) func(Genome, evolve.Result) []string {
	return func(g Genome, _ evolve.Result) []string {
		c := Grow(g)
		m := compare(c.Ice, f)
		return []string{
			"settings: " + plain(g),
			fmt.Sprintf("it grew %d ice cells in %d steps, reaching %d cells from the centre: a %s (fills %.0f%% of its hexagon)",
				c.Cells, c.Steps, c.Reach, kind(c), 100*c.Fill()),
			fmt.Sprintf("best matched with the target %s; %d cells grew that the target lacks (blue), %d target cells did not grow (pink)",
				turnName(m.Turn), m.Extra, m.Miss),
			"settings as JSON: " + jsonOf(g),
		}
	}
}

func draw(f *facing) func(Genome) image.Image {
	return func(g Genome) image.Image {
		c := Grow(g)
		return drawAgainst(c.Ice, f.masks[compare(c.Ice, f).Turn])
	}
}

// ------------------------------------------------------------ references

// known are settings that give each kind of crystal, found by growing a
// grid of settings and looking (crystal_test.go checks the kinds). Their
// steps are set so they stop at about the targets' size.
var known = []struct {
	name string
	s    Settings
}{
	{"plate", Settings{Beta: 0.4, Gamma: 0.05, Alpha: 0.2, Seed: "dot"}},
	{"broad star", Settings{Beta: 0.4, Gamma: 0.01, Alpha: 1, Seed: "dot"}},
	{"thin star", Settings{Beta: 0.4, Gamma: 0.0001, Alpha: 1, Seed: "dot"}},
	{"fern", Settings{Beta: 0.6, Gamma: 0.0001, Alpha: 1, Seed: "dot"}},
	{"lace", Settings{Beta: 0.95, Gamma: 0.001, Alpha: 1, Seed: "dot"}},
}

// sized sets s.Steps so the crystal reaches about reach cells.
func sized(s Settings, reach int) Settings {
	s.Steps = stepsHi
	s.Steps = grow(s, reach).Steps
	return s
}

func references() []evolve.Ref[Genome] {
	var refs []evolve.Ref[Genome]
	for _, k := range known {
		refs = append(refs, evolve.Ref[Genome]{Name: k.name, Genome: sized(k.s, 30)})
	}
	return append(refs,
		evolve.Ref[Genome]{Name: "seed only", Genome: Settings{Beta: 0.4, Gamma: 0.0001, Alpha: 1, Steps: stepsLo, Seed: "dot"}},
		evolve.Ref[Genome]{Name: "fills the grid", Genome: Settings{Beta: 0.97, Gamma: 0.05, Alpha: 1, Steps: stepsHi, Seed: "hexagon"}},
	)
}

// ------------------------------------------------------------ the problem

func problem(t target) evolve.Problem[Genome] {
	f := prepare(t.Mask)
	return evolve.Problem[Genome]{
		Starts:     starts,
		Mutate:     mutate,
		Crossover:  crossover,
		Evaluate:   evaluate(f),
		Draw:       draw(f),
		Review:     review(f),
		References: references(),

		Goal: fmt.Sprintf("Settings of Reiter's snow crystal model that grow a flake as close as possible to the target: %s.", t.What),
		Freedom: "any humidity, surface vapour, diffusion and growth time inside the model's ranges, and any of five seed shapes; " +
			"the flake may match the target turned or mirrored",
		Rules: []evolve.Rule{
			{Name: "settings in range", Kind: "hard",
				Fact:  "Reiter's model is meant for background levels below 1 and stable diffusion.",
				Value: fmt.Sprintf("beta %g to %g, gamma %g to %g, alpha %g to %g, %d to %d steps; built into the genome", betaLo, betaHi, gammaLo, gammaHi, alphaLo, alphaHi, stepsLo, stepsHi),
				Basis: "alpha's upper end is a fact of the diffusion step; the others are chosen"},
			{Name: "likeness", Kind: "reward",
				Fact:  "A flake that covers the same cells as the target looks like it.",
				Value: fmt.Sprintf("%g points times the overlap (shared over total) of the two masks, each blurred two cells, at the best of twelve turns and mirrors", wLike),
				Basis: "chosen; the blur lets a flake one cell off still earn part"},
			{Name: "grew", Kind: "check", Fact: "A crystal is more than its seed.", Value: "more than six cells beyond the seed", Basis: "fact"},
			{Name: "clear of the edge", Kind: "check", Fact: "Ice that reaches the grid's edge is shaped by the box, not by the air.",
				Value: fmt.Sprintf("no ice within %d cells of the edge", rim), Basis: "fact of the model"},
			{Name: "exact overlap", Kind: "measure", Fact: "How many cells agree exactly, shared over total.", Value: "0 to 1", Basis: "counted"},
			{Name: "ice cells", Kind: "measure", Fact: "The size of the flake.", Value: "count", Basis: "counted"},
			{Name: "reach", Kind: "measure", Fact: "How far the flake reaches from its centre.", Value: "cells", Basis: "counted"},
			{Name: "fill", Kind: "measure", Fact: "How much of its own hexagon the flake fills: near 1 for a plate, low for a dendrite.", Value: "0 to 1", Basis: "counted"},
			{Name: "steps run", Kind: "measure", Fact: "How long it grew before its steps ran out or it reached the edge.", Value: "steps", Basis: "counted"},
		},
		Assumptions: []string{
			"the flake has six-fold symmetry (an off-centre seed may break it)",
			"the flake starts from a single cell",
			"humidity alone decides the kind of crystal",
		},
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		gallery(args)
		return
	}
	t, ok := targetNamed(args[0])
	if !ok {
		var names []string
		for _, t := range targets {
			names = append(names, t.Name)
		}
		fmt.Fprintf(os.Stderr, "unknown target %q: give one of %s first, or no arguments for the whole run\n",
			args[0], strings.Join(names, ", "))
		os.Exit(2)
	}
	os.Args = slices.Delete(os.Args, 1, 2)
	evolve.Run(problem(t))
}
