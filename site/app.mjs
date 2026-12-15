import { fnstate } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fntags.mjs'
import {
  a, button, code, div, footer, h1, h2, h3, header, img, li, main, p, pre, section, span, ul
} from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fnelements.mjs'

import { blob, INSTALL, REPO, RULES, SKILLS } from './data.mjs'
import { makeIgloo } from './igloo.mjs'
import { startSnow } from './snow.mjs'

// What the visitor has picked: a skill block or a rule slab.
const chosen = fnstate(null)

const igloo = makeIgloo({ skills: SKILLS, rules: RULES, chosen })

const isRule = item => RULES.includes(item)
const fileOf = item => isRule(item) ? item.file : `skills/${item.name}/SKILL.md`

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

// The names under the igloo, for anyone who would rather read than hunt for
// a block. They pick the same thing the blocks do.
const Names = (title, items) => div({ class: 'names' },
  p({ class: 'names-title' }, title),
  ul(...items.map(item => li(
    button({
      type: 'button',
      class: chosen.bindAttr(c => c === item ? 'name chosen' : 'name'),
      onclick: () => chosen(item)
    }, item.name)
  )))
)

const Reading = () => div({ class: 'reading', 'aria-live': 'polite' },
  chosen.bindAs(item => item
    ? div({ class: 'reading-body' },
      p({ class: 'kind' }, isRule(item) ? 'Rule, in every session' : 'Skill, when the job calls for it'),
      h3(item.name),
      p({ class: 'line' }, item.line),
      p(item.more),
      a({ href: blob(fileOf(item)) }, `Read ${item.name} on GitHub`)
    )
    : div({ class: 'reading-body empty' },
      p({ class: 'line' }, 'Pick a carved block or a slab of the base.'),
      p('The carved blocks are skills, which your agent loads when a job calls for one. The three slabs under the dome are rules, which it follows in every session.')
    )
  )
)

const Page = () => div({ class: 'page' },
  header({ class: 'top' },
    p({ class: 'wordmark' }, 'aigloo'),
    h1('Snow is everywhere, building something that lasts is the challenge.'),
    p({ class: 'say' }, 'Rules and skills for AI coding agents, for software and for things you can hold. Pronounced "igloo".')
  ),

  main(
    section({ class: 'stage', 'aria-label': 'The igloo' },
      igloo.el,
      div({ class: 'index' },
        Names('Skills', SKILLS),
        Names('Rules', RULES)
      ),
      Reading()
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
      p({ class: 'aside' }, 'Every skill is a plain SKILL.md folder, so it also works in any agent that reads that format. Every rule is a RULE.md you can paste into CLAUDE.md or AGENTS.md. ',
        a({ href: blob('plugins/coding-laws/HISTORY.md') }, 'Where the coding laws come from'), '.')
    )
  ),

  footer(
    p('MIT licensed. Built with ', a({ href: 'https://github.com/SRFNStack/fntags' }, 'fntags'), '. ', a({ href: REPO }, 'snowbldr/aigloo'), '.')
  )
)

document.body.append(Page())
igloo.start()

// The page is drawn after load, so a link to #start has nothing to land on
// until now.
if (location.hash) document.getElementById(location.hash.slice(1))?.scrollIntoView()

startSnow(document.getElementById('snow'))
