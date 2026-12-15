#!/usr/bin/env bash
# Installs the guard hooks into the shared hooks folder, so every worktree of
# this repository runs them. Safe to re-run. Does nothing outside a git
# checkout (a container build, an unpacked archive).
#
#   .guards/install-hooks.sh          install, refusing to replace a foreign hook
#   .guards/install-hooks.sh --chain  keep a foreign hook and run it first
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
CHAIN=0; [ "${1:-}" = --chain ] && CHAIN=1

common="$(git rev-parse --git-common-dir 2>/dev/null)" || { echo "install-hooks: not a git checkout, nothing to do"; exit 0; }
hooks_path="$(git config --get core.hooksPath || true)"
if [ -n "$hooks_path" ]; then
  echo "install-hooks: core.hooksPath is set to $hooks_path, so git ignores the hooks folder."
  echo "  Point it back (git config --unset core.hooksPath) or call .guards/pre-commit.sh from the hooks there."
  exit 1
fi
HOOKS_DIR="$(cd "$common" && pwd)/hooks"
mkdir -p "$HOOKS_DIR"

install_one() { # hook name, source file
  local target="$HOOKS_DIR/$1"
  if [ -e "$target" ] && ! cmp -s "$2" "$target" && ! grep -q 'guards' "$target"; then
    if [ $CHAIN -eq 1 ]; then
      mv "$target" "$target.before-guards"
      echo "install-hooks: kept the existing $1 hook as $1.before-guards; it runs first"
    else
      echo "install-hooks: a $1 hook that is not ours is already installed ($target)."
      echo "  Rerun with --chain to keep it and run it before the guards."
      exit 1
    fi
  fi
  cp "$2" "$target"
  chmod +x "$target" "$2"
  cmp -s "$2" "$target" || { echo "install-hooks: $target does not match $2"; exit 1; }
  echo "install-hooks: $1 installed in $HOOKS_DIR"
}

install_one pre-commit .guards/pre-commit.sh
install_one pre-push .guards/pre-push.sh
chmod +x .guards/*.sh
