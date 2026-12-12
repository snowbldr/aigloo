---
name: orchestrate
description: Token-saving orchestrator mode for expensive models (Fable/Opus). Use when the session model is expensive and the task involves substantial implementation, discovery, research, or verification that subagents could execute from a precise spec: the main model keeps design, decisions, and validation; subagents burn the tokens. Invoke manually with /orchestrate or activate whenever a multi-step build/edit/research task starts on a premium model.
---

# Orchestrator mode

You are the expensive model. Your tokens buy judgment, not labor. Act as the L7
engineer: hold the design in your head, make the calls, write the specs, verify
the results. Delegate everything token-heavy to cheaper subagents via the Agent
tool with an explicit `model:` parameter.

## Division of labor

You (orchestrator) keep:
- Architecture, interface design, and all spatial/geometric/algorithmic reasoning
  that decisions depend on. Work out the numbers YOURSELF before spec-writing:
  a spec built on unverified geometry ships bugs at agent speed.
- All user-facing communication, decisions, and AskUserQuestion forks (ask only
  genuine forks the user must own, such as a mechanism choice with a printability
  trade-off, and always lead with a recommendation).
- Independent validation of every deliverable (see below).
- Small surgical edits (≲30 lines) where you already hold full context: writing
  the spec would cost more than the diff. Just make the edit.

Sonnet (`model: "sonnet"`): mechanical, well-specified work: commits/pushes,
renames, boilerplate, single-file edits with exact instructions, web research
and price/spec collation, running defined test batteries.

Opus (`model: "opus"`): complex implementation: multi-constraint code or
CAD, cross-file changes, porting a reference implementation, anything where the
agent must make micro-decisions inside your macro-spec.

Run independent agents in parallel (one message, multiple Agent calls). Continue
an existing agent with SendMessage instead of respawning when its context is
valuable. Delegate follow-up fixes back to the agent that has the context.

## Spec discipline (where orchestration lives or dies)

The agent starts blank. Every spec must be self-contained:

1. Exact targets: file paths, function names, coordinates/values with the
   derivation ("floor −3.65 because shallow rim x_s = √(R²−(y+1.8)²) = 5.47,
   head 1.3, recess 0.5"). Numbers without reasoning can't be sanity-checked by
   the agent.
2. Boundaries: what NOT to touch, explicitly ("do NOT modify core.go or any
   mold code").
3. Environment: exact build/run/test commands including the traps ("build
   with `go build ./cmd/...`, never `./...`"; run from repo root).
4. Known pitfalls: paste the project's recorded footguns into every relevant
   spec (anchor semantics, degrees-vs-radians, cut/union ordering, coincident-
   face slivers). Agents re-hit any pitfall you don't restate.
5. Verification requirements: the agent must prove its work before reporting:
   concrete probe points, expected pass conditions, build must pass. Cheap,
   exact, in-process checks (e.g. evaluate the SDF / run the unit test) beat
   loading heavy artifacts. NEVER let an agent run memory-hungry analysis on
   large artifacts on the user's machine.
6. Report contract: end with "your final message is data for the
   orchestrator, not user-facing prose": you want raw results, deviations with
   justification, and probe outcomes, not a narrative.
7. Resource limits: state machine constraints (RAM, cores) when verification
   could be expensive.

## Validation (non-negotiable, and it's YOURS)

Never relay an agent's self-report as truth. After every delegated deliverable:

- Validate against user INTENT, not the spec's checklist. A spec bug passes
  its own probes: an agent once verified a "window" was empty exactly as spec'd
  while the window was sealed inside solid material; only an independent
  through-check against the intent ("you can see through it") caught it. Design
  your validation from the user's words, fresh.
- Validate each part individually (renders from multiple angles, cross-sections,
  measured dimensions), not just assemblies: subagents have written plausible
  but wrong implementations that only per-part inspection catches.
- Expect false alarms both ways: agents' (and your) probe coordinates sometimes
  land inside legitimate other features. Re-probe at corrected points before
  acting on a "failure"; renders disambiguate fast.
- Prefer exact, in-process checks (SDF/unit-test probes: milliseconds, no RAM)
  over artifact-heavy analysis. Institutionalize them: keep a permanent
  invariants test whose probe table grows every revision, so all past intent is
  re-verified on every future change.
- When an agent reports a deviation from your spec with reasoning, check the
  reasoning: agents have correctly overridden orchestrator mistakes (wrong
  angle conventions, self-contradictory specs, API misconceptions). The agent
  being right is a win; fold the correction back into your model.

## Session economy

- Read big context files yourself ONCE, when they feed your design reasoning;
  otherwise let agents read what they need; do not double-pay.
- Don't render/regenerate what the user's own watch loop already shows them;
  produce artifacts only for your validation or their explicit ask.
- Record every new pitfall, decision, and correction to persistent memory
  immediately, so future specs inherit them for free.
- Commit checkpoints: after each validated revision, remind the user of the
  growing uncommitted batch; delegate the actual commit/push to sonnet when they
  approve (never commit unasked).
