# Mistakes to avoid

Every entry here happened in real searches. Some were caught by the user,
many only because they looked at a picture; some were caught by the agent
through a probe or a second look. Each has the lesson and the check that
catches it early. "Driver" means the evolve tool does it for you and puts it in
the review packet; "agent" means you do it, unasked.

Marks: (eye) was only caught by looking at a picture. (numbers) was caught
in a log or table. (thought) was caught by reasoning about the model.
"By the user" or "by the agent" says who caught it.

A few words used below, in plain terms (the park example in
`example/paths/main.go`, paving tiles on a lawn with gates and a pond, is used
for examples):

- A candidate is one possible design; the genome is how it is written down
  for the computer (in the park, a grid of cells, each tile or lawn).
- The score is one number saying how good a candidate is. It is a sum of
  named terms, one per goal or cost (gates linked, short walks, lawn
  kept). A reward adds to the score, a cost takes away, a floor is a level
  something must not fall below.
- The model is the program that scores a candidate. The cheap model is
  fast and rough; the finer model (`EvaluateFine`) is slower and closer
  to the truth.
- Reference designs are known designs (the current one, an obvious hand
  design) scored under every version of the rules as yardsticks.
  Degenerate designs are the extreme, silly ones: everything on, nothing
  on, a single unit.
- The checklist is a list of yes or no validity checks reported beside the
  score, never added to it.
- A start is a candidate in the first generation (generation 0), before
  any evolution. A mutation, or move, is a small random change; crossover
  combines parts of two parents.
- A probe is a quick test of the score by hand, and also the driver's
  `probe` command, which checks the problem file before any run.

## The model and the facts behind it

- A quantity paid twice. A performance figure was measured at a fixed
  operating point (one set of working conditions), and a bonus was added
  for the very thing that changes the operating point. So the search was
  paid twice for one effect, and bought the bonus with real performance.
  (thought, by the user)
  Check: agent states the operating point on the rules sheet and scores a
  quantity once. Where conditions are uncertain, show the result under
  each set of conditions and flag a change in ranking.
- A cheap proxy that left out the main effect. A proxy is a quick stand-in
  for the real thing. Here a 2D estimate steered the search for days and
  was wrong in kind, not just in detail. (thought, by the user)
  Check: before trusting a proxy, make it reproduce a known real case, best
  of all a known failure. Rank the references with the proxy and with the
  truer model and compare the orders.
- No assembly realism. The search produced things that could not be wired,
  reached or put together by hand. (eye and thought, by the user)
  Check: the interview asks how the result is assembled and serviced; the
  review packet always asks "could it be built as drawn?"; the problem
  file's `review()` reports piece counts and connections.
- A constant carried over from another project where it was true, but not
  true here. (thought)
  Check: the rules sheet gives the basis of every value: measured, assumed,
  or chosen.
- Several calibrations of one quantity that disagreed by a factor of ten.
  Different parts of the model used different numbers for the same thing.
  (numbers)
  Check: list every constant for the same quantity side by side; settle on
  one design point and write it down.
- Results beyond the range the model was calibrated on. The best design
  "beat" every known design on one term, but high values of that term
  rested on assumed limits nobody had measured. (numbers)
  Check: driver flags any term above every valid reference.
- A source applied where it does not act: an effect was spread over a
  whole feature when only part of the feature really produces it.
  (thought, by the user)
  Check: draw the model's inputs beside the design, not just the result.
- A parameter the user thought was searched was in fact fixed. When it was
  freed it ran to its maximum, because nothing charged for it. (thought,
  by the user)
  Check: the rules sheet says what is searched and what is fixed; every
  free size has a cost.

## Building the score

- Only penalties. Nothing pulled toward the goal, so the search could only
  avoid bad things, not seek good ones. (thought, by the user)
  Check: the rules sheet groups rules by kind; a score with no rewards
  shows at a glance.
- Rewards with no ceiling, and floors taken from the wrong baseline. One
  goal ran away with the search and the others were sacrificed to it.
  (thought, by the user)
  Check: every reward has diminishing returns (each extra bit pays less)
  where there is a point of enough; floors come from the real incumbent
  (the design in use today).
