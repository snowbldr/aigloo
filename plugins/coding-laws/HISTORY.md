# Where the coding laws come from

The laws are new in their wording, not in their ideas. Each one condenses
work by engineers and researchers who earned it the hard way, and most
were shaped by two open source projects about writing code with agents.
This page names those sources, so you can judge how much weight each law
carries.

None of the people or projects named here reviewed or endorsed these
laws. They are named because their work is where the ideas come from.

## The projects

- ponytail, by Dietrich Gebert (github.com/DietrichGebert/ponytail, MIT):
  an always-on "lazy senior developer" rule for coding agents, with skills
  for review, audit and technical debt. Law 6 is its rule that a shortcut
  carries a comment naming its limit and when to upgrade, nearly word for
  word.
- pstack, in Cursor's plugin collection (github.com/cursor/plugins, MIT):
  dozens of short engineering principles and playbooks for agents.
- The issue trackers of the open source agent frameworks: Microsoft's
  Agent Framework and Magentic, LangChain's LangGraph, CrewAI, the OpenAI
  Agents SDK, Letta, OpenHands, CAMEL and MetaGPT. Their users report the
  same failures again and again: a retry after a crash that pays an
  invoice or sends an email twice, a queue that hands out work still
  running, a tool that reports success for a run that never happened,
  shared state overwritten by whoever wrote last. Laws 1 and 5 are the
  answer to those threads.

Laws 1 to 5 and 7 were adapted from ideas in ponytail and pstack, with
what those threads show.

## Law by law

1. Run twice, die midway. Pat Helland, "Idempotence Is Not a Medical
   Condition" (ACM Queue, 2012); George Candea and Armando Fox,
   "Crash-Only Software" (HotOS, 2003); Kyle Kingsbury's Jepsen analyses
   of databases under failure; Netflix's Chaos Monkey.
2. A test can fail. Mutation testing, proposed by Richard Lipton and set
   out by Richard DeMillo, Lipton and Frederick Sayward in "Hints on Test
   Data Selection" (IEEE Computer, 1978): plant small bugs and see whether
   the tests notice. Kent Beck's red, green, refactor: a test you have not
   seen fail proves nothing.
3. Reproduce before fixing. Kent Beck, Test-Driven Development: By Example
   (2002); Andreas Zeller, Why Programs Fail (2005), on tracing a failure
   back to where the state first went wrong.
4. A mistake seen twice becomes a guard. Shigeo Shingo's poka-yoke at
   Toyota: design the process so the mistake cannot be made, rather than
   asking people to be careful. Yaron Minsky's "make illegal states
   unrepresentable", which puts the guard in the type.
5. One writer, one way. Martin Thompson's single writer principle; Tim
   Peters' Zen of Python, "there should be one, and preferably only one,
   obvious way to do it".
6. A shortcut names its limit. Ward Cunningham's technical debt metaphor
   (OOPSLA, 1992): debt is fine if you know you owe it. And ponytail.
7. A number is checked before it is trusted. Brendan Gregg's active
   benchmarking; Gernot Heiser's "Systems Benchmarking Crimes"; Charles
   Goodhart on measures that become targets; Richard Feynman, "Cargo Cult
   Science" (1974): the first principle is that you must not fool
   yourself.
8. No cap before an issue. Ron Jeffries' "you aren't gonna need it",
   applied to limits instead of features: a limit set before anything went
   wrong is an untested assumption that fails silently. The one exception,
   guards against a runaway, comes from Alan Turing: you cannot know in
   general that a process will stop, so bound it.
9. Reliability first. The case made in Google's Site Reliability
   Engineering (Beyer, Jones, Petoff and Murphy, 2016) that reliability is
   the most basic feature of any product, and the Toyota habit of stopping
   the line rather than trading quality for speed.
