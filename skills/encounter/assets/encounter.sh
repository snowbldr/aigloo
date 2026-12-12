#!/usr/bin/env bash
# encounter.sh: the shared output helper for operator shell scripts.
# See references/encounter_format.md (bundled with the encounter skill) for the rules.
#
# Usage:
#   source scripts/lib/encounter.sh
#   begin my_script.sh
#   cast build_image [target]
#   hit "The forge glows. 14 layers cached." [exit_code] [detail]
#   miss "The spell fizzles." [exit_code] [detail]
#   crit "The party falls." [exit_code] [detail]      # prints, ends, exits
#   save pass|fail <check> "DM line" [detail]
#   respond rollback.sh "you failed a readiness check"
#   rest <seconds> "why"
#   end [exit_code]
#
# Narration is printed when stdout is a TTY. Plain one-line-per-step output
# is printed when stdout is piped, when PLAIN=1, when ENCOUNTER=0, or when the
# script was passed --plain. ENCOUNTER=1 forces narration even when piped.
# Never echo narration by hand; every line comes from these functions so the
# three helpers (shell, Go, Node) stay byte-identical.

_ENC_SCRIPT=""
_ENC_OPEN=""
_ENC_REASON=""
_ENC_TARGET=""
_ENC_START=0
_ENC_CAST=0
_ENC_HIT=0
_ENC_MISS=0
_ENC_NARRATE=1

_enc_mode() {
  if [ "${ENCOUNTER:-}" = "1" ]; then _ENC_NARRATE=1; return 0; fi
  if [ "${ENCOUNTER:-}" = "0" ] || [ "${PLAIN:-}" = "1" ]; then _ENC_NARRATE=0; return 0; fi
  local a
  for a in "$@"; do
    if [ "$a" = "--plain" ]; then _ENC_NARRATE=0; return 0; fi
  done
  if [ -t 1 ]; then _ENC_NARRATE=1; else _ENC_NARRATE=0; fi
}
_enc_mode "$@"

_enc_fail() {
  printf 'encounter: %s\n' "$1" >&2
  exit 70
}

_enc_dur() {
  local secs=$(( $(date +%s) - _ENC_START ))
  if [ "$secs" -lt 60 ]; then
    printf '%ss' "$secs"
  else
    printf '%sm%ss' "$((secs / 60))" "$((secs % 60))"
  fi
}

_enc_line() {
  printf '%-8s%s\n' "$1" "$2"
}

_enc_first_line() {
  printf '%s' "${1%%$'\n'*}"
}

_enc_detail() {
  # Prints a multi-line detail block indented under the DM line (narrated)
  # or under the step line (plain). Single-line detail on a failure is only
  # shown in the ROLL meta, so it is skipped here.
  local detail=$1 failing=$2 indent
  [ -z "$detail" ] && return 0
  if [ "$failing" = "1" ] && [ "$detail" = "$(_enc_first_line "$detail")" ]; then
    return 0
  fi
  if [ "$_ENC_NARRATE" = "1" ]; then indent="        "; else indent="  "; fi
  while IFS= read -r line || [ -n "$line" ]; do
    printf '%s%s\n' "$indent" "$line"
  done <<< "$detail"
}

_enc_open() {
  if [ -n "$_ENC_OPEN" ]; then
    _enc_fail "cast $_ENC_OPEN was never closed before $1"
  fi
  _ENC_OPEN=$1
  _ENC_TARGET=${2:-}
  _ENC_REASON=${3:-}
  _ENC_START=$(date +%s)
  _ENC_CAST=$((_ENC_CAST + 1))
}

_enc_close() {
  # $1 roll word (narrated), $2 plain word, $3 DM line, $4 meta, $5 detail, $6 failing
  if [ -z "$_ENC_OPEN" ]; then
    _enc_fail "$1 called with no open cast"
  fi
  if [ "$_ENC_NARRATE" = "1" ]; then
    _enc_line "DM" "$3"
    _enc_detail "$5" "$6"
    _enc_line "ROLL" "$1 ($4)"
  else
    local step="$_ENC_OPEN"
    [ -n "$_ENC_TARGET" ] && step="$step on $_ENC_TARGET"
    [ -n "$_ENC_REASON" ] && step="$step (because: $_ENC_REASON)"
    printf '[%s] %s ... %s (%s)\n' "$_ENC_SCRIPT" "$step" "$2" "$4"
    _enc_detail "$5" "$6"
  fi
  _ENC_OPEN=""
  _ENC_TARGET=""
  _ENC_REASON=""
}

