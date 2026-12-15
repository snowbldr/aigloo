# Techniques, and when each one earns its place

Read this when choosing how to set up a search, and again when a short run
shows a problem. Pick from the interview answers and from what the runs
show, and tell the user which you picked and why, in a sentence each. Start
with few. Add one when a run shows the need.

A few words used throughout, in plain terms:

- A candidate is one possible design. In the park example
  (`example/paths/main.go`) a candidate is one layout of paving tiles on a lawn
  with five gates and a pond.
- The genome is how a candidate is written down for the computer: here, a
  grid of 24 by 24 cells, each either tile or lawn.
- The population is the group of candidates alive at one time. A
  generation is one round of scoring them, keeping the better ones and
  making new ones from those.
- A mutation (or move) is a small random change to a copy of a candidate:
  lay one tile, take up a short path. Crossover makes a child from two
  parents by combining parts of each.
- The score is one number saying how good a candidate is, higher is
  better. It is a sum of named terms, one per goal or cost (in the park:
  gates linked, short walks, lawn kept).
- A seed is a random number that fixes how a run plays out, so the same
  seed gives the same run. "Seeding" a run from designs means starting it
  from those designs instead of from random ones.

Each entry: what it is, when it helps, when it hurts or is wasted, and the
sign in a log or a picture that it is needed.

## Describing a candidate

### Raw units from noise
The genome is the smallest makeable unit and nothing else: cells, dots,
steps. In the park that is one tile. Starts are white noise: tiles
scattered at random, with no shape in mind.
- Helps: when nobody knows what the answer looks like, or you suspect your
  rules are really pictures of the answer. It finds arrangements no
  structured genome can express, because it was never told what shapes are
  allowed.
- Hurts: when a candidate takes seconds to score (there are so many
  possible arrangements that a slow score cannot try enough of them), or
  when the makeable unit is far smaller than any feature that matters.
- Sign it is needed: a design someone made by hand beats everything the
  search produces, and the search could never have drawn it.

### Structured or parametric genome
The genome is a list of shapes, or a handful of named numbers with ranges
(a path width from 1 to 3 tiles, a hub position anywhere on the lawn).
- Helps: when the form is truly fixed and only sizes are open, when scoring
  is slow, or for the last tuning of a design already chosen.
- Hurts: every structure is an assumption. If the genome is "five straight
  paths to a hub", the search can only ever return a hub. It can only
  confirm the picture you gave it.
- Sign it is wrong: all runs end at the edge of a range (the width always
  hits its maximum), or the result looks like your first sketch with the
  numbers nudged.
- Say in the rules sheet which numbers are searched and which are fixed. A
  size the score does not charge for will run to its maximum.

### Grown genomes
The candidate is built by steps (extend a path, branch it, erase a piece)
so every stage is a whole, connected design.
- Helps: when a valid design must be connected and a random one almost
  never is. Scattered random tiles almost never link all five gates.
- Hurts: the order of growth biases the result. Also, a move that erases
  part of a design usually scores worse before the replacement grows and
  scores better, so the search must tolerate a dip: accept some worse steps
  now and then (as simulated annealing does, a method that sometimes keeps
  a worse candidate so it can climb past a low point).
- Sign it is needed: noise starts never become connected within a minute.

### A person as the score
When only taste can judge (a look, a sound, "it should pop"), the person
does the scoring. This is interactive evolution, the method of Dawkins's
biomorphs and of Picbreeder: nobody can write down the right camera height
or light for "the name reads and it looks good", but anyone can point at
the better of two pictures. The driver here does not run it; a short
script does, and the rest of this skill (interview, genome, small runs,
judging the result) still applies.

What worked, from a search for the camera and lighting of a product photo:

- The genome is the settings, not the picture: about fifteen numbers
  (camera height, angle and distance, lens, focus, light type and
  strengths, background brightness, exposure). Each candidate is rendered
  from them, so the winner can be rendered again at full quality and its
  settings recorded for the next time.
- Round 0 holds today's version as tile 1 and random settings for the
  rest, so there is always something to beat.
