import { fnstate } from 'https://cdn.jsdelivr.net/npm/@srfnstack/fntags@1.4.1/src/fntags.mjs'
import {
  a, article, button, code, div, footer, h1, h2, header, img, li, main, p, pre, section, span, ul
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

// A chapter card: a centred heading that opens the rules or the skills.
const Chapter = (word, title, ...body) => {
  const el = Section(word, h2(title), ...body.map(t => p(t)))
  el.classList.add('chapter')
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

// A rule's own section, a little shorter than a skill's: its name, its
// one line, and what it makes the agent do.
const RuleSection = r => {
  const el = Section(r.name, Tool(r.name, r.file), h2(r.line), ...r.detail.map(t => p(t)))
  el.classList.add('rule-step')
  return el
}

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
  Section('snow',
    h2('AI is like snow'),
    p('Building things that last from snow takes skill, that is what aigloo gives you. The rules and skills guide your agents to help ensure that the projects you build will last.')
  ),
  Chapter('rules', 'Agents need rules',
    'These always on rules ensure your agents make good choices and get the job done right.'),
  ...RULES.map(RuleSection),
  Chapter('skills', 'Skilled agents get better results'),
  ...SKILLS.map(SkillSection)
]

const Hero = () => header({ class: 'hero' },
  wordmark.el,
  h1('Build things that won\'t melt.'),
  p({ class: 'lede' }, 'aigloo helps turn your ideas into reality.'),
  p({ class: 'actions' },
    a({ class: 'button quiet', href: REPO }, 'Source on GitHub')
  )
)

const Story = () => {
  // Text alternates sides from section to section; chapter cards sit in
  // the middle and start each run again on the left.
  let side = 0
  STEPS.forEach(s => {
    if (s.classList.contains('chapter')) side = 0
    else if (side++ % 2) s.classList.add('flip')
    s.drift()
  })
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