_enc_meta() {
  # $1 head (exit N or check name), $2 detail, $3 failing
  local meta="$1, $(_enc_dur)"
  if [ "$3" = "1" ] && [ -n "$2" ]; then
    meta="$meta, $(_enc_first_line "$2")"
  fi
  printf '%s' "$meta"
}

begin() {
  _ENC_SCRIPT=$1
  _ENC_OPEN=""
  _ENC_CAST=0
  _ENC_HIT=0
  _ENC_MISS=0
  if [ "$_ENC_NARRATE" = "1" ]; then
    printf '=== ENCOUNTER: %s ===\n' "$1"
  fi
}

cast() {
  _enc_open "$1" "${2:-}" ""
  if [ "$_ENC_NARRATE" = "1" ]; then
    if [ -n "${2:-}" ]; then
      _enc_line "PLAYER" "I cast $1 on $2."
    else
      _enc_line "PLAYER" "I cast $1."
    fi
  fi
}

respond() {
  _enc_open "$1" "" "$2"
  if [ "$_ENC_NARRATE" = "1" ]; then
    _enc_line "PLAYER" "In response, I cast $1, because $2."
  fi
}

hit() {
  local code=${2:-0} detail=${3:-}
  _ENC_HIT=$((_ENC_HIT + 1))
  _enc_close "hit" "ok" "$1" "$(_enc_meta "exit $code" "$detail" 0)" "$detail" 0
}

miss() {
  local code=${2:-1} detail=${3:-}
  _ENC_MISS=$((_ENC_MISS + 1))
  _enc_close "miss" "miss" "$1" "$(_enc_meta "exit $code" "$detail" 1)" "$detail" 1
}

crit() {
  local code=${2:-1} detail=${3:-}
  _ENC_MISS=$((_ENC_MISS + 1))
  _enc_close "critical miss" "FAIL" "$1" "$(_enc_meta "exit $code" "$detail" 1)" "$detail" 1
  end "$code"
}

save() {
  # save pass|fail <check> "DM line" [detail]
  local result=$1 check=$2 dm=$3 detail=${4:-}
  case "$result" in
    pass)
      _ENC_HIT=$((_ENC_HIT + 1))
      _enc_close "saving throw passed" "check passed" "$dm" "$(_enc_meta "$check" "$detail" 0)" "$detail" 0
      ;;
    fail)
      _ENC_MISS=$((_ENC_MISS + 1))
      _enc_close "saving throw failed" "check failed" "$dm" "$(_enc_meta "$check" "$detail" 1)" "$detail" 1
      ;;
    *) _enc_fail "save expects pass or fail, got '$result'" ;;
  esac
}

rest() {
  local secs=$1 reason=$2
  if [ -n "$_ENC_OPEN" ]; then
    _enc_fail "rest called while cast $_ENC_OPEN is open"
  fi
  if [ "$_ENC_NARRATE" = "1" ]; then
    _enc_line "PLAYER" "I rest for ${secs}s, because $reason."
  else
    printf '[%s] rest %ss: %s\n' "$_ENC_SCRIPT" "$secs" "$reason"
  fi
  sleep "$secs"
}

end() {
  local code=${1:-0} verdict
  if [ -n "$_ENC_OPEN" ]; then
    _enc_fail "end called while cast $_ENC_OPEN is open"
  fi
  if [ "$code" = "0" ]; then verdict="the party is victorious"; else verdict="the party retreats"; fi
  if [ "$_ENC_NARRATE" = "1" ]; then
    printf '=== ENCOUNTER ENDS: %s. %s cast, %s hit, %s miss. exit %s ===\n' \
      "$verdict" "$_ENC_CAST" "$_ENC_HIT" "$_ENC_MISS" "$code"
  else
    printf '[%s] done. %s cast, %s hit, %s miss. exit %s\n' \
      "$_ENC_SCRIPT" "$_ENC_CAST" "$_ENC_HIT" "$_ENC_MISS" "$code"
  fi
  exit "$code"
}
