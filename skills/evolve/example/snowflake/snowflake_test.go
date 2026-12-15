package main

// go test ./... from the evolve folder, or go test . here. The end-to-end
// test builds this example and runs a short search per target, about half a
// minute.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Known settings grow the kind of crystal they are named for: humid
// surface growth with slow diffusion makes a plate, and little surface
// vapour with fast diffusion makes thin arms.
func TestShapeClass(t *testing.T) {
	for _, c := range []struct {
		s      Settings
		lo, hi float64 // the fill must fall in this range
		kind   string
	}{
		{Settings{Beta: 0.4, Gamma: 0.05, Alpha: 0.2, Seed: "dot"}, 0.8, 1, "plate"},
		{Settings{Beta: 0.4, Gamma: 0.0001, Alpha: 1, Seed: "dot"}, 0, 0.35, "thin star or dendrite"},
		{Settings{Beta: 0.6, Gamma: 0.0001, Alpha: 1, Seed: "dot"}, 0, 0.35, "thin star or dendrite"},
		{Settings{Beta: 0.4, Gamma: 0.01, Alpha: 1, Seed: "dot"}, 0.45, 0.8, "broad star (sectored plate)"},
	} {
		g := Grow(sized(c.s, 30))
		if f := g.Fill(); f < c.lo || f > c.hi || kind(g) != c.kind {
			t.Errorf("%+v: fill %.2f, %s; want %.2f to %.2f, %s", c.s, f, kind(g), c.lo, c.hi, c.kind)
		}
		if g.Reach != 30 || g.AtEdge {
			t.Errorf("%+v: reach %d, at edge %v; want 30 and clear", c.s, g.Reach, g.AtEdge)
		}
	}
}

// A crystal grown from one cell has the hexagon's twelve symmetries, since
// the rule treats all six neighbours alike; a bar seed breaks them.
func TestSymmetry(t *testing.T) {
	s := sized(Settings{Beta: 0.6, Gamma: 0.0001, Alpha: 1, Seed: "dot"}, 30)
	if f := prepare(Grow(s).Ice); !symmetric(f) {
		t.Error("a crystal grown from a dot is not symmetric")
	}
	s.Seed = "bar"
	if f := prepare(Grow(s).Ice); symmetric(f) {
		t.Error("a crystal grown from a bar is fully symmetric; the seed shape does nothing")
	}
}

func symmetric(f *facing) bool {
	for k := 1; k < 12; k++ {
		for i := range f.masks[0] {
			if f.masks[k][i] != f.masks[0][i] {
				return false
			}
		}
	}
	return true
}

// The score does not punish a turned or mirrored match.
func TestTurnedMatch(t *testing.T) {
	s := sized(Settings{Beta: 0.6, Gamma: 0.0001, Alpha: 1, Seed: "bar"}, 30)
	grown := Grow(s).Ice
	f := prepare(grown)
	for k := range 12 {
		if m := compare(f.masks[k], f); m.Soft < 0.999 {
			t.Errorf("the flake turned to position %d matches itself at only %.3f", k, m.Soft)
		}
	}
}

// End to end: a short search per target through the evolve driver, then
// the contact sheets and the README.
func TestShortSearch(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "snowflake")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	res, runs := filepath.Join(dir, "results"), filepath.Join(dir, "runs")
	out, err := exec.Command(bin, "--gens", "8", "--seeds", "1", "--out", res, "--runs", runs).CombinedOutput()
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	for _, name := range []string{"plate.png", "star.png", "fern.png", "flakes.png", "known.png", "README.md"} {
		if _, err := os.Stat(filepath.Join(res, name)); err != nil {
			t.Errorf("missing %s", name)
		}
	}
	readme, _ := os.ReadFile(filepath.Join(res, "README.md"))
	if !strings.Contains(string(readme), "| 1 |") {
		t.Errorf("README has no result rows:\n%s", readme)
	}
	// even eight generations beat every fresh start's typical score on
	// each target, and the best flake is a whole crystal
	for _, tg := range targets {
		o := readRun(filepath.Join(runs, tg.Name, "seed1"))
		if o.score < 50 || !o.checks["grew"] {
			t.Errorf("%s: weak result after 8 generations: likeness %.1f, checks %v", tg.Name, o.score, o.checks)
		}
	}
}
