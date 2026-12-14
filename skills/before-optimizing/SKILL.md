---
name: before-optimizing
description: How to make something faster, cheaper or better without fooling yourself. Name the one constraint, measure it, guard the number against gaming, change one thing, compare runs fairly, and stop when the constraint moves. Use before any optimization of code, a service, a query, a build, a pipeline, a process or a queue; when the user says slow, speed up, optimize, tune, too expensive, bottleneck, throughput or latency; and before claiming that something is faster or better.
---

# Before optimizing

Most optimization effort is wasted on the wrong part, measured badly, or
spent making a number look good while the real result gets worse. This
skill is the order of work that prevents all three. It draws on Goldratt's
[theory of constraints](https://en.wikipedia.org/wiki/Theory_of_constraints), Brendan Gregg's
[USE method](https://www.brendangregg.com/usemethod.html), Knuth on
premature optimization
(["Structured Programming with go to Statements"](https://doi.org/10.1145/356635.356640),
1974), [Amdahl's law](https://en.wikipedia.org/wiki/Amdahl%27s_law), [Little's law](https://en.wikipedia.org/wiki/Little%27s_law)
and [Kingman's formula](https://en.wikipedia.org/wiki/Kingman%27s_formula), and
[Goodhart's law](https://en.wikipedia.org/wiki/Goodhart%27s_law).

Done means: the user knows what the constraint was, what changed, how much
the real result improved with the evidence (runs, errors, conditions), what
it cost, and what the constraint is now.

## 1. Say what better means

Write the outcome the user cares about as one number with a direction and
a condition: "p95 latency of the checkout call under 200 requests a second",
"cost per thousand jobs", "build time on a clean checkout". If the user's
word is vague (faster, cheaper, better), say in one line how you read it.

Write the guard next to it: the real result the number must not be allowed
to hide. Ask what someone, or an agent, could do to move the number without
improving the outcome. Fewer failed requests by dropping slow ones? Faster
builds by skipping tests? Pair the number with a check of the real thing
(the requests still succeed, the tests still run and pass). This is
Goodhart's law: a measure that becomes a target stops measuring.

Also write what must not get worse: correctness, reliability, readability,
memory, cost. An optimization that trades reliability for speed is not an
optimization.

## 2. Find the one constraint

A system goes as fast as its slowest necessary step. Improving anything
else does nothing for the whole (Goldratt). So before changing anything:

- Measure, do not guess. Profile, trace or time each stage of the real
  path, under realistic load and data. Knuth's warning is about guessing:
  most time is spent in a small part of the code, and intuition about which
  part is usually wrong.
- For each resource (CPU, memory, disk, network, a lock, a pool, a queue,
  an outside API, a person's attention) check utilization, saturation and
  errors (Gregg's USE method). The constraint is usually the one that is
  saturated or queuing, not the one that is busiest.
- Use Amdahl's law to bound the gain before working for it: speeding up a
  part that takes a share p of the time by a factor s gives at most
  1 / ((1 - p) + p / s) overall. A part that is 10% of the time can never
  give more than about 11%, however fast it gets.
- Queues: waiting time is work in progress divided by throughput (Little's
  law), and waits grow sharply as a resource nears full use, faster the
  more variable the work (Kingman). The cheapest fix for a long wait is
  often less work in progress or more slack, not a faster worker. Never
  plan a resource at 100%.

Write the constraint down in one sentence with the measurement that shows
it. If you cannot point to a measurement, you have not found it yet.

## 3. Cheapest lever first

In order, stop at the first that is enough:

1. Delete. Does the slow step need to happen at all, or this often? Work
   not done is the fastest work.
2. Use the constraint better: stop it doing work others could do, stop it
   waiting, batch or cache in front of it, feed it steadily.
3. Make everything else follow the constraint's pace, so work does not
   pile up in front of it.
4. Only then make the constraint itself faster or bigger.

Change one thing at a time. Two changes at once that help teach nothing
about which one did.

## 4. Compare fairly

A number is checked before it is trusted:

- Write the bar before the run: the baseline, the improvement that would
  count, and the result that would end the idea. Deciding after seeing the
  numbers is how noise becomes a finding.
- Run before and after alternated, at least five runs a side (A B A B ...,
  never all of A then all of B, which mixes the change with drift in the
  machine, the cache or the network).
- Confirm the work really ran: the same number of items processed, no
  errors swallowed, no cache serving stale results, no step skipped. A
  faster run that did less work is not faster.
- Report the spread, not only the best or the mean, and the conditions
  (machine, load, data size).
- Name what limited the measurement itself: was the benchmark bound by the
  thing you changed, or by something else?
- Check the guard from step 1 on the same runs.

## 5. Stop

Stop when the outcome clears the bar the user set, or when the constraint
has moved elsewhere. Then the old constraint is no longer worth work:
measure again and name the new one, or stop. Good enough now beats
perfect later ([Simon: satisfice](https://en.wikipedia.org/wiki/Satisficing)), and each extra gain costs more than the
last.

Keep slack. A system tuned to the edge has no room for a bad day.

## 6. Report

Answer first: the improvement in the user's number, with the evidence.
Then:

- the constraint, and how it was found
- what changed, one line per change
- before and after, with the runs, the spread and the conditions
- the guard: the real result still holds, with the check that shows it
- what it cost (complexity, memory, money, readability)
- the constraint now, and whether more is worth doing

Say plainly when a change did not help. A null result removes a branch
from the search; it is not a failure.