- Each round is one numbered grid of 16. The person names two. Children
  take each setting from one parent or the other, then a few settings are
  nudged, by less each round. The two picks go into the next round
  unchanged, so a round can never be worse than the one before, and a
  round that looks worse costs nothing.
- Tell the person to pick for different reasons: one for the angle, one
  for the light. Crossover can only combine what the picks carry.
- Render the grid cheap and fast, and say what to judge (angle, framing,
  whether the name reads) and what not to (fine detail, noise). Warn about
  what the cheap render gets wrong: here random lighting made black parts
  read grey, which is exposure, not colour.
- Stop when it converges. Five rounds were enough: by the fourth most
  tiles were the same diagonal close-up with small differences.
- Then finish by hand. The search finds the region; a person finishes the
  picture. Show the winner three or four ways (darker, pulled back so
  nothing is cut off, recentred) and let them choose. In this case they
  kept the winner's light and changed only the framing.
- Render one image at a time into a folder that outlives the session, and
  keep every grid and every pick. The first try here was lost to a crash
  mid-round; the second picked up from the saved round.

Start from examples the person already likes when you have them; pure
random rarely lands anywhere good. Five rounds of 16 is about 80 renders
and a few minutes of the person's attention, so it fits anything that can
be rendered in seconds: a photo's camera and light, a palette, a sound, a
layout, an animation's timing.

## Starts

A start is a candidate in the first generation (generation 0), before any
evolution.

### Noise at several densities
Several separate kinds of start, each with its own density (how much of
the grid is filled), drawn from a bell curve. The park has two kinds:
sparse noise and dense noise.
- Helps: almost always. Comparing the kinds at generation 0 shows what the
  score thinks of sparse against dense before any evolution.
- Sign of trouble: one kind dies out in the first generations. Look at its
  term breakdown (the score split into its named parts) before believing
  the score: one term may be punishing it unfairly.

### Starting from known designs
Starting the search from designs already known, instead of from noise.
- Helps: polishing a design the user has already chosen.
- Hurts: the search stays near the seed design. In the work this came from
  it was measured no better than noise starts, so the seed bought nothing
  but bias.
- Use the known designs as references (yardsticks, see below). Seed only
  when the user asks for a better version of that one design.

### Repairing starts
If a start breaks a rule just by the way it is made (two things placed too
close together), repair it when it is made. Later moves stay unrepaired
and pay graded costs instead, so the search learns to avoid the problem.
- Sign it is needed: generation 0 has no slope (every start scores about
  the same, so the search has no direction to climb), or a wanted
  ingredient is gone after one generation.

### Sprints feeding a long run
Ten one-minute runs from different seeds (the `sprints` command); their
winners start a long run (through `--seed-from`).
- Helps: each start commits to a first idea, and sprints give ten ideas for
  ten minutes. It also absorbs the unlucky start.
- Wasted: when every sprint ends in the same arrangement, the long run will
  only polish it; say so and consider skipping to refinement.

## Moves

### One-unit moves
Flip the smallest unit (lay or lift one tile), mostly at the edge of what
already exists.
- Helps: polishing. Cheap and always available.
- Sign they are not enough: stray pieces that never go away; early in the
  run, almost no one-unit child beats its parent.

### Whole-piece moves
Delete, carry or grow a connected piece in one step (in the park: take up
a whole dead-end path back to its junction).
- Helps: whenever designs are made of pieces. One step does what single
  units would need many steps for, and each of those single steps would
  score worse, so the search would never take them.
- Sign it is needed: the picture shows fragments the log says the search
  keeps failing to remove.

### Every add has an inverse
If a move can place something, some move must be able to erase it. Without
that the search can only pile things up.

### Long jumps
A rare move far larger than usual, its size drawn from a power law (a
shape where most values are small and a few are huge).
- Helps: leaving a local best, a design that every small change makes
  worse though better designs exist further away. Tie its chance to the
  rut counter (see below), so jumps get likelier the longer the search is
  stuck.
