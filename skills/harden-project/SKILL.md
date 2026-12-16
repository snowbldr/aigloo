---
name: harden-project
description: Audit a project against the project-hardening rule, report what is missing, then install it in the project's own language and conventions without breaking anything that works. Installs a commit gate that runs test lanes by path (worktree safe, shared hooks, per-checkout test resources, locks), a pre-push steel thread, secret and style-ban scans on added lines, a feature ledger check, access test rules, an agent guard hook that refuses --no-verify, force push, stash, reset and add -A, an agent rules file, and a backup check that stays loud at every session and commit until backups are proven and a restore drilled, or the owner forces it quiet. Use when the user asks to guard, harden or set up a project for many agents, add pre-commit hooks or test gates, make sure backups are really happening, or start a new project the safe way.
---

# harden-project

Brings a project up to the project-hardening rule: a gate on every commit,
tests that cover access, no secrets in git, data that is backed up and
proven, and agents that cannot break it for each other. It works on a new
project and on one that is already running, and it never breaks a working
project on the way in: every check is proven green on the current tree
before it is turned on.

The rule is in `rules/project-hardening/RULE.md` of this repository (or in
the session's context, if the plugin is installed). The drop-in files are
in `templates/guards/`; they are bash, because git hooks and coding agents'
hooks run them in any project with nothing to build. The git hooks guard
every commit whoever makes it, person or agent; the agent guard adds a
second line for whichever coding agents work in the project. Everything else you
write (access test checks, proof commands, drill scripts) goes in the
project's own language.

"The owner" below is the person who owns the project. Some steps are
theirs alone, and say so.

## Done means

- An audit table (every item in `references/audit.md`: present, partial or
  missing, with evidence) was shown to the user before anything changed.
- `.guards/` is in the project, the hooks are installed in the shared hooks
  folder, and each lane, each always-check and the agent guard were shown
  passing on the current tree, then shown failing on a planted defect.
- CI runs the same `.guards/lanes`.
- The backup check is in place and loud, or proven by a real proof
  command and a drill, or quieted by the owner. Never quieted by you.
- The agent rules are merged into the project's rules file.
- Anything not turned on is a ledger row with its reason and next action.
- Nothing committed unless the user asked; the report lists every file.

## 1. Recon (read-only)

Learn the project before judging it:

- Languages, package managers, and the real commands for lint, format,
  type check, test, build, end-to-end. Read the README, the rules file
  (CLAUDE.md, AGENTS.md), the Makefile or package scripts, CI files.
- Existing hooks: the common hooks folder (`git rev-parse
  --git-common-dir`), `core.hooksPath`, husky, lefthook, the pre-commit
  framework. Whatever is there keeps working.
- How tests get a database or ports, and whether two runs at once collide.
- Data: every store, what takes its backups, where they go.
- Deploy: the script, what it checks, how it rolls back.
- Whether agents work in worktrees, and what the push and merge policy is.

Time the test suite. A gate that takes ten minutes on every commit gets
skipped; that is what lanes are for.

## 2. Audit and report

Walk `references/audit.md` item by item. Show the table, then the plan:
what you will install, in what order, and what is the owner's call. Lead
with the worst gap (no backups proven usually beats everything).

A new project has nothing to audit: say so and go to step 3, building the
lanes as the project's first commands exist (start with one lane and one
test that can fail; a steel thread as soon as there is a path to drive).

## 3. Install, proving each piece before it is on

Copy `templates/guards/` to `.guards/` in the project. Then, in order:

### a. Lanes

Write `.guards/lanes` from the project's real commands. One lane per
component that has its own test command; `skip:` for docs; `borrow:` for
dependency folders a fresh worktree lacks; `lock` on a lane whose tests
use a fixed port or device; `push:` for the steel thread and slow suites.

Make tests isolate per checkout: test setup names its database and picks
ports from `GUARD_SLUG` and `GUARD_PORT_SEED` (exported by the hook), in
the project's language. Where it cannot yet, the lane takes `lock`.

Prove it: run each lane's command by hand in its folder on the current
tree. A lane that fails now is not turned on. Do not fix it by weakening a
test, and do not skip the failing test. Either fix the real cause (if it
is small and clearly a bug, with the user's go-ahead) or leave the lane
commented out with a ledger row: what fails, and the next action.

### b. Always-checks

- `secret-scan.sh --all` on the whole tree first. Old hits do not block
  (only added lines are checked), but each one is a finding for the
  owner: a real secret in history must be rotated, not just deleted.
- `.guards/banned` from the project's rules file (its banned words,
  characters, patterns). `style-bans.sh --all` to count old hits; report
  them, do not mass-rewrite without the user's word.
- The ledger: put `ledger.md` where the project keeps docs (set
  `GUARD_LEDGER` in the always line if not `docs/ledger.md`). Add a row
  for every switch already in the code that is not on for good.

Run each always-check with nothing staged: it must pass.

### c. Hooks

Run `.guards/install-hooks.sh` (with `--chain` if a foreign hook is there;
it keeps it and runs it first). Wire the installer into the project's setup
step (an npm `prepare` script, a `make setup` target, the bootstrap
script) so every clone and every worktree's first setup gets it.

