# Techniques, and when each one earns its place

Read this when choosing how to set up a search, and again when a short run
shows a problem. Pick from the interview answers and from what the runs
show, and tell the user which you picked and why, in a sentence each. Start
with few. Add one when a run shows the need.

Each entry: what it is, when it helps, when it hurts or is wasted, and the
sign in a log or a picture that it is needed.

## Describing a candidate

### Raw units from noise
The genome is the smallest makeable unit and nothing else: cells, dots,
steps. Starts are white noise.
- Helps: when nobody knows what the answer looks like, or you suspect your
  rules are really pictures of the answer. It finds arrangements no
  structured genome can express.
- Hurts: when a candidate takes seconds to score (the space is huge), or
  when the makeable unit is far smaller than any feature that matters.
- Sign it is needed: a design someone made by hand beats everything the
  search produces, and the search could never have drawn it.

### Structured or parametric genome
A list of shapes or a handful of named numbers with ranges.
- Helps: when the form is truly fixed and only sizes are open, when scoring
  is slow, or for the last tuning of a design already chosen.
- Hurts: every structure is an assumption. The search can only confirm the
  picture you gave it.
- Sign it is wrong: all runs end at the edge of a range, or the result
  looks like your first sketch with the numbers nudged.
- Say in the rules sheet which numbers are searched and which are fixed. A
  size the score does not charge for will run to its maximum.

### Grown genomes
The candidate is built by steps (extend, branch, erase) so every stage is a
whole design.
- Helps: when a valid design must be connected and a random one almost
  never is.
- Hurts: growth order biases the result, and moves that erase score worse
  before the replacement scores better, so the search must tolerate a dip
  (accept some worse steps, as annealing does).
- Sign it is needed: noise starts never become connected within a minute.

### A person as the score
When only taste can judge (a sound, a look). Small batches, the person
picks, every pick saved. Narrow the space first by starting from examples
the person already likes; pure random rarely lands anywhere good. Not what
this driver does.

## Starts

### Noise at several densities
Separate kinds of start, density drawn from a bell curve.
- Helps: almost always. Comparing kinds at generation 0 shows what the
  score thinks of sparse against dense before any evolution.
- Sign of trouble: one kind dies in the first generations. Look at its
  term breakdown before believing the score.

### Starting from known designs
- Helps: polishing a design the user has already chosen.
- Hurts: the search stays near the seed. Measured the same as noise starts
  in the work this came from, so the seed bought nothing but bias.
- Use the known designs as references. Seed only when the user asks for a
  better version of that one design.

### Repairing starts
If a start breaks a rule by construction (two things placed too close),
repair it when it is made. Later moves stay unrepaired and pay graded
costs.
- Sign it is needed: generation 0 has no slope, or a wanted ingredient is
  gone after one generation.

### Sprints feeding a long run
Ten one-minute runs from different seeds; their winners start a long run.
- Helps: each start commits to a first idea, and sprints give ten ideas for
  ten minutes. It also absorbs the unlucky start.
- Wasted: when every sprint ends in the same arrangement the long run will
  only polish; say so and consider skipping to refinement.

## Moves

### One-unit moves
Flip the smallest unit, mostly at the edge of what exists.
- Helps: polishing. Cheap and always available.
- Sign they are not enough: stray pieces that never go away; the share of
  one-unit children that beat their parent near zero early on.

### Whole-piece moves
Delete, carry or grow a connected piece in one step.
- Helps: whenever designs are made of pieces. One step where single units
  would need many, each of them scoring worse.
- Sign it is needed: the picture shows fragments the log says the search
  keeps failing to remove.

### Every add has an inverse
If a move can place, some move must erase. Without it the search can only
accumulate.

### Long jumps
A rare move far larger than usual, drawn from a power law.
- Helps: leaving a local best. Tie its chance to the rut counter.
- Hurts: at full rate all the time it is noise. A higher mutation rate
  overall was measured as worse.

### Crossover that swaps meaning
Carry a region, a layer or a subsystem from one parent to the other.
- Helps: when good parts can be combined.
- Hurts: a unit-by-unit mix of two parents destroys both. If the moves
  table shows crossed children never win, turn it down.

## Selection and diversity

- Contests of three instead of "the top half breeds": late bloomers get a
  chance. Measured better than breeding winners with everyone.
