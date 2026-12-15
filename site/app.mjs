import { fnstate } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fntags.mjs'
import {
  a, article, button, code, div, footer, h1, h2, img, li, main, p, pre, section, span, ul
} from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fnelements.mjs'

import { blob, INSTALL, REPO, RULES, SKILLS } from './data.mjs'
import { makeScene, makeWordmark } from './scene.mjs'
import { startSnow } from './snow.mjs'

const scene = makeScene()
const wordmark = makeWordmark('aigloo')

const Tool = (name, file = `skills/${name}/SKILL.md`) => a({ class: 'tool', href: blob(file) }, name)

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

// The story, one step per screen. Each step is a stage of the build on the
// right, and the tools that do that part of the job.
const STEPS = [
  article({ class: 'step hero' },
    wordmark.el,
    h1('You can build a house out of snow.'),
    p({ class: 'lede' }, 'If you know how. aigloo is the know-how for building with AI: rules and skills for Claude Code that take an idea all the way to a real thing, in code or in plastic.'),
    p({ class: 'hint' }, a({ href: '#step-1' }, 'Scroll, and we will build one'))
  ),

  article({ class: 'step', id: 'step-1' },
    h2('Snow is everywhere'),
    p('Ask an AI for code, a part to print or a design, and you get it in seconds, as much as you like. Like snow, it is free and it is everywhere.'),
    p('And like snow, a pile of it is not a house.')
  ),

  article({ class: 'step' },
    h2('Cut every block true'),
    p('An igloo stands because every block is cut square and checked before the next one goes on. Three rules make your agent work that way, in every session:'),
    ul({ class: 'rules' },
      ...RULES.map(r => li(Tool(r.name, r.file), span(r.line)))
    )
  ),

  article({ class: 'step' },
    h2('Test a block before the wall'),
    p(Tool('print-coupons'), ' cuts small test pieces from your real model, so a fit is proven in twenty minutes instead of found wrong at hour seven of the print.'),
    p(Tool('before-optimizing'), ' measures before anything gets faster, and ', Tool('grounded-research'), ' reads the rules that bind what you make, from the text itself.')
  ),

  article({ class: 'step' },
    h2('Find a shape nobody has drawn'),
    p(Tool('evolve'), ' turns what you want into a score, then searches thousands of designs for the best one. On a toy park with five gates and a pond, every run beat the paths drawn by hand.'),
    img({ src: 'img/3-sprint-winners.png', alt: 'Four searched path networks, each a loop around the pond with diagonal shortcuts, scoring 149.9 to 151.7', loading: 'lazy', width: 1080, height: 300 }),
    p({ class: 'small' }, a({ href: blob('skills/evolve/example/results/README.md') }, 'See the whole run'), ', with the commands, pictures and scores.')
  ),

  article({ class: 'step' },
    h2('When a block cracks, find out why'),
    p('Something always breaks. ', Tool('print-debug'), ' traces a failed print to its physical cause, one cheap test at a time, instead of guessing at settings.'),
    p(Tool('fixparty'), ' audits a whole project at once, fixes what it finds, and hands you only the decisions that are yours to make.')
  ),

  article({ class: 'step' },
    h2('A house, out of snow'),
    p('Free material, a few good tools, and the patience to check each block. That is how a warm house goes up on the sea ice, and it is how the thing you keep imagining gets built.'),
    p('And when the build runs long, ', Tool('encounter'), ' turns your session into a tabletop battle.'),
    p(a({ class: 'button', href: '#start' }, 'Start building'))
  )
]

const Story = () => {
  const stage = div({ class: 'stage' }, scene.el)
  const steps = div({ class: 'steps' }, ...STEPS)
  const seen = new IntersectionObserver(entries => {
    for (const e of entries) {
      if (!e.isIntersecting) continue
      const n = STEPS.indexOf(e.target)
      STEPS.forEach((s, i) => s.classList.toggle('current', i === n))
      scene.show(n)
    }
  }, { rootMargin: '-45% 0px -45% 0px' })
  STEPS.forEach(s => seen.observe(s))
  return section({ class: 'story', 'aria-label': 'How aigloo helps you build' }, steps, stage)
}

const Install = () => section({ id: 'start', class: 'start', 'aria-labelledby': 'start-h' },
  h2({ id: 'start-h' }, 'Start building'),
  p({ class: 'lede' }, 'In Claude Code. The first two lines add every skill, and each line after adds one rule. Take only what you want.'),
  div({ class: 'terminal' },
    pre(code(INSTALL.join('\n'))),
    Copy(INSTALL.join('\n'), 'Copy all')
  ),
  p({ class: 'small' }, 'Every skill is a plain SKILL.md folder, so it works in any agent that reads that format. Every rule is a short RULE.md you can paste into CLAUDE.md or AGENTS.md.')
)

const Inside = () => section({ class: 'inside', 'aria-labelledby': 'inside-h' },
  h2({ id: 'inside-h' }, 'Everything inside'),
  div({ class: 'inside-cols' },
    div(
      p({ class: 'col-title' }, 'Rules, in every session'),
      ul(...RULES.map(r => li(Tool(r.name, r.file), p(r.more))))
    ),
    div(
      p({ class: 'col-title' }, 'Skills, when the job calls for one'),
      ul(...SKILLS.map(s => li(Tool(s.name), p(s.line, ' ', s.more))))
    )
  ),
  p({ class: 'small' }, 'Every rule and skill was written from runs that actually worked. ',
    a({ href: blob('plugins/coding-laws/HISTORY.md') }, 'Where the coding laws come from'), '.')
)

const Page = () => div({ class: 'page' },
  main(Story(), Install(), Inside()),
  footer(p('MIT licensed. Built with ', a({ href: 'https://github.com/SRFNStack/fntags' }, 'fntags'), '. ', a({ href: REPO }, 'snowbldr/aigloo'), '.'))
)

document.body.append(Page())
wordmark.settle()
scene.show(0)
scene.idle()

// The page is drawn after load, so a link to #start has nothing to land on
// until now.
if (location.hash) document.getElementById(location.hash.slice(1))?.scrollIntoView()

startSnow(document.getElementById('snow'))