Prove it, in a throwaway worktree (`git worktree add`), never in the
user's working tree:

1. `HOOK_RUN_ALL=1 .guards/pre-commit.sh` passes.
2. A commit of a docs-only change skips the lanes.
3. A planted failing test, a planted fake key (`AKIA` plus 16 capitals)
   and a banned character are each refused.
4. Remove the worktree.

### d. Agent guard

`agent-guard.sh` works with any coding agent that can run a command before
a tool call and block it on exit 2. Wire it into each agent the project
uses, merging into what is there and never replacing a file:

| Agent | Template | Merge into |
|---|---|---|
| Claude Code | `agents/claude-code.json` | `.claude/settings.json` |
| Codex | `agents/codex.json` | `.codex/hooks.json` (the user trusts it once with `/hooks`) |
| Gemini CLI | `agents/gemini-cli.json` | `.gemini/settings.json` |
| Cursor | `agents/cursor.json` | `.cursor/hooks.json` |
| GitHub Copilot | `agents/copilot.json` | a file in `.github/hooks/` |

The non-Claude templates follow each vendor's hook docs as read on
2026-12-15; check the docs if a hook does not fire. Ask which agents the
project uses rather than wiring all five. Known gaps, to say in the
report: Cursor's template guards shell commands only, not file edits; on
Copilot the guard sees shell commands but its edit events were not
documented; and the backup banner at session start reaches Claude Code and
Codex only (for the others it still shows at every commit). OpenCode has
no command hooks, only JS plugins: there the git hooks are the guard.

Fill `.guards/agent-deny`
with the project's owner-only commands (deploy, push to main if agents work
on branches, a production database client). Prove it by piping sample
events through `agent-guard.sh`: `git stash` and `git commit --no-verify`
exit 2, `git commit -m x` and the project's test command exit 0. For an
agent other than Claude Code, pipe that agent's own event shape (for
Cursor `{"command":"git stash"}`, for Copilot
`{"toolName":"bash","toolArgs":"{\"command\":\"git stash\"}"}`).

### e. Backups

Follow `references/backups.md`. With the owner, write `.guards/backups`:
the data, where it goes, the proof command. Write the proof command in the
project's language or as a small script, read-only.

Run `.guards/backup-check.sh`. Until the proof passes and a drill is on
record, it is loud, and that is correct: it is the point. If the proof
command passes for real, `confirm` records it. If you ran a real restore
drill into scratch, `drill --passed "..."` records it. If neither is
possible now, leave it loud and say so in the report. Quieting it is the
owner's alone; the agent guard refuses it from you.

If backups do not exist at all, that is the top finding. Propose the
setup (schedule, destination, retention after success only, a monitor
that checks age) and build it only with the owner's go-ahead: it touches
infrastructure and costs money.

### f. Access tests

Find every route, handler or tool that takes an id. For each, check its
query is scoped by the caller and its tests cover happy path, 401, a
foreign id and refused roles. Then add a check in the project's language
that fails when an endpoint has no such test (for file-routed servers:
each route file has a test file that mentions both 401 and a foreign id;
for others, a table of endpoints the test suite must cover). Add it as a
lane only once it passes; until the gaps are filled it is a ledger row
with the list of endpoints.

### g. Rules file

Merge `templates/agent-rules.md` into the project's CLAUDE.md or AGENTS.md
with every placeholder filled by the real command or path. Keep the
project's voice and its existing rules; where one already says the same
thing, keep theirs.

### h. CI

Make CI run `HOOK_RUN_ALL=1 .guards/pre-commit.sh` and the `push:` lines,
so CI and the hook can never drift apart. If there is no CI, say so; do
not invent a hosted setup without asking.

### i. Deploy

Read the deploy script. Add only what is missing and safe: refuse a dirty
tree or a branch other than main, wait for the health check and print logs
on failure. A backup step before migrations and a rollback runbook are the
owner's call if they need infrastructure.

## 4. Report

Answer first: what is guarded now, and the worst thing that is not.

- The audit table, updated: what was missing and is now present.
- Each check with its proof (the command, pass on the tree, refusal of the
  planted defect).
- What is not on, and why (each with its ledger row).
- The owner's decisions, one line each: confirm or set up backups, run the
  first drill, rotate any secret found in history, push and merge policy,
  deploy rights.
- Every file added or changed. Nothing committed unless the user asked.

## Things that go wrong

- Replacing a hook that was there. The installer refuses unless
  `--chain`; never delete a hook to make room.
- A lane that passes alone and fails in the hook: git runs hooks with
  `GIT_DIR` set, and a git command after `cd sub` in a worktree sees `sub`
  as the root. The template runs git from the root; keep it that way.
- Two worktrees running the same suite on one database. Use the slug and
  port seed, or `lock`.
- A gate so slow that people skip it. Split lanes; move the slow suite to
  `push:`.
- A backup check that cries wolf (an idle store reported as broken) gets
  ignored. Tell idle from broken in the proof and the monitor.
- Confirming backups from the job's own log. Ask the store, not the job.
