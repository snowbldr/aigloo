#!/usr/bin/env bash
# Pre-commit gate. Runs the lanes in .guards/lanes that the staged paths
# touch, in parallel, and blocks the commit when one fails.
#
#   docs only (the skip: patterns)  -> no lane runs
#   a path one or more lanes claim  -> those lanes run
#   a path no lane claims           -> every lane runs (when unsure, check)
#
# HOOK_RUN_ALL=1 runs every lane (CI runs it this way, so CI and the hook
# share one list). Installed by .guards/install-hooks.sh into the shared
# hooks folder, so every worktree runs this same file.
set -uo pipefail
set -f # lane patterns are globs to match paths, never to expand

# Git starts a hook at the top of the work tree being committed. In a linked
# worktree a git command run after "cd sub" sees sub/ as the root, so keep
# the root here and run git from it.
ROOT="$PWD"
COMMON_DIR="$(cd "$(git rev-parse --git-common-dir)" && pwd)"
MAIN_ROOT="$(cd "$COMMON_DIR/.." && pwd)"
LANES_FILE="$ROOT/.guards/lanes"

RED=$'\033[0;31m'; GREEN=$'\033[0;32m'; YELLOW=$'\033[1;33m'; NC=$'\033[0m'
if [ ! -t 1 ]; then RED=''; GREEN=''; YELLOW=''; NC=''; fi

# A hook that was here before the guards keeps running, first.
if [ -x "$COMMON_DIR/hooks/pre-commit.before-guards" ]; then
  "$COMMON_DIR/hooks/pre-commit.before-guards" || exit $?
fi

[ -f "$LANES_FILE" ] || { echo "${RED}pre-commit: $LANES_FILE is missing; the gate cannot run.${NC}"; exit 1; }

