# aigloo

Pronounced "igloo". AI glue: skills that help coding agents do better work,
built from runs that actually worked.

Each skill is a plain `SKILL.md` folder, so it works in Claude Code and in
any agent that reads the same format.

## Skills

| Skill | What it does |
|---|---|
| [fixparty](skills/fixparty/SKILL.md) | A whole-project audit that fixes what it finds. It researches the project first, splits it into lanes (one per major component, plus security, UX and reliability), runs each lane in its own worktree with clear file ownership, then verifies, merges and hands you one ranked list of decisions only you can make. |

## Install

As a Claude Code plugin:

```
/plugin marketplace add snowbldr/aigloo
/plugin install aigloo@aigloo
```

Then run `/aigloo:fixparty`.

Or clone it and link the skills you want into your skills folder:

```bash
git clone https://github.com/snowbldr/aigloo.git ~/aigloo
ln -s ~/aigloo/skills/fixparty ~/.claude/skills/fixparty
```

Then run `/fixparty`. A `git pull` in `~/aigloo` updates it.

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
   owns the UI files. At most six lanes write at once.
3. Fix or hold. Lanes fix bugs (with a test), dead code, duplication and
   needless layers. Anything that changes what production does, removes a
   feature, or touches money, customers or outside accounts is held for you.
4. Merge. Every claimed fix is spot-checked, the branches are merged on one
   integration branch with every gate green, and nothing is pushed or
   deployed without your word.

Each lane leaves a report at `<docs>/audits/<lane>.md`, ranked by risk to
the business rather than by how ugly the code is.

It spends a lot of tokens: several long sessions on a strong model. It is
meant for the moment before a project's next level, not for every week.

## License

MIT
