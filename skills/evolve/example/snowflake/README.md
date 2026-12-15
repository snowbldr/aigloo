# Snowflakes: a second evolve example

Grow snow crystals with a cellular automaton, then let evolve find the
growth settings that make a flake look like a picture.

    go run .                      # a short search per target, about 3 minutes
    go run . --gens 40 --seeds 3  # the same, said in full
    go run . star probe -o out/probe
    go run . fern run --minutes 1 -o out/fern

With no arguments it runs every target and writes `results/`: a contact
sheet per target, `flakes.png` with the best flake beside each target,
`known.png` with the reference settings, and a `README.md` of the run's
numbers. Each search's own run folder (log, review packet, pictures) goes
to `out/`. With a target name first (`plate`, `star` or `fern`), the rest
is the ordinary evolve command line for that target.

## The growth rule

The model is C. A. Reiter, "A local cellular model for snow crystal
growth", Chaos, Solitons & Fractals 23 (2005) 1111 to 1119, implemented
as the paper gives it ([crystal.go](crystal.go)). Every cell of a
hexagonal grid holds an amount of water. A cell at 1 or more is ice. A
cell is receptive when it is ice or touches ice. Each step, receptive
cells keep their water out of diffusion and gain a constant amount; the
water in the other cells diffuses, with receptive cells taking part as
zero, so the crystal soaks vapour up from around it. Cells on the grid's
edge stay at the background level, the air far away.

| Knob | Reiter's name | In plain words |
|---|---|---|
| background level | beta | how humid the air is |
| constant addition | gamma | how much vapour freezes onto the surface each step |
| diffusion | alpha | how fast vapour spreads through the air |
| steps | | how long the crystal grows |
| seed | | the shape of the first speck of ice: dot, pair, bar, triangle or hexagon |

Reiter charts the kind of crystal over beta and gamma, much as the Nakaya
diagram charts real snow over temperature and supersaturation. On this
grid (see `known.png` in the results): a lot of surface growth with slow
diffusion makes plates, little surface growth makes thin stars and ferns,
and air near saturation makes lacy crystals full of holes. There is no
temperature knob in the model; humidity and surface growth together do
that work.

Two things here are not in the paper. The seed shapes: Reiter starts from
one cell; the other seeds are this example's, to let the search break the
six-fold symmetry the way a lopsided nucleus does. And the grid is small
(radius 40 cells) so a growth takes a few to a few hundred milliseconds.
Reiter's noise-free rule is kept; no noise term was added.

## The problem

- Genome: the five knobs, each held inside its range by `legal`.
- Targets ([targets.go](targets.go)): a hexagonal plate, a six-arm star and
  a fern-like dendrite, drawn by hand in code on the same hex grid. They are
  pictures of kinds of snow, not outputs of the model, so a perfect match
  is not promised.
- Score ([score.go](score.go)): 100 times the overlap (shared over total)
  of the grown flake and the target, both blurred a little so a flake one
  cell off still earns part. The target is tried in all twelve turns and
  mirrors of the hexagon and the best counts, so a rotated match is not
  punished.
- Checks: the crystal grew past its seed, and stayed clear of the grid's
  edge (ice at the edge is shaped by the box).
- Moves: a nudge to one knob (gamma on a log scale, since it spans four
  orders of size), a small nudge to all, or a new seed shape. Crossover
  takes each knob from one parent or the other.
- Starts: random settings in dry air (beta near 0.4) and in humid air
  (beta near 0.8).

## What the run showed

One run, `go run .` with its defaults (3 targets, 3 seeds each, 40
generations of 64), on an 11-core Apple silicon laptop: 181 seconds in
all, 8 to 36 seconds a search. The numbers and pictures are in
[results/README.md](results/README.md). Every likeness is a model score.

- Plate: matched. All three seeds reach likeness 96.6 to 100; seed 2
  grows the target cell for cell (exact overlap 1.00). The plate is the
  easiest target because the model makes perfect hexagons on its own.
  Two winners sit on a range limit (gamma at its top, 0.05, on seed 1;
  alpha at its bottom, 0.05, on seed 2), so the plate likes the edge of
  the space the model is meant for.
- Star: close, not matched. 66.8 to 69.0 on every seed, with the same
  answer each time: little surface vapour (gamma 0.00002 to 0.00005),
  humidity 0.30 to 0.40. The arms are in the right place and length, but
  the model always grows short side spikes along them (blue in
  `star.png`) that the target's clean arms lack. No setting found removes
  them; on this grid that looks like a limit of the model, not of the
  search.
- Fern: close in outline, not in detail. 72.3 to 76.7. The arms and the
  envelope match; the side branches grow at the right angle and spacing
  but often one cell out of step with the drawn ones, which shows as
  blue and pink stripes in `fern.png`. Seed 1's best grew out to the
  grid's edge and fails that check; the run flagged it.

What to doubt:

- The blurred score is kind to branches one cell out of step. On the
  fern, seed 2 scores highest (76.7) with an exact overlap of 0.50, while
  seed 1 scores 72.3 with 0.69. A person might pick seed 1. This is the
  price of the blur, which is there so the score has a slope; whether
  exact overlap should count too is a choice for whoever uses this.
- Every search's best beats every reference on likeness (the run flags
  it nine times). Here that is expected, since the references are
  generic settings for each kind, not tuned to the drawn targets.
- The "humid air" starts died out within five generations on three of
  the nine runs: the targets all sit at modest humidity except the fern.
- Not run: no finer model (a bigger grid would be the truer check), no
  sprints, no long runs, no refinement.
