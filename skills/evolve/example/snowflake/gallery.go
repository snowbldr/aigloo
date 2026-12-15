package main

// The whole run: a short search per target and seed, each a separate
// evolve run of this same program, then contact sheets and a README of the
// real numbers.

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type outcome struct {
	seed     int
	g        Genome
	score    float64
	exact    float64
	checks   map[string]bool
	gens     int
	seconds  float64 // wall clock for the whole run, start to finish
	crystal  Crystal
	matching match
}

func gallery(args []string) {
	fs := flag.NewFlagSet("snowflake", flag.ExitOnError)
	gens := fs.Int("gens", 40, "generations per search")
	nSeeds := fs.Int("seeds", 3, "searches per target, each from its own random seed")
	out := fs.String("out", "results", "where the contact sheets and README go")
	runs := fs.String("runs", "out", "where each search's run folder goes")
	must(fs.Parse(args))

	self, err := os.Executable()
	must(err)
	t0 := time.Now()
	all := map[string][]outcome{}
	for _, t := range targets {
		for s := 1; s <= *nSeeds; s++ {
			dir := filepath.Join(*runs, t.Name, fmt.Sprintf("seed%d", s))
			must(os.MkdirAll(dir, 0o755))
			start := time.Now()
			cmd := exec.Command(self, t.Name, "run", "--gens", strconv.Itoa(*gens), "--seed", strconv.Itoa(s), "-o", dir)
			log, err := cmd.CombinedOutput()
			must(os.WriteFile(filepath.Join(dir, "stdout.txt"), log, 0o644))
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s seed %d failed: %v\n%s", t.Name, s, err, log)
				os.Exit(1)
			}
			o := readRun(dir)
			o.seed, o.seconds = s, time.Since(start).Seconds()
			o.crystal = Grow(o.g)
			o.matching = compare(o.crystal.Ice, prepare(t.Mask))
			all[t.Name] = append(all[t.Name], o)
			fmt.Printf("%-6s seed %d: likeness %.1f, exact overlap %.2f, %.0f s; %s\n",
				t.Name, s, o.score, o.exact, o.seconds, plain(o.g))
		}
	}
	total := time.Since(t0).Seconds()

	must(os.MkdirAll(*out, 0o755))
	var rowIms []image.Image
	var rowCaps []string
	for _, t := range targets {
		f := prepare(t.Mask)
		ims := []image.Image{drawMask(t.Mask)}
		caps := []string{"target: " + t.Name + "\n" + fmt.Sprintf("%d cells", count(t.Mask))}
		for _, o := range all[t.Name] {
			ims = append(ims, drawAgainst(o.crystal.Ice, f.masks[o.matching.Turn]))
			caps = append(caps, fmt.Sprintf("seed %d: likeness %.1f, exact %.2f\nb %.3f  g %.5f  a %.2f\n%d steps, %s seed",
				o.seed, o.score, o.exact, o.g.Beta, o.g.Gamma, o.g.Alpha, o.crystal.Steps, o.g.Seed))
		}
		contactSheet(ims, caps, len(ims), filepath.Join(*out, t.Name+".png"))

		b := best(all[t.Name])
		rowIms = append(rowIms, drawMask(t.Mask), drawMask(b.crystal.Ice))
		rowCaps = append(rowCaps, "target: "+t.Name,
			fmt.Sprintf("best grown (seed %d)\nlikeness %.1f, exact overlap %.2f", b.seed, b.score, b.exact))
	}
	contactSheet(rowIms, rowCaps, 2, filepath.Join(*out, "flakes.png"))

	var refIms []image.Image
	var refCaps []string
	for _, k := range known {
		s := sized(k.s, 30)
		c := Grow(s)
		refIms = append(refIms, drawMask(c.Ice))
		refCaps = append(refCaps, fmt.Sprintf("%s\nb %.2f  g %.4f  a %.1f\n%d steps, fill %.2f", k.name, s.Beta, s.Gamma, s.Alpha, s.Steps, c.Fill()))
	}
	contactSheet(refIms, refCaps, len(refIms), filepath.Join(*out, "known.png"))

	writeReadme(filepath.Join(*out, "README.md"), all, *gens, *nSeeds, total)
	fmt.Printf("contact sheets and README in %s (%.0f s in all)\n", *out, total)
}

