#!/usr/bin/env bash
# A Claude Code PreToolUse hook for Bash. It refuses the commands that let
# one agent break the project for everyone: skipping the hooks, rewriting
# shared history, sweeping up or throwing away other sessions' files, and
# silencing the backup check. Exit 2 blocks the command and shows the reason
# to the agent. The owner can still run any of these themself.
#
# Extra refusals for this project (deploys, pushes to main, a production
# database) go in .guards/agent-deny:  extended-regex<TAB>reason
set -uo pipefail
input="$(cat)"
if command -v jq >/dev/null 2>&1; then
  cmd="$(printf '%s' "$input" | jq -r '.tool_input.command // empty' 2>/dev/null)"
else
  cmd="$input" # no jq: match the raw event; a false refusal is safer than a miss
fi
# File edits (Edit, Write): the backup record and the installed hooks are not
# edited by hand.
if printf '%s' "$input" | grep -qE '"file_path"[[:space:]]*:[[:space:]]*"[^"]*(backup-state|\.git/hooks/[^"]*)"'; then
  echo "project-hardening: refused: the backup record is written only by .guards/backup-check.sh, and hooks only by .guards/install-hooks.sh." >&2
  exit 2
fi
[ -z "$cmd" ] && exit 0

deny() { echo "project-hardening: refused: $1" >&2; echo "If the owner wants it, they run it themself." >&2; exit 2; }
has() { printf '%s' "$cmd" | grep -qE -- "$1"; }
# git, its global options (-C dir, -c key=value), then the subcommand
G='git[[:space:]]+((-C|-c)[[:space:]]+[^[:space:]]+[[:space:]]+)*'

has "$G"'(commit|push|merge|rebase)[^;&|]*--no-verify' && deny "skipping the git hooks (--no-verify). Fix what the gate found."
has "$G"'commit[^;&|]*[[:space:]]-[a-zA-Z]*n[a-zA-Z]*([[:space:]]|$)' && deny "commit -n skips the git hooks. Fix what the gate found."
has 'core\.hooksPath|\.git/hooks' && deny "changing where git hooks live or what they are. Edit .guards/ and run .guards/install-hooks.sh."
has "$G"'push[^;&|]*([[:space:]]-f([[:space:]]|$)|--force([[:space:]]|$|=)|[[:space:]]\+[^[:space:]]+)' && deny "force push rewrites shared history."
has "$G"'reset[^;&|]*--hard' && deny "reset --hard throws away work, maybe another session's."
has "$G"'clean[^;&|]*-[a-zA-Z]*f' && deny "clean -f deletes untracked files, maybe another session's."
has "$G"'stash' && deny "stash takes every session's uncommitted changes, not just yours."
has "$G"'(checkout|restore)[^;&|]*[[:space:]](--[[:space:]]+)?\.([[:space:]]|$)' && deny "checking out over the whole tree discards other sessions' changes. Name your own files."
has "$G"'add[^;&|]*([[:space:]]-A|[[:space:]]--all|[[:space:]]\.([[:space:]]|$))' && deny "add files by name; -A and . sweep in other sessions' work."
has "$G"'commit[^;&|]*[[:space:]]-[a-zA-Z]*a[a-zA-Z]*([[:space:]]|$)' && deny "commit -a sweeps in other sessions' work; add files by name."
has 'backup-check\.sh[^;&|]*[[:space:]](quiet|unquiet)' && deny "only the owner may quiet the backup check."
has '(>|tee[[:space:]]|sed[^;&|]*-i|perl[^;&|]*-i|mv[[:space:]]|cp[[:space:]]|rm[[:space:]])[^;&|]*backup-state' && deny "the backup record is written only by .guards/backup-check.sh."

if [ -f "${CLAUDE_PROJECT_DIR:-.}/.guards/agent-deny" ]; then
  while IFS=$'\t' read -r re why || [ -n "$re" ]; do
    case "$re" in ''|'#'*) continue ;; esac
    has "$re" && deny "${why:-this project reserves it for the owner} ($re)"
  done < "${CLAUDE_PROJECT_DIR:-.}/.guards/agent-deny"
fi
exit 0
