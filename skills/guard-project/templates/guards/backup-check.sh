#!/usr/bin/env bash
# The backup check. It complains loudly, at every session start and every
# commit, until backups are proven to be happening and a restore has been
# drilled, or until the owner forces it quiet with a reason on record.
#
#   backup-check.sh            check; exit 1 and a loud banner when not proven
#   backup-check.sh hook       the same banner, exit 0 (session start, commits)
#   backup-check.sh status     what is on record, no banner
#   backup-check.sh confirm    run the proof command and record a fresh backup
#   backup-check.sh confirm --manual "how it was checked"
#                              record a backup checked by hand (no command)
#   backup-check.sh drill --passed "what was restored into scratch and checked"
#   backup-check.sh quiet --reason "why" [--until YYYY-MM-DD]   owner only
#   backup-check.sh unquiet
#
# Reads .guards/backups (what data, where it goes, how to prove it) and
# appends to .guards/backup-state (the record; commit it, so every clone and
# every agent sees the same answer).
set -uo pipefail
ROOT="$(git rev-parse --show-toplevel 2>/dev/null || pwd)"
CONF="$ROOT/.guards/backups"
STATE="$ROOT/.guards/backup-state"
COMMON_DIR="$(git rev-parse --git-common-dir 2>/dev/null || echo "$ROOT/.guards")"
CACHE="$COMMON_DIR/guard-backup-ok" # last time the proof command passed; not committed

conf() { # key; prints every value for that key, one per line
  [ -f "$CONF" ] || return 0
  sed -n "s/^$1:[[:space:]]*//p" "$CONF"
}
conf1() { conf "$1" | head -1; }

now() { date -u +%s; }
now_iso() { date -u +%Y-%m-%dT%H:%M:%SZ; }
today() { date -u +%Y-%m-%d; }

to_epoch() { # a time as epoch seconds or ISO 8601; prints epoch seconds or nothing
  local t="$1" f
  case "$t" in ''|*[!0-9]*) ;; *) echo "$t"; return ;; esac
  t="${t%%.*Z}"; t="${t%Z}"; t="${t%+00:00}"; t="${t%%.*}"
  if date -u -d "$t" +%s 2>/dev/null; then return; fi
  for f in '%Y-%m-%dT%H:%M:%S' '%Y-%m-%d %H:%M:%S' '%Y-%m-%dT%H:%M' '%Y-%m-%d'; do
    if date -u -j -f "$f" "$t" +%s 2>/dev/null; then return; fi
  done
}

hours_ago() { echo $(( ( $(now) - $1 ) / 3600 )); }

run_with_timeout() { # seconds, command; stdout to $OUT, stderr to $ERR
  local secs="$1" pid watcher st
  (cd "$ROOT" && bash -c "$2") > "$OUT" 2> "$ERR" &
  pid=$!
  ( sleep "$secs"; kill "$pid" 2>/dev/null ) > /dev/null 2>&1 &
  watcher=$!
  wait "$pid"; st=$?
  kill "$watcher" 2>/dev/null
  return $st
}

record() { mkdir -p "$(dirname "$STATE")"; echo "$*" >> "$STATE"; }

# ---- What is on record --------------------------------------------------------
last_line() { [ -f "$STATE" ] && grep "^$1 " "$STATE" | tail -1; }

quiet_line() { # the quiet in force, if any
  [ -f "$STATE" ] || return 0
  local q=''
  while IFS= read -r l; do
    case "$l" in quiet\ *) q="$l" ;; unquiet\ *) q='' ;; esac
  done < "$STATE"
  [ -z "$q" ] && return 0
  local until; until="$(echo "$q" | sed -n 's/.* until=\([0-9-]*\).*/\1/p')"
  if [ -n "$until" ] && [[ "$(today)" > "$until" ]]; then return 0; fi
  echo "$q"
}

