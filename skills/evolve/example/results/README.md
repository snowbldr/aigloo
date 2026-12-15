# Results: the park paths example

One run of the whole method on [`paths/main.go`](../paths/main.go), the
toy problem that ships with the skill, to show what the driver produces and how far
to trust it. Every score is a model score, not a measurement.

The problem: a 24 by 24 lawn with five gates (red) and a pond (blue). Lay
paving so people can walk between every pair of gates without long
detours, keeping as much lawn as possible. Nothing says what the network
should look like.

Run on an 11-core laptop (Apple silicon) with Go 1.24, from the evolve
folder. Runs are limited by time, not generation count, so a rerun lands
close to these numbers but not on them.

## 1. Known designs first

    go run ./example/paths probe -o out
    go run ./example/paths refs -o out/refs

![references](1-references.png)

Three hand-drawn designs (a ring round the edge, a spine, a hub) and two
extremes. The best hand design, the ring, scores 149.8. Paving everything
scores 100; paving nothing but the gates fails the checklist.

## 2. A one-minute run

    go run ./example/paths run --minutes 1 --seed 1 -o out/run1

![one-minute run](2-one-minute-run.png)

From random noise to a clean network in 272 generations, about one second
of the minute; 90% of the gain was in by generation 124. The minute ran
32,345 generations and the last 32,000 found nothing better, which the
driver says plainly. Best 151.5, above every hand design, and it passes
every check: all gates linked, one piece, no dead ends. Its shape is none
of the three hand designs: a loop round the pond that cuts the corners on
diagonals, so walks between neighbouring gates are shorter (longest detour
1.28 against the ring's 1.41).

The review packet flagged one thing unasked: the sparse kind of start died
out by generation 2, because random sparse tiles almost never link two
gates.

## 3. Sprints, then a long run seeded from them

    go run ./example/paths sprints --n 4 --minutes 1 -o out/sprints
    go run ./example/paths run --seed-from out/sprints --minutes 3 --gain 0.25 -o out/long

![sprint winners](3-sprint-winners.png)

Four one-minute runs with different seeds scored 151.0 to 152.7, and they
found two kinds of answer: a loop round the pond (s03, s00) and a bar
across the top half with branches down to the low gates (s01, s02). The
problem has more than one good answer, and the user should see both. The
three-minute run seeded from them kept s03's loop at 152.7 (81 tiles,
longest detour 1.21) and found nothing better in 77,000 generations; the
driver says so rather than letting the clock run on.

## 4. Does the cheap score lie?

    go run ./example/paths rescore out/run1 out/sprints out/long

The search scores walks in four directions. The finer model walks in eight
directions with true distances. Rescored with it:

| design | cheap score | finer score | change |
|---|---|---|---|
| sprint s03 (and the long run) | 152.7 | 147.4 | -5.3 |
| sprint s01 | 152.1 | 146.4 | -5.7 |
| one-minute run (and s00) | 151.5 | 146.6 | -4.9 |
| sprint s02 | 151.0 | 146.2 | -4.9 |
| ring (hand) | 149.8 | 142.8 | -7.0 |
| spine (hand) | 149.7 | 143.8 | -5.9 |
| hub (hand) | 149.5 | 143.5 | -6.0 |

Every searched design still beats every hand design under the truer model,
and all but s01 fall less than the hand designs do, so the search was not
leaning on a quirk of the cheap model. s01 falls a little more than the
spine; its diagonal staircase is where the two models disagree.

## 5. Refinement

    go run ./example/paths refine out/long --minutes 1 -o out/refined

![refined](4-refined.png)

The second pass cleans the rough result without losing anything it had:
the staircases become straight runs, and no term falls. The rough score
rises from 152.7 to 153.6 (one tile fewer, walks a little more direct),
the longest detour stays 1.21 and all checks still pass.
