# Operator script output: the encounter format

Multi-step scripts that a human runs in a terminal print their progress as a
Dungeons and Dragons combat transcript. The script is the player character,
the systems it touches (hosts, APIs, databases, test runners) are the Dungeon
Master, and each step is a spell. The format is fixed so every script reads
like the same game, and so the log stays greppable.

Three helpers ship with this skill under `assets/`: `encounter.sh` (bash),
`encounter.js` (Node, ESM) and `go/encounter.go` (Go). They print
byte-identical output, and `assets/check.sh` proves it against the goldens in
`assets/testdata/`. Copy the helper for your language into the repo (see
`assets/README.md`) and call it from your scripts. Never print narration by
hand.

## When to use it

Use the encounter format for:

- Deploy, rollback and restore scripts.
- Command-line tools a person runs by hand: backfills, audits, sweeps,
  calibrations, one-off maintenance.
- Any multi-step script where a human watches the terminal.

Do not use it for:

- Service and daemon logs. Those are read by log tooling, not by a person at
  a keyboard.
- Any output meant for a pipe: JSON, CSV, tables, ids on stdout for xargs.
- Test runners and test output.
- Git hooks and single-step wrappers. One command is not an encounter.
- stderr. Raw error text always goes to stderr unchanged so it can be
  grepped and pasted into an issue.

Plain mode is automatic when stdout is not a TTY, when `PLAIN=1` or
`ENCOUNTER=0` is set, or when the script is passed `--plain`. In plain mode
the same helper prints one conventional line per step
(`[deploy.sh] run_tests ... ok (exit 0, 1m12s)`). CI logs and cron output
are therefore never narrated. `ENCOUNTER=1` forces narration when piped,
which the golden tests use.

## The verbs

The three helpers expose the same verbs:

| Shell | Go | Meaning |
|-------|----|---------|
| `begin <script>` | `Begin(script)` | Opens the encounter. Prints the header. |
| `cast <step> [target]` | `Cast(step, target...)` | Declares a step. `step` is the real function or command name, verbatim. `target` is the host, service, database or table. |
| `respond <step> <reason>` | `Respond(step, reason)` | Declares a retry, fallback or rollback step. `reason` is the previous miss. |
| `hit <dm> [exit] [detail]` | `Hit(dm, detail...)` | Closes the open cast as a success. |
| `miss <dm> [exit] [detail]` | `Miss(dm, code, detail...)` | Closes it as a failure the script survives. |
| `crit <dm> [exit] [detail]` | `Crit(dm, code, detail...)` | Closes it as a fatal failure, prints the tally, exits with the code. |
| `save pass\|fail <check> <dm> [detail]` | `Save(pass, check, dm, detail...)` | Closes a check or wait step (readiness, health, lint, dry-run diff). |
| `rest <seconds> <reason>` | `Rest(d, reason)` | A deliberate sleep. Not allowed inside a cast. |
| `end [exit]` | `End(code)` | Prints the tally and exits with the code (default 0). |

Node mirrors the shell signatures (`hit(dm, code = 0, detail = '')`,
`save('pass' | 'fail', check, dm, detail)`), and `rest` is async.

Every cast is closed by exactly one of `hit`, `miss`, `crit` or `save`
before the next cast. The helper exits 70 if a cast is left open, if a close
is called with no open cast, or if `rest` or `end` is called mid-cast, so a
protocol mistake is caught on the first run rather than in review.

`detail` is optional raw output for the step (an error string, a diff, a
digest). A single-line detail on a failure appears only in the ROLL meta.
Multi-line detail is printed verbatim, indented, under the DM line, and its
first line goes in the ROLL meta on a failure.

## The transcript

Three speaker labels, padded to eight columns, always in this order per step:

```
=== ENCOUNTER: deploy.sh ===
PLAYER  I cast run_tests.
DM      The fast tests answer the summons. 48 pass.
ROLL    hit (exit 0, 1m12s)
PLAYER  I cast sync_env on prod-1.
DM      Three keys cross the water and land in .env.
ROLL    hit (exit 0, 3s)
PLAYER  I cast wait_for_readiness on prod-1.
DM      The webserver does not answer.
ROLL    saving throw failed (readiness, 60s, connection refused)
PLAYER  In response, I cast rollback_webserver.sh, because you failed a readiness check.
DM      The previous container rises again. Health returns.
ROLL    hit (exit 0, 8s)
=== ENCOUNTER ENDS: the party retreats. 4 cast, 3 hit, 1 miss. exit 1 ===
```

Rules for each line:

