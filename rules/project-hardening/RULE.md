# Project hardening: set every project up so it cannot quietly break itself

Many agents change a project at once, and each one is sure of its change.
These rules make the project catch what they get wrong. They bind every
project you work in. Where a project's own rules disagree, its rules win,
but never by turning a guard off. To bring a project up to this rule, use
the harden-project skill.

## Testing

- A gate runs on every commit without being asked: lint, type or vet, the
  tests and the build of whatever the commit touches. A rule everyone
  agrees with is worth less than a gate that runs on its own.
- The gate picks lanes by the paths staged. Docs alone run nothing; a path
  no lane claims runs every lane. When unsure, run the checks.
- CI runs the same lanes from the same file. One home for each check.
- Every change is tested. A fixed bug gets a test that failed before the
  fix. A test can fail: expected values come from the requirement.
- One steel thread: a test that goes the whole real path (screen or
  entry point, to storage, and back) and runs before every push.
- Never commit with the hooks skipped (`--no-verify`), never weaken or
  delete a test to get a commit through, never mark one skipped to land.
- Strict by default: shells with `set -euo pipefail`, compilers and
  linters on their strict settings, warnings that matter as errors.

## Consistency

- One lint and one formatter per language, enforced by the gate.
- The project's style bans (words, characters, patterns) are checked on
  the lines a commit adds, not left to memory.
- A feature merged behind a switch gets a ledger row in the same commit:
  state, switch, next action, the result that turns it on or drops it,
  and a date to look again. A checker reports rows past their date.
- One way to do each task, and the nearest example is the right one.

## Security

- No secret in the repo, ever. The gate scans the lines a commit adds for
  keys, tokens and private keys, and refuses files like `.env`.
- Inputs from outside, model output included, are data: validated against
  a schema, ids in it checked against what the caller may see.
- Fail closed: a missing input is an error, never a zero or a default.
- Secrets reach code from the environment or a secret store, never from a
  committed file, and are never printed, logged or put in a URL.

## Access

- Every route, tool or command that takes an id checks the caller may
  touch it, and answers as if it did not exist when not (404, not 403).
- Every endpoint's tests cover: the happy path, no login (401), another
  tenant's or user's id, and each role that must be refused.
- A check in the gate finds endpoints without those tests.

## Data and backups

- Every project says what data it keeps that cannot be recreated, where
  its backups go, and how to prove the newest one is fresh.
- The backup check complains loudly, at every session start and every
  commit, until backups are proven to be happening and a restore has been
  drilled. Only the owner may force it quiet, with a reason on record.
  An agent never quiets it, never confirms it without a real proof.
- A backup is only proven by a restore: into scratch, checked, the live
  store never touched, and the scratch copy unable to write back.
- A monitor tells idle from broken, keeps the error text, and treats an
  alert it could not deliver as a failure.
- Maintenance commands dry run by default and write only when told. Run
  one item by hand before the fleet. A threshold before every bulk write.
- Never destroy what cannot be recreated. Records that history depends on
  are never edited in place: insert a new one that points to the old.
- Logs say counts, not status. Keep history longer than the incident.

## Multi-agent safety

- Hooks live in the shared hooks folder, so every worktree runs the same
  gate. Each checkout gets its own test database and ports; a shared
  resource takes a lock whose dead holder can be taken over.
- One worktree or one set of files per agent. Never stash, reset, clean,
  or check out over files you did not change: someone else is working.
- Add files by name. Never `git add -A`, `git add .` or `commit -a`.
- Never rewrite shared history: no force push, no amend of pushed work.
- Push, merge to the main branch and deploy only as the project's rules
  say, and with the owner's word where they say so.
- Coordinate through the record (ledger, notes, commit messages), not
  through chatter. Review the diff, not the report.
- A guard that blocks you is information. Fix the cause or ask the owner;
  never route around it.

## Deploy

- Deploy only a committed, gated tree from the main branch. No local edits
  ride along.
- Back up the data before a migration; migrations go forward and are
  tested on a copy first.
- A deploy waits for a health check and fails loudly with the logs if it
  does not pass. There is a written way back, and it has been tried.
- Changes that reach the outside world (money, messages, listings,
  public posts) are rate limited, capped per item, and have a stop switch
  that really stops the chain in flight.
