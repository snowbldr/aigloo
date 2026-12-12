package encounter

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// testdataDir finds the shared goldens. ENCOUNTER_TESTDATA wins; otherwise
// the bundled layout (../testdata) and then a repo layout where the shell
// helper owns the goldens (../../../scripts/lib/testdata) are tried.
func testdataDir(t *testing.T) string {
	t.Helper()
	candidates := []string{os.Getenv("ENCOUNTER_TESTDATA"),
		filepath.Join("..", "testdata"),
		filepath.Join("..", "..", "..", "scripts", "lib", "testdata")}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if fi, err := os.Stat(c); err == nil && fi.IsDir() {
			return c
		}
	}
	t.Fatal("encounter goldens not found; set ENCOUNTER_TESTDATA")
	return ""
}

func golden(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(testdataDir(t), name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

type exitCall struct{ code int }

func capture(t *testing.T, narrate bool, run func()) (out string, code int) {
	t.Helper()
	var buf bytes.Buffer
	Out = &buf
	code = -1
	Exit = func(c int) { code = c; panic(exitCall{c}) }
	Sleep = func(time.Duration) {}
	SetNarrate(narrate)
	defer func() {
		Out = os.Stdout
		Exit = os.Exit
		Sleep = time.Sleep
		if r := recover(); r != nil {
			if _, ok := r.(exitCall); !ok {
				panic(r)
			}
		}
		out = buf.String()
	}()
	run()
	return buf.String(), code
}

// scenario mirrors testdata/scenario.sh and testdata/scenario.mjs.
func scenario() {
	Begin("demo.sh")
	Cast("forge_image")
	Hit("The forge glows. 14 layers cached, 2 rebuilt.")
	Cast("push_image", "remote-host")
	Hit("The image sails to the registry. 512 MB cross the water.", "digest sha256:abc123")
	Cast("wait_for_readiness", "remote-host")
	Save(false, "readiness", "The webserver does not answer.", "connection refused")
	Respond("rollback_webserver.sh", "you failed a readiness check")
	Hit("The previous container rises again. Health returns.")
	Cast("diff_config")
	Miss("The config drifts from the plan.", 1, ErrDetail(errors.New("--- want\n+++ got\n-replicas: 2\n+replicas: 1")))
	Rest(0, "letting the dust settle")
	End(1)
}

func critScenario() {
	Begin("demo.sh")
	Cast("open_portal", "remote-host")
	Crit("The portal collapses.", 3, "ssh: connect to host remote-host port 22: Connection refused")
}

func TestScenarioMatchesGoldens(t *testing.T) {
	cases := []struct {
		name    string
		narrate bool
		run     func()
		golden  string
		code    int
	}{
		{"narrated", true, scenario, "encounter_narrated.txt", 1},
		{"plain", false, scenario, "encounter_plain.txt", 1},
		{"crit narrated", true, critScenario, "encounter_crit_narrated.txt", 3},
		{"crit plain", false, critScenario, "encounter_crit_plain.txt", 3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, code := capture(t, c.narrate, c.run)
			if want := golden(t, c.golden); out != want {
				t.Errorf("output differs from %s\n--- want\n%s--- got\n%s", c.golden, want, out)
			}
			if code != c.code {
				t.Errorf("exit code: want %d, got %d", c.code, code)
			}
		})
	}
}

func TestOpenCastIsAnError(t *testing.T) {
	_, code := capture(t, true, func() {
		Begin("demo.sh")
		Cast("one")
		Cast("two")
	})
	if code != 70 {
		t.Errorf("want exit 70 for an unclosed cast, got %d", code)
	}
}
