# Results: the park paths example

One run of the whole method on [`paths.py`](../paths.py), the toy problem
that ships with the skill, to show what the driver produces and how far
to trust it. Every score is a model score, not a measurement.

The problem: a 24 by 24 lawn with five gates (red) and a pond (blue). Lay
paving so people can walk between every pair of gates without long
detours, keeping as much lawn as possible. Nothing says what the network
should look like.

Run on an 11-core laptop (Apple silicon) with uv 0.13. Runs are limited by
time, not generation count, so a rerun lands close to these numbers but
not on them.

## 1. Known designs first

    uv run evolve.py probe example/paths.py -o out
    uv run evolve.py refs example/paths.py -o out/refs

![references](1-references.png)

Three hand-drawn designs (a ring round the edge, a spine, a hub) and two
extremes. The best hand design, the ring, scores 149.8. Paving everything
scores 100; paving nothing but the gates fails the checklist.

## 2. A one-minute run

    uv run evolve.py run example/paths.py --minutes 1 --seed 1 -o out/run1

![one-minute run](2-one-minute-run.png)

From random noise to a clean network in about 330 generations (3 seconds
of the minute); 90% of the gain was in by generation 103. Best 151.3,
above every hand design, and it passes every check: all gates linked, one
piece, no dead ends. Its shape is none of the three hand designs: a loop
round the pond that cuts the corners on diagonals, so walks between
neighbouring gates are shorter (longest detour 1.25 against the ring's
1.41).

The review packet flagged one thing unasked: the sparse kind of start died
out by generation 2, because random sparse tiles almost never link two
gates.

## 3. Sprints, then a long run seeded from them

    uv run evolve.py sprints example/paths.py --n 4 --minutes 1 -o out/sprints
    uv run evolve.py run example/paths.py --seed-from out/sprints --minutes 3 --gain 0.25 -o out/long

![sprint winners](3-sprint-winners.png)

Four one-minute runs with different seeds scored 149.9 to 151.7. All four
found the same kind of answer, a loop round the pond with diagonal cuts,
which says the answer is robust rather than luck. The three-minute run
seeded from them reached 152.3 (84 tiles, longest detour 1.25) within 18
generations and found nothing better after; the driver says so rather
than letting the clock run on.

## 4. Does the cheap score lie?

    uv run evolve.py rescore example/paths.py out/run1 out/sprints out/long

The search scores walks in four directions. The finer model walks in eight
directions with true distances. Rescored with it:

| design | cheap score | finer score | change |
|---|---|---|---|
| long run | 152.3 | 147.5 | -4.7 |
| sprint s03 | 151.7 | 147.2 | -4.5 |
| one-minute run | 151.3 | 146.6 | -4.7 |
| sprint s01 | 150.1 | 146.4 | -3.7 |
| sprint s02 | 149.9 | 145.7 | -4.1 |
| ring (hand) | 149.8 | 142.8 | -7.0 |
| spine (hand) | 149.7 | 143.8 | -5.9 |
| hub (hand) | 149.5 | 143.5 | -6.0 |

Every searched design falls less than the hand designs do, so the search
was not leaning on a quirk of the cheap model. Its lead widens under the
truer one.

## 5. Refinement

    uv run evolve.py refine example/paths.py out/long --minutes 1 -o out/refined

![refined](4-refined.png)

The second pass cleans the rough result without losing anything it had:
the staircases become straight runs, and every term is unchanged (score
152.3, 84 tiles, longest detour 1.25, all checks pass).
