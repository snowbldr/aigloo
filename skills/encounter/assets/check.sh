#!/usr/bin/env bash
# Checks that the shell, Node and Go encounter helpers print byte-identical
# output by running the same scenario through each and diffing against the
# goldens in testdata/. The helpers sit next to this script and the Go package in go/. If your repo
# keeps the Go package elsewhere, set ENCOUNTER_GO_DIR (and ENCOUNTER_GO_PKG).
# Run from anywhere.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TD="$HERE/testdata"
fails=0

check() {
  # $1 label, $2 golden, $3 expected exit, then the command
  local label=$1 golden=$2 want=$3; shift 3
  local out code
  out=$("$@" 2>&1); code=$?
  if ! diff <(printf '%s\n' "$out") "$TD/$golden" >/dev/null; then
    echo "FAIL $label: output differs from $golden"
    diff <(printf '%s\n' "$out") "$TD/$golden"
    fails=$((fails + 1))
  elif [ "$code" != "$want" ]; then
    echo "FAIL $label: exit $code, want $want"
    fails=$((fails + 1))
  else
    echo "ok   $label"
  fi
}

check "shell narrated"      encounter_narrated.txt      1 env ENCOUNTER=1 bash "$TD/scenario.sh"
check "shell plain"         encounter_plain.txt         1 env PLAIN=1 bash "$TD/scenario.sh"
check "shell crit narrated" encounter_crit_narrated.txt 3 env ENCOUNTER=1 SCENARIO=crit bash "$TD/scenario.sh"
check "shell crit plain"    encounter_crit_plain.txt    3 env PLAIN=1 SCENARIO=crit bash "$TD/scenario.sh"
check "node narrated"       encounter_narrated.txt      1 env ENCOUNTER=1 node "$TD/scenario.mjs"
check "node plain"          encounter_plain.txt         1 env PLAIN=1 node "$TD/scenario.mjs"
check "node crit narrated"  encounter_crit_narrated.txt 3 env ENCOUNTER=1 SCENARIO=crit node "$TD/scenario.mjs"
check "node crit plain"     encounter_crit_plain.txt    3 env PLAIN=1 SCENARIO=crit node "$TD/scenario.mjs"

GO_DIR="${ENCOUNTER_GO_DIR:-$HERE/go}"; GO_PKG="${ENCOUNTER_GO_PKG:-./...}"
if (cd "$GO_DIR" && ENCOUNTER_TESTDATA="$TD" go test "$GO_PKG" >/dev/null 2>&1); then
  echo "ok   go (go test in $(cd "$GO_DIR" && pwd))"
else
  echo "FAIL go: go test $GO_PKG in $GO_DIR"
  (cd "$GO_DIR" && ENCOUNTER_TESTDATA="$TD" go test "$GO_PKG")
  fails=$((fails + 1))
fi

if [ "$fails" = "0" ]; then echo "all helpers agree"; else echo "$fails failure(s)"; exit 1; fi
