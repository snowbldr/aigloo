package evolve_test

// End to end on the example problem: builds example/paths and runs every
// command. Takes about half a minute.
//
//	go test ./...

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var bin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "evolve-test")
	if err != nil {
		panic(err)
	}
	bin = filepath.Join(dir, "paths")
	if out, err := exec.Command("go", "build", "-o", bin, "./example/paths").CombinedOutput(); err != nil {
		panic(fmt.Sprintf("build: %v\n%s", err, out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func tool(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	cmd := exec.Command(bin, args...)
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out.String())
	}
	return out.String()
}

type best struct {
	Score  float64
	Terms  map[string]float64
	Checks map[string]bool
}

func bestOf(t *testing.T, dir string) best {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "best.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got best
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func has(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Errorf("missing %q in:\n%s", p, text)
		}
	}
}

func exists(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("missing %s", p)
		}
	}
}

func allPass(c map[string]bool) bool {
	for _, v := range c {
		if !v {
			return false
		}
	}
	return true
}

// keptEverything: refinement never loses a check the input passed or a
// kept term.
func keptEverything(t *testing.T, before, after best) {
	t.Helper()
	for k, v := range before.Checks {
		if v && !after.Checks[k] {
			t.Errorf("refinement lost check %q", k)
		}
	}
	if after.Terms["links"] < before.Terms["links"] {
		t.Errorf("refinement lowered links: %v -> %v", before.Terms["links"], after.Terms["links"])
	}
}

func TestEndToEnd(t *testing.T) {
	out := t.TempDir()
	p := func(parts ...string) string { return filepath.Join(append([]string{out}, parts...)...) }

	has(t, tool(t, "probe", "-o", out), "probe: ok")
	exists(t, p("probe_start.png"))

	sheet := tool(t, "rules", "-o", p("rules"))
	has(t, sheet, "Hard limits", "first sheet")
	if strings.Contains(sheet, "PROBLEM") {
		t.Errorf("rules sheet has problems:\n%s", sheet)
	}
	has(t, tool(t, "rules", "-o", p("rules")), "(0 changes marked)")

	has(t, tool(t, "refs", "-o", p("refs"), "--note", "first"), "ring: score 149.8", "spine: score 149.7",
		"hub: score 149.5", "everything: score 100", "gates only: score 63.24")
	has(t, tool(t, "refs", "-o", p("refs")), "ranking unchanged")

	// the same seed and generation count give the same run, and a resumed
	// run ends where an unbroken one does
	tool(t, "run", "--gens", "60", "--seed", "5", "-o", p("a"))
	tool(t, "run", "--gens", "30", "--seed", "5", "-o", p("b"))
	tool(t, "run", "--gens", "60", "--seed", "5", "-o", p("b"), "--resume")
	if a, b := bestOf(t, p("a")), bestOf(t, p("b")); a.Score != b.Score {
		t.Errorf("resumed run differs: %v against %v", b.Score, a.Score)
	}
	for _, name := range []string{"best.png", "filmstrip.png", "top.png", "log.txt", "lineage.jsonl",
		"events.jsonl", "summary.txt", "review.md"} {
		exists(t, p("a", name))
	}

	// a search from noise beats the starts and reaches a valid design
	text := tool(t, "run", "--gens", "500", "--seed", "1", "-o", p("c"))
	if got := bestOf(t, p("c")); got.Score <= 145 || !allPass(got.Checks) {
		t.Errorf("weak result: %+v", got)
	}
	has(t, text, "stall breaker sprinkle: fired")
	packet, _ := os.ReadFile(p("c", "review.md"))
	has(t, string(packet), "## Flags", "## Questions for the user", "## Rules in force", "settling:",
		"finer model:", "start kind 'noise_sparse' died out")

	// the control switch turns the breakers off
	has(t, tool(t, "run", "--gens", "500", "--seed", "1", "--no-breakers", "-o", p("d")), "stall breakers: none fired")

	tool(t, "sprints", "--n", "2", "--gens", "60", "-o", p("s"))
	exists(t, p("s", "sprints.png"))
	seeded := tool(t, "run", "--seed-from", p("s"), "--gens", "20", "-o", p("long"))
	has(t, seeded, "gen0 kind seed:s00")
	if l, s0, s1 := bestOf(t, p("long")), bestOf(t, p("s", "s00")), bestOf(t, p("s", "s01")); l.Score < max(s0.Score, s1.Score) {
		t.Errorf("seeded run lost ground: %v against %v and %v", l.Score, s0.Score, s1.Score)
	}

	has(t, tool(t, "rescore", p("s"), p("long")), "changed place")

	// two passes in one go: the rough search, then refinement of its best,
	// which works on another description (straight runs) of the same design
	tool(t, "run", "--gens", "60", "--seed", "5", "--refine", "0.1", "-o", p("two"))
	exists(t, p("two", "refined", "before_after.png"), p("two", "refined", "refined_genome.json"))
	keptEverything(t, bestOf(t, p("two")), bestOf(t, p("two", "refined")))

	tool(t, "refine", p("a"), "--gens", "300", "-o", p("r"))
	before, after := bestOf(t, p("a")), bestOf(t, p("r"))
	keptEverything(t, before, after)
	count := func(c map[string]bool) (n int) {
		for _, v := range c {
			if v {
				n++
			}
		}
		return n
	}
	if count(after.Checks) < count(before.Checks) {
		t.Errorf("refinement passes fewer checks: %v against %v", after.Checks, before.Checks)
	}

	has(t, tool(t, "show", p("c")), "lineage of the best")
}
