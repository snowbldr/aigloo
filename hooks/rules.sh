#!/bin/sh
# Prints the aigloo rules into a session's context when it starts.
#
# Every rule in rules/ is on unless AIGLOO_RULES_OFF names it. Set it in
# the "env" block of a Claude Code settings.json (your own, for every
# project, or a project's, for that project):
#
#   "env": { "AIGLOO_RULES_OFF": "coding-laws, check-your-understanding" }
#
# Names are separated by commas or spaces. "all" turns every rule off.
#
# With rule names as arguments it prints only those. hooks.json runs it
# once per rule: Claude Code cuts one hook's output past about 10,000
# characters down to a short preview, and all the rules together are more
# than that. With no arguments it prints every rule (agents-md.sh uses it).
root=${CLAUDE_PLUGIN_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}
off=" $(printf '%s' "${AIGLOO_RULES_OFF:-}" | tr ',\n\t' '   ') "
case "$off" in *" all "*) exit 0 ;; esac
if [ $# -gt 0 ]; then
  set -- $(for n in "$@"; do printf '%s\n' "$root/rules/$n/RULE.md"; done)
else
  set -- "$root"/rules/*/RULE.md
fi
for rule in "$@"; do
  [ -f "$rule" ] || continue
  name=$(basename "$(dirname "$rule")")
  case "$off" in *" $name "*) continue ;; esac
  cat "$rule"
  echo
done
