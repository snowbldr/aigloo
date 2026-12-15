#!/usr/bin/env bash
# Refuses a commit that adds a secret. Looks only at the lines this commit
# adds, so old content never blocks; run with --all to scan the whole tree
# once (the audit does, before turning this on).
#
# A line that is not a secret (a test fixture, a public key id) carries the
# marker  guard:allow-secret  on the same line. A file that must be
# committed despite its name is listed in .guards/secret-allow, one path a line.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)"
ALLOW_FILE=.guards/secret-allow

# Patterns, extended regex, matched case-insensitively.
PATTERNS='-----BEGIN [A-Z ]*PRIVATE KEY-----
AKIA[0-9A-Z]{16}
gh[pousr]_[A-Za-z0-9]{30,}
github_pat_[A-Za-z0-9_]{30,}
xox[abprs]-[A-Za-z0-9-]{10,}
sk_live_[A-Za-z0-9]{16,}
sk-[A-Za-z0-9_-]{32,}
AIza[0-9A-Za-z_-]{35}
(api[_-]?key|secret|token|passw(or)?d|client[_-]?secret)["'"'"']?[[:space:]]*[:=][[:space:]]*["'"'"'][^"'"'"'[:space:]]{12,}["'"'"']'

# File names that hold secrets by convention.
BAD_NAMES='(^|/)\.env(\.[a-z]+)?$|\.pem$|\.p12$|\.pfx$|(^|/)id_(rsa|ed25519|ecdsa)$|\.key$'

allowed() { [ -f "$ALLOW_FILE" ] && grep -qxF "$1" "$ALLOW_FILE"; }

if [ "${1:-}" = --all ]; then
  files=$(git ls-files)
  added() { git ls-files -z | xargs -0 grep -nIE "" 2>/dev/null; }
else
  files=$(git diff --cached --name-only --diff-filter=AR)
  added() {
    git diff --cached -U0 --no-color | awk '
      /^\+\+\+ b\// { f = substr($0, 7); next }
      /^@@/ { split($3, a, ","); n = substr(a[1], 2) + 0; next }
      /^\+/ && !/^\+\+\+/ { print f ":" n ":" substr($0, 2); n++ }'
  }
fi

found=0
while IFS= read -r f; do
  [ -z "$f" ] && continue
  if echo "$f" | grep -qiE "$BAD_NAMES" && ! echo "$f" | grep -qiE '\.example$|\.sample$' && ! allowed "$f"; then
    echo "secret-scan: $f is a file name that holds secrets; keep it out of git (or list it in $ALLOW_FILE)"
    found=1
  fi
done <<< "$files"

re="$(echo "$PATTERNS" | paste -sd '|' -)"
tmp="$(mktemp)"; trap 'rm -f "$tmp"' EXIT
added | grep -v 'guard:allow-secret' > "$tmp"
hits="$(grep -iE -e "$re" "$tmp")"
[ $? -gt 1 ] && { echo "secret-scan: the scan itself failed; refusing rather than passing blind"; exit 1; }
if [ -n "$hits" ]; then
  while IFS= read -r h; do
    f="${h%%:*}"; rest="${h#*:}"; n="${rest%%:*}"
    allowed "$f" && continue
    echo "secret-scan: $f:$n adds what looks like a secret (value not shown)"
    found=1
  done <<< "$hits"
fi

if [ $found -ne 0 ]; then
  echo "secret-scan: move secrets to the environment or the secret store. A false alarm takes the marker guard:allow-secret on its line."
  exit 1
fi
exit 0
