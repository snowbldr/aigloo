# Results: the igloo example

Pictures and the step table are written by `go run . gallery` in
`example/igloo`; the search's best design came from
`go run . run --minutes 1 --seed 25 -o out/run25` (476 generations in 60
seconds). Every temperature here is the model's, not a measurement of a real
igloo: the model is fitted where data exists and guesses where it does not
(see "What is measured and what is not" below).

The question: which snow-block shelter keeps four sleeping people warmest
through a night at −25 °C with a 10 m/s wind from any side, for the least
building by two people? The search may use one to four domes of any size and
profile, a pillar under a ring vault, a door in the wall or a dug tunnel of
any length, depth and bends, snow banked over a dome, and chinked tunnel
joints.

![the classic igloo, three small domes, a ring vault and the search's best](igloo.png)

Each picture is the design that was scored, rendered as built. The plan in
the corner shows it from above with a ring of 16 wind directions: blue where
that wind leaves the inside cold, orange where it stays warm, hollow where
the structure itself stands upwind of the door.

| Design | Inside, mean | Hours for two | Score | Checks |
|---|---|---|---|---|
| classic igloo: 3.6 m dome, straight 2.5 m tunnel dug 1 m | −19.3 °C | 4.0 | −28.9 | all pass |
| three small domes | −19.7 °C | 5.6 | −74.9 | only three people fit |
| ring vault on a pillar, 4.4 m across | −20.0 °C | 6.2 | −52.2 | all pass |
| found by a one-minute search | −6.3 °C | 4.4 | −6.7 | all pass |

## What the search found

One dome 3.7 m across and 1.55 m high, banked with 15 cm of snow, and a 2 m
tunnel that turns 90° right at the dome wall and runs alongside it. The
tunnel is dug 1.12 m down, so the sleeping floor stands 0.32 m above the top
of the door, and its joints are chinked. The inside holds at −6.3 °C whichever
way the wind blows.

From the classic igloo to the found design, one change at a time:

![the steps from the classic igloo to the found design](steps.png)

| Step | Inside, mean | Worst wind | Hours | Score |
|---|---|---|---|---|
| classic | −19.3 °C | −20.2 °C | 4.0 | −28.9 |
| + the tunnel turns at the dome wall | −15.1 °C | −17.3 °C | 3.9 | −19.0 |
| + floor 0.32 m above the door's top | −13.1 °C | −15.6 °C | 4.0 | −15.8 |
| + tunnel joints chinked | −12.3 °C | −13.8 °C | 4.0 | −14.3 |
| + dome banked with 15 cm of snow | −7.8 °C | −9.0 °C | 4.7 | −12.6 |
| found by the search (lower, wider dome) | −6.3 °C | −6.4 °C | 4.4 | −6.7 |

The same found design with a straight tunnel is back at −19.3 °C. The bend
slows the gusts before they reach the step up to the sleeping floor, and
the step then holds the warm air in: the warmer the inside, the heavier the
cold air in the entrance is by comparison, and the better the step holds.
Below some gust strength the inside stays warm on its own.

Most of this is traditional practice: the raised sleeping platform, banked
walls and chinked joints. Entrance tunnels that bend are known too. The
pairing the search leaned on, a tunnel that turns at once to hug the dome,
together with a step up, is one we have not seen described, though we have
not searched for it.

## What is measured and what is not

- Air leaking through the block joints is fitted to Turner et al., "Carbon
  monoxide exposure in mountaineers on Denali", Alaska Medicine 30(3), 1988:
  about 13 air changes an hour in a fresh-block igloo, 4 to 5 once its walls
  had glazed, 3.6 in a snow cave whose entrance was below its sleeping floor
  (its air change followed its vent, not its entrance).
- Gusts at the door follow BS 5925 (0.025 times the opening's area times the
  wind speed).
- Shell statics are membrane theory for a shell of revolution under its own
  weight; hoop tension beyond 1 kPa fails the check.
- Chosen, not measured: that gusts push with eddies at a quarter of the
  wind's speed; the smooth curve for how much cold air gets over the step;
  that chinking seals as well as glazing; every time per block, per metre
  dug and per square metre banked or chinked. The 13 °C jump from the bend
  rests on the first two: a different gust speed could make it larger or
  smaller.

The whole rules sheet, with each value and its basis, is written by
`go run . rules -o out/rules`.

## The hand-made references

The score was proved on these before any search: each keeps its expected
place (the hemisphere fails on hoop tension, the too-small dome on space).

![references](references.png)
