// Package encounter is the shared output helper for operator Go tools.
// See references/encounter_format.md (bundled with the encounter skill) for
// the rules. It prints byte-identical output to encounter.sh and
// encounter.js.
//
// Narration is printed when stdout is a TTY. Plain one-line-per-step output
// is printed when stdout is piped, when PLAIN=1, when ENCOUNTER=0, or when
// the tool was passed --plain. ENCOUNTER=1 forces narration even when piped.
// Never print narration by hand; every line comes from this package.
package encounter

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// Out, Exit, Now and Sleep are package variables so tests can capture output
// and intercept exits without a real clock or sleep.
var (
	Out   io.Writer = os.Stdout
	Exit            = os.Exit
	Now             = time.Now
	Sleep           = time.Sleep
)

var st struct {
	script, open, target, reason string
	start                        time.Time
	cast, hit, miss              int
	narrate                      bool
}

func init() {
	st.narrate = detect(os.Args[1:])
}

func detect(args []string) bool {
	switch os.Getenv("ENCOUNTER") {
	case "1":
		return true
	case "0":
		return false
	}
	if os.Getenv("PLAIN") == "1" {
		return false
	}
	for _, a := range args {
		if a == "--plain" {
			return false
		}
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// SetNarrate overrides TTY detection. Tests use it; tools should not.
func SetNarrate(b bool) { st.narrate = b }

// ErrDetail turns an error into a detail string, empty for nil.
func ErrDetail(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func fail(msg string) {
	fmt.Fprintf(os.Stderr, "encounter: %s\n", msg)
	Exit(70)
}

func dur() string {
	secs := int(Now().Sub(st.start).Seconds())
	if secs < 60 {
		return fmt.Sprintf("%ds", secs)
	}
	return fmt.Sprintf("%dm%ds", secs/60, secs%60)
}

func line(label, text string) {
	fmt.Fprintf(Out, "%-8s%s\n", label, text)
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func printDetail(detail string, failing bool) {
	if detail == "" {
		return
	}
	if failing && detail == firstLine(detail) {
		return
	}
	indent := "  "
	if st.narrate {
		indent = "        "
	}
	for _, l := range strings.Split(strings.TrimSuffix(detail, "\n"), "\n") {
		fmt.Fprintf(Out, "%s%s\n", indent, l)
	}
}

func open(step, target, reason string) {
	if st.open != "" {
		fail(fmt.Sprintf("cast %s was never closed before %s", st.open, step))
	}
	st.open, st.target, st.reason = step, target, reason
	st.start = Now()
	st.cast++
}

func meta(head, detail string, failing bool) string {
	m := head + ", " + dur()
	if failing && detail != "" {
		m += ", " + firstLine(detail)
	}
	return m
}

func closeCast(roll, plain, dm, meta, detail string, failing bool) {
	if st.open == "" {
		fail(roll + " called with no open cast")
	}
	if st.narrate {
		line("DM", dm)
		printDetail(detail, failing)
		line("ROLL", roll+" ("+meta+")")
	} else {
		step := st.open
		if st.target != "" {
			step += " on " + st.target
		}
		if st.reason != "" {
			step += " (because: " + st.reason + ")"
		}
		fmt.Fprintf(Out, "[%s] %s ... %s (%s)\n", st.script, step, plain, meta)
		printDetail(detail, failing)
	}
	st.open, st.target, st.reason = "", "", ""
}

func joinDetail(detail []string) string { return strings.Join(detail, "\n") }

// Begin opens the encounter and prints the header.
func Begin(script string) {
	st.script = script
	st.open = ""
	st.cast, st.hit, st.miss = 0, 0, 0
	if st.narrate {
		fmt.Fprintf(Out, "=== ENCOUNTER: %s ===\n", script)
	}
}

// Cast declares a step. step is the real function or command name. An
// optional target names the host, service, database or table it acts on.
func Cast(step string, target ...string) {
	t := ""
	if len(target) > 0 {
		t = target[0]
	}
	open(step, t, "")
	if st.narrate {
		if t != "" {
			line("PLAYER", "I cast "+step+" on "+t+".")
		} else {
			line("PLAYER", "I cast "+step+".")
		}
	}
}

// Respond declares a retry, fallback or rollback step taken because of a
// previous miss or failed saving throw.
func Respond(step, reason string) {
	open(step, "", reason)
	if st.narrate {
		line("PLAYER", "In response, I cast "+step+", because "+reason+".")
	}
}

// Hit closes the open cast as a success. Detail lines, if any, are printed
// verbatim under the DM line.
func Hit(dm string, detail ...string) {
	d := joinDetail(detail)
	st.hit++
	closeCast("hit", "ok", dm, meta("exit 0", d, false), d, false)
}

// Miss closes the open cast as a failure the tool survives.
func Miss(dm string, code int, detail ...string) {
	d := joinDetail(detail)
	st.miss++
	closeCast("miss", "miss", dm, meta(fmt.Sprintf("exit %d", code), d, true), d, true)
}

// Crit closes the open cast as a fatal failure, ends the encounter and exits
// with code.
func Crit(dm string, code int, detail ...string) {
	d := joinDetail(detail)
	st.miss++
	closeCast("critical miss", "FAIL", dm, meta(fmt.Sprintf("exit %d", code), d, true), d, true)
	End(code)
}

// Save closes the open cast as a check or wait (readiness, health, lint,
// dry-run diff) that passed or failed.
func Save(pass bool, check, dm string, detail ...string) {
	d := joinDetail(detail)
	if pass {
		st.hit++
		closeCast("saving throw passed", "check passed", dm, meta(check, d, false), d, false)
		return
	}
	st.miss++
	closeCast("saving throw failed", "check failed", dm, meta(check, d, true), d, true)
}

// Rest sleeps for d and says why. It may not be called inside a cast.
func Rest(d time.Duration, reason string) {
	if st.open != "" {
		fail("rest called while cast " + st.open + " is open")
	}
	secs := int(d.Seconds())
	if st.narrate {
		line("PLAYER", fmt.Sprintf("I rest for %ds, because %s.", secs, reason))
	} else {
		fmt.Fprintf(Out, "[%s] rest %ds: %s\n", st.script, secs, reason)
	}
	Sleep(d)
}

// End prints the tally and exits with code. 0 is a victory.
func End(code int) {
	if st.open != "" {
		fail("end called while cast " + st.open + " is open")
	}
	verdict := "the party retreats"
	if code == 0 {
		verdict = "the party is victorious"
	}
	if st.narrate {
		fmt.Fprintf(Out, "=== ENCOUNTER ENDS: %s. %d cast, %d hit, %d miss. exit %d ===\n",
			verdict, st.cast, st.hit, st.miss, code)
	} else {
		fmt.Fprintf(Out, "[%s] done. %d cast, %d hit, %d miss. exit %d\n",
			st.script, st.cast, st.hit, st.miss, code)
	}
	Exit(code)
}
