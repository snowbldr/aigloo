#!/usr/bin/env bash
# Checks the feature ledger (docs/ledger.md, or GUARD_LEDGER): every row has a
# known state and a date to look again, and parked or dropped rows say why.
# A malformed row blocks the commit; rows past their date are reported and
# never block, until someone acts on them, re-dates them with a reason, or
# drops them.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)"
LEDGER="${GUARD_LEDGER:-docs/ledger.md}"
[ -f "$LEDGER" ] || exit 0
today="$(date -u +%Y-%m-%d)"
awk -F'|' -v today="$today" -v file="$LEDGER" '
  /^## Tracked rows/ { inside = 1; next }
  /^## / && inside { inside = 0 }
  !inside || !/^\|/ { next }
  /^\|[-| ]+\|$/ { next }
  {
    for (i = 2; i < NF; i++) { gsub(/^ +| +$/, "", $i) }
    if ($2 == "Feature") next
    if (NF != 9) { printf "ledger: %s: row \"%s\" has %d columns, not 7\n", file, $2, NF - 2; bad = 1; next }
    state = $4; cond = $7; look = $8
    if (state !~ /^(asked|building|built-off|live|parked|dropped)$/) {
      printf "ledger: %s: \"%s\" has state \"%s\"; use asked, building, built-off, live, parked or dropped\n", file, $2, state; bad = 1
    }
    if (look !~ /^[0-9]{4}-[0-9]{2}-[0-9]{2}$/) { printf "ledger: %s: \"%s\" needs a look-again date (YYYY-MM-DD)\n", file, $2; bad = 1 }
    else if (look < today) { printf "ledger: overdue since %s: %s (next: %s)\n", look, $2, $6 }
    if ((state == "parked" || state == "dropped") && cond == "") { printf "ledger: %s: \"%s\" is %s with no reason\n", file, $2, state; bad = 1 }
  }
  END { exit bad }
' "$LEDGER"
