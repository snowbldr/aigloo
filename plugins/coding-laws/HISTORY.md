# Where the coding laws come from

The laws are new in their wording, not in their ideas. Each one condenses
work by engineers and researchers who earned it the hard way, and most
were shaped by two open source projects about writing code with agents.
This page names those sources, so you can judge how much weight each law
carries.

None of the people or projects named here reviewed or endorsed these
laws. They are named because their work is where the ideas come from.

## The projects

- [ponytail](https://github.com/DietrichGebert/ponytail), by Dietrich
  Gebert (MIT): an always-on "lazy senior developer" rule for coding
  agents, with skills for review, audit and technical debt. Law 6 is its
  rule that a shortcut carries a comment naming its limit and when to
  upgrade, nearly word for word.
- [pstack](https://github.com/cursor/plugins/tree/main/pstack), in
  Cursor's plugin collection (MIT): dozens of short engineering principles
  and playbooks for agents.
- The issue trackers of the open source agent frameworks:
  Microsoft's [Agent Framework](https://github.com/microsoft/agent-framework)
  and [Magentic-One](https://microsoft.github.io/autogen/stable/user-guide/agentchat-user-guide/magentic-one.html),
  LangChain's [LangGraph](https://github.com/langchain-ai/langgraph),
  [CrewAI](https://github.com/crewAIInc/crewAI),
  the [OpenAI Agents SDK](https://github.com/openai/openai-agents-python),
  [Letta](https://github.com/letta-ai/letta),
  [OpenHands](https://github.com/OpenHands/OpenHands),
  [CAMEL](https://github.com/camel-ai/camel) and
  [MetaGPT](https://github.com/FoundationAgents/MetaGPT). Their users
  report the same failures again and again: a retry after a crash that
  pays an invoice or sends an email twice, a queue that hands out work
  still running, a tool that reports success for a run that never
  happened, shared state overwritten by whoever wrote last. Laws 1 and 5
  are the answer to those threads.

Laws 1 to 5 and 7 were adapted from ideas in ponytail and pstack, with
what those threads show.

## Law by law

1. Run twice, die midway. Pat Helland,
   ["Idempotence Is Not a Medical Condition"](https://queue.acm.org/detail.cfm?id=2187821)
   (ACM Queue, 2012); George Candea and Armando Fox,
   ["Crash-Only Software"](https://www.usenix.org/conference/hotos-ix/crash-only-software)
   (HotOS, 2003); Kyle Kingsbury's [Jepsen analyses](https://jepsen.io/analyses)
   of databases under failure; Netflix's
   [Chaos Monkey](https://netflix.github.io/chaosmonkey/).
2. A test can fail. [Mutation testing](https://en.wikipedia.org/wiki/Mutation_testing),
   proposed by Richard Lipton and set out by Richard DeMillo, Lipton and
   Frederick Sayward in
   ["Hints on Test Data Selection"](https://doi.org/10.1109/C-M.1978.218136)
   (IEEE Computer, 1978): plant small bugs and see whether the tests
   notice. Kent Beck's red, green, refactor: a test you have not seen fail
   proves nothing.
3. Reproduce before fixing. Kent Beck,
   [Test-Driven Development: By Example](https://www.oreilly.com/library/view/test-driven-development/0321146530/)
   (2002); Andreas Zeller, [Why Programs Fail](https://www.whyprogramsfail.com/)
   (2005), on tracing a failure back to where the state first went wrong.
4. A mistake seen twice becomes a guard. Shigeo Shingo's
   [poka-yoke](https://en.wikipedia.org/wiki/Poka-yoke) at Toyota: design
   the process so the mistake cannot be made, rather than asking people to
   be careful. Yaron Minsky's
   ["make illegal states unrepresentable"](https://blog.janestreet.com/effective-ml-revisited/),
   which puts the guard in the type.
5. One writer, one way. Martin Thompson's
   [single writer principle](https://mechanical-sympathy.blogspot.com/2011/09/single-writer-principle.html);
   Tim Peters' [Zen of Python](https://peps.python.org/pep-0020/), "there
   should be one, and preferably only one, obvious way to do it".
6. A shortcut names its limit. Ward Cunningham's
   [technical debt metaphor](http://c2.com/doc/oopsla92.html) (OOPSLA,
   1992): debt is fine if you know you owe it. And ponytail.
7. A number is checked before it is trusted. Brendan Gregg's
   [active benchmarking](https://www.brendangregg.com/activebenchmarking.html);
   Gernot Heiser's
   ["Systems Benchmarking Crimes"](https://gernot-heiser.org/benchmarking-crimes.html);
   Charles Goodhart on
   [measures that become targets](https://en.wikipedia.org/wiki/Goodhart%27s_law);
   Richard Feynman,
   ["Cargo Cult Science"](https://calteches.library.caltech.edu/51/2/CargoCult.htm)
   (1974): the first principle is that you must not fool yourself.
8. No cap before an issue. Ron Jeffries'
   ["you aren't gonna need it"](https://martinfowler.com/bliki/Yagni.html),
   applied to limits instead of features: a limit set before anything went
   wrong is an untested assumption that fails silently. The one exception,
   guards against a runaway, comes from Alan Turing's
   [halting problem](https://en.wikipedia.org/wiki/Halting_problem): you
   cannot know in general that a process will stop, so bound it.
9. Reliability first. The case made in Google's
   [Site Reliability Engineering](https://sre.google/sre-book/table-of-contents/)
   (Beyer, Jones, Petoff and Murphy, 2016) that reliability is the most
   basic feature of any product, and Toyota's
   [jidoka](https://en.wikipedia.org/wiki/Autonomation): stop the line
   rather than trade quality for speed.
