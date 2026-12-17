// What the page says: links, rules, skills and the install lines.

export const REPO = 'https://github.com/snowbldr/aigloo'
export const blob = p => `${REPO}/blob/main/${p}`

// `line` is the one-liner, `detail` is what opens when the rule is clicked,
// and `more` is the dense summary in the reference list.
export const RULES = [
  {
    name: 'what-done-means',
    file: 'rules/what-done-means/RULE.md',
    line: 'Done means everything that was asked, with proof.',
    more: 'Write the done condition before the work. Shortcuts in how, never in what. When it says done, it shows proof for each thing asked: the command and what it printed, the passing test, or the file changed. Stop the line on a defect. Answer first.',
    detail: [
      'Agents like to say done. This rule makes the word mean something. Before the work starts, the agent writes down what finished looks like, as an outcome someone could observe. It may take any shortcut in how it gets there, but it may not quietly drop a requirement: shrinking the job is your call.',
      'When it says it\'s done, it shows proof for each thing you asked for: the command it ran and what it printed, the test that passes, or the file it changed. When it finds something broken that it cannot fix, it stops and says so instead of shipping around it. And "not done, here is what remains" is a normal answer.'
    ]
  },
  {
    name: 'back-your-claims',
    file: 'rules/back-your-claims/RULE.md',
    line: 'Say how you know.',
    more: 'A claim you might act on carries a source, the record, a run or a line of logic. Memory is searched first, and anything unbacked is marked and never acted on.',
    detail: [
      'An agent states a wrong fact in exactly the voice it states a right one. With this rule, anything that is not common knowledge and that you might act on comes with how it is known: where it says so, the file or log it came from, the command that showed it, or the reasoning, step by step.',
      'When it can check something cheaply, it checks instead of recalling. It searches its memory before saying what was done before. What it cannot back yet is marked as from memory, and nothing is built, bought or printed on it.'
    ]
  },
  {
    name: 'coding-laws',
    file: 'rules/coding-laws/RULE.md',
    line: 'Nine laws for code that lasts.',
    more: 'Run twice and die midway. A test can fail. Reproduce before fixing. A mistake seen twice becomes a guard. One writer, one way. No cap before an issue. Reliability before speed.',
    detail: [
      'Nine laws that bind any code the agent writes or changes. They are about what breaks later: a step that runs twice or dies midway, a test that could never fail, a fix made without first reproducing the bug, a second way to do the same task.',
      'They also keep numbers honest (a measurement is checked before it is trusted), stop limits from being added before a real problem shows up, and set an order that is never traded away: reliability, then stability, then performance, then efficiency. Where your project has its own rules, those win.'
    ]
  },
  {
    name: 'check-your-understanding',
    file: 'rules/check-your-understanding/RULE.md',
    line: 'Say what you understood, then go.',
    more: 'Smooth, clean, better: say in one line what you took it to mean and carry on. Ask one short question only when a wrong guess would be costly.',
    detail: [
      'Words like smooth, clean, simple and better can be built more than one way. With this rule the agent checks its understanding out loud: it says in one line what it took the word to mean, then gets on with it, so you can correct it in seconds instead of after the work is done.',
      'It stops to ask only when it really cannot tell what you mean and a wrong guess would be costly: a long run, something that cannot be undone, something you are about to print or buy. Then it asks one short question. It settles small details itself, and it never adds things you did not ask for.'
    ]
  },
  {
    name: 'project-hardening',
    file: 'rules/project-hardening/RULE.md',
    line: 'Harden every project so it cannot quietly break itself.',
    more: 'A gate on every commit, tests that cover access, no secrets in git, backups proven by a restore, worktree safety for many agents at once, and deploy gates. The harden-project skill brings a project up to it.',
    detail: [
      'Many agents can change a project at once, each one sure of its own change. This rule hardens the project so it catches what they get wrong: a gate on every commit that runs the checks for whatever was touched, tests that cover who may see what, and no secrets in git.',
      'Backups count only once a restore has been proven. Agents sharing a checkout cannot stash, reset or skip the hooks, and a deploy has to pass its health check. The harden-project skill audits a project against the rule and installs what is missing.'
    ]
  }
]

