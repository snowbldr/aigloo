#!/bin/sh
# Writes the aigloo rules into an AGENTS.md (or any instructions file), for
# agents that read always-on instructions from a file instead of a
# session-start hook: Codex, Cursor, Copilot, Gemini CLI and others.
#
#   sh ~/aigloo/hooks/agents-md.sh                 # ./AGENTS.md
#   sh ~/aigloo/hooks/agents-md.sh ~/.codex/AGENTS.md
#   AIGLOO_RULES_OFF=coding-laws sh ~/aigloo/hooks/agents-md.sh GEMINI.md
#
# The rules go between two marker lines. Run it again to update them: only
# the text between the markers changes, the rest of the file is kept. A
# file without the markers gets them appended at the end. Which rules are
# included follows AIGLOO_RULES_OFF, as in rules.sh.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
file=${1:-AGENTS.md}
start='<!-- aigloo rules: start (written by aigloo/hooks/agents-md.sh; edit the rules in aigloo, not here) -->'
end='<!-- aigloo rules: end -->'

block=$(mktemp)
out=$(mktemp)
trap 'rm -f "$block" "$out"' EXIT
{
  echo "$start"
  echo
  sh "$here/rules.sh"
  echo "$end"
} > "$block"

if [ -f "$file" ] && grep -qF "$end" "$file"; then
  awk -v s="$start" -v e="$end" -v b="$block" '
    index($0, "<!-- aigloo rules: start") == 1 { while ((getline l < b) > 0) print l; skip = 1; next }
    skip && $0 == e { skip = 0; next }
    !skip { print }
  ' "$file" > "$out"
else
  if [ -s "$file" ]; then
    cat "$file" > "$out"
    echo >> "$out"
  fi
  cat "$block" >> "$out"
fi
mkdir -p "$(dirname "$file")"
cat "$out" > "$file"
echo "aigloo rules written to $file"
