# The audit: what to look for, and how to tell

Read-only. For each line, mark present, partial or missing, with the
evidence (a path, a command and its output). Partial means it exists but
something in the "how to tell" column fails.

## Testing

| Item | How to tell |
|---|---|
| A commit gate | `git rev-parse --git-common-dir`/hooks/pre-commit exists and is executable; or `core.hooksPath`, husky, lefthook, the pre-commit framework. Read what it runs. |
| Gate is per worktree safe | The hook is in the common hooks folder (not copied per clone by hand); it runs git from the root; tests use per-checkout database names and ports or a lock. |
| Lanes by path | Docs-only commits skip; a path no lane claims runs everything. A gate that always runs everything is partial (slow gates get skipped). |
| CI runs the same checks | The CI file calls the same script or list as the hook, not its own copy. |
| Tests exist and pass now | Run the project's test command. Record the time it takes. |
| Steel thread | One test drives the real path end to end (entry point to storage and back). Name it. |
| Strict settings | Shell scripts `set -euo pipefail`; compiler and linter strict flags; type checking on. |
| Bug tests | Recent fix commits carry a test (`git log --grep fix -p` on a few). |

## Consistency

| Item | How to tell |
|---|---|
| One linter and formatter per language | Config files present and the gate runs them. |
| Style bans checked | The project's banned words or characters (from its rules file) are in `.guards/banned` or an equivalent check. Count old hits with `style-bans.sh --all`. |
| Feature ledger | A table of open features with state, switch, next action and a date; a checker reads it. Switches in code (env flags, settings columns) all appear in it. |

## Security

| Item | How to tell |
|---|---|
| No secrets in git | `secret-scan.sh --all`; `git ls-files` for `.env`, keys, certificates. A hit already in history is a finding: rotate it, the owner decides. |
| Secrets from the environment | Config reads env or a secret store; `.env.example` holds names, not values; `.env` is in `.gitignore`. |
| Outside input validated | Request bodies and model output pass a schema; ids from them are checked. |
| Fail closed | Spot-read lookups that default to zero or empty on failure. |

## Access

| Item | How to tell |
|---|---|
| Ownership checks | Every route or tool taking an id scopes its query by the caller (tenant, user, team). Grep for queries by id alone. |
| Access tests | Each endpoint's test covers happy path, 401, foreign id, refused role. Count endpoints without them. |
| A check that finds gaps | Something in the gate fails when a new endpoint has no access tests. |

## Data and backups

| Item | How to tell |
|---|---|
| Inventory | What cannot be recreated is written down. |
| Backups run | A schedule, a sidecar or a managed setting takes them. Find it. |
| Proven fresh | A command can say when the newest backup finished. Run it, read-only. |
| Monitor | Something alerts when backups stop (age, not just status). |
| Restore drilled | A drill script or runbook, and a date it last passed. |
| Dry run default | Maintenance and bulk commands change nothing without a write flag. |
| Immutable history | Records history depends on are inserted, not updated. |

## Multi-agent safety

| Item | How to tell |
|---|---|
| Agent rules file | CLAUDE.md or AGENTS.md states the gate, add by name, no stash or reset, the push and merge policy. |
| Agent guard | Each agent the project uses has a pre-tool hook (`.claude/settings.json`, `.codex/hooks.json`, `.gemini/settings.json`, `.cursor/hooks.json`, `.github/hooks/`) refusing `--no-verify`, force push, stash, reset --hard, add -A. |
| Worktrees | Sessions use worktrees, or the rules say who owns which files. |
| Shared resource locks | Tests that share a fixed port or device take a lock that survives a dead holder. |

## Deploy

| Item | How to tell |
|---|---|
| Deploys from a gated tree | The deploy script refuses a dirty tree or a branch other than main. |
| Health gate | It waits for a health check and fails with logs. |
| Backup before migration | Migrations run after a backup, are forward only, tested on a copy. |
| Way back | A written rollback, tried at least once. |
| Outside-world limits | Calls that spend money or post publicly are rate limited, capped per item, with a stop switch. |
