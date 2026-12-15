#!/usr/bin/env bash
# Refuses a commit whose added lines break the project's style bans, listed
# in .guards/banned as:  pattern<TAB>why. Patterns are extended regex; \xHH
# escapes are decoded first, so a character can be banned without being
# written into this file. Only added lines are checked: old content never
# blocks. --all checks the whole tree (the audit uses it to count old hits).
set -uo pipefail
cd "$(git rev-parse --show-toplevel)"
BANNED=.guards/banned
[ -f "$BANNED" ] || exit 0
SKIP_RE="${GUARD_STYLE_SKIP:-^(\.guards/banned|.*\.(png|jpe?g|gif|webp|ico|pdf|zip|lock))$}"

if [ "${1:-}" = --all ]; then
  added() { git ls-files -z | xargs -0 grep -nIE "" 2>/dev/null; }
else
  added() {
    git diff --cached -U0 --no-color | awk '
      /^\+\+\+ b\// { f = substr($0, 7); next }
      /^@@/ { split($3, a, ","); n = substr(a[1], 2) + 0; next }
      /^\+/ && !/^\+\+\+/ { print f ":" n ":" substr($0, 2); n++ }'
  }
fi

lines="$(added | LC_ALL=C grep -vE "^[^:]*(\.guards/banned):" || true)"
found=0
while IFS=$'\t' read -r raw why || [ -n "$raw" ]; do
  case "$raw" in ''|'#'*) continue ;; esac
  pat="$(printf '%b' "$raw")"
  hits="$(printf '%s\n' "$lines" | LC_ALL=C grep -E -- "$pat")"
  [ $? -gt 1 ] && { echo "style-bans: pattern $raw is not a valid regex"; exit 1; }
  [ -z "$hits" ] && continue
  while IFS= read -r h; do
    f="${h%%:*}"; rest="${h#*:}"; n="${rest%%:*}"
    echo "$f" | grep -qE "$SKIP_RE" && continue
    echo "style-bans: $f:$n: ${why:-banned pattern $raw}"
    found=1
  done <<< "$hits"
done < "$BANNED"
[ $found -eq 0 ] || { echo "style-bans: rewrite the lines above."; exit 1; }
exit 0