- PLAYER is one of "I cast <step>", "In response, I cast <step>, because
  <reason>" or "I rest for <n>s, because <reason>". An optional " on
  <target>" follows the step. Nothing else ever appears on a PLAYER line.
- DM is one sentence, present tense, under 100 characters, and carries the
  real numbers and ids from the step's output (counts, durations, record
  ids, hosts). It is written by the script author at the call site, so it
  is the one place for flavour. Keep the flavour and the facts in the same
  sentence.
- ROLL is one of `hit`, `miss`, `critical miss`, `saving throw passed`,
  `saving throw failed`, followed by the meta in parentheses. For a hit or a
  miss the meta starts with the exit code; for a saving throw it starts with
  the check name. Then the duration, then the first line of the error if the
  step failed.
- The closing line is "the party is victorious" on exit 0 and "the party
  retreats" otherwise, followed by the tally and the exit code.

## Glossary

Only these terms are used. Do not invent new ones.

- cast: run a step.
- hit: the step succeeded.
- miss: the step failed and the script continues (retry, fallback, rollback).
- critical miss: the step failed and the script aborts.
- saving throw: a check or wait, not an action. Passed or failed.
- rest: a sleep, with the duration and why.
- in response: any step taken because of a miss or a failed saving throw.
- the party: the script and whatever it is deploying or repairing.
- DM: the world answering back. The DM never lies and never guesses.

## Honesty

- The dice are real. A ROLL line reflects the actual exit code or check
  result. A DM line only reports what the output said.
- Every number on a DM line comes from the step's real output. Never
  decorate with invented counts.
- Failure text is never softened or paraphrased away. The raw message goes
  in `detail`, and to stderr.
- No em dashes, no bold, no emoji on any line.

## A reference conversion

A small idempotent script, before:

```bash
#!/usr/bin/env bash
echo "Installing git hooks..."
if [ ! -d .git ]; then
  echo "Error: .git not found. Run from the project root."
  exit 1
fi
cp scripts/pre-commit.sh .git/hooks/pre-commit
chmod +x .git/hooks/pre-commit
echo "Pre-commit hook installed."
```

After:

```bash
#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"
source scripts/lib/encounter.sh

begin install_hooks.sh

cast find_git_root
if [ -d .git ]; then
  hit "The party stands in the project root. .git is here."
else
  crit "There is no .git here. The party is lost." 1 "run this script from the project root, not from $PWD"
fi

cast install_pre_commit .git/hooks
if out=$(cp scripts/pre-commit.sh .git/hooks/pre-commit 2>&1 && chmod +x .git/hooks/pre-commit 2>&1); then
  hit "The pre-commit hook takes its place. Tests now guard every commit."
else
  crit "The hook will not take." $? "$out"
fi

cast verify_pre_commit .git/hooks
if cmp -s scripts/pre-commit.sh .git/hooks/pre-commit && [ -x .git/hooks/pre-commit ]; then
  save pass hook_matches "The installed hook matches the source and is executable."
else
  save fail hook_matches "The installed hook does not match the source." "$(cmp scripts/pre-commit.sh .git/hooks/pre-commit 2>&1 || true)"
  end 1
fi

end 0
```

Which prints, in a terminal:

```
=== ENCOUNTER: install_hooks.sh ===
PLAYER  I cast find_git_root.
DM      The party stands in the project root. .git is here.
ROLL    hit (exit 0, 0s)
PLAYER  I cast install_pre_commit on .git/hooks.
DM      The pre-commit hook takes its place. Tests now guard every commit.
ROLL    hit (exit 0, 0s)
PLAYER  I cast verify_pre_commit on .git/hooks.
DM      The installed hook matches the source and is executable.
ROLL    saving throw passed (hook_matches, 0s)
=== ENCOUNTER ENDS: the party is victorious. 3 cast, 3 hit, 0 miss. exit 0 ===
```

And piped, the same run:

```
[install_hooks.sh] find_git_root ... ok (exit 0, 0s)
[install_hooks.sh] install_pre_commit on .git/hooks ... ok (exit 0, 0s)
[install_hooks.sh] verify_pre_commit on .git/hooks ... check passed (hook_matches, 0s)
[install_hooks.sh] done. 3 cast, 3 hit, 0 miss. exit 0
```

The Go form of the same steps:

```go
encounter.Begin("backfill")
encounter.Cast("load_rows", "table orders")
rows, err := loadRows(ctx)
if err != nil {
	encounter.Crit("The archive will not open.", 1, encounter.ErrDetail(err))
}
encounter.Hit(fmt.Sprintf("%d rows step out of the archive.", len(rows)))
encounter.End(0)
```