- Wildcards: a few fresh starts each generation. At worst a wasted seat.
- Distinct winners: when all the best look alike, the search has one idea.
  Requiring a minimum difference among the kept few holds more than one.
  Needs a distance function from the problem; not in the driver.
- Lineage: record parents so you can answer "did an outsider ever win?"
  Without a baseline the answer means little.

## Randomness and stalls

### Natural-law randomness
Sizes and counts from bell curves, log-normal and power-law shapes; plain
choices even.
- Helps: mostly medium changes, some tiny, some huge, with no tuning of a
  fixed step size.
- Keep the shapes in one place (`laws`) so they can be read and changed.

### Rut counter and stall breakers
Count generations since a gain. Escalate: long jumps, a sprinkle of noise
that leaves the best clean, then the stall rule.
- Helps: a little. In the work this came from about a fifth of breakers
  were followed by a gain, and no control run proved they caused it.
- Wasted: when the search has simply finished. The review's "last gain"
  line tells you.
- Stop rule: "no gain of X in N generations" is the honest end of a run.

## Trusting the score

### Reference set
Known designs scored under every version of the rules.
- Helps: always. The only fixed ground. Shows a broken rule in seconds.
- Include degenerate designs: all on, all off, one unit.
- Measure the incumbent under the same rules every time; a yardstick built
  under old rules is not a yardstick.

### Validity checklist apart from the score
- Helps: always. The user wants valid results, and a score cannot say which
  runs are acceptable.
- A check may need a small tolerance so that grid noise does not fail it.
  Say the tolerance on the rules sheet.

### Graded costs against hard rejects
- Graded cost: for anything a candidate can have a little of. The search
  can climb out.
- Built into the genome: for simple real limits (cells that can never be
  on). No candidate wastes an evaluation breaking it.
- Hard reject: only in refinement, for floors against the input, and even
  there ranked by how far below, so a start that breaks one is led back.
- Sign a cost should be graded: a term reads the same on every candidate,
  or one small change moves the score by hundreds.

### Generation-0 diagnostics
Score and term breakdown per kind of start, and a census of when each kind
dies. Costs nothing. Catches wrongly built starts and cliffs.

### One-step probes
Change a reference by one unit by hand and read the score. Grow a feature
unit by unit and plot the score: it should rise steadily, not jump at the
first unit and not sit at zero until the last.

### Finer-resolution rescoring
Score finalists and references under a finer model.
- Helps: whenever the model has a grid or a step. Searches park on edges.
- Sign it is needed: the best sits exactly on a floor; thin features one
  unit wide.

### Higher-fidelity cross-check
A slower, truer model for finalists only, first made to reproduce a known
real case, best of all a known failure.
- Helps: when the cheap model may be wrong in kind, not just in detail.
- Check each cheap term against it by rank on the references. A cheap term
  that ranks them wrongly is steering nowhere.

## Running

### One-minute runs
The development cycle. Several seeds.
- Not enough for: late features and fine-detail rules. Say so when a rule
  is about detail, and give that one a longer look.

### Tuning log
One change per round, each with the fact behind it and the before and
after. Lets the next session, and the user, see what moved and why.

### Rules sheet
The goal, every rule and check, the fact behind each, measured or assumed.
Written by the driver from the problem file, agreed before the first run,
shown with changes marked after every change.

### Review packet
Written by the driver after every run: the result, its pictures if any, automatic flags with
evidence, questions. Sent to the user unasked.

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
  machines. Use the fastest first. Run groups side by side, not one after
  another, so no machine idles.

## Two passes: rough search, then refinement

The rough search finds the arrangement under rules free of preference. The
refinement pass starts from its result and cleans it.

- Worth it: the rough result passes the checklist, or misses narrowly, but
  is ragged; the user is about to clean it by hand; the user wants
  regularity (symmetry, even widths, straight runs) that would be an
  assumption if put in the rough search.
- Not worth it: the rough result fails for a reason of substance (fix the
  score), or it is already clean, or the user likes the natural shapes.
- It may use another description: curves or runs fitted to what the raw
  units formed (`refine_start`, `refine_express`), so one move shifts a
  whole feature.
- Its rules: a check the input passed may not be lost; hard floors
  (`REFINE_KEEP`: nothing thinner or weaker than the input); every term
  that falls below the input is charged; tidiness earns a modest reward.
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
