# aigloo

Build something that won't melt.

You're knee-deep in everything you need.

Pronounced "igloo": AI glue. Rules every session of your agent follows
(finish what was asked and prove it, build things that survive a crash
and a rerun, ask only when a guess would be costly), and skills for the
hard parts of making things: auditing a whole project and fixing what it
finds, guarding a project so many agents cannot break it, optimizing
without fooling yourself, searching for a design nobody
has drawn yet, proving fits with small test prints before a long print,
finding out why a print failed, and researching the rules that bind what
you make and sell.

All of it was written with Claude, from runs that actually worked.

## Quick start

In Claude Code:

```bash
claude plugin marketplace add snowbldr/aigloo
claude plugin install aigloo@aigloo
claude plugin install done-means@aigloo
claude plugin install coding-laws@aigloo
claude plugin install say-your-reading@aigloo
claude plugin install project-guards@aigloo
```

Installing `aigloo` adds every skill; the other four add the rules, which
apply to every session from then on. Start a new session and work as
usual. Each piece is described below, so you can take only the ones you
want.

Each skill is a plain `SKILL.md` folder, so it works in Claude Code and in
any agent that reads the same format.

## Skills

| Skill | What it does |
|---|---|
| [fixparty](skills/fixparty/SKILL.md) | A whole-project audit that fixes what it finds. It researches the project first, splits it into lanes (one per major component, plus security, UX and reliability), runs each lane in its own worktree with clear file ownership, then verifies, merges and hands you one ranked list of decisions only you can make. |
| [encounter](skills/encounter/SKILL.md) | Narrates the session as a tabletop combat encounter: every command is a spell, the machine answers as the Dungeon Master, and real exit codes are the dice. Ships drop-in helpers for bash, Node and Go so your own scripts can print the same way. |
| [print-debug](skills/print-debug/SKILL.md) | Diagnoses 3D print failures by physical mechanism instead of by symptom: cheap tests that tell look-alike causes apart, then one-variable experiments with predictions written before each print. |
| [print-coupons](skills/print-coupons/SKILL.md) | Cuts small test prints from the real model so fits, threads and overhangs are proven in minutes before a long print. Finds round holes and pegs, thin walls and overhangs in the mesh, ladders one feature's clearance without touching the rest, and plates the pieces as named 3MF objects. Reads STL, 3MF, OBJ, OpenSCAD and STEP. |
| [before-optimizing](skills/before-optimizing/SKILL.md) | Makes something faster or cheaper without fooling yourself: say what better means and guard the number against gaming, find the one constraint by measurement, try the cheapest lever first, compare alternated runs against a bar set in advance, and stop when the constraint moves. Built on Goldratt, Gregg's USE method, Amdahl, Little, Kingman and Goodhart. |
| [grounded-research](skills/grounded-research/SKILL.md) | Researches the rules that bind you (laws, regulations, platform terms, licences, contracts) from the actual text: every statement cites the text on file with its section and the date read, or is marked from memory and never acted on. Writes the case against before a position, keeps decision records, and drafts one question at a time for a professional. Not legal advice. |
| [evolve](skills/evolve/SKILL.md) | Runs an evolutionary search on a design or optimisation problem. It interviews you until the problem can be modelled, sorts real limits from assumptions, proves the score on designs you already know, then searches in one-minute runs whose results you judge before anything long starts. After every run it sends you a review packet: the result in the form you judge it by (pictures for shapes and layouts, the key numbers for parameters or schedules), problems it found on its own with the evidence, and the rules in force. Ships a driver (natural-law randomness, logged stall breakers, sprints that seed long runs, finer-model rescoring, a rough search then refinement pass), a catalogue of techniques, a list of mistakes to avoid and a worked example. |
| [harden-project](skills/harden-project/SKILL.md) | Audits a project against the project-guards rule, shows you what is missing, then installs it in the project's own conventions, proving each check green on the current tree before turning it on. A commit gate that runs test lanes by the paths staged (safe across worktrees, each checkout on its own test database and ports), a steel thread before every push, secret and style-ban scans on the lines a commit adds, a feature ledger, access test rules, a Claude Code hook that refuses `--no-verify`, force push, stash, reset and `add -A`, and a backup check that stays loud at every session and commit until backups are proven and a restore drilled, or you force it quiet. Ships the drop-in files. |

## Rules

