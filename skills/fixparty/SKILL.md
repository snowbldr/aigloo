---
name: fixparty
description: Whole-project code, architecture, security and UX audit that fixes what it finds. Researches the project first, splits it into lanes (one session per major component plus cross-cutting security, UX and reliability lanes), runs them in parallel worktrees with clear ownership, then verifies, merges and hands the operator one list of decisions. Use when the user runs /fixparty, or asks to audit and clean up a whole app, make the foundation solid, find slop, cruft and duplicate code across the codebase, or "get audit sessions running".
---

# fixparty

A party of auditors, each owning one part of the project, each fixing what
is safe to fix and reporting the rest. You are the host: you research,
split the work, brief the lanes, then verify, merge and report. You do not
audit code yourself beyond spot-checking what the lanes claim. "The
operator" below is the person who ran the skill.

Arguments, all optional: a focus ("ui only", "skip security"), extra lanes,
or a note on why now (pass it into every brief; it sets the bar for what
"solid" means).

Done means: every lane has a committed report and committed fixes on its
own branch, each claimed fix was spot-checked, the branches are merged on
one integration branch with every project gate green, and the operator has
one ranked list of decisions only they can make. Never deploy or push to
the default branch without the operator's word in this conversation.

## Phase 1: recon (you, before any lane starts)

The lanes start blank. Everything they must not rediscover, and everything
that would make two of them collide, comes from this phase. Do it yourself
or with read-only Explore agents on a cheaper model; keep the conclusions,
not the file dumps.

Find and write down:

1. Shape. Read CLAUDE.md, AGENTS.md, README, architecture docs, build and
   compose files. List the components: each service, deployable, package
   tree or language island, with its root folder and rough size (files,
   lines). Note which talk to each other and through what (HTTP, queue,
   DB tables, shared packages).
2. Conventions and rules. Project instructions, lint config, framework
   rules, data-integrity rules, "never do X" lines. Lanes must obey them.
3. Gates. How each component is tested, linted and built; what the
   pre-commit hook and deploy script run; how long the slow suites take.
4. Shared test infrastructure. A shared test database, fixed ports,
   singleton containers, global caches. Parallel lanes running tests at
   once will collide on these (it happened: sessions dropped each other's
   test DB mid-run). Find how to run each suite privately (env vars for DB
   name and ports) and put that in every brief. If no private mode exists,
   say which suites must run one at a time.
5. In-flight and off-limits work. `git status`, open branches and
   worktrees, open PRs, other running sessions, untracked files, dormant
   or paused features named in the docs, areas another branch is
   rewriting. Lanes report on these but do not edit them.
6. Settled decisions. Search project memory (memory files, any memory
   tool the session has, decision docs, ledgers, ADRs) for what was already decided and why, so no
   lane "fixes" a deliberate choice. Quote them in the briefs.
7. Production. How it is deployed, what touches real money, real
   customers or real external accounts. Anything a fix could change in
   production behaviour is an operator decision, not a lane fix.
8. The humans. Who uses the UI and for what job; the main flows. The UX
   lane needs this.

Write it to a scratch folder outside the repo as `fixparty-recon.md`. It is the record every
lane is briefed from.

## Phase 2: plan the lanes

Component lanes: one per major component from recon. Merge small ones
(under a few thousand lines, or tightly coupled) into a neighbour; split a
huge one only along a real seam. Each component lane owns its folder: only
it edits there.

Cross-cutting lanes, on by default:

- Security: auth, tenant or user isolation, input validation, secrets,
  file and path handling, injection, dependency advisories (`npm audit`,
  `govulncheck`, `pip-audit` and kin). It owns security fixes everywhere,
  so component lanes report security findings to it instead of fixing
  them. This rule exists because without it the security and API lanes
  fixed the same bugs two different ways and the merge had to pick.
- UX: walks the app as its user would, flow by flow, in a browser when
  one can run locally. Finds clunky flows, dead ends, half-built screens,
  inconsistent patterns. It fixes nothing in UI files itself: every
  finding goes to the UI lane, which owns those files. The UX lane writes
  its report as it goes and ends with a findings list the UI lane can act
  on (screen, problem, proposed change, severity). You forward that list
  to the UI lane's session as soon as it arrives, and the UI lane fixes
  what is safe on its own branch and marks each item FIXED, OPERATOR or
  OPEN in its report. If the project has no UI lane, the UX lane owns the
  UI files instead.