- Hurts: at full rate all the time it is noise. A higher mutation rate
  overall was measured as worse.

### Crossover that swaps meaning
Carry a region, a layer or a subsystem from one parent to the other (in
the park: copy a rectangle of one layout into another).
- Helps: when good parts can be combined.
- Hurts: a unit-by-unit mix of two parents (each tile taken from one or the
  other at random) destroys both. If the moves table shows crossed children
  never win, turn crossover down.

## Selection and diversity

Selection decides which candidates get to have children.

- Contests of three instead of "the top half breeds": pick three at random
  and let the best of them breed. Late bloomers (candidates that are not
  yet good but would become good) get a chance. Measured better than
  breeding the winners with everyone.
- Wildcards: a few fresh random starts each generation. At worst a wasted
  seat.
- Distinct winners: when all the best look alike, the search has one idea.
  Requiring a minimum difference among the kept few holds more than one.
  Needs a way to measure how different two designs are, which depends on
  the problem; not in the driver.
- Lineage: record each candidate's parents so you can answer "did an
  outsider ever win?" Without a baseline (a run without the feature, to
  compare with) the answer means little.

## Randomness and stalls

### Natural-law randomness
Sizes and counts come from the shapes found in nature: bell curves,
log-normal and power-law shapes (mostly small, now and then large). Plain
choices between a few options stay even.
- Helps: mostly medium changes, some tiny, some huge, with no tuning of a
  fixed step size.
- Keep the shapes in one place (`laws`) so they can be read and changed.

### Rut counter and stall breakers
A stall, or rut, is a stretch where the best score stops improving. The
rut counter counts generations since the last gain. Stall breakers
escalate as the rut gets longer: first long jumps get likelier, then a
sprinkle of noise is added to the population (leaving the best untouched),
then the stall rule stops the run.
- Helps: a little. In the work this came from about a fifth of breakers
  were followed by a gain, and no control run (the same seed with
  `--no-breakers`) proved they caused it.
- Wasted: when the search has simply finished. The review's "last gain"
  line tells you.
- Stop rule: "no gain of X in N generations" is the honest end of a run.

## Trusting the score

### Reference set
Known designs, called references, scored under every version of the rules
(the `refs` command). In the park: a hub, a ring round the edge, a spine.
- Helps: always. They are the only fixed ground. A broken rule shows in
  seconds, because a design everyone agrees is good suddenly scores badly.
- Include degenerate designs, the extreme and silly ones: all on, all off,
  one unit. In the park: every cell tiled, and only the gate tiles. A score
  that ranks one of these near the top is broken.
- Measure the incumbent (the current best design) under the same rules
  every time; a yardstick built under old rules is not a yardstick.

### Validity checklist apart from the score
A list of yes or no checks (in the park: every gate linked, one piece, no
dead ends), reported beside the score and never added to it.
- Helps: always. The user wants valid results, and a score cannot say which
  runs are acceptable.
- A check may need a small tolerance so that grid noise (a sliver smaller
  than anything real, caused only by the grid) does not fail it. Say the
  tolerance on the rules sheet.

### Graded costs against hard rejects
Three ways to enforce a limit:
- Graded cost: for anything a candidate can have a little of. The more it
  breaks the limit, the more it pays, so the search can climb out.
- Built into the genome: for simple real limits (cells that can never be
  on). In the park, no tile can ever sit on the pond. No candidate wastes
  an evaluation breaking it.
- Hard reject (thrown out entirely): only in refinement, for floors
  against the input (nothing worse than the design you started from), and
  even there ranked by how far below, so a start that breaks one is led
  back.
- Sign a cost should be graded: a term reads the same on every candidate,
  or one small change moves the score by hundreds.

### Generation-0 diagnostics
Before evolution starts, the score and term breakdown for each kind of
start, and a census of when each kind dies out. Costs nothing. Catches
wrongly built starts and cliffs (places where a tiny change makes the
score drop sharply).

