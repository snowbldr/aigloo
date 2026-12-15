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
  }
]

export const SKILLS = [
  { name: 'evolve', side: 'make', line: 'Search for a design nobody has drawn yet.', more: 'Interviews you until the problem can be scored, proves the score on designs you know, then searches in one-minute runs whose results you judge before anything long starts.' },
  { name: 'print-coupons', side: 'make', line: 'Prove the fit before the long print.', more: 'Cuts small test pieces from the real model: holes, pegs, thin walls, overhangs. Ladders one clearance at a time and plates them as named 3MF objects.' },
  { name: 'print-debug', side: 'make', line: 'Find out why a print failed.', more: 'Diagnoses by physical mechanism, not by symptom: cheap tests that tell look-alikes apart, then one variable per print with the prediction written first.' },
  { name: 'fixparty', side: 'build', line: 'Audit a whole project, and fix what it finds.', more: 'Splits the project into lanes, runs each in its own worktree, verifies and merges, and hands you one ranked list of the decisions only you can make.' },
  { name: 'before-optimizing', side: 'build', line: 'Make it faster without fooling yourself.', more: 'Name the one constraint, measure it, guard the number against gaming, compare alternated runs against a bar set in advance, and stop when the constraint moves.' },
  { name: 'grounded-research', side: 'build', line: 'Read the rules that bind what you make.', more: 'Laws, platform terms, licences, contracts: every claim cites the text on file, or is marked from memory and never acted on. Not legal advice.' },
  { name: 'encounter', side: 'play', line: 'Your session, as a tabletop battle.', more: 'Every command is a spell, the machine answers as the Dungeon Master, and real exit codes are the dice. Helpers for bash, Node and Go.' }
]

export const INSTALL = [
  'claude plugin marketplace add snowbldr/aigloo',
  'claude plugin install aigloo@aigloo',
  'claude plugin install done-means@aigloo',
  'claude plugin install coding-laws@aigloo',
  'claude plugin install say-your-reading@aigloo'
]