A rule is an instruction meant to apply to every request, so it ships as
a plugin that adds it to every session's context, not as a skill that
loads only when the agent thinks it fits.

| Rule | What it does |
|---|---|
| [say-your-reading](plugins/say-your-reading/RULE.md) | For requests that can be read more than one way. Say in one line how you read a word like smooth, clean or better, and go ahead; ask one short question only when you truly cannot tell which reading is meant and a wrong guess would be costly (a long run, something that cannot be undone, something about to be printed or bought). Settle small details yourself and never add what was not asked for. |
| [done-means](plugins/done-means/RULE.md) | For finishing work. Write the done condition before the work, as an outcome you could observe. Shortcuts in how, never in what: a requirement left out is not done. A claim of done carries its evidence, requirement by requirement. Stop the line on a defect instead of shipping around it. Answer first. Drawn from Lamport, Simon, Feynman, Toyota and Minto. |
| [coding-laws](plugins/coding-laws/RULE.md) | Nine laws for code an agent writes: run twice and die midway, a test can fail, reproduce before fixing, a mistake seen twice becomes a guard, one writer and one way, a shortcut names its limit, a number is checked before it is trusted, no cap before an issue, and reliability before speed. [Where each one comes from](plugins/coding-laws/HISTORY.md). |
| [project-guards](plugins/project-guards/RULE.md) | How every project is set up so many agents at once cannot quietly break it: a gate on every commit, tests that cover access, no secrets in git, data that is backed up and proven by a restore, a backup check only the owner may silence, worktree safety (add by name, never stash or reset over others' work, no force push) and deploy gates. The harden-project skill brings a project up to it. |

Each rule is its own plugin, so take only the ones you want. Install one
for every project with the second line, or for one project with the last
line, run from inside that project (say-your-reading shown):

```bash
claude plugin marketplace add snowbldr/aigloo
claude plugin install say-your-reading@aigloo
claude plugin install say-your-reading@aigloo --scope project
```

Or paste a rule's `RULE.md` into your `CLAUDE.md`, or your agent's
`AGENTS.md`, under its own heading.

## Install

As a Claude Code plugin:

```
/plugin marketplace add snowbldr/aigloo
/plugin install aigloo@aigloo
```

Plugin skills carry the pack name: `/aigloo:fixparty`, `/aigloo:print-coupons` and so on.

Or clone it and link the skills you want into your skills folder:

```bash
git clone https://github.com/snowbldr/aigloo.git ~/aigloo
ln -s ~/aigloo/skills/fixparty ~/.claude/skills/fixparty
ln -s ~/aigloo/skills/print-coupons ~/.claude/skills/print-coupons
```

Then run `/fixparty`, `/print-coupons` and so on. A `git pull` in `~/aigloo` updates it.

## fixparty in short

Run it in a project that has grown fast and gotten clunky. Optionally say
what to focus on and why now:

```
/fixparty we just got real customers, make the foundation solid
```

What happens:

1. Recon. It maps the components, rules, test gates, shared test
   infrastructure (the usual cause of parallel lanes colliding), work in
   flight, decisions already made, and what touches production.
2. Lanes. One per major component, each owning its folders. Security owns
   security fixes everywhere. UX reports its findings to the UI lane, which
   owns the UI files. Lanes that do not apply are skipped with a reason. At
   most six lanes write at once, and none starts until you say go.
3. Fix or hold. Lanes fix bugs (with a test that fails without the fix),
   dead code, duplication and needless layers. Anything that changes what
   production does, removes a feature, or touches money, customers or
   outside accounts is held for you.
4. Merge. Every lane's report and diff are checked, its claimed fixes
   spot-checked by reverting them, and the branches merged on one
   integration branch with every gate green, and nothing is pushed or
   deployed without your word.

Each lane leaves a report at `<docs>/audits/<lane>.md`, ranked by risk to
the business rather than by how ugly the code is.

It spends a lot of tokens: several long sessions on a strong model. It is
meant for the moment before a project's next level, not for every week.

## Requirements

Most skills are plain instructions and need nothing. print-coupons runs a
small Python tool through [uv](https://docs.astral.sh/uv/) (or any Python
with trimesh and manifold3d). evolve needs Go 1.24 or later: the problem
is a small Go program built on its package. encounter's helpers need bash, Node or Go,
whichever you use. harden-project's drop-in files need bash and git (jq
if you have it).

## License

MIT