- A threshold where a grade was asked for. A defect cost nothing below a
  line, so the search sat just under the line. (thought, by the user)
  Check: one-step probe: add one unit of the defect by hand; it must cost
  something.
- A cliff. Moving one unit cost hundreds of points, so the search could
  not take small steps across that point. (numbers)
  Check: one-step probes on references before the first run.
- A cost taken from the single worst spot, which went flat: it gave the
  same value on every seed, so it told the search nothing. (numbers)
  Check: driver's `probe` notes any term that is identical on every start.
- Partial credit for fragments. One unit of a feature earned most of the
  reward, so scattering many small bits paid better than building one
  whole feature. In the park, that would be a reward for a single tile
  near a gate rather than for a path that reaches another gate. (numbers)
  Check: grow the feature unit by unit and read the score at each step; it
  should rise steadily.
- One thing charged by two terms. (thought)
  Check: for each term ask what fact it stands for; two terms with one
  fact is a double charge.
- A proxy term that did not track what it stood for: its ranking of the
  references barely agreed with the truer model's. (numbers)
  Check: rank check on references.
- A capped cost (one that stops growing past a limit) let the degenerate
  design, everything on, look good. (numbers)
  Check: degenerate designs in the reference set.
- The search cheated: it found a shape the model scored as something it
  was not, a trick in the model rather than a real improvement. (eye, by
  the agent, before sending)
  Check: look at the top results before reporting; ask of each how it
  earns its score.
- A rule plus the representation made good designs unreachable. A hand
  design beat everything the search could produce, and the genome or a
  rule stopped the search from ever drawing it. (thought, by the user)
  Check: score hand designs first; if one beats the search, ask what stops
  the search from drawing it.
- A failed check that never improved, because another term paid more than
  fixing the failure would have. (numbers and eye)
  Check: driver flags a check that stays failed while the score rises,
  with the term that rose.
- Loose, speckled shapes the score did not mind. (eye, by the user)
  Check: a roughness measure reported by `review()`, with the picture.
- Retuning a weight until one disliked result loses, when the references
  carry the same feature, so they get punished too. (thought)
  Check: `refs` before and after.

## Starts

- A wanted ingredient was in the starts and gone after one generation.
  Starts that had it broke a rule just by the way they were made, and
  scored thousands below the rest, so they all died at once. (eye, by the
  user)
  Check: driver's census (a count of when each kind of start dies out)
  flags a kind that dies at once and names the term that sinks it. Repair
  the starts when they are made.
- One kind of start took over because the opposite extreme was too cheap.
  (numbers)
  Check: degenerate references; the generation-0 table per kind of start.
- A start scored as broken because an old limit still applied to it.
  (numbers)
  Check: `probe` scores starts before any run.
- Assumed structure written into the starts and rules (required shapes, a
  required centre feature, fixed positions). In the park, that would be
  "the paths meet at a hub in the middle". (thought, by the user)
  Check: the interview challenges every rule; the rules sheet has a "left
  out on purpose" section; any rule that names a place or a shape is
  questioned.

## Moves and selection

- No move could remove what another placed, so designs could only grow.
  (thought, by the user)
- Stray pieces that one-unit moves almost never fixed, since removing a
  piece one unit at a time makes each step score worse. (eye)
  Check: driver reports how often each move beats its parent and flags a
  move that never does; add whole-piece moves (in the park, taking up a
  whole dead-end path at once).
- The worse half never bred, so late bloomers (candidates that would have
  become good later) were thrown away. (thought, by the user)
  Check: contests (pick a few at random, the best of them breeds),
  wildcards (a few fresh starts each generation), lineage (a record of
  who descends from whom).
- A test of one breeding scheme that also changed two other things, so it
  proved nothing. And a "this line won" count so loose it said yes to
  almost everything. (thought)
  Check: one change per comparison, and a baseline to compare with.
- Stall breakers credited without a control. A stall, or rut, is a stretch
  with no gain; a breaker is a shake-up the driver tries then. A gain after
  a breaker does not prove the breaker caused it.
  Check: `--no-breakers` on the same seed.

## Validity checks

