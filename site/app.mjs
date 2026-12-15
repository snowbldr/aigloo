import { fnstate } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fntags.mjs'
import {
  a, button, code, div, footer, h1, h2, h3, header, img, li, main, p, pre, section, span, ul
} from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fnelements.mjs'
import { clipPath, defs, g, linearGradient, path, rect, stop, svg } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/svgelements.mjs'

import { startSnow } from './snow.mjs'

const REPO = 'https://github.com/snowbldr/aigloo'
const blob = p => `${REPO}/blob/main/${p}`

const RULES = [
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

const SKILLS = [
  { name: 'evolve', side: 'make', line: 'Search for a design nobody has drawn yet.', more: 'Interviews you until the problem can be scored, proves the score on designs you know, then searches in one-minute runs whose results you judge before anything long starts.' },
  { name: 'print-coupons', side: 'make', line: 'Prove the fit before the long print.', more: 'Cuts small test pieces from the real model: holes, pegs, thin walls, overhangs. Ladders one clearance at a time and plates them as named 3MF objects.' },
  { name: 'print-debug', side: 'make', line: 'Find out why a print failed.', more: 'Diagnoses by physical mechanism, not by symptom: cheap tests that tell look-alikes apart, then one variable per print with the prediction written first.' },
  { name: 'fixparty', side: 'build', line: 'Audit a whole project, and fix what it finds.', more: 'Splits the project into lanes, runs each in its own worktree, verifies and merges, and hands you one ranked list of the decisions only you can make.' },
  { name: 'before-optimizing', side: 'build', line: 'Make it faster without fooling yourself.', more: 'Name the one constraint, measure it, guard the number against gaming, compare alternated runs against a bar set in advance, and stop when the constraint moves.' },
  { name: 'grounded-research', side: 'build', line: 'Read the rules that bind what you make.', more: 'Laws, platform terms, licences, contracts: every claim cites the text on file, or is marked from memory and never acted on. Not legal advice.' },
  { name: 'encounter', side: 'play', line: 'Your session, as a tabletop battle.', more: 'Every command is a spell, the machine answers as the Dungeon Master, and real exit codes are the dice. Helpers for bash, Node and Go.' }
]

const INSTALL = [
  'claude plugin marketplace add snowbldr/aigloo',
  'claude plugin install aigloo@aigloo',
  'claude plugin install done-means@aigloo',
  'claude plugin install coding-laws@aigloo',
  'claude plugin install say-your-reading@aigloo'
]

// ---------------------------------------------------------------- the igloo
// Elevation of a dome laid in courses of snow blocks, clipped to the dome's
// outline. Each block carries its course number so the CSS can lay them
// bottom to top.

const W = 520
const R = 216
const CX = W / 2
const BASE = 250
const COURSES = 7
const DOOR = { x: CX + 92, w: 92, h: 86 }

const dome = `M ${CX - R} ${BASE} A ${R} ${R} 0 0 1 ${CX + R} ${BASE} Z`

const blocks = () => {
  const out = []
  let n = 0
  for (let k = 0; k < COURSES; k++) {
    const y0 = BASE - (k + 1) * (R / COURSES)
    const h = R / COURSES
    const half = Math.sqrt(Math.max(0, R * R - (BASE - (y0 + h)) ** 2))
    const count = Math.max(2, Math.round((2 * half) / 84))
    const bw = (2 * half + 40) / count
    const shift = k % 2 ? bw / 2 : 0
    for (let i = -1; i <= count; i++) {
      const x = CX - half - 20 + i * bw + shift
      out.push(rect({
        class: 'block' + (n % 5 === 2 ? ' lit' : ''),
        x: x + 2.5,
        y: y0 + 2.5,
        width: bw - 5,
        height: h - 5,
        rx: 5,
        style: `--k:${k};--n:${n++ % 7}`
      }))
    }
  }
  return out
}

const Igloo = () => svg(
  { class: 'igloo', viewBox: `0 0 ${W} 280`, role: 'img', 'aria-label': 'An igloo built from snow blocks' },
  defs(
    clipPath({ id: 'dome' }, path({ d: dome })),
    linearGradient({ id: 'ice', x1: 0, y1: 0, x2: 0.4, y2: 1 },
      stop({ offset: '0', 'stop-color': '#f4fbff' }),
      stop({ offset: '0.55', 'stop-color': '#cbe9f8' }),
      stop({ offset: '1', 'stop-color': '#86bfdc' })
    ),
    linearGradient({ id: 'door', x1: 0, y1: 0, x2: 0, y2: 1 },
      stop({ offset: '0', 'stop-color': '#0a2236' }),
      stop({ offset: '1', 'stop-color': '#041019' })
    )
  ),
  path({ class: 'shadow', d: `M ${CX - R - 40} ${BASE + 6} Q ${CX} ${BASE + 34} ${CX + R + 60} ${BASE + 6}` }),
  g({ 'clip-path': 'url(#dome)' }, rect({ class: 'mortar', x: 0, y: 0, width: W, height: BASE }), ...blocks()),
  g({ class: 'tunnel' },
    path({ d: `M ${DOOR.x - 8} ${BASE} v -${DOOR.h - 30} a ${DOOR.w / 2 + 8} ${DOOR.w / 2 + 8} 0 0 1 ${DOOR.w + 16} 0 v ${DOOR.h - 30} Z`, fill: 'url(#ice)' }),
    path({ d: `M ${DOOR.x + 10} ${BASE} v -${DOOR.h - 44} a ${DOOR.w / 2 - 10} ${DOOR.w / 2 - 10} 0 0 1 ${DOOR.w - 20} 0 v ${DOOR.h - 44} Z`, fill: 'url(#door)' })
  )
)

// ---------------------------------------------------------------- pieces

const Copy = (text, label) => {
  const done = fnstate(false)
  return button({
    class: done.bindAttr(d => d ? 'copy copied' : 'copy'),
    type: 'button',
    onclick: async () => {
      try {
        await navigator.clipboard.writeText(text)
        done(true)
        setTimeout(() => done(false), 1600)
      } catch {
        done(false)
      }
    }
  }, done.bindAs(d => span(d ? 'Copied' : label)))
}

const Rule = r => li({ class: 'rule' },
  h3(a({ href: blob(r.file) }, r.name)),
  p({ class: 'line' }, r.line),
  p({ class: 'more' }, r.more)
)

// One open block at a time: the wall is a choice, not a page of cards.
const open = fnstate(SKILLS[0].name)

const Block = s => li(
  { class: 'skill', 'data-side': s.side },
  button({
    type: 'button',
    class: 'brick',
    'aria-expanded': open.bindAttr(o => String(o === s.name)),
    onclick: () => open(s.name)
  },
  span({ class: 'brick-name' }, s.name),
  span({ class: 'brick-line' }, s.line))
)

const SkillDetail = () => div({ class: 'detail', 'aria-live': 'polite' },
  open.bindAs(name => {
    const s = SKILLS.find(x => x.name === name)
    return div({ class: 'detail-body' },
      h3(s.name),
      p(s.more),
      a({ href: blob(`skills/${s.name}/SKILL.md`) }, `Read ${s.name}'s SKILL.md`)
    )
  })
)

const Page = () => div({ class: 'page' },
  header({ class: 'hero' },
    div({ class: 'hero-text' },
      p({ class: 'name' }, 'aigloo'),
      h1('Build anything with AI, even an igloo.'),
      p({ class: 'sub' }, 'Snow is everywhere, building something that lasts is the challenge.'),
      p({ class: 'say' }, 'Pronounced "igloo": AI glue. Rules your agent follows every session, and skills for the hard parts of making things, from code to a 3D print you can hold.'),
      div({ class: 'hero-actions' },
        a({ class: 'button', href: '#start' }, 'Install it'),
        a({ class: 'button ghost', href: REPO }, 'Source on GitHub')
      )
    ),
    Igloo()
  ),

  main(
    section({ class: 'rules', 'aria-labelledby': 'rules-h' },
      h2({ id: 'rules-h' }, 'The foundation'),
      p({ class: 'lede' }, 'Rules load into every session, so they apply to every request: the course of blocks everything else sits on.'),
      ul({ class: 'rule-list' }, ...RULES.map(Rule)),
      p({ class: 'aside' }, a({ href: blob('plugins/coding-laws/HISTORY.md') }, 'Where the coding laws come from'), ', with links to every source.')
    ),

    section({ class: 'skills', 'aria-labelledby': 'skills-h' },
      h2({ id: 'skills-h' }, 'The blocks'),
      p({ class: 'lede' }, 'Skills load when the job calls for them. Pick a block.'),
      div({ class: 'wall' },
        ul({ class: 'bricks' }, ...SKILLS.map(Block)),
        SkillDetail()
      )
    ),

    section({ class: 'proof', 'aria-labelledby': 'proof-h' },
      h2({ id: 'proof-h' }, 'A run you can check'),
      p({ class: 'lede' }, 'evolve on its toy problem: paths across a park with five gates and a pond. Four one-minute runs with different seeds all found a loop round the pond, and every one beats the hand-drawn designs, by more under the truer model than the cheap one.'),
      img({ src: 'img/3-sprint-winners.png', alt: 'Four searched path networks, each a loop around the pond with diagonal shortcuts, scoring 149.9 to 151.7', loading: 'lazy', width: 1080, height: 300 }),
      p({ class: 'aside' }, a({ href: blob('skills/evolve/example/results/README.md') }, 'The whole run'), ': commands, pictures and the score table.')
    ),

    section({ id: 'start', class: 'start', 'aria-labelledby': 'start-h' },
      h2({ id: 'start-h' }, 'Install'),
      p({ class: 'lede' }, 'In Claude Code. The first two lines add every skill; each of the others adds one rule. Take only what you want.'),
      div({ class: 'terminal' },
        pre(code(INSTALL.join('\n'))),
        Copy(INSTALL.join('\n'), 'Copy all')
      ),
      p({ class: 'aside' }, 'Every skill is a plain SKILL.md folder, so it also works in any agent that reads that format. Every rule is a RULE.md you can paste into CLAUDE.md or AGENTS.md.')
    )
  ),

  footer(
    p('MIT licensed. Built with ', a({ href: 'https://github.com/SRFNStack/fntags' }, 'fntags'), '. ', a({ href: REPO }, 'snowbldr/aigloo'), '.')
  )
)

document.body.append(Page())

// The page is drawn after load, so a link to #start has nothing to land on
// until now.
if (location.hash) document.getElementById(location.hash.slice(1))?.scrollIntoView()

startSnow(document.getElementById('snow'))
