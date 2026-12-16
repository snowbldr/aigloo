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
root=${CLAUDE_PLUGIN_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}
off=" $(printf '%s' "${AIGLOO_RULES_OFF:-}" | tr ',\n\t' '   ') "
case "$off" in *" all "*) exit 0 ;; esac
for rule in "$root"/rules/*/RULE.md; do
  [ -f "$rule" ] || continue
  name=$(basename "$(dirname "$rule")")
  case "$off" in *" $name "*) continue ;; esac
  cat "$rule"
  echo
done
