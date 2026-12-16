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
```

That one plugin adds every skill and every rule. The rules apply to every
session from then on; the skills load when a job calls for one. Start a
new session and work as usual. Each piece is described below, and any
rule can be [turned off](#turning-a-rule-off).

### Other agents

Nothing here needs Claude. The skills are plain `SKILL.md` folders in the
open [Agent Skills](https://agentskills.io/specification) format, and the
rules are plain markdown. Codex, Gemini CLI, Cursor, GitHub Copilot and
OpenCode all read skills from `~/.agents/skills`:

```bash
git clone https://github.com/snowbldr/aigloo.git ~/aigloo
mkdir -p ~/.agents/skills
for s in ~/aigloo/skills/*/; do ln -s "${s%/}" ~/.agents/skills/; done
```

Those agents load always-on instructions from a file rather than a plugin,
so `hooks/agents-md.sh` writes the rules into one, between two marker
lines, and leaves the rest of the file alone. Run it again after a
`git pull` to update them.

| Agent | Command |
|---|---|
| Codex | `sh ~/aigloo/hooks/agents-md.sh ~/.codex/AGENTS.md` |
| Gemini CLI | `sh ~/aigloo/hooks/agents-md.sh ~/.gemini/GEMINI.md` |
| GitHub Copilot CLI | `sh ~/aigloo/hooks/agents-md.sh ~/.copilot/copilot-instructions.md` |
| OpenCode | `sh ~/aigloo/hooks/agents-md.sh ~/.config/opencode/AGENTS.md` |
| Cursor | `sh ~/aigloo/hooks/agents-md.sh AGENTS.md` in a project (Cursor keeps its user rules in its settings, not in a file) |

The file locations are from each agent's own docs as read on 2026-12-15.

## Skills

| Skill | What it does |
|---|---|
| [fixparty](skills/fixparty/SKILL.md) | A whole-project audit that fixes what it finds. It researches the project first, splits it into lanes (one per major component, plus security, UX and reliability), runs each lane in its own worktree with clear file ownership, then verifies, merges and hands you one ranked list of decisions only you can make. |
| [encounter](skills/encounter/SKILL.md) | Narrates the session as a tabletop combat encounter: every command is a spell, the machine answers as the Dungeon Master, and real exit codes are the dice. Ships drop-in helpers for bash, Node and Go so your own scripts can print the same way. |
| [print-debug](skills/print-debug/SKILL.md) | Diagnoses 3D print failures by physical mechanism instead of by symptom: cheap tests that tell look-alike causes apart, then one-variable experiments with predictions written before each print. |
| [print-coupons](skills/print-coupons/SKILL.md) | Cuts small test prints from the real model so fits, threads and overhangs are proven in minutes before a long print. Finds round holes and pegs, thin walls and overhangs in the mesh, ladders one feature's clearance without touching the rest, and plates the pieces as named 3MF objects. Reads STL, 3MF, OBJ, OpenSCAD and STEP. |
| [optimize](skills/optimize/SKILL.md) | Makes something faster, smaller or cheaper, for real. Says what better means and guards the number against gaming, builds a harness checked against the real figure, finds the one constraint by profiling against a floor, tries the cheapest lever first, proves each change with interleaved runs and a test of old against new, and stops when users can no longer tell. Ships references on measuring and on the techniques that paid off, drawn from two optimization rounds that took a UI library and a web framework up public benchmarks. |
| [grounded-research](skills/grounded-research/SKILL.md) | Backs every claim that matters with something you can check: a source, the record, a run, or a line of logic. Searches memory before saying anything about past work, marks what comes from memory and never acts on it, writes the case against before taking a position, keeps decision records, and drafts one question at a time for an expert. For research of any kind, and for any fact that is not common knowledge. |
| [evolve](skills/evolve/SKILL.md) | Runs an evolutionary search on a design or optimisation problem. It interviews you until the problem can be modelled, sorts real limits from assumptions, proves the score on designs you already know, then searches in one-minute runs whose results you judge before anything long starts. After every run it sends you a review packet: the result in the form you judge it by (pictures for shapes and layouts, the key numbers for parameters or schedules), problems it found on its own with the evidence, and the rules in force. Ships a driver (natural-law randomness, logged stall breakers, sprints that seed long runs, finer-model rescoring, a rough search then refinement pass), a catalogue of techniques, a list of mistakes to avoid and a worked example. |
| [harden-project](skills/harden-project/SKILL.md) | Brings a project up to the project-hardening rule, so many agents can change it at once without quietly breaking it, and its data is proven safe rather than assumed. It looks first, tells you what is missing and why it matters, then fits each guard to the way the project already works. Ships the drop-in files. |

## Rules

A rule is an instruction meant to apply to every request, so the plugin
adds it to every session's context when the session starts, instead of
leaving it as a skill that loads only when the agent thinks it fits.

| Rule | What it does |
|---|---|
| [check-your-understanding](rules/check-your-understanding/RULE.md) | For requests that can be understood more than one way. Say in one line what you understood by a word like smooth, clean or better, and go ahead; ask one short question only when you truly cannot tell which meaning is intended and a wrong guess would be costly (a long run, something that cannot be undone, something about to be printed or bought). Settle small details yourself and never add what was not asked for. |
| [back-your-claims](rules/back-your-claims/RULE.md) | A claim that is not common knowledge, and that the user might act on, says how it is known: a source, the record, a run, or a line of logic. Check cheaply instead of recalling, search memory before claiming to know or not know past work, and mark anything unbacked as from memory, never to be acted on. The grounded-research skill takes it further for longer research and high stakes. |
| [what-done-means](rules/what-done-means/RULE.md) | What done means when finishing work. Write the done condition before the work, as an outcome you could observe. Shortcuts in how, never in what: a requirement left out is not done. A claim of done carries its evidence, requirement by requirement. Stop the line on a defect instead of shipping around it. Answer first. Drawn from Lamport, Simon, Feynman, Toyota and Minto. |
| [coding-laws](rules/coding-laws/RULE.md) | Nine laws for code an agent writes: run twice and die midway, a test can fail, reproduce before fixing, a mistake seen twice becomes a guard, one writer and one way, a shortcut names its limit, a number is checked before it is trusted, no cap before an issue, and reliability before speed. [Where each one comes from](rules/coding-laws/HISTORY.md). |
| [project-hardening](rules/project-hardening/RULE.md) | How every project is hardened so many agents at once cannot quietly break it: a gate on every commit, tests that cover access, no secrets in git, data that is backed up and proven by a restore, a backup check only the owner may silence, worktree safety (add by name, never stash or reset over others' work, no force push) and deploy gates. The harden-project skill brings a project up to it. |

### Turning a rule off

All five rules are on once the plugin is installed. To turn some off,
name them in `AIGLOO_RULES_OFF`, in the `env` block of a Claude Code
`settings.json`: `~/.claude/settings.json` for every project, or a
project's `.claude/settings.json` for that project alone.

```json
{
  "env": { "AIGLOO_RULES_OFF": "coding-laws, check-your-understanding" }
}
```

Names are separated by commas or spaces, and `all` turns every rule off.
It takes effect in the next session. With another agent, set it when
writing the rules file:
`AIGLOO_RULES_OFF=coding-laws sh ~/aigloo/hooks/agents-md.sh ~/.codex/AGENTS.md`.

To use one rule alone, paste its `RULE.md` into your `CLAUDE.md` or
`AGENTS.md` under its own heading.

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
if you have it); its agent guard plugs into Claude Code, Codex, Gemini CLI,
Cursor and GitHub Copilot.

## License

MIT
