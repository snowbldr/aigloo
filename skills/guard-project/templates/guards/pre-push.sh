#!/usr/bin/env bash
# Pre-push gate: runs the slow lanes (the push: lines in .guards/lanes), such
# as the steel thread, before anything leaves this machine. Installed by
# .guards/install-hooks.sh. Never push with --no-verify.
set -uo pipefail
ROOT="$(git rev-parse --show-toplevel)"
COMMON_DIR="$(cd "$(git rev-parse --git-common-dir)" && pwd)"
if [ -x "$COMMON_DIR/hooks/pre-push.before-guards" ]; then
  "$COMMON_DIR/hooks/pre-push.before-guards" "$@" || exit $?
fi
LANES_FILE="$ROOT/.guards/lanes"
[ -f "$LANES_FILE" ] || { echo "pre-push: $LANES_FILE is missing; the gate cannot run."; exit 1; }
status=0
while IFS= read -r line || [ -n "$line" ]; do
  case "$line" in
    push:*)
      cmd="${line#push:}"
      echo "pre-push:$cmd"
      (cd "$ROOT" && bash -c "set -o pipefail; $cmd") || { echo "pre-push: failed:$cmd"; status=1; }
      ;;
  esac
done < "$LANES_FILE"
[ $status -eq 0 ] || echo "Push blocked. Fix the failures above; never skip the hook."
exit $status