### One-step probes
Change a reference by one unit by hand and read the score. Grow a feature
unit by unit and plot the score: it should rise steadily, not jump at the
first unit and not sit at zero until the last. For example, lay a path
from one gate to another tile by tile: the score should improve a little
with each tile, not only when the last tile links the gates.

### Finer-resolution rescoring
Score finalists and references under a finer model: a slower, more
detailed version of the score (`EvaluateFine`, the `rescore` command). In
the park the cheap model walks in four directions and counts steps; the
finer one walks in eight directions and measures true distance.
- Helps: whenever the model has a grid or a step. Searches park on edges:
  they find tricks that only work because of the grid.
- Sign it is needed: the best sits exactly on a floor; thin features one
  unit wide.

### Higher-fidelity cross-check
A slower, truer model used for finalists only (a real simulation, say). It
must first reproduce a known real case, best of all a known failure.
- Helps: when the cheap model may be wrong in kind, not just in detail.
- Check each cheap term against it by rank on the references: do both put
  the references in the same order? A cheap term that ranks them wrongly
  is steering nowhere.

## Running

### One-minute runs
The development cycle: run for one minute, look, adjust. Use several
seeds, since one run can be lucky or unlucky.
- Not enough for: late features and fine-detail rules. Say so when a rule
  is about detail, and give that one a longer look.

### Tuning log
One change per round, each with the fact behind it and the before and
after. Lets the next session, and the user, see what moved and why.

### Rules sheet
The goal, every rule and check, the fact behind each, and whether its
value was measured or assumed. Written by the driver from the problem file
(the `rules` command), agreed before the first run, shown with changes
marked after every change.

### Review packet
Written by the driver after every run: the result, its pictures if any,
automatic flags with evidence, questions. Sent to the user unasked.

### A reviewer at checkpoints
A person or a cheap model looks at the best at checkpoints or stalls and
may propose edited candidates.
- Helps: when a look catches what the score misses.
- Rules: the reviewer is a designer, never a judge. Edits are scored like
  any member and get no bonus. A reviewer that can overrule the score makes
  the search optimise for what looks good to the reviewer.
- Not proven: built and exercised in the source work, but no run showed its
  edits winning. Not in the driver. Start with the user reading the review
  packet.

### Several machines
Different seeds per machine, results merged by `--seed-from`.
- First: time one evaluation on each, and compare `refs` numbers across
  machines (they should match). Use the fastest first. Run groups side by
  side, not one after another, so no machine idles.

## Two passes: rough search, then refinement

The rough search finds the arrangement under rules free of preference. The
refinement pass (the `refine` command) starts from its result and cleans
it: in the park, it straightens wobbly paths and takes up dead ends.

- Worth it when any of these hold:
  - the rough result passes the checklist, or misses narrowly, but is
    ragged;
  - the user would otherwise tidy it by hand, which tends to break what
    the search found without anyone noticing (the pass checks that
    nothing is lost);
  - the user wants regularity (symmetry, even widths, straight runs) that
    would be an assumption if put in the rough search.
- Not worth it: the rough result fails for a reason of substance (fix the
  score instead), or it is already clean, or the user likes the natural
  shapes.
- It may use another description: curves or runs fitted to what the raw
  units formed (`RefineIn`), so one move shifts a
  whole feature. In the park the tiles become straight runs, and one move
  shifts or stretches a whole run.
- Its rules:
  - a check the input passed may not be lost;
  - hard floors (the keep list: nothing thinner or weaker than the input;
    in the park, no gate pair may be unlinked);
  - every term that falls below the input is charged;
  - tidiness earns a modest reward.
- Ask the user what tidy means before rewarding anything. A reward for
  straightness or fewer points that nobody asked for will flatten the
  shapes the search found, and the user will see their result disappear.
  Do the smallest literal thing asked, show a one-minute result, then go
  on.
- Prove it with short runs. In the source work a one-minute refinement
  cleared every check; later minutes only bought back lost performance.
- Show the term-by-term table every time, and the before and after picture
  when the problem has one.
  A cleaned design is a new design and gets its own score and label.
