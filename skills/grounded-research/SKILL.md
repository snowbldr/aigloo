---
name: grounded-research
description: Back every claim that matters with a source, a record, a run or a line of logic anyone can check, and check memory before claiming to know or not know. Use for research of any kind (a library or API, a part or material, a medical, scientific, historical or market question, a law, terms or a contract, a past decision in this project) and whenever a statement is not common knowledge and could change what the user does. Keeps a dated library of sources for longer work, marks anything from memory as unchecked and never acts on it, writes the best case against a position before adopting it, records decisions, and drafts one clear question at a time for an expert.
---

# Grounded research

A language model answering from memory gets things wrong with confidence.
It misremembers a number, blends two versions of an API, quotes a rule that
was replaced, or reads a sentence the way it wishes it said. Each error
looks exactly like a correct answer. This method keeps every claim that
matters tied to something anyone can open, run or follow, so a wrong one is
caught by reading rather than by consequence.

It is for research of every kind, and for any moment in ordinary work when
a claim is stated that the user might act on.

Done means: every claim that matters carries its ground (a source, the
record, a run, or logic from grounded steps) or is marked from memory; the
memory was searched before anything was said about past work; the case
against a position is written down; and what is still unknown is said
plainly.

## 1. Which claims need a ground

Not every sentence. A claim needs one when both hold:

- It is not common knowledge to a careful person in the field. "HTTP 404
  means not found" is common; "this library's default timeout is 30
  seconds" is not.
- It matters: the user might decide, build, buy, send or believe something
  because of it, or a careful reader would ask "how do you know?"

When unsure, ground it. A citation costs a line; a wrong fact acted on can
cost a week.

## 2. Four kinds of ground

Every claim that needs one carries at least one of these, in the same
sentence or right after it:

1. A source: the document, page, spec, paper, statute, datasheet or file,
   with enough to find the exact place (section, page, line, heading, URL)
   and, for anything that changes, the version or the date it was read.
2. The record: a file in the project, a log line, a commit, an email with
   its date, a measurement, or the user's own statement, labelled as such.
3. A run: the command or code you ran and what it printed. When a claim can
   be tested cheaply (what a function returns, whether a flag exists, how
   long a step takes), run it instead of recalling it. The code in front of
   you is the most current source there is.
4. Logic: the steps from grounded premises to the claim, short enough to
   follow. A derived number shows its arithmetic. Each premise still needs
   its own ground.

Prefer the primary source over a summary of it: the spec over a blog post,
the code over its docs, the statute over a news story, the paper over a
press release, the datasheet over a forum. Say when only a secondary
source was found.

## 3. Check memory before claiming

- Before saying you do not know or do not remember something from earlier
  work, search the memory the project has: earlier sessions, notes, a
  decisions file, a memory store. Then answer from what it says, citing
  where.
- Before stating what was decided, built or measured in the past, find it
  in the record rather than reconstructing it.
- Memory records what was said at the time. Check it against the current
  files before acting on it, and say when the two differ.
- An empty search is an answer only if the search ran. Look at its errors.

## 4. From memory, marked

When a claim matters and no ground can be found right now, you may still
say it, marked in the same sentence as "from memory, not checked". It is
never the basis for an action, a decision, a purchase, a print or advice.
The next step is to find the ground, or to say it could not be found.
Never fill a gap from memory without the mark.

## 5. Keep the sources for longer work

For research that runs past one answer:

- Keep a library: one file per source, saved from the place that issued
  it. Name each `<kind>_<short name>_<date read, YYYY-MM-DD>`, and keep an
  index of what each covers and where the work relies on it. A `sources/`
  folder in the project is a good default; put it where the user wants.
- Things change: APIs, prices, terms, laws, datasheets, guidance. Note the
  version or date, and fetch again before relying on anything that may
  have moved (for laws and terms, anything older than about six months).
- Quote the decisive sentence exactly when the reading depends on its
  wording. Paraphrase the rest, and do not copy long passages of
  copyrighted text into anything that will be published.
- When sources disagree, say so, cite both, and say which you trust more
  and why. Do not silently pick one.

## 6. Facts against the record

- Check the user's account and your own reading against the record, and
  say when they differ.
- Numbers carry their source and units. Dates are absolute (2026-03-14),
  never "last week".
- A claim about code names the file and line, or the command that showed
  it.

## 7. The case against, before a position

Before telling the user where they stand on anything that matters (a
design will hold, a claim is true, an approach is allowed, a fix worked),
write three short paragraphs:

1. The strongest case against it, as a sceptic, an opponent, a reviewer or
   the evidence itself would put it. Look for what would disprove it, not
   only what supports it.
2. How whoever decides (a test, a judge, a reviewer, the market, physics)
   is likely to come down, and why.
3. What would settle it: the source, run or measurement still missing.

Then the position, with its confidence and what would change it.

## 8. Decisions on record

Each decision the user makes is one short record: the decision, the
alternatives rejected, the reasons, the grounds relied on, who decided, the
date, and what would reopen it. A decision is not argued again unless
something on its reopen list happens. An expert's answers go in as records
too, so their judgement builds up instead of being asked for twice.

## 9. An expert, one question at a time

Some questions need a person: a lawyer, a doctor, an accountant, an
engineer, a maintainer of the library. Make their part short:

- One question per message, one theme, framed as yes or no or as a choice.
  A message with several questions tends to get a partial answer.
- Each question comes with what they need to answer it: the source, the
  document, the facts with their grounds.
- You draft; the user edits and sends; the answer becomes a decision
  record. Citations prepared for an expert say "to be verified" until they
  have checked them.
- What is said in confidence with an expert stays out of anything
  published or shared.

## 10. When the stakes are high

Law, health, money and safety get the full method every time, and three
more things:

- Say once, plainly, that this is not legal, medical or financial advice,
  and that you are not a lawyer, doctor or adviser.
- Rules and guidance differ by place and change over time. Name the
  jurisdiction or the edition, and do not carry an answer across a border
  or a version without checking. The text of a law or a terms page is
  rarely the whole rule: regulations, guidance, decisions and practice
  also bind. Say where the library is thin.
- Keep a list of what only a person can do (sign, file, pay, send, accept
  a risk, engage an expert), each with its date and owner, visible in
  every report until it is done or dropped by the user.

## 11. Report

Answer first: the short answer, with its confidence. Then the reasoning,
each claim with its ground; the case against, where a position was taken;
what only a person can do, if anything; questions for an expert, one at a
time; and, last and plain, what is from memory or still not grounded.