// One section of the page per skill, in this order. To add a skill, add an
// entry: `title` and `pitch` are what the page says, and `proof` is an
// optional picture (with its pixel size) and a link; `list` is an optional
// bulleted list after the pitch. Each section gets its own snowflake.
export const SKILLS = [
  {
    name: 'evolve',
    line: 'Evolve a better answer to any problem you can score.',
    more: 'Interviews you until the problem can be scored, proves the score on designs you know, then searches in one-minute runs whose results you judge before anything long starts.',
    title: 'Evolve solutions',
    pitch: [
      'A shape, a layout, a schedule, a set of parameters: if you can say what good looks like, evolve can search for it. It turns that into a score, proves the score on answers you already know, then breeds thousands of candidates and keeps the best.',
      'Asked for a warmer igloo, a one-minute search found one 13 °C warmer than the classic.'
    ],
    proof: {
      img: 'img/igloo.png', width: 1448, height: 908,
      alt: 'Four igloos at night, each with its plan in the corner. The classic igloo, -19.3 C inside. Three small domes, -19.7 C, where only three people fit. A ring vault on a pillar, -20.0 C and 6.2 hours to build. The search\'s best, -6.3 C: one banked dome with a tunnel that turns at the wall and runs alongside it.',
      file: 'skills/evolve/example/igloo/results/README.md',
      text: 'See the whole run, with the commands, pictures and scores'
    }
  },
  {
    name: 'print-coupons',
    line: 'Prove the fit before the long print.',
    more: 'Cuts small test pieces from the real model: holes, pegs, thin walls, overhangs. Parts that move or connect come as matching pairs in a few clearances, all on one small plate.',
    title: 'Stop wasting filament',
    pitch: [
      'Before an eight-hour print, print-coupons cuts small test pieces from your real model: the holes, the pegs, the thin walls, the overhangs.',
      'Parts that move or connect are cut as matching pairs, each in a few clearances side by side, so one small plate finds the fit for every hinge, snap and thread.',
      'Twenty minutes later you know it fits, instead of finding out at hour seven.'
    ]
  },
  {
    name: 'print-debug',
    line: 'Find out why a print failed.',
    more: 'Diagnoses by physical mechanism, not by symptom: cheap tests that tell look-alikes apart, then one variable per print with the prediction written first.',
    title: 'Find out why a print failed',
    pitch: [
      'print-debug works from the physics, not from a list of symptoms. Cheap tests tell look-alike problems apart, then it changes one thing per print, with the prediction written down first.'
    ]
  },
  {
    name: 'fixparty',
    line: 'Audit a whole project, and fix what it finds.',
    more: 'Splits the project into lanes (each major part, security, UX, reliability, and more when there is a reason), runs each in its own worktree, verifies and merges, and hands you one ranked list of the decisions only you can make.',
    title: 'Audit a whole project, and fix it',
    pitch: [
      'fixparty splits your project into lanes, sends a session down each one, checks and merges the fixes, and hands you one short list of the decisions only you can make. The lanes:'
    ],
    list: [
      'one for each major part of your project',
      'security, everywhere',
      'UX, walking the app as its user would',
      'reliability: timeouts, retries, stuck states, silent failures',
      'and when there is a reason: data and schema, tests and CI, unfinished work, performance'
    ]
  },
  {
    name: 'optimize',
    line: 'Make it faster, for real.',
    more: 'Say what better means, find the one constraint by measuring against a floor, try the cheapest lever first, prove every change, and stop when no one can tell the difference.',
    title: 'Make it faster, for real',
    pitch: [
      'Find the one thing that limits speed, by measuring rather than guessing, and fix the cheapest thing first. Every change is proven against the old code, and the work stops when no one could tell the difference.'
    ]
  },
  {
    name: 'grounded-research',
    line: 'Prove what you claim.',
    more: 'Every claim that matters carries a source, the record, a run or a line of logic. Memory is searched before anything is said about past work, and anything unchecked is marked and never acted on.',
    title: 'Prove what you claim',
    pitch: [
      'Research of any kind, and any fact that is not common knowledge, comes with something you can check: a source, the record, a run or the logic. What comes from memory is marked as such, and never acted on.'
    ]
  },
  {
    name: 'encounter',
    line: 'Your session, as a tabletop battle.',
    more: 'Every command is a spell, the machine answers as the Dungeon Master, and real exit codes are the dice. Helpers for bash, Node and Go.',
    title: 'Running scripts is casting spells',
    pitch: [
      'Every command is a spell, the machine answers as the Dungeon Master, and the real exit codes are the dice.'
    ]
  },
  {
    name: 'harden-project',
    line: 'Bring a project up to the project-hardening rule.',
    more: 'So many agents can change it at once without quietly breaking it, and your data is proven safe rather than assumed.',
    title: 'Harden the project',
    pitch: [
      'Every agent is sure of its own change. This skill gives the project the guards that catch what they get wrong, so mistakes stop at the door instead of in production.',
      'It looks first and tells you what is missing and why it matters, then fits each guard to the way the project already works.'
    ]
  }
]