- Reliability: what happens at the edges. Timeouts on every outside call,
  retries and idempotency, what a failure tells a human, stuck states with
  no sweeper, unbounded growth, scheduled work that never runs. Reports
  from earlier runs found the worst risks here. Fold it into the backend
  component lane when the project has one small backend.

Opt-in lanes, only when recon shows a signal (say which signal):

- Data and schema: migrations, constraints, indexes, orphaned rows. When
  there is a real database with history.
- Tests and CI: flaky tests, shared-state collisions, slow suites, gaps on
  the money path. When recon found collisions or the suites are slow.
- Unfinished work: asked versus built versus abandoned, feature flags
  left off, half-built screens. When the docs or user mention a pile of
  half-built things. Report only; deleting a feature is an operator call.
- Performance: only with a named constraint and a way to measure it.

Keep at most six lanes writing at once. More lanes mean more overlap, more
merge work and a longer decision list for the operator; past six the
return drops. Show the operator the lane table (lane, owns, does not
touch, why) in one message and start; do not wait for approval unless
recon found something that changes the scope.

## Phase 3: brief and start the lanes

Each lane is its own session or agent in its own git worktree, on the
strongest model available. Use whatever your harness offers for that: in
the Claude Code desktop app, `start_session` with `use_worktree: true` and
`context` "fresh" gives each lane a session the operator can open and
steer; elsewhere, a subagent with worktree isolation (`isolation:
"worktree"` on the Agent tool), or a worktree per lane by hand
(`git worktree add`). Sessions are better than subagents for this: lanes
run for a long time and the operator may want to talk to one.

Every brief is self-contained and has:

- Goal: audit this lane for flaws, poor decisions, duplicate code, cruft,
  fluff and slop; make it as clean and sleek as possible; fix what is
  safe; the operator's why-now in their words.
- Owns: the folders it may edit. Does not touch: everything else, plus
  the in-flight and dormant areas from recon by name.
- Settled decisions it must not undo, quoted from recon.
- Rules and conventions from recon, and the project's own instructions
  file by path.
- How to run its gates privately (DB name, ports, timeouts), and which
  suites must not run while others do.
- Fix versus hold. Fix: bugs with a test that shows them, dead code,
  duplication, needless layers, wrong names, missing tests on touched
  code. Hold for the operator: anything that changes what production
  does, removes or hides a feature, touches money, customers or external
  accounts, edits dormant work, or needs a production read. Held items
  name the exact change and the command to check it.
- Report: `<docs folder>/audits/<lane>.md` (use the project's docs folder
  from recon), committed on its branch. Start with the commit audited and
  how it was checked, then a top-ten table ranked by risk to the business
  (not by ugliness) with a state per row (FIXED with test, OPERATOR, OPEN
  with reason), then the detail, then "what is good" so it is not lost,
  then what could not be checked.
- Discipline: small commits, one concern each; every gate green before
  each commit; never push, deploy, merge or switch the main checkout's
  branch; end with a summary naming the branch, the commits and the
  operator list.

Security and reliability lanes may use read-only sub-reviewers for wide
sweeps, but must re-read each finding in the source before acting on it.

## Phase 4: verify, merge, report (you)

As each lane reports (forward the UX findings list to the UI lane the
moment it arrives; the UI lane is not done until it has answered every
item):

1. Read its report and diff. Spot-check its top three FIXED claims: the
   test exists and fails without the fix. A note is a report, not proof.
2. When all lanes are in, create an integration branch in its own
   worktree. Merge lanes one at a time, smallest risk first, running the
   affected gates after each. Doc conflicts (progress logs, import
   lists): keep both sides. Code conflicts where two lanes fixed the same
   thing: keep the stricter version and adjust its tests; say which.
3. Run every gate the deploy runs, on the integration branch, alone.
4. Report to the operator: what changed per lane (one line each), what
   was verified and how, and one merged decision list ranked by risk,
   each item with its exact action. Then ask whether to fast-forward the
   default branch and deploy, using the project's own deploy path.

If a lane is stuck or its branch breaks the gates, send it back to that
session with the failure; do not fix lane work yourself beyond a merge
conflict.
