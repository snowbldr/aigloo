---
name: evolve
description: Run an evolutionary (genetic) search on any design or optimisation problem the user brings, from a part's shape or a layout to a schedule, a set of parameters or a rule set. Interviews the user until the problem can be modelled (what success is, the smallest unit that can be changed, which limits are real and which are assumptions, how a candidate is scored cheaply and checked truly), builds a small problem file, proves the score on known designs, then searches in one-minute runs whose results the user judges before anything long is started. Ships a driver with natural-law randomness, a rut counter and logged stall breakers, sprints that seed long runs, reference rescoring, finer-model rescoring and a refinement stage. Use when the user asks to evolve, breed, optimise or search for a design, says "genetic algorithm", "evolution", "let the computer find it", or has a problem where candidates can be generated and scored but nobody knows what the best one looks like.
---

# evolve

An evolutionary search
([genetic algorithm](https://en.wikipedia.org/wiki/Genetic_algorithm)) makes many candidates, scores them, keeps the good
ones, changes them a little and repeats. It is patient and has no taste, so
it finds designs nobody would think of, and it also finds every mistake in the
score. Most of the work is therefore not the search. It is building a score
that says what the user means, and that work is a conversation.

The method in one line: start from the rawest input and the fewest rules,
look at what forms, and add a rule only when a result shows that a true fact
is missing.

Done means: the user has a result they have seen and judged, its validity
checklist, how it compares with known designs under the cheap and the finer
model, a plain list of what is doubtful, a rules sheet they agreed to that
matches the code, and a tuning log of every rule change. No long run was
started before one-minute runs gave results that look right to the user.

Two reference files sit beside this one. Read both before building the
problem file:

- `references/techniques.md`: every technique, when it helps, when it is
  wasted, and the sign in a run that it is needed. Choose from the
  interview answers and from what short runs show, and tell the user which
  you chose and why.
- `references/mistakes.md`: what went wrong in real searches, who caught it
  and how, and the check that catches each early.

The user should never have to dig through a result to find a problem you
could have found first. The driver writes a review packet after every run
with automatic flags; you add what only a careful look at the result can
tell, and you send it unasked.

It fits when candidates can be made and scored by a program in well under a
second to a few seconds, and when the user can tell a good result from a bad
one by looking. It does not fit when a formula or a solver already gives the
answer, or when each candidate needs a real experiment. When the only judge
is a person's taste (a sound, a look), the same ideas hold but the person is
the score: a numbered grid of 16 each round, the person picks two, the next
16 are bred from them, and the picks carry over unchanged. Five rounds found
the camera and lighting for a product photo that nobody could have
specified. How to run it is under "A person as the score" in
`references/techniques.md`. The driver here is for scores a program can
compute.

## 1. Interview

Ask before building anything. Ask in rounds of three or four questions, in
plain words, most important first, and say back what you understood after
each round. Write the answers to `brief.md` in the work folder as you go; it
is the record the model is built from.

The goal
- What is being designed, and what is it for? What does it replace?
- What does success look like, in the user's words? Which goals, in what
  order of importance?
- For each goal: is more always better, is there a point of enough
  (diminishing returns), or is it only a floor (not worse than today)?

The unit
- What is the smallest thing that can be made or changed? One line of the
  printer, one cell, one bolt, one time block, one parameter step. This
  becomes the genome's grain.
- How is the result made, assembled and serviced? What can the process not
  do? What has to pass through, reach or connect (a wire, a tool, a hand)?
- Which sizes or settings are open to the search and which are fixed? Every
  open size needs a cost, or it runs to its maximum.

Limits against assumptions
- List every rule the user and you have in mind. For each one ask: is this
  a fact (it cannot be made, wired, assembled, paid for, or it breaks a law
  of nature), or is it how we picture the answer? Go through them one by
  one. Required shapes, counts, positions, symmetry and "it has to have a
  centre post" are usually pictures of the answer.
- Only facts become rules. Assumptions are written in the brief and left
  out, so the search is free to break them. Say this back to the user.

The score
- How can a candidate be scored cheaply? What does the cheap model leave out
  or get wrong?
- What truer check exists (a finer grid, a slower simulation, a real test)?
  Is there a known case, best of all a known failure, that the model must
  reproduce before it is believed?
- Which numbers in the model are measured and which are placeholders?

References
- Which designs are already known: the current one, earlier tries, the
  obvious hand design, a known bad one? Which is better than which, as far
  as anyone knows? They become the reference set. They are yardsticks; they
  are not starts, unless the user asks for that.

Judging it
- How does the user judge a result at a glance? For something with a
  shape (a part, a layout, a path) that is usually a picture; for
  parameters, schedules or rule sets it is the few numbers or facts they
  would check first, as a short table or a chart. What must be marked or
  listed? What would make them say "that is wrong"?
- What does valid mean, as a list of yes or no checks apart from the score?

Running it
- How long may a test run and a long run take? Which machines may be used,
  and in what order of preference?
- May anything leave the machine? Scripts here never call a model or an
  outside service either way.
- When does the user want to be asked go or not yet?
- After the rough search, is a clean-up pass wanted? What would tidy mean
  to them (smoother edges, even widths, symmetry, straight runs), and what
  must it never make worse (nothing thinner, nothing weaker)?

If an answer is "I don't know", write that down, pick the simplest
reversible choice, and say which one you picked.

## 2. Build the problem file

The tool is a Go package in this skill's folder
(`github.com/snowbldr/aigloo/skills/evolve`). The problem is a small Go
program that fills in an `evolve.Problem` and hands it to `evolve.Run`,
which is the whole command line. Write it as `main.go` in the work folder,
then point the module at this skill's folder:

    go mod init problem
    go mod edit -replace github.com/snowbldr/aigloo/skills/evolve=<skill folder>
    go mod tidy
    go run . probe -o out

`example/paths/main.go` is a complete problem (paths for a park, on a grid,
from noise); read it before writing yours. `example/results/` shows one
full run of it, from the reference designs to the refined result, with the
pictures and numbers the driver gave.

`example/snowflake/` is a second problem, of another shape: the genome is
a handful of settings, not a grid of cells. It grows snow crystals with
Reiter's cellular automaton and searches the growth settings (humidity,
surface vapour, diffusion, growth time, seed shape) for the flake closest
to a drawn target, scored the same under every turn and mirror. Its
`go run .` runs a short search per target and writes contact sheets and a
results README; read it when the thing being searched is the settings of
a simulation rather than the design itself.

`example/igloo/` is a third: a layout with physics. It searches
snow-block shelters (domes, pillars, tunnels, banking) for warmth against
building time, with membrane statics, a heat and air balance fitted to
measured igloos where data exists, and a picture that renders exactly the
design that was scored. Its results README walks from the classic igloo
to the search's best one change at a time; read it when the score is a
physical model with measured and chosen parts, and see how it says which
is which.

Use any Go library the problem needs (fluent-sdfx for printable geometry,
say); `go mod tidy` fetches it.

`Problem[G]` is generic in the genome `G`: any value that encodes to JSON
and back. Keep maps out of it so one genome always encodes the same way.
`Evaluate`, `EvaluateFine`, `Mutate` and `Crossover` run on many goroutines
at once, so they must not write to anything shared.

| Field | What it is |
|---|---|
| `Starts` | fresh starts: a list of `{Name, Make(laws)}`, one per kind of start, so the kinds can be compared |
| `Mutate(genome, laws)` | a changed copy. May set `laws.Move = "name"` so the log shows which moves work |
| `Evaluate(genome)` | returns an `evolve.Result`: `Score` (higher is better), `Terms` (the named parts of the score), `Checks` (the validity checklist, yes or no each), and `Broken: true` when a hard rule is broken |
| `Crossover(a, b, laws)` | optional. Swap a meaningful chunk, not random bits |
| `Draw(genome)` | optional. Returns an `image.Image` of a result, for problems judged by eye. A problem needs `Draw`, `Review` or both, so the user has something to judge |
| `References` | a list of `{Name, Genome}`, the known designs |
| `Goal`, `Freedom`, `Rules`, `Assumptions` | the rules sheet: the goal in one sentence, what the search is free to do, one `evolve.Rule` per rule (`Name`, `Kind`, `Fact`, `Value`, `Basis`), and what was left out as not a real limit |
| `Review(genome, result)` | optional. Plain sentences for the review packet: the numbers and facts a person judges the result by (piece counts, totals, roughness, connections, anything the score alone hides) |
| `EvaluateFine(genome)` | optional, the truer and slower model |
| `Refine` | optional, the refinement pass. `evolve.RefineSame(mutate, score, keep...)` refines in the genome itself; `evolve.RefineIn(start, express, mutate, score, keep...)` works on another description (curves or runs fitted to what the raw units formed) |

`Evaluate` may also return `Measures`: numbers reported with every result
but not scored (the thinnest section, the piece count).

How to turn the interview into the file:

- Genome. Use the smallest makeable unit as the grain and nothing above it:
  cells on a grid, a list of small pieces, a vector of steps. Do not build
  the imagined answer into it. Let the genome's grid be the model's grid, so
  what is shown is what is scored.
- Starts. White noise at several densities, drawn from a bell curve, as
  separate kinds. Not the references.
- Hard limits. Where a real limit is simple, build it into the genome so no
  candidate can break it (cells that can never be on). Use `Broken: true`
  only for what cannot be built in.
- Moves. Take sizes from `laws`: `laws.Count()` and `laws.Step()` give
  mostly small changes and now and then a long jump, longer when the search
  is stuck. Bias moves to the edge of what exists. When the design is made
  of connected pieces, add a move on whole pieces (drop one, carry one);
  single-unit moves rarely fix a stray piece.
- Score. A sum of named terms. State each goal as a reward that pays along
  its whole range, with diminishing returns where there is a point of
  enough. A goal that is only a floor pays nothing above the floor and
  costs steeply below it. Costs are graded by how much (area, length,
  count), so every small improvement shows.
- Checklist. Every "valid means" answer as a yes or no check. It is
  reported next to the score and never added to it.
- Presentation. Show what fails a check plainly: in a loud colour in a
  picture, or named first in the review lines. Take every label and number
  from the same result the score came from.
- Rules. One `Rules` entry for every term, check, measure and built-in
  limit. `Fact` is one sentence that is true about the real thing; `Value`
  is the weight or threshold in plain words; `Basis` says measured, assumed
  or chosen. `probe` refuses a sheet that does not match what `Evaluate`
  returns, so the sheet and the code cannot drift apart.

### The rules sheet

    go run . rules -o out/rules --note "first"

It prints one coherent statement of the search: the goal, what the search
is free to do, hard limits, rewards, costs, floors, the checklist, measures,
and the assumptions left out on purpose, each with the fact it stands for
and whether its value is measured or assumed.

- Show it to the user and get their agreement before the first run. Go
  through it with them; this is where a wrong rule is cheapest to find.
- Run it again after every rule change. It marks what is new, changed or
  removed. Show the marked sheet, not a description of the change.
- Every run copies the rules in force into its `review.md`, so any result
  can be read against the rules that made it.

The user should never have to ask for a rundown of the rules.

## 3. Prove the score before searching

A search on a wrong score wastes the run and teaches the wrong thing. Before
the first run:

1. `probe`. It checks that starts differ, mutation changes things and does
   not edit in place, scores repeat, the rules sheet matches `Evaluate`,
   and it gives the evaluation speed. It notes any term that reads the same
   on every start. Fix everything it calls a PROBLEM. Look at the start (its picture, or
   its numbers and review lines): it should look like noise.
2. `refs -o out/refs --note "first"`. Show the user the table,
   and the picture when there is one. The ranking must agree with what is known. If a known
   bad design scores well, the score is wrong: fix it now.
3. Degenerate designs. Put the extremes in `References`: everything on,
   nothing on, a single unit. Each must score clearly worse than a real
   design. If one does not, a term is capped or missing.
4. One-step probes. Change a reference by the smallest unit, by hand. The
   score should move a little. A jump of hundreds is a cliff the search
   cannot climb; a change of zero is a flat it cannot feel.
5. If there is a finer model, `rescore` the references now and see how far
   the two models differ on designs you understand.

## 4. The short loop

One-minute runs are the development cycle. A minute shows the arrangement
the rules lead to; it does not show the finish.

    go run . run --minutes 1 --seed 1 -o out/r1

Run three or four seeds, since each start commits to a different first
idea.

### The review packet

Every run writes `review.md` in its folder: the result, its pictures if
the problem draws, flags
found without being asked (each with its evidence), notes, questions for
the user, and the rules in force. The run prints each flag as a `FLAG:`
line. The driver raises these itself:

- a kind of start that died out at once, with the term that sank it
- a check that stays failed while the score rises, with the term that rose
- the top score failing the checklist while a lower member passes it
- a term above every valid reference
- the result losing more under the finer model than any reference does, or
  a check changing under it
- a result sitting on a declared limit
- a move that never beat its parent
- how early the result settled (the length your test runs need) and when
  the last gain came
- whatever the problem file's `review()` reports

After every run, before telling the user anything:

- Look at the result yourself: `top.png` and `filmstrip.png` when the
  problem draws, the terms, measures and review lines otherwise. Never show
  a result you have not looked at, and never describe one from the log
  alone. Check each label against the numbers in the packet.
- Read `review.md`. Add what only a careful look can tell, from the table
  below.
- Send the user the result in the form they judge it by (the pictures for
  something with a shape, the key numbers otherwise), every flag with its
  evidence in a line, and the packet's questions. Do this unasked, after the first short run, at a
  stall, and at the end of every stage.
- Wait for their answer wherever a wrong model would waste a long run:
  before the first sprints, before any run over a few minutes, and before
  a refinement pass. Short runs on fresh seeds can go on meanwhile.

What to look for in the results and raise unasked:

| What you notice | What it usually means |
|---|---|
| Loose, speckled or ragged shapes | partial credit for fragments; a missing fact about what can be made |
| A feature that scores but cannot be built, connected or carried out as it stands | a missing rule; ask the user how it would really be made |
| One kind of start always losing at generation 0 | the start is built wrongly, or a cost has a cliff |
| A check that stays failed while the score climbs | another term pays more than that failure costs |
| A term above every reference | the search found a gap in that term; a high value is a warning before it is a win |
| The best sitting exactly on a limit | it is using the model's edge; rescore finer |
| Every seed ending the same way | either a robust answer or a rule that forces it; check which |
| Something nobody asked for | a finding. Show it; do not tidy it away |
| Nearly usable but untidy | the cue to offer the refinement stage |
| A picture or table that disagrees with the scored numbers | fix the presentation before anything else |

Show the user the results with one line each on what looks wrong and what
you propose. When the user says a result looks wrong, find the fact the
score is missing and add that fact, graded. Do not add a rule that names
the shape you wanted. Do not judge results against the designs people drew
before.

Change one thing per round, and for each change:

1. Write it in `tuning_log.md`: what the runs showed, the fact (one
   sentence that is true about making or using the thing), the change, the
   result. Update `Rules` and run `rules --note "<the change>"`; show the
   user the marked sheet.
2. `refs --note "<the change>"` before and after. It prints what moved and
   whether the ranking changed. A change that reorders known designs the
   wrong way is rejected.
3. One-minute runs on fresh seeds, not the seeds used to find the problem.

If a reference carries the same flaw as the result you want to punish, do
not raise the weight until the result loses; the flaw is then acceptable or
the references are wrong too. Ask the user which.

Go to the next stage only when one-minute runs give results that pass the
checklist or miss it narrowly, and the user has seen them and said go.

## 5. Sprints, long runs, finer check, refinement

    go run . sprints --n 10 --minutes 1 -o out/sprints
    go run . run --seed-from out/sprints --minutes 60 --gain 0.25 -o out/long
    go run . rescore out/sprints out/long
    go run . refine out/long --minutes 1 -o out/refined

Each stage ends with a review packet for the user (section 4).

- Sprints make varied starts: ten one-minute runs from noise, each with its
  own seed. The sprints packet lists every winner's score and terms, and
  `sprints.png` shows them when the problem draws. If they all found the same
  arrangement unaided, that is strong evidence; if they differ, there are
  several answers and the user should see them all.
- The long run starts from the sprint winners and their mutants. Long runs
  give little late: the summary says when the last gain came. Several
  medium runs from different seeds, picked by checklist, usually beat one
  very long run. `--resume` continues a run that was stopped.
- `rescore` scores every run's best and the references under the finer
  model. A searched design that falls further than the references do was
  leaning on the cheap model. Tell the user, and fix the cheap model or
  search with `--fine`. Keep a margin on any floor; do not park on it.

### Two passes: rough search, then refinement

The rough search finds the arrangement under rules that hold no preference.
The refinement pass starts from its result and cleans it. Both in one go:

    go run . run --minutes 10 --refine 1 -o out/two

or `refine` on a finished run. Offer it when the rough result passes the
checklist or misses narrowly but is ragged, when the user is about to clean
a result by hand, or when they want a regularity (symmetry, even widths,
straight runs) that would be an assumption inside the rough search. Do not
offer it for a result that fails for a reason of substance (fix the score),
or one the user likes as it grew.

- It is scored against its input. A check the input passed may not be
  lost. Nothing named in the refinement's keep list may fall below the input: these are
  the hard floors, such as "nothing gets thinner or weaker". Every other
  term that falls is charged in its score function. A member that breaks a
  floor ranks below all that do not, by how far, so the pass can climb
  back if the first conversion broke one.
- Tidiness earns a modest reward, and only for what the user said tidy
  means. Do not add a reward for smoothness or simplicity on your own: it
  will flatten the shapes the search found. Put every refinement term on
  the rules sheet first.
- It may work on another description of the candidate, through
  `RefineIn`: its start function turns the rough result into curves or runs
  fitted to what the raw units formed, its mutate moves those, and its
  express turns them back so the same `Evaluate` and `Draw` judge them. One move then shifts a
  whole feature. The example does this with straight runs.
- It prints the rough score and each term before and after, and, when the
  problem draws, writes a before and after picture. A loss there is the price of tidiness; say it
  to the user. Hand cleaning loses performance without anyone noticing.
- Prove it with a one-minute pass and show its result before any long
  one. Often the first minute does the cleaning and later minutes only buy
  back performance.

Several machines: build the problem for each (`GOOS=linux go build`) and
copy the binary, run `refs` on each
and compare the numbers with the first machine before trusting it, give
each machine its own `--seed`, fetch the run folders, and pass them all to
`--seed-from`. Use the fastest machines first. Do not change the problem
while runs are going.

## 6. When the search is stuck

The driver counts generations since the best last gained (`--gain` is how
much counts as a gain; a slow creep adds up). Over a ladder of `--rut`
generations it escalates: long jumps get likelier and longer from a third
of the way, at two thirds it sprinkles noise over the population while the
best quarter stays clean, and at the end the stall rule applies
(`--on-stall repeat`, `stop` or `restart`). Any gain resets it.

Every breaker is logged with whether a gain followed, and the summary
counts them. "Followed by a gain" is not proof: run the same seed with
`--no-breakers` if it matters. Expect breakers to help now and then, not
often.

A long rut usually means one of three things: the search is done (stop, use
more seeds), the score has a flat or a cliff (go back to section 3), or a
move is missing (look at which moves ever beat their parent, and add one on
whole pieces).

## 7. Reporting

- Answer first: what was found, and whether it passes the checklist.
- Every result in the form the user judges it by (a picture for something
  with a shape, the key numbers otherwise), looked at by you first.
- Say every time that scores are model numbers, not measurements, and name
  the real check that would settle it.
- Give the comparison with the references under both models.
- Say what looks wrong or doubtful, plainly: failed checks, terms that beat
  every reference, anything sitting on a limit, placeholders in the model.
- Say what was not run or not checked.
- Lead with what the design does. The limits come after.
- End with the one decision you need from the user.

## 8. Rules, each with its reason

Assumptions and limits
- A rule states what can be made, connected or made to work. It never
  favours a shape. An assumption written as a rule hides every answer that
  breaks it.
- Start from noise and the fewest rules, then add rules from what you see.
  The search then tells you which of your assumptions were needed.
- The unexpected feature is a finding. It may be using a place your old
  rules forbade.

The score
- The search exploits whatever the score gets wrong. For every top result,
  ask how it earns each term.
- Reward goals along their whole range. A score made only of penalties
  parks the search just inside its limits and says nothing about better.
- A reward that is nearly full at the first sign of the thing is no slope.
  Pay for the amount delivered.
- Where a thing has no partial form, partial credit rewards scattered
  fragments. Make the credit grow faster than the amount and charge for
  loose pieces.
- A cost taken from the single worst spot goes flat. Sum over the whole
  violation so every repair counts.
- Check the largest term against the others. A dominant term drowns the
  rest, and a failure it can outbid will never be fixed.
- Make costs uncapped toward the degenerate extremes. A capped cost lets
  "everything on" look acceptable.
- Check each proxy term against the truer model on the references, by rank.
  A proxy that does not rank known designs correctly steers nowhere.
- One home for each rule. When the raw search and the refinement share a
  rule, they share the function.

Randomness and stalls
- Draw sizes and counts from natural shapes: bell curves, log-normal
  sizes, power-law jumps. Mostly medium moves, sometimes tiny, sometimes
  huge. Plain choices (which direction, which parent) stay even.
- Tie the long jumps to being stuck. When nothing nearby helps, look far
  away.
- Keep clean copies of the best through every breaker. A breaker must not
  cost what was found.
- Keep diversity on purpose: a few wildcards each generation, contests
  instead of "the top half breeds", and lineage so you can see whether an
  outsider ever won.

Process
- One-minute runs on several seeds before anything long. A long run on an
  unproven score is the most expensive way to find a bug.
- One change per round, with the fact behind it, in the tuning log.
- Rescore the reference set before and after every rule change. Known
  designs are the only fixed ground.
- Judge a change on fresh seeds. The seeds that showed a problem are
  already fitted to it.
- Repair starts, not later moves. If generation 0 has no slope the search
  never begins; later moves stay free and pay graded costs.
- The checklist is separate from the score. A higher score with a failed
  check is not a better result.
- Rescore finalists on the finer model, and make the finer model reproduce
  a known case before believing it.
- Before speeding up the evaluation, measure where the time goes, and keep
  the old numbers equal afterwards.
- Refinement is its own stage and is scored against its input.

Honesty
- Model numbers are never called measurements.
- Look at every result before showing it, and check its labels and numbers
  against the data.
- Say what you added without being asked, and keep it switchable.

## 9. Running it without waste

- The scripts never call a model or an outside service. A candidate is
  scored by code only.
- Start runs in the background and wait once for the end. Do not poll.
  Read the summary and the review packet, not the whole log.
- A cheaper agent can run the loop (start runs, read summaries, look at
  results, apply the section 4 list). Keep the stronger model for the
  interview, the score and the judgement calls.
- On a remote machine use `nohup` so the run outlives the shell, and stop
  runs by process id.
- Delete run folders that have been superseded, and keep the brief, the
  tuning log, the reference history and the runs the report cites.

`evolve_test.go` next to the tool checks the driver end to end on the
example (`go test ./...` in this folder); run it if the tool changed.
