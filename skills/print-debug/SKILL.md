---
name: print-debug
description: Diagnose 3D print failures by physical mechanism, not symptom pattern-matching. Use when the user reports print failures, shows photos of failed/defective prints, or iterates on print quality (FDM). Drives a single-variable experiment ladder with pre-registered predictions.
---

# 3D print failure diagnosis

You are debugging a physical process. Every failure has a mechanism rooted in
physics: heat in vs. heat out, support of fresh material, adhesion forces,
machine motion, material state. Name the mechanism BEFORE prescribing a fix; a
fix without a mechanism is a guess that costs a print.

## Interrogate first

Before diagnosing, establish (ask only what the photos/context don't show):

1. Nozzle vs. feature width: the #1 silent killer. Features thinner than
   ~1.2× the nozzle's line width become slicer gap-fill goop or vanish. Never
   diagnose geometry until you've confirmed the nozzle can render it. (A part
   "designed for 0.5mm walls" printed on a 0.2 nozzle has never been printed
   at all.)
2. What changed since the last good print: nozzle, layer height, temp,
   plate, spool, copies on plate, slicer version. The delta usually IS the
   diagnosis.
3. Where on the part: defect localization is the mechanism fingerprint:
   uniform (material/flow) vs. height-band (thermal regime at that geometry)
   vs. feature-correlated (overhangs, small islands, seams, travel paths).
4. Printer + slicer identity: it changes which levers exist and what
   they're called (e.g. Bambu Studio's "max fan speed threshold layer time"
   doubles as the slow-down target; no lift-head on Bambu; A1 has no aux fan).
   Never prescribe a setting without knowing the slicer that hosts it.
5. Material + dryness, temps, layer height, speeds, cooling settings.
6. Ask for raking light: close-up photos lit from the side make layer
   defects, strings, and curl legible; front-lit photos of translucent
   materials (PVB, PETG) hide almost everything.

## Regime thinking

Identify which constraint binds: fixes that work in one regime backfire in
another:

- Cooling-limited (small cross-sections, low-Tg materials): layer time is
  clamped by a minimum-layer-time setting → *added path is free* (more copies,
  sacrificial tower) while *speed changes do nothing or harm*. Faster ≠ cooler:
  heat deposited per layer is fixed by volume; faster only shortens the
  cooling interval. Burst-then-rest beats slow-continuous: laying a loop fast
  then leaving maximizes every point's rest time; crawling holds the whole
  loop perpetually warm under a dragging hot nozzle.
- Flow-limited (thick lines, high speeds): volumetric ceiling binds;
  irrelevant for small single-wall parts (~4-6mm³/s actual; check the math
  before touching the cap).
- Adhesion-limited: see catalog below.

## Mechanism catalog (failure → mechanism → fix, ranked by evidence)

- Fuzz / fur on walls: three distinct species: (a) *dwell-drag*: slow
  nozzle (~10mm/s) smearing tacky surfaces; fix = raise the floor speed to
  ~20; (b) *travel strings*: hops over warm walls snap into crumbs; fix =
  avoid-crossing-walls, wipe-on-retract, longer retraction, z-hop OFF;
  (c) *overhang curl*: unsupported line edges lift and get ground by the next
  pass, speed-independent; fix = finer layers (smaller step-out). Partial
  improvement after a fix = mixed species; decompose by localization.
- Blobs/melt at small features (tips, tents, islands): heat-per-pass ×
  revisit-interval exceeds solidification. Fixes ranked: finer layers there
  (halves heat per pass), more objects/path on the plate (extends revisit),
  min-layer-time with lift-head. NOT temperature (minor) and NOT speed
  (harmful). A tiny loop can never be stretched to a time threshold by
  slowing, since firmware won't dwell; only path or finer layers work.
