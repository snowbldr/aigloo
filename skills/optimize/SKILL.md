---
name: optimize
description: Make something faster, smaller, cheaper or lighter, for real. Say what better means and guard the number against gaming, build a harness you trust, find the one constraint by profiling against a floor, attack it with the cheapest lever, prove each change with interleaved runs and a differential test, and stop when users can no longer tell or the constraint moves. Use for any optimization of code, a library, a service, a query, a build, a pipeline, a bundle, memory use or a process; when the user says slow, speed up, optimize, tune, benchmark, too big, too expensive, bottleneck, throughput or latency; and before claiming that anything is faster or better.
---

# Optimize

Most optimization effort is wasted three ways: on the wrong part, measured
badly, or spent moving a number while the real result gets worse. This
skill is the order of work that avoids all three, and the ways of
measuring and the techniques that have paid off in practice.

It comes from two optimization rounds that worked. A UI library went from
about twice the time of hand-written DOM code to within a few percent of
it, and rose from the middle of a public benchmark into the top twenty. A
web framework went from half the speed of the raw server engine under it
to within a few percent of it, and from sixth to third in a public
benchmark. Their lessons appear below as examples. The method also draws
on Goldratt's [theory of constraints](https://en.wikipedia.org/wiki/Theory_of_constraints),
Brendan Gregg's [USE method](https://www.brendangregg.com/usemethod.html),
Knuth on premature optimization
(["Structured Programming with go to Statements"](https://doi.org/10.1145/356635.356640), 1974),
[Amdahl's law](https://en.wikipedia.org/wiki/Amdahl%27s_law),
[Little's law](https://en.wikipedia.org/wiki/Little%27s_law),
[Kingman's formula](https://en.wikipedia.org/wiki/Kingman%27s_formula) and
[Goodhart's law](https://en.wikipedia.org/wiki/Goodhart%27s_law).

Two references go with it:

- [references/measuring.md](references/measuring.md): harnesses, profilers,
  load generators, memory and size, noise, and checking a result is real.
  Read it before the first measurement.
- [references/techniques.md](references/techniques.md): the levers that
  paid off, by kind of system, and the ones that did not. Read it when
  choosing what to change.

Done means: the user knows what better meant, what the constraint was,
what changed, how much the real result improved with the evidence (runs,
spread, conditions, the correctness check), what it cost, and what the
constraint is now.

## 1. Say what better means

Write the outcome as one number with a direction and a condition: "p95
latency of checkout at 200 requests a second", "script time to create
1,000 rows, as a ratio to plain DOM code", "minified and gzipped bundle
size", "cost per thousand jobs". If the user's word is vague (faster,
lighter, better), say in one line how you read it.

Then write three more lines next to it:

- The guard. What could move the number without improving the outcome?
  Dropping slow requests, skipping tests, caching the benchmark's exact
  answer, a trick that only works on the benchmark. Pair the number with a
  check of the real thing. A measure that becomes a target stops measuring.
- What must not get worse: correctness first, then the public API,
  reliability, memory, size, readability. Write which of these the user
  will trade and which never.
- When to stop. Often it is not a number but a person: stop when no user
  could tell the difference. Ask what would be enough.

If a public benchmark is involved, read its rules before the first change
and write down what counts as fair (documented APIs only, no tuned flags,
no response caching, and so on). Gains built as real features survive
scrutiny; tricks aimed at the benchmark get flagged, and a jump in the
rankings brings that scrutiny.

## 2. Build a harness you trust

No number is worth reading until the harness is checked:

- Reproduce the real measurement locally: the same workload, the same
  settings (CPU throttling, request mix, data sizes), the same warmup and
  the same way of computing the result. Check one number against the
  official or production figure before trusting the rest.
- Fix what is broken first. A benchmark app that fails some operations, a
  harness that skips steps, or code that errors on the measured path gives
  numbers that mean nothing.
- The load or test driver must be stronger than the thing measured. A
  load generator that tops out below the server makes every server look
  alike.
- Measure against a floor: the same work done by the simplest possible
  code (hand-written DOM, the raw engine with the same routes, a plain
  loop). Report the ratio to the floor, run in the same session, since
  absolute numbers drift with the machine.
- On a busy or shared machine, prefer a number that holds under
  contention: CPU time per operation rather than throughput.

[references/measuring.md](references/measuring.md) has the details.

## 3. Find the one constraint

A system goes as fast as its slowest necessary step. Improving anything
else does nothing for the whole (Goldratt).

- Profile, do not guess. Most of the time is in a small part of the code,
  and intuition about which part is usually wrong (Knuth). In both rounds
  above, the biggest win was not where the owner expected: a quadratic
  re-render on every update in one, and a thrown and caught parse error on
  every bodiless request in the other.
- Split the total into the part you control and the part you do not. In a
  browser, paint and layout can be 80% or more of each operation and are
  the same for every library; the script time shows the real gap. In a
  server, the kernel and the engine set a ceiling the application layer
  cannot pass.
- Break your cost down against the floor: unavoidable work, avoidable
  patterns, bookkeeping, machinery. Attack the largest avoidable part.
- For each resource (CPU, memory, disk, network, a lock, a pool, a queue,
  an outside API, a person's attention) check utilization, saturation and
  errors (Gregg's USE method). The constraint is usually the one saturated
  or queuing, not the busiest.
- Bound the gain before working for it (Amdahl): speeding up a share p of
  the time by a factor s gives at most 1 / ((1 - p) + p / s) overall. When
  the part you control is 15% of the request, no rewrite of it can give
  more than about 15%. That number is also when to stop.
- Queues: waiting time is work in progress divided by throughput (Little),
  and waits grow sharply as a resource nears full use (Kingman). The
  cheapest fix for a long wait is often less work in progress or more
  slack. Never plan a resource at 100%.

Write the constraint down in one sentence with the measurement that shows
it. A large share in a profile is a lead, not a promise: a parser that was
18% of the profile gave nothing end to end, because the path was already
at its floor.

## 4. Cheapest lever first

In order, stop at the first that is enough:

1. Delete. Does the slow step need to happen at all, this often, for this
   caller? Work not done is the fastest work. Remove code that did not
   measurably help: it costs size and attention.
2. Fix the algorithm. Look for hidden quadratic work, repeated scans,
   re-doing work whose input did not change. One identity check took an
   update from 5.4 ms to 0.6.
3. Skip work nobody observes. Make it lazy, decide it once at setup
   instead of per call, take a fast path for the common shape.
4. Use the constraint better: batch, cache in front of it, stop it
   waiting, feed it steadily, or move the work to a faster layer (the
   engine's native path, the database, the compiler).
5. Only then make the constraint itself faster: fewer allocations, tighter
   loops, cheaper primitives.

[references/techniques.md](references/techniques.md) lists the levers by
kind of system, with what each gained and what did not work.

## 5. One change, proven

- Write the bar before the run: the baseline, the gain that would count,
  and the result that would end the idea.
- Change one thing at a time, then measure all the kept changes together.
  Two changes at once teach nothing about which one helped.
- Compare interleaved runs against a frozen copy of the old code (A B A B,
  at least five a side, never all of A then all of B). Report the median
  and the spread, and the conditions.
- A difference inside the run-to-run noise is no result. Before believing a
  regression or a win, run it again on a quiet machine; bisect old commits
  if it persists. Early numbers on a loaded machine have been wrong in
  both directions.
- Confirm the work really ran: the same items processed, no swallowed
  errors, no stale cache, the right build under test (grep the built
  output for a string unique to the change).
- Prove behaviour did not change: run the tests, and also a differential
  test that sends the same inputs to the old and new code and compares
  the outputs. Randomized tests (hundreds of random operations against a
  simple model) find ordering bugs that hand-written tests miss. In the
  framework round, the differential test caught two real regressions the
  unit tests passed.
- List every change that alters behaviour, however small, for the user to
  accept.

## 6. Stop

Stop when the outcome clears the bar, when users can no longer tell the
difference, or when the constraint has moved somewhere you do not control.
Each further gain costs more than the last, and usually costs size,
memory or clarity. Then measure what the speed work cost elsewhere: one
round of speed work tripled a bundle's size, and the next round had to win
that back.

Keep slack. A system tuned to the edge has no room for a bad day.

## 7. Working with several agents

Optimization fans out well when it is split with care:

- First a read-only phase: the real standings, the profile, the harness,
  and a study of how the fastest competitors do it (their source, and for
  compiled frameworks their compiled output).
- Then one agent per area in its own worktree, each owning named
  functions, merged one at a time into an integration branch with the
  tests after every merge.
- Each brief carries the profile numbers, what not to touch, how to
  measure its own worktree, and the report to return: a before and after
  table, what was kept and what rejected with numbers, and any contract
  other agents must keep.
- Never let agents share a build output, a scratch folder or a machine
  during final measurements. Final runs happen alone, one after another.

## 8. Report

Answer first: the change in the user's number, with the evidence. Then:

- the constraint, and how it was found
- what changed, one line each, with its own measured gain
- before and after: runs, spread, conditions, the ratio to the floor
- the guard and the correctness check, with what they showed
- every change in behaviour, for the user to accept
- what it cost (size, memory, complexity)
- what was tried and did not help, with numbers
- the constraint now, and whether more is worth doing

Say plainly when a change did not help. A null result removes a branch
from the search; it is not a failure. Local numbers predict the direction
more reliably than the size: say so when estimating an official result.