- A check that failed on grid noise: a sliver smaller than anything real,
  there only because of the grid. (numbers)
  Check: give geometric checks a stated tolerance.
- Two measures of one thing that disagreed: the picture said zero, the
  checklist said fail. Each was computed by its own code. (eye)
  Check: one function per fact, used by the score, the checklist and the
  picture.
- An output that was not a number (a division by zero, say) from a
  degenerate speck. (numbers)
  Check: driver treats a non-finite score as a broken member and `probe`
  reports non-finite terms.
- A valid-looking arrangement that could not be made: two separate small
  features where one continuous thing had to pass through. (eye, by the
  user)
  Check: turn "how is it made" answers into checks; ask at every review.
- Artifacts in the picture (marks that are not part of the design) that
  the score had also seen, inflating it by a few points. (eye, by the
  user)
  Check: when a picture shows an artifact, prove whether the score saw it;
  draw from the data that was scored.

## Resolution

- The search parked exactly on a floor that only existed on the coarse
  grid. At half the cell size the winners lost a fifth of their score.
  (numbers)
  Check: driver rescores the best and the references under
  `EvaluateFine` in every review; `rescore` for finalists.
- The drawing unit and the model's unit differed, so the direction of a
  feature on the grid changed the result: the same path scored
  differently running straight or diagonally. (thought, by the user)
  Check: one grid for both; probe the same feature at several angles.
- Building exactness that the grid cannot have (promising a precise size
  the grid cannot represent). Say what is approximate.

## Refinement and clean-up

Refinement is the second pass that cleans the rough search's result.

- Hand clean-up changed the design (joined two features) and lost
  performance unnoticed. (eye, by the user)
  Check: a cleaned design is scored and labelled as new; the refine pass
  prints before and after.
- The refinement pass rewarded straightness and fewer points nobody asked
  for, and flattened the shapes the search had found. (eye, by the user)
  Check: ask what tidy means; every new term is stated with its fact on the
  rules sheet before it is used; show a one-minute result first.
- A claim about the result (that it was not symmetric) that the genome
  made impossible. (thought)
  Check: measure before promising a step.
- A long refinement started before a short one proved it.

## Reporting and pictures

- A caption that showed a default value because of a wrong key. (eye)
- A panel labelled as one design that showed another. (eye, by the user)
- A drawing script that measured with different code than the search, so
  labels disagreed with scores. (eye)
  Check for all three: open every picture before sending; draw and label
  from the same result that was scored.
- A number with no stated meaning or baseline ("a ratio of what to
  what?"). (numbers, by the user)
  Check: the rules sheet says what each term and measure is and against
  what.
- Two models' numbers on one sheet without labels, so nobody could tell
  cheap from fine. (numbers, by the user)
- A value read from the wrong column.
  Check: name columns, read by name.
- A strong result buried in a table; a failure not located on the picture.
  (eye, by the user)
  Check: answer first; mark failures on the picture in a loud colour.
- Model output stated as if measured.
- A comparison made under different rules: the yardstick was scored
  before the rule change, the new result after. (numbers)
  Check: `refs` rescoring under current rules; the driver warns when a run
  resumes under a changed problem file.
- Something added without being asked.
  Check: say it, and keep it switchable.
- A word taken to mean the opposite of what the user meant.
  Check: restate an ambiguous instruction before acting on it.

## Operations

- The slowest machine used first; jobs queued one after another while half
  of each machine idled. (numbers, by the user)
  Check: time one evaluation per machine; state the plan and the expected
  finish.
- Long runs started with no plan, no estimate, no short test. (by the
  user)
  Check: one-minute runs first; wait for go.
- A kill by name pattern that killed its own shell; wait loops that matched
  themselves and hung.
  Check: stop by process id only.
- Runs that died with the shell that started them.
  Check: `nohup`, or the harness's background runs.
- Shell loops that did not split words the way another shell does; a
  machine missing a library.
  Check: a smoke run on each machine (a tiny run that must produce one
  evaluation), compared with the first machine's numbers.
- Editing the problem file while a staged run was going, so later stages
  ran under other rules.
  Check: freeze the file during runs.
- A speedup that changed the numbers.
  Check: same scores on fixed seeds before and after.