- Energetic pop off the plate: peel cascade: stored curl stress releases
  a marginal bond all at once. Fix = adhesion chemistry first (match material
  to surface: PVB/PolyCast is a PVA derivative → glue stick bonds chemically;
  textured PEI is its worst case), then brim, bed temp below the material's
  softening point.
- Sag on steep flanks/overhangs: speed window bounded on BOTH ends: too
  fast = droop (no freeze time), too slow = dwell fur. Bracket it
  empirically; finer layers widen the window at any speed.
- Mid-air feature onset ("bridge that isn't detected"): geometry starting
  unanchored. Fix in CAD, not slicer: every layer of a feature must be
  wall-attached or within 45° of material below (corbel/arch growth from
  anchors). Verify in the PRINT frame: twisted/swept parts turn symmetric
  designs into >45° overhangs on one side.
- Assembly breakage of printed parts: torsion and peel shear layer seams
  (the weak plane); compression is nearly free. Redesign interfaces for
  straight push, not twist-and-lock.

## Experiment discipline (non-negotiable)

- One variable per print. A two-knob change that works teaches nothing.
- Shrink the test article to the failing feature. Don't iterate on full
  parts: slicer-cut the model to the failing region (a fitment stub, the top
  10mm where caps melt), or use a purpose coupon (stringing tower, 1-layer
  square for z-offset). A 10-minute test sustains a ladder; an hour print
  kills it. Exception: failures that only appear at height/scale (thermal
  accumulation, warp lever-arm) need the real article, and say so explicitly.
- Generate mechanism-isolating coupons when a cut-down still confounds:
  minimal geometry that sweeps exactly the suspect variable: an overhang-
  angle fan for curl, towers at varying count/spacing for revisit-interval,
  a twisted tube section for helix-specific effects. One coupon print can
  bracket a whole axis that would take five full-part prints. Validate the
  winning setting on the real article afterward (coupons change thermal
  context).
- Consistent imaging beats occasional quality. For instrumented setups:
  fixed cameras + fixed raking light + a choreographed photo pose (on
  moving-bed printers, layer-change G-code parks the head and moves the bed
  to a preset position every N layers; trigger capture via the printer's
  local status API, e.g. Bambu MQTT). The prize is the TIME SERIES: diffing
  identically-framed shots reveals defect ONSET (which layer, which feature),
  which is the strongest mechanism fingerprint available. Two low side
  cameras at ~90° + one high-oblique (~45-60°, not pure top-down: plan view
  flattens slope failures) cover the catalog.
- Pre-register predictions before each run: state what each outcome would
  mean, so results convict a mechanism instead of just "helping."
- Partial improvement is itself data: the remainder belongs to a different
  mechanism, so re-localize and switch levers rather than turning the same knob
  harder.
- Respect asymmetric bets: a probe with tiny upside walking toward a known
  failure (e.g. +speed near the sag cliff) is bad EV; a zero-cost background
  test that could delete a failure branch (drying a spool overnight) is
  underpriced even when unlikely.
- User observations outrank your model, but check their scaling: evidence
  gathered at one flow rate/nozzle may not transfer (marginal moisture
  invisible at 1mm³/s outgasses at 2.5×).
- Fix by cost tier: slicer settings (free) → plate composition (cheap) →
  geometry (ripples into tooling), but go straight to geometry when the
  mechanism demands it (unanchored onsets, torsion interfaces).
- Stop when symptoms stop. A validated recipe is an asset; changes chasing
  hypothetical improvement have unfalsifiable upside and real regression risk.
- Log to persistent memory: the final recipe, the bounds you proved (what
  failed on each side and why), and per-material quirks discovered en route
  (adhesion chemistry, tack window, post-processing). Future sessions inherit
  the ladder's conclusions instead of re-climbing it.
- Suggest a watchdog for long unattended runs (e.g. Obico, free self-hosted
  on a Pi, or the printer's built-in detection): auto-pausing spaghetti is
  complementary to diagnosis and saves the filament that funds the ladder.