func count(m []bool) int {
	n := 0
	for _, v := range m {
		if v {
			n++
		}
	}
	return n
}

func best(xs []outcome) outcome {
	b := xs[0]
	for _, o := range xs[1:] {
		if o.score > b.score {
			b = o
		}
	}
	return b
}

// readRun takes the best result from a finished run folder: its numbers
// from best.json, its settings from the review packet's line for them.
func readRun(dir string) outcome {
	raw, err := os.ReadFile(filepath.Join(dir, "best.json"))
	must(err)
	var b struct {
		Score       float64
		Measures    map[string]float64
		Checks      map[string]bool
		Generations int
	}
	must(json.Unmarshal(raw, &b))
	packet, err := os.ReadFile(filepath.Join(dir, "review.md"))
	must(err)
	const mark = "settings as JSON: "
	at := strings.Index(string(packet), mark)
	if at < 0 {
		panic("no settings line in " + filepath.Join(dir, "review.md"))
	}
	line, _, _ := strings.Cut(string(packet)[at+len(mark):], "\n")
	var g Genome
	must(json.Unmarshal([]byte(line), &g))
	return outcome{g: g, score: b.Score, exact: b.Measures["exact overlap"], checks: b.Checks, gens: b.Generations}
}

func writeReadme(path string, all map[string][]outcome, gens, nSeeds int, total float64) {
	var w strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&w, format+"\n", a...) }
	p("# Results: the snowflake example")
	p("")
	p("Written by `go run .` in `example/snowflake`. Every number here comes from that run;")
	p("likeness is a model score (100 times the overlap of the blurred masks), not a")
	p("measurement of real snow.")
	p("")
	p("The run: %d targets, %d searches each (seeds 1 to %d), %d generations of 64 per search,",
		len(targets), nSeeds, nSeeds, gens)
	p("on %d cores (%s/%s). It took %.0f seconds in all.", runtime.NumCPU(), runtime.GOOS, runtime.GOARCH, total)
	p("")
	p("![best flake beside each target](flakes.png)")
	p("")
	p("In the per-target sheets the grown flake is laid over the target, turned the way it")
	p("matches best: white where both have ice, blue where ice grew that the target lacks,")
	p("pink where the target has ice that did not grow.")
	for _, t := range targets {
		p("")
		p("## %s", t.Name)
		p("")
		p("Target: %s.", t.What)
		p("")
		p("![%s](%s.png)", t.Name, t.Name)
		p("")
		p("| seed | likeness | exact overlap | humidity beta | surface vapour gamma | diffusion alpha | steps run | seed shape | kind grown | checks | seconds |")
		p("|---|---|---|---|---|---|---|---|---|---|---|")
		for _, o := range all[t.Name] {
			p("| %d | %.1f | %.2f | %.3f | %.5f | %.2f | %d | %s | %s | %s | %.0f |",
				o.seed, o.score, o.exact, o.g.Beta, o.g.Gamma, o.g.Alpha, o.crystal.Steps, o.g.Seed,
				kind(o.crystal), checkText(o.checks), o.seconds)
		}
	}
	p("")
	p("## Known settings")
	p("")
	p("The reference designs: settings that give each kind of crystal, grown to about the")
	p("targets' size. They are yardsticks, never starts.")
	p("")
	p("![known settings](known.png)")
	must(os.WriteFile(path, []byte(w.String()), 0o644))
}

func checkText(c map[string]bool) string {
	var failed []string
	for k, v := range c {
		if !v {
			failed = append(failed, k)
		}
	}
	if len(failed) == 0 {
		return "all pass"
	}
	return "fails: " + strings.Join(failed, ", ")
}
