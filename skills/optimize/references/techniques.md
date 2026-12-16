# Techniques

The levers that paid off, roughly in the order to try them, with what
each gained in real work, then what did not help. Every one of them still
goes through the proof in SKILL.md step 5: a lever that worked elsewhere
is a hypothesis here.

## Any system

- Delete work. Ask whether each step must run at all, this often, for
  this caller. Remove code that did not measurably help: in one library,
  deleting a speed path that measured within noise saved 3.4 KB.
- Hunt algorithmic waste first. Every data update re-ran every row's
  bindings and searched the list once per row, making updates quadratic.
  Re-rendering only when the item's reference changed took update times
  from 5.4 ms to 0.6 and from 13 to 5.2. It beat every win on the path
  the owner thought was slow.
- Fix the pathological case the profile shows. Every bodiless POST threw
  and caught a JSON parse error, a third of its CPU. Checking the first
  byte took POST from 74k to 236k requests a second.
- Decide once, at setup, not per call: route method, binding kinds,
  handler shape, template structure.
- Make work lazy so callers that do not use something do not pay for it:
  parse the query string, create the body promise, decorate the response
  object, register the abort watcher only when asked for.
- Skip work nobody can observe. If a handler's parameters show it never
  reads the headers, do not copy them (and fall back to full behaviour on
  any doubt).
- Fast paths for the common shape, with the general path kept: no
  middleware, no body, a single text child, a full replacement of a list.
- Move work to a faster layer: the engine's native response path (static
  responses served without running JS were faster than the raw engine's
  own JS callbacks), the database, a build step, a compiler.
- Batch and amortize: one microtask flush instead of one promise per
  update, one bulk clear instead of many removals.
- Tune to how the result is scored or used: pick the compression level by
  measuring every level on real bodies against the scoring rule; fit
  buffers and windows to the real sizes.

## Allocation and memory

- One prototype instead of per-object setup: one `setPrototypeOf` replaced
  27 property writes per request; methods on a shared prototype left each
  state object one own property.
- Shared sentinels and frozen empty arrays instead of fresh empty
  containers; containers created only on first use.
- Objects with a `dispose()` method instead of closures for cleanups and
  observers. No closures created per request on the hot path.
- Reuse expensive objects (one compressor per window size, reset between
  uses), with a self-test and a fallback.
- An API that needs no per-item state where the caller does not need it:
  rows as pure functions of item and selection took memory from 720 to
  233 bytes a row (the floor was 182).
- Correctness can improve too: a shared fast-path request object let an
  async handler read another request's headers after an await; allocating
  per request fixed the bug and was still faster.

## Browser and DOM

- Clone a template and write into nodes that already exist (empty text
  nodes filled in place) instead of creating and replacing them.
- Find nodes with one firstChild and nextSibling walk, not indexed
  childNodes lookups per binding.
- On the hot path, skip writes for empty attributes, use `setAttribute`
  without a namespace, `textContent` for a lone text child.
  `textContent` on a text node beat `.data` and `.nodeValue` in one
  measurement and tied in another: measure on your engine.
- List reconciliation: skip the common prefix and suffix, special-case
  a two-item swap, use a longest increasing subsequence for the rest, and
  clear in bulk when no key survives.
- Read the fastest competitors, including the compiled output of compiled
  frameworks: it shows which tricks work at runtime.

## Servers

- Call the handler straight from the engine's callback when there is no
  middleware; run synchronous middleware on the same stack, with no
  promises between.
- Skip the body machinery when the request has no length and no transfer
  encoding.
- Build gains as framework features (compression middleware, TLS,
  precompressed static files), not tricks in a benchmark entry.

## Databases and I/O (general practice, not from these rounds)

- N+1 queries, missing indexes and full scans dominate most slow
  endpoints: look at the query plan on real data sizes first.
- Fewer round trips beat faster ones: batch, pipeline, join, or move the
  loop into the query.
- Cache only with an owner for invalidation and a measured hit rate.
- For queues and pools, cut work in progress before adding workers.

## Tried and did not help

Measure these before assuming they help; in these rounds they did not:

- DocumentFragment for bulk inserts (+4 ms per 10k rows), detaching the
  parent first, reverse insertion, batched cloning of 8 to 32 rows.
- `Object.defineProperties` (ten times slower) and `Object.assign` in hot
  paths; rest arguments against reading `arguments`; captured native
  getters called with `.call`.
- Generated straight-line code with `new Function`: about 6% faster, not
  worth the content security policy risk.
- A rewrite of a query parser that was 18% of the profile: no end-to-end
  change, the path was already at its floor.
- Event delegation: about 1 ms per 10k rows, so it shipped only as an
  option.
- Forking the server engine, swapping in a native engine, or building a
  new I/O backend: estimated gains of 5 to 13% for permanent ownership of
  native builds on every platform. Rejected.
- Tuned runtime flags and response caching, where the benchmark forbids
  them.
