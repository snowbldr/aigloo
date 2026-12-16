#!/usr/bin/env bash
# A pre-tool hook for coding agents. It refuses the commands that let one
# agent break the project for everyone: skipping the hooks, rewriting shared
# history, sweeping up or throwing away other sessions' files, and silencing
# the backup check. The owner can still run any of these themself.
#
# It reads the agent's event as JSON on stdin and blocks with exit 2 and the
# reason on stderr, which Claude Code, Codex, Gemini CLI, Cursor and Copilot
# all accept. The wiring for each is in agents/. It understands their event
# shapes: tool_input.command (Claude Code, Codex, Gemini CLI, Copilot with
# PascalCase events), command (Cursor beforeShellExecution) and toolArgs
# (Copilot), and an apply_patch's file headers (Codex).
#
# Extra refusals for this project (deploys, pushes to main, a production
# database) go in .guards/agent-deny:  extended-regex<TAB>reason
set -uo pipefail
input="$(cat)"
proj="${CLAUDE_PROJECT_DIR:-${GEMINI_PROJECT_DIR:-$(git rev-parse --show-toplevel 2>/dev/null || pwd)}}"
tool=""
if command -v jq >/dev/null 2>&1; then
  tool="$(printf '%s' "$input" | jq -r '.tool_name // .toolName // empty' 2>/dev/null)"
  cmd="$(printf '%s' "$input" | jq -r '
    .tool_input.command // .command //
    (.toolArgs | if type == "string" then (fromjson? // {}) else . end | .command?) //
    empty' 2>/dev/null)"
else
  cmd="$input" # no jq: match the raw event; a false refusal is safer than a miss
fi
# File edits: the backup record and the installed hooks are not edited by
# hand. Edit and Write tools name the file in file_path; Codex's apply_patch
# names it in a "*** Update File:" header of the patch.
patch_hit=no
case "$tool" in
  apply_patch|Edit|Write)
    printf '%s' "$cmd" | grep -qE '^\*\*\* (Add|Update|Delete) File:.*(backup-state|\.git/hooks/)' && patch_hit=yes
    cmd="" ;; # a patch's text is code, not a command: do not match it below
esac
if [ "$patch_hit" = yes ] || printf '%s' "$input" | grep -qE '"file_path"[[:space:]]*:[[:space:]]*"[^"]*(backup-state|\.git/hooks/[^"]*)"'; then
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

if [ -f "$proj/.guards/agent-deny" ]; then
  while IFS=$'\t' read -r re why || [ -n "$re" ]; do
    case "$re" in ''|'#'*) continue ;; esac
    has "$re" && deny "${why:-this project reserves it for the owner} ($re)"
  done < "$proj/.guards/agent-deny"
fi
exit 0
