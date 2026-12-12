# Encounter helpers

Three implementations of one output format. Copy the one for your language
into your repo; keep the file name so scripts and docs agree.

| Language | File | Install |
|----------|------|---------|
| bash | `encounter.sh` | Copy to `scripts/lib/encounter.sh`, then `source scripts/lib/encounter.sh` at the top of a script. |
| Node (ESM) | `encounter.js` | Copy to `scripts/lib/encounter.js`, then `import { begin, cast, hit, miss, crit, save, respond, rest, end } from './lib/encounter.js'`. |
| Go | `go/encounter.go` | Copy to `<module>/pkg/encounter/encounter.go` and change nothing; the package name is `encounter`. Optionally copy `go/encounter_test.go` too. |

Verify the copies still agree by keeping `check.sh` and `testdata/` together
(for example under `scripts/lib/`) and running `check.sh`. It finds the Go
package at `go/` next to itself; set `ENCOUNTER_GO_DIR` if your repo keeps it
elsewhere, and `ENCOUNTER_TESTDATA` if the goldens live elsewhere.

Runtime switches, identical in all three:

- Narration when stdout is a TTY, plain one-line-per-step output otherwise.
- `PLAIN=1`, `ENCOUNTER=0` or a `--plain` argument force plain mode.
- `ENCOUNTER=1` forces narration even when piped.

The rules, verbs and glossary are in `../references/encounter_format.md`.
