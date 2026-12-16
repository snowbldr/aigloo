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
  // No word, no giant word behind the section.
  const ghost = word ? span({ class: 'ghost', 'aria-hidden': 'true' }, word) : null
  const text = div({ class: 'step-text' }, ...body)
  const el = article({ class: 'step' }, ...(ghost ? [ghost] : []), text)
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
  ghost?.animate([{ transform: `translateX(${6 * flip}%)` }, { transform: `translateX(${-6 * flip}%)` }],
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
    ? [img({ src: s.proof.img, alt: s.proof.alt, loading: 'lazy', width: s.proof.width, height: s.proof.height }),
        p({ class: 'small' }, a({ href: blob(s.proof.file) }, s.proof.text), '.')]
    : [])
)

const STEPS = [
  Chapter(null, 'AI is like snow',
    'Building things that last from snow takes skill: that is what aigloo gives you. The rules and skills guide your agents to help ensure that the projects you build will last.'),
  Chapter('rules', 'Agents need rules',
    'These always-on rules ensure your agents make good choices and get the job done right.'),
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

// Text with `code` in backticks, as in the install notes.
const withCode = t => t.split('`').map((part, i) => i % 2 ? code(part) : part)

// One tab per agent: the commands for it, a copy button, and what they do.
// Arrow keys, Home and End move between tabs, as in the ARIA tabs pattern.
const InstallTabs = () => {
  const chosen = fnstate(0)
  const tabs = INSTALL.map((t, i) => button({
    class: 'tab',
    type: 'button',
    role: 'tab',
    id: `tab-${i}`,
    'aria-controls': `panel-${i}`,
    'aria-selected': chosen.bindAttr(c => String(c === i)),
    tabindex: chosen.bindAttr(c => c === i ? '0' : '-1'),
    onclick: () => chosen(i)
  }, t.agent))
  const move = e => {
    const n = tabs.length
    const to = { ArrowRight: chosen() + 1, ArrowLeft: chosen() - 1 + n, Home: 0, End: n - 1 }[e.key]
    if (to === undefined) return
    e.preventDefault()
    chosen(to % n)
    tabs[chosen()].focus()
  }
  const panels = INSTALL.map((t, i) => div({
    // A class, not the hidden attribute: fntags leaves out empty attributes.
    class: chosen.bindAttr(c => c === i ? 'tab-panel' : 'tab-panel is-hidden'),
    role: 'tabpanel',
    id: `panel-${i}`,
    'aria-labelledby': `tab-${i}`,
    tabindex: '0'
  },
  div({ class: 'terminal' },
    pre(code(t.lines.join('\n'))),
    Copy(t.lines.join('\n'), 'Copy all')
  ),
  p({ class: 'small' }, ...withCode(t.note))
  ))
  return div({ class: 'install-tabs' },
    div({ class: 'tabs', role: 'tablist', 'aria-label': 'Your agent', onkeydown: move }, ...tabs),
    ...panels)
}

const Install = () => section({ id: 'start', class: 'start', 'aria-labelledby': 'start-h' },
  h2({ id: 'start-h' }, 'Start building'),
  p({ class: 'lede' }, 'Pick your agent. Every skill is a plain SKILL.md folder in the open Agent Skills format, and the rules are plain text, so they work the same everywhere.'),
  InstallTabs(),
  p({ class: 'small' }, a({ href: blob('README.md') + '#turning-a-rule-off' }, 'How to turn a rule off'), '. ', a({ href: blob('README.md') + '#other-agents' }, 'More on other agents'), '.')
)

const Inside = () => section({ id: 'inside', class: 'inside', 'aria-labelledby': 'inside-h' },
  h2({ id: 'inside-h', tabindex: '-1' }, 'Everything inside'),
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
  a({ class: 'button quiet to-reference', href: '#inside' }, 'Reference'),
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
