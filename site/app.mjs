import { fnstate } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fntags.mjs'
import {
  a, article, button, code, div, footer, h1, h2, header, img, li, main, p, pre, section, span, ul
} from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fnelements.mjs'

import { blob, INSTALL, REPO, RULES, SKILLS } from './data.mjs'
import { SCENES } from './critters.mjs'
import { makeWordmark } from './wordmark.mjs'
import { startSnow } from './snow.mjs'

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

// The story: a scene beside each section, playing when it scrolls into
// view. The skill sections come straight from SKILLS in data.mjs.
const Section = (word, sceneName, ...body) => {
  const scene = (SCENES[sceneName] || SCENES.snowflake)()
  const ghost = span({ class: 'ghost', 'aria-hidden': 'true' }, word)
  const text = div({ class: 'step-text' }, ...body)
  const stage = div({ class: 'step-scene' }, scene.el)
  const el = article({ class: 'step' }, ghost, text, stage)
  el.play = scene.play
  el.drift = () => drift(el, ghost, text, stage)
  return el
}

// Scroll-linked motion: the giant word slides across as the section passes,
// and the text and scene meet in the middle as it comes into view. Only
// where the browser has scroll timelines; elsewhere everything simply sits
// in place.
const drift = (el, ghost, text, stage) => {
  if (typeof ViewTimeline === 'undefined' || matchMedia('(prefers-reduced-motion: reduce)').matches) return
  const timeline = new ViewTimeline({ subject: el })
  const flip = el.classList.contains('flip') ? -1 : 1
  ghost.animate([{ transform: `translateX(${6 * flip}%)` }, { transform: `translateX(${-6 * flip}%)` }],
    { timeline, rangeStart: 'cover 0%', rangeEnd: 'cover 100%', fill: 'both' })
  const enter = (node, from) => node.animate([{ opacity: 0, transform: `translateX(${from}px)` }, { opacity: 1, transform: 'none' }],
    { timeline, rangeStart: 'entry 10%', rangeEnd: 'entry 85%', fill: 'both', easing: 'cubic-bezier(.2,.7,.2,1)' })
  enter(text, -24 * flip)
  enter(stage, 24 * flip)
}

const SkillSection = s => Section(s.name, s.scene,
  Tool(s.name),
  h2(s.title),
  ...s.pitch.map(t => p(t)),
  ...(s.proof
    ? [img({ src: s.proof.img, alt: s.proof.alt, loading: 'lazy', width: 1080, height: 300 }),
        p({ class: 'small' }, a({ href: blob(s.proof.file) }, s.proof.text), '.')]
    : [])
)

const STEPS = [
  Section('everywhere', 'snowman',
    h2('Snow is everywhere'),
    p('Ask an AI for code, a part to print or a design, and you get it in seconds, as much as you like. Like snow, it is free and it is everywhere.'),
    p('Making it into something that lasts takes know-how. That is what is here: three rules your agent follows in every session, and a skill for each hard part of making things.')
  ),
  Section('rules', 'waver',
    h2('Three rules, every session'),
    p('They load when a session starts and shape how your agent works, whatever the job:'),
    ul({ class: 'rules' }, ...RULES.map(r => li(Tool(r.name, r.file), span(r.line))))
  ),
  ...SKILLS.map(SkillSection)
]

const Hero = () => header({ class: 'hero' },
  wordmark.el,
  h1('Build something that won\'t melt.'),
  p({ class: 'lede' }, 'Everything you need is all around you. aigloo is the rules and skills for Claude Code that turn it into real things, in code, plastic, or anything you can imagine.'),
  p({ class: 'actions' },
    a({ class: 'button quiet', href: REPO }, 'Source on GitHub')
  )
)

const Story = () => {
  const seen = new IntersectionObserver(entries => {
    for (const e of entries) {
      if (!e.isIntersecting) continue
      seen.unobserve(e.target)
      e.target.play()
    }
  }, { threshold: 0.4 })
  STEPS.forEach((s, i) => { if (i % 2) s.classList.add('flip'); seen.observe(s); s.drift() })
  return section({ class: 'story', 'aria-label': 'What aigloo helps with' }, ...STEPS)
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
  Hero(),
  main(Story(), Install(), Inside()),
  a({ class: 'button quiet to-reference', href: '#start' }, 'Reference'),
  footer(p('MIT licensed. Built with ', a({ href: 'https://github.com/SRFNStack/fntags' }, 'fntags'), '. ', a({ href: REPO }, 'snowbldr/aigloo'), '.'))
)

document.body.append(Page())
wordmark.settle()

// The page is drawn after load, so a link to #start has nothing to land on
// until now.
if (location.hash) document.getElementById(location.hash.slice(1))?.scrollIntoView()

startSnow(document.getElementById('snow'))