// One tab per agent on the install section. `lines` are the commands
// (copied together); `note` is what they do, with `code` in backticks.
// The non-Claude paths come from each agent's own docs, read 2026-12-15.
const LINK_SKILLS = [
  'git clone https://github.com/snowbldr/aigloo.git ~/aigloo',
  'mkdir -p ~/.agents/skills',
  'for s in ~/aigloo/skills/*/; do ln -s "${s%/}" ~/.agents/skills/; done'
]
const rulesNote = file => `Links every skill into \`~/.agents/skills\` and writes the rules into \`${file}\`, between two marker lines, leaving the rest of the file alone. Run the last line again after a \`git pull\` to update the rules. To leave a rule out, put \`AIGLOO_RULES_OFF=coding-laws\` (or any rule names) in front of it.`

export const INSTALL = [
  {
    agent: 'Claude Code',
    lines: ['claude plugin marketplace add snowbldr/aigloo', 'claude plugin install aigloo@aigloo'],
    note: 'One plugin adds every rule and every skill. To turn a rule off, name it in `AIGLOO_RULES_OFF` in your settings.'
  },
  {
    agent: 'Codex',
    lines: [...LINK_SKILLS, 'sh ~/aigloo/hooks/agents-md.sh ~/.codex/AGENTS.md'],
    note: rulesNote('~/.codex/AGENTS.md')
  },
  {
    agent: 'Gemini CLI',
    lines: [...LINK_SKILLS, 'sh ~/aigloo/hooks/agents-md.sh ~/.gemini/GEMINI.md'],
    note: rulesNote('~/.gemini/GEMINI.md')
  },
  {
    agent: 'Cursor',
    lines: [...LINK_SKILLS, 'cd your-project && sh ~/aigloo/hooks/agents-md.sh AGENTS.md'],
    note: 'Links every skill into `~/.agents/skills`. Cursor keeps your own rules in its settings rather than in a file, so the last line writes the rules into a project\'s `AGENTS.md`: run it in each project, and again after a `git pull`.'
  },
  {
    agent: 'Copilot',
    lines: [...LINK_SKILLS, 'sh ~/aigloo/hooks/agents-md.sh ~/.copilot/copilot-instructions.md'],
    note: rulesNote('~/.copilot/copilot-instructions.md')
  },
  {
    agent: 'OpenCode',
    lines: [...LINK_SKILLS, 'sh ~/aigloo/hooks/agents-md.sh ~/.config/opencode/AGENTS.md'],
    note: rulesNote('~/.config/opencode/AGENTS.md')
  }
]
