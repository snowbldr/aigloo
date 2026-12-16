// What the page says: links, rules, skills and the install lines.

export const REPO = 'https://github.com/snowbldr/aigloo'
export const blob = p => `${REPO}/blob/main/${p}`

export const RULES = [
  {
    name: 'done-means',
    file: 'plugins/done-means/RULE.md',
    line: 'Finish what was asked, and prove it.',
    more: 'Write the done condition before the work. Shortcuts in how, never in what. A claim of done carries its evidence, requirement by requirement. Stop the line on a defect. Answer first.'
  },
  {
    name: 'coding-laws',
    file: 'plugins/coding-laws/RULE.md',
    line: 'Nine laws for code that lasts.',
    more: 'Run twice and die midway. A test can fail. Reproduce before fixing. A mistake seen twice becomes a guard. One writer, one way. No cap before an issue. Reliability before speed.'
  },
  {
    name: 'say-your-reading',
    file: 'plugins/say-your-reading/RULE.md',
    line: 'Say how a vague word was read, then go.',
    more: 'Smooth, clean, better: say in one line how it was read and carry on. Ask one short question only when a wrong guess would be costly.'
  },
  {
    name: 'project-guards',
    file: 'plugins/project-guards/RULE.md',
    line: 'Set every project up so it cannot quietly break itself.',
    more: 'A gate on every commit, tests that cover access, no secrets in git, backups proven by a restore, worktree safety for many agents at once, and deploy gates. The harden-project skill brings a project up to it.'
  }
]

// One section of the page per skill, in this order. To add a skill, add an
// entry: `title` and `pitch` are what the page says, `scene` names one of
// the snow scenes in critters.mjs (snowflake if left out), and `proof` is
// an optional picture with a link.
export const SKILLS = [
  {
    name: 'evolve',
    line: 'Search for a design nobody has drawn yet.',
    more: 'Interviews you until the problem can be scored, proves the score on designs you know, then searches in one-minute runs whose results you judge before anything long starts.',
    title: 'Find a design nobody has drawn',
    pitch: [
      'Tell it what good looks like. evolve turns that into a score, proves the score on designs you already know, then searches thousands of designs for the best one.',
      'On a toy park with five gates and a pond, every one-minute run beat the paths drawn by hand.'
    ],
    scene: 'snowflake',
    proof: {
      img: 'img/3-sprint-winners.png',
      alt: 'Four searched path networks, each a loop around the pond with diagonal shortcuts, scoring 149.9 to 151.7',
      file: 'skills/evolve/example/results/README.md',
      text: 'See the whole run, with the commands, pictures and scores'
    }
  },
  {
    name: 'print-coupons',
    line: 'Prove the fit before the long print.',
    more: 'Cuts small test pieces from the real model: holes, pegs, thin walls, overhangs. Ladders one clearance at a time and plates them as named 3MF objects.',
    title: 'Test the fit before the long print',
    pitch: [
      'Before an eight-hour print, print-coupons cuts small test pieces from your real model: the holes, the pegs, the thin walls, the overhangs.',
      'Twenty minutes later you know it fits, instead of finding out at hour seven.'
    ],
    scene: 'fox'
  },
  {
    name: 'print-debug',
    line: 'Find out why a print failed.',
    more: 'Diagnoses by physical mechanism, not by symptom: cheap tests that tell look-alikes apart, then one variable per print with the prediction written first.',
    title: 'Find out why a print failed',
    pitch: [
      'print-debug works from the physics, not from a list of symptoms. Cheap tests tell look-alike problems apart, then it changes one thing per print, with the prediction written down first.'
    ],
    scene: 'seal'
  },
  {
    name: 'fixparty',
    line: 'Audit a whole project, and fix what it finds.',
    more: 'Splits the project into lanes, runs each in its own worktree, verifies and merges, and hands you one ranked list of the decisions only you can make.',
    title: 'Audit a whole project, and fix it',
    pitch: [
      'fixparty splits your project into lanes, sends a session down each one, checks and merges the fixes, and hands you one short list of the decisions only you can make.'
    ],
    scene: 'bears'
  },
  {
    name: 'optimize',
    line: 'Make it faster, for real.',
    more: 'Say what better means, find the one constraint by measuring against a floor, try the cheapest lever first, prove every change, and stop when no one can tell the difference.',
    title: 'Make it faster, for real',
    pitch: [
      'Find the one thing that limits speed, by measuring rather than guessing, and fix the cheapest thing first. Every change is proven against the old code, and the work stops when no one could tell the difference.'
    ],
    scene: 'snowball'
  },
  {
    name: 'grounded-research',
    line: 'Prove what you claim.',
    more: 'Every claim that matters carries a source, the record, a run or a line of logic. Memory is searched before anything is said about past work, and anything unchecked is marked and never acted on.',
    title: 'Prove what you claim',
    pitch: [
      'Research of any kind, and any fact that is not common knowledge, comes with something you can check: a source, the record, a run or the logic. What comes from memory is marked as such, and never acted on.'
    ],
    scene: 'owl'
  },
  {
    name: 'encounter',
    line: 'Your session, as a tabletop battle.',
    more: 'Every command is a spell, the machine answers as the Dungeon Master, and real exit codes are the dice. Helpers for bash, Node and Go.',
    title: 'Running scripts is casting spells',
    pitch: [
      'Every command is a spell, the machine answers as the Dungeon Master, and the real exit codes are the dice.'
    ],
    scene: 'snowfight'
  },
  {
    name: 'harden-project',
    line: 'Bring a project up to the project-guards rule.',
    more: 'So many agents can change it at once without quietly breaking it, and your data is proven safe rather than assumed.',
    title: 'Harden the project',
    pitch: [
      'Every agent is sure of its own change. This skill gives the project the guards that catch what they get wrong, so mistakes stop at the door instead of in production.',
      'It looks first and tells you what is missing and why it matters, then fits each guard to the way the project already works.'
    ],
    scene: 'husky'
  }
]

export const INSTALL = [
  'claude plugin marketplace add snowbldr/aigloo',
  'claude plugin install aigloo@aigloo',
  'claude plugin install done-means@aigloo',
  'claude plugin install coding-laws@aigloo',
  'claude plugin install say-your-reading@aigloo',
  'claude plugin install project-guards@aigloo'
]