trim() { local s="$1"; s="${s#"${s%%[![:space:]]*}"}"; s="${s%"${s##*[![:space:]]}"}"; printf '%s' "$s"; }

matches() { # path, comma separated globs
  local f="$1" pat
  local IFS=','
  for pat in $2; do
    pat="$(trim "$pat")"
    [ -n "$pat" ] && [[ $f == $pat ]] && return 0
  done
  return 1
}

# ---- Read the lanes file -----------------------------------------------------
NAMES=(); DIRS=(); PATHS=(); LOCKS=(); CMDS=()
SKIP=''; BORROW=''; ALWAYS=(); NOTICE=()
while IFS= read -r line || [ -n "$line" ]; do
  case "$(trim "$line")" in
    ''|'#'*) continue ;;
    skip:*) SKIP="$SKIP,$(trim "${line#*:}")"; continue ;;
    borrow:*) BORROW="$BORROW,$(trim "${line#*:}")"; continue ;;
    always:*) ALWAYS+=("$(trim "${line#*:}")"); continue ;;
    notice:*) NOTICE+=("$(trim "${line#*:}")"); continue ;;
    push:*) continue ;; # read by pre-push.sh
  esac
  IFS='|' read -r n d p l c <<< "$line"
  NAMES+=("$(trim "$n")"); DIRS+=("$(trim "$d")"); PATHS+=("$(trim "$p")")
  LOCKS+=("$(trim "$l")"); CMDS+=("$(trim "$c")")
done < "$LANES_FILE"

# ---- Notices never block; always-checks run on every commit, docs too -------
for cmd in ${NOTICE[@]+"${NOTICE[@]}"}; do (cd "$ROOT" && set +f && bash -c "$cmd") || true; done
for cmd in ${ALWAYS[@]+"${ALWAYS[@]}"}; do
  if ! (cd "$ROOT" && set +f && bash -c "$cmd"); then
    echo "${RED}Commit blocked by: $cmd${NC}"
    exit 1
  fi
done

# ---- Which lanes does this commit touch? ------------------------------------
RUN=(); for i in "${!NAMES[@]}"; do RUN[i]=0; done
DOCS=0; CODE=0; WHY_ALL=''
while IFS= read -r f; do
  [ -z "$f" ] && continue
  if matches "$f" "$SKIP"; then DOCS=$((DOCS + 1)); continue; fi
  CODE=$((CODE + 1)); hit=0
  for i in "${!NAMES[@]}"; do
    if matches "$f" "${PATHS[i]}"; then RUN[i]=1; hit=1; fi
  done
  if [ $hit -eq 0 ] && [ -z "$WHY_ALL" ]; then WHY_ALL="$f"; fi
done < <(git diff --cached --name-only)

if [ "${HOOK_RUN_ALL:-0}" = 1 ]; then WHY_ALL='HOOK_RUN_ALL=1'; fi
if [ -n "$WHY_ALL" ]; then for i in "${!NAMES[@]}"; do RUN[i]=1; done; fi

ANY=0; for i in "${!NAMES[@]}"; do [ "${RUN[i]}" = 1 ] && ANY=1; done
if [ $ANY -eq 0 ]; then
  echo "${GREEN}pre-commit: nothing a lane checks is staged ($DOCS docs), lanes skipped.${NC}"
  exit 0
fi

echo "${YELLOW}pre-commit: $CODE code files, $DOCS docs staged.${NC}"
[ -n "$WHY_ALL" ] && echo "${YELLOW}  every lane runs because of: $WHY_ALL${NC}"
for i in "${!NAMES[@]}"; do
  [ "${RUN[i]}" = 0 ] && echo "${YELLOW}  skipped: ${NAMES[i]} (nothing staged under ${PATHS[i]})${NC}"
done

# ---- A linked worktree borrows the main checkout's installed packages -------
if [ "$MAIN_ROOT" != "$ROOT" ]; then
  IFS=',' read -r -a borrow_dirs <<< "$BORROW"
  for b in ${borrow_dirs[@]+"${borrow_dirs[@]}"}; do
    b="$(trim "$b")"; [ -z "$b" ] && continue
    if [ ! -e "$ROOT/$b" ] && [ -d "$MAIN_ROOT/$b" ]; then
      ln -s "$MAIN_ROOT/$b" "$ROOT/$b" && echo "${YELLOW}  worktree: linked $b to the main checkout's${NC}"
    fi
  done
fi

# ---- Each checkout tests on its own resources -------------------------------
# Test setup should name its database and pick its ports from these, so a hook
# run in one worktree cannot drop a database another session is using.
GUARD_SLUG="$(basename "$ROOT" | tr 'A-Z' 'a-z' | tr -c 'a-z0-9\n' '_' | cut -c1-40)"
GUARD_PORT_SEED=$(( $(printf '%s' "$ROOT" | cksum | cut -d' ' -f1) % 400 ))
export GUARD_SLUG GUARD_PORT_SEED GUARD_ROOT="$ROOT"

# A lane marked "lock" shares something it cannot isolate (a fixed port, a
# device). mkdir is the lock because it is atomic; it lives in the common git
# folder so every worktree sees it; a lock whose holder is gone is taken over.
LOCK_WAIT="${GUARD_LOCK_WAIT:-900}"
acquire_lock() { # lane name
  local lock="$COMMON_DIR/guard-lock-$1" waited=0 holder
  until mkdir "$lock" 2>/dev/null; do
    holder="$(cat "$lock/pid" 2>/dev/null)"
    if [ -n "$holder" ] && ! kill -0 "$holder" 2>/dev/null; then rm -rf "$lock"; continue; fi
    [ $waited -eq 0 ] && echo "  $1: $(cat "$lock/worktree" 2>/dev/null || echo another checkout) holds the lock; waiting..." >&2
    if [ $waited -ge "$LOCK_WAIT" ]; then echo "gave up after ${LOCK_WAIT}s waiting for $lock (pid ${holder:-unknown})"; return 1; fi
    sleep 3; waited=$((waited + 3))
  done
  sh -c 'echo $PPID' > "$lock/pid"; echo "$ROOT" > "$lock/worktree"
  trap 'rm -rf "'"$lock"'"' EXIT
}

# ---- Run the lanes in parallel ----------------------------------------------
PIDS=(); LOGS=()
for i in "${!NAMES[@]}"; do
  [ "${RUN[i]}" = 1 ] || continue
  LOGS[i]="$(mktemp)"
  echo "${YELLOW}  ${NAMES[i]}: ${CMDS[i]}${NC}"
  (
    cd "$ROOT/${DIRS[i]}" || exit 1
    if [ "${LOCKS[i]}" = lock ]; then acquire_lock "${NAMES[i]}" || exit 1; fi
    set +f
    bash -c "set -o pipefail; ${CMDS[i]}"
  ) > "${LOGS[i]}" 2>&1 &
  PIDS[i]=$!
done

FAILED=0
for i in "${!NAMES[@]}"; do
  [ "${RUN[i]}" = 1 ] || continue
  wait "${PIDS[i]}"; status=$?
  if [ $status -ne 0 ]; then
    echo "${RED}${NAMES[i]} failed (exit $status):${NC}"
    cat "${LOGS[i]}"
    FAILED=1
  else
    echo "${GREEN}${NAMES[i]} passed.${NC}"
  fi
  rm -f "${LOGS[i]}"
done

if [ $FAILED -ne 0 ]; then
  echo "${RED}Commit blocked. Fix the failures above; never skip the hook.${NC}"
  exit 1
fi
echo "${GREEN}pre-commit: every lane passed.${NC}"