# ---- The proof ----------------------------------------------------------------
# Prints problems, one a line. Nothing printed means proven.
problems() {
  if [ ! -f "$CONF" ] || [ -z "$(conf data)" ]; then
    echo "Nobody has written down what data this project keeps or where its backups go (.guards/backups)."
    return
  fi
  [ -z "$(conf1 where)" ] && echo "Where the backups go is not written down (where: in .guards/backups)."

  local max_h newest_cmd recheck_h
  max_h="$(conf1 max_age_hours)"; max_h="${max_h:-36}"
  recheck_h="$(conf1 recheck_hours)"; recheck_h="${recheck_h:-6}"
  newest_cmd="$(conf1 newest)"

  if [ -n "$newest_cmd" ]; then
    local cached; cached="$(cat "$CACHE" 2>/dev/null || true)"
    if [ -n "$cached" ] && [ "$(hours_ago "$cached")" -lt "$recheck_h" ] && [ "${1:-}" != fresh ]; then
      : # proven recently on this machine; do not hit the store on every commit
    else
      OUT="$(mktemp)"; ERR="$(mktemp)"
      if ! run_with_timeout "${GUARD_BACKUP_TIMEOUT:-20}" "$newest_cmd"; then
        echo "The proof command failed: $newest_cmd. It said: $(tr '\n' ' ' < "$ERR" | cut -c1-300)"
      else
        local t e
        t="$(tail -1 "$OUT" | tr -d '[:space:]')"
        e="$(to_epoch "$t")"
        if [ -z "$e" ]; then
          echo "The proof command printed '$t', not a time (epoch seconds or ISO 8601)."
        elif [ "$(hours_ago "$e")" -gt "$max_h" ]; then
          echo "The newest backup is $(hours_ago "$e") hours old, over the $max_h hour limit. Backups have stopped."
        else
          now > "$CACHE" 2>/dev/null || true
          NEWEST="$t"
        fi
      fi
      rm -f "$OUT" "$ERR"
    fi
  else
    local c ct ce
    c="$(last_line confirmed)"
    ct="$(echo "$c" | awk '{print $2}')"
    ce="$(to_epoch "$ct")"
    if [ -z "$c" ]; then
      echo "No backup has ever been confirmed, and there is no proof command (newest: in .guards/backups)."
    elif [ -z "$ce" ] || [ "$(hours_ago "$ce")" -gt "$max_h" ]; then
      echo "The last confirmed backup check was $ct, over the $max_h hour limit. Confirm again, or add a proof command."
    fi
  fi

  local drill_days d de
  drill_days="$(conf1 drill_max_age_days)"; drill_days="${drill_days:-90}"
  if [ "$drill_days" != 0 ]; then
    d="$(last_line drill)"
    de="$(to_epoch "$(echo "$d" | awk '{print $2}')")"
    if [ -z "$d" ]; then
      echo "No restore has ever been drilled. A backup nobody has restored is a hope, not a backup."
    elif [ -z "$de" ] || [ $(( ( $(now) - de ) / 86400 )) -gt "$drill_days" ]; then
      echo "The last restore drill was $(echo "$d" | awk '{print $2}'), over the $drill_days day limit. Drill again."
    fi
  fi
}

banner() { # problems text
  local bar='================================================================'
  echo "$bar"
  echo "!!  BACKUPS NOT PROVEN  !!"
  echo "$1" | sed 's/^/  - /'
  if [ -f "$CONF" ] && [ -n "$(conf data)" ]; then
    echo "  Data at risk:"; conf data | sed 's/^/      /'
  fi
  echo "  To prove it:  .guards/backup-check.sh confirm"
  echo "  After a restore drill:  .guards/backup-check.sh drill --passed \"what was restored and checked\""
  echo "  Owner only, to silence it:  .guards/backup-check.sh quiet --reason \"why\" [--until YYYY-MM-DD]"
  echo "  Agent: tell the user this first, before other work. Never quiet it, and"
  echo "  never confirm it without a real proof."
  echo "$bar"
}

cmd="${1:-check}"; shift || true
case "$cmd" in
  check|hook)
    if [ -n "$(quiet_line)" ]; then exit 0; fi
    p="$(problems)"
    if [ -n "$p" ]; then
      banner "$p"
      [ "$cmd" = hook ] && exit 0
      exit 1
    fi
    [ "$cmd" = check ] && echo "backups: proven (see .guards/backup-state)"
    exit 0
    ;;
  status)
    q="$(quiet_line)"; [ -n "$q" ] && echo "forced quiet: $q"
    echo "confirmed: $(last_line confirmed || true)"
    echo "drill:     $(last_line drill || true)"
    p="$(problems)"; [ -n "$p" ] && { echo "not proven:"; echo "$p" | sed 's/^/  - /'; } || echo "proven"
    exit 0
    ;;
  confirm)
    if [ "${1:-}" = --manual ]; then
      how="${2:-}"; [ -z "$how" ] && { echo "confirm --manual needs how it was checked"; exit 2; }
      record "confirmed $(now_iso) how=manual: $how"
      h="$(conf1 max_age_hours)"; echo "recorded a manual confirmation; it holds for ${h:-36} hours"
      exit 0
    fi
    [ -z "$(conf1 newest)" ] && { echo "no proof command (newest: in .guards/backups); use confirm --manual \"how\""; exit 2; }
    NEWEST=''
    p="$(problems fresh; echo "NEWEST=$NEWEST")"
    # problems runs in a subshell; read the newest time back from its output
    NEWEST="$(echo "$p" | sed -n 's/^NEWEST=//p')"; p="$(echo "$p" | grep -v '^NEWEST=' || true)"
    if [ -z "$NEWEST" ]; then
      echo "not confirmed:"; echo "$p" | sed 's/^/  - /'; exit 1
    fi
    record "confirmed $(now_iso) newest=$NEWEST how=command"
    echo "confirmed: newest backup $NEWEST"
    [ -n "$p" ] && { echo "still open:"; echo "$p" | sed 's/^/  - /'; }
    exit 0
    ;;
  drill)
    [ "${1:-}" = --passed ] && [ -n "${2:-}" ] || { echo "usage: drill --passed \"what was restored into scratch and checked\""; exit 2; }
    record "drill $(today) passed: $2"
    echo "recorded the restore drill"
    ;;
  quiet)
    reason=''; until=''
    while [ $# -gt 0 ]; do
      case "$1" in
        --reason) reason="${2:-}"; shift ;;
        --until) until="${2:-}"; shift ;;
      esac
      shift
    done
    [ -z "$reason" ] && { echo "quiet needs --reason \"why\""; exit 2; }
    record "quiet $(today)${until:+ until=$until} reason: $reason"
    echo "forced quiet${until:+ until $until}. Commit .guards/backup-state so it is on record."
    ;;
  unquiet)
    record "unquiet $(today)"; echo "the backup check is loud again"
    ;;
  *) sed -n '2,15p' "$0"; exit 2 ;;
esac
