import { fnstate } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fntags.mjs'
import {
  a, article, button, code, details, div, footer, h1, h2, header, img, li, main, p, pre, section, span, summary, ul
} from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fnelements.mjs'

import { blob, INSTALL, REPO, RULES, SKILLS } from './data.mjs'
import { flakeField } from './flake.mjs'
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

// The story: one block of text per section, on alternating sides. The
// skill sections come straight from SKILLS in data.mjs.
const Section = (word, ...body) => {
  const ghost = span({ class: 'ghost', 'aria-hidden': 'true' }, word)
  const text = div({ class: 'step-text' }, ...body)
  const el = article({ class: 'step' }, ghost, text)
  el.drift = () => drift(el, ghost, text)
  return el
}

// Scroll-linked motion: the giant word slides across as the section passes,
// and the text eases in as it comes into view. Only where the browser has
// scroll timelines; elsewhere everything simply sits in place.
const drift = (el, ghost, text) => {
  if (typeof ViewTimeline === 'undefined' || matchMedia('(prefers-reduced-motion: reduce)').matches) return
  const timeline = new ViewTimeline({ subject: el })
  const flip = el.classList.contains('flip') ? -1 : 1
  ghost.animate([{ transform: `translateX(${6 * flip}%)` }, { transform: `translateX(${-6 * flip}%)` }],
    { timeline, rangeStart: 'cover 0%', rangeEnd: 'cover 100%', fill: 'both' })
  text.animate([{ opacity: 0, transform: `translateX(${-24 * flip}px)` }, { opacity: 1, transform: 'none' }],
    { timeline, rangeStart: 'entry 10%', rangeEnd: 'entry 85%', fill: 'both', easing: 'cubic-bezier(.2,.7,.2,1)' })
}

// A rule in the story: its name and one line, opening to a fuller
// explanation and a link to the rule itself.
const Rule = r => li(details({ class: 'rule' },
  summary(span({ class: 'tool' }, r.name), span({ class: 'rule-line' }, r.line)),
  div({ class: 'rule-more' },
    ...r.detail.map(t => p(t)),
    p({ class: 'small' }, a({ href: blob(r.file) }, `Read the ${r.name} rule on GitHub`), '.'))
))

const SkillSection = s => Section(s.name,
  Tool(s.name),
  h2(s.title),
  ...s.pitch.map(t => p(t)),
  ...(s.proof
    ? [img({ src: s.proof.img, alt: s.proof.alt, loading: 'lazy', width: 1080, height: 300 }),
        p({ class: 'small' }, a({ href: blob(s.proof.file) }, s.proof.text), '.')]
    : [])
)

const STEPS = [
  Section('everywhere',
    h2('Snow is everywhere'),
    p('Ask an AI for code, a part to print or a design, and you get it in seconds, as much as you like. Like snow, it is free and it is everywhere.'),
    p('Making it into something that lasts takes know-how. That is what is here: rules your agent follows in every session, and a skill for each hard part of making things.')
  ),
  Section('rules',
    h2('Rules for every session'),
    p('They load when a session starts and shape how your agent works, whatever the job:'),
    ul({ class: 'rules' }, ...RULES.map(Rule))
  ),
  ...SKILLS.map(SkillSection)
]

const Hero = () => header({ class: 'hero' },
  wordmark.el,
  h1('Build something that won\'t melt.'),
  p({ class: 'lede' }, 'Everything you need is all around you. aigloo is rules and skills for Claude to turn your ideas into code, plastic, or anything you can imagine.'),
  p({ class: 'actions' },
    a({ class: 'button quiet', href: REPO }, 'Source on GitHub')
  )
)

const Story = () => {
  STEPS.forEach((s, i) => { if (i % 2) s.classList.add('flip'); s.drift() })
  return section({ class: 'story', 'aria-label': 'What aigloo helps with' },
...STEPS)
}

const Install = () => section({ id: 'start', class: 'start', 'aria-labelledby': 'start-h' },
  h2({ id: 'start-h' }, 'Start building'),
  p({ class: 'lede' }, 'In Claude Code, one plugin adds every rule and every skill. Codex, Gemini CLI, Cursor, Copilot and OpenCode take the same skills and rules, set up in a minute.'),
  div({ class: 'terminal' },
    pre(code(INSTALL.join('\n'))),
    Copy(INSTALL.join('\n'), 'Copy all')
  ),
  p({ class: 'small' }, 'Any rule can be turned off: name it in ', code('AIGLOO_RULES_OFF'), ' in your settings. ', a({ href: blob('README.md') + '#turning-a-rule-off' }, 'How to turn a rule off'), '. ', a({ href: blob('README.md') + '#other-agents' }, 'Setup for other agents'), ': every skill is a plain SKILL.md folder in the open Agent Skills format, and one script writes the rules into AGENTS.md.')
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
    a({ href: blob('rules/coding-laws/HISTORY.md') }, 'Where the coding laws come from'), '.')
)

const Page = () => div({ class: 'page' },
  Hero(),
  main(Story(), Install(), Inside()),
  a({ class: 'button quiet to-reference', href: '#start' }, 'Reference'),
  footer(p('MIT licensed. Built with ', a({ href: 'https://github.com/SRFNStack/fntags' }, 'fntags'), '. ', a({ href: REPO }, 'snowbldr/aigloo'), '.'))
)

const page = Page()
document.body.append(page)
// Behind everything, a field of evolving snowflakes drifts at its own pace,
// sized to the page once it has been laid out.
page.prepend(flakeField(page.scrollHeight))
wordmark.settle()

// The page is drawn after load, so a link to #start has nothing to land on
// until now.
if (location.hash) document.getElementById(location.hash.slice(1))?.scrollIntoView()

startSnow(document.getElementById('snow'))
