# Guards (merge into the project's CLAUDE.md or AGENTS.md)

Fill each placeholder with the project's real command or path, in the
project's own voice. Drop a line only when the project has no such thing,
and say so in the report.

## Gate

- `<check command>` (lint, tests, build) passes before any commit. The
  pre-commit hook runs the lanes in `.guards/lanes`; install it with
  `.guards/install-hooks.sh` (`<setup command>` runs it). Never commit with
  `--no-verify`, never weaken, skip or delete a test to land a change.
- A new check goes in `.guards/lanes`, once. CI runs that same file.
- `<steel thread command>` runs the whole real path before every push.
- Every bug fixed gets a test that failed before the fix.

## Security and access

- Every route or tool that takes an id checks it belongs to the caller
  and answers 404 otherwise. Its tests cover the happy path, no login
  (401), another `<tenant/user/team>`'s id, and each refused role.
- No secret in a file. Secrets come from `<env or secret store>`; never
  print, log or commit one. `.guards/secret-scan.sh` runs on every commit.
- Outside input and model output are data: schema checked, ids checked
  against what the caller may see, numbers that matter computed in code.

## Data

- What cannot be recreated is listed in `.guards/backups`. If the backup
  check is loud at session start, tell the user first. Never quiet it and
  never confirm it without a real proof; that is the owner's call.
- Maintenance commands dry run by default; `<write flag>` applies. Run one
  item by hand before the whole set.
- `<immutable tables or files>` are never edited in place: insert a new
  record that points to the old one.
- Migrations go forward only, run on a copy first, after a backup.

## Many agents at once

- Work in your own worktree or your own set of files. Never stash, reset,
  clean or check out over files you did not change.
- Add files by name. Never `git add -A`, `git add .` or `commit -a`.
- No force push. `<push policy: who pushes and merges to main>`.
- A feature behind a switch gets a row in `<ledger path>` in the same
  commit. Before stopping with work unfinished, update its next action and
  look-again date.
- A guard that refuses you is information: fix the cause or ask the owner.

## Deploy

- `<deploy command>` runs only from a clean, committed, gated tree on main,
  `<with the owner's word / by the owner>`. It waits for `<health check>`
  and prints the logs when that fails. The way back is `<rollback>`.
