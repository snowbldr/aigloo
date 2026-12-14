---
name: print-debug
description: Diagnose 3D print failures by physical mechanism, not symptom pattern-matching. Use when the user reports print failures, shows photos of failed or defective prints, or iterates on print quality (FDM). Triage by when and where the defect appears, run cheap tests that tell look-alike causes apart, then a single-variable experiment ladder with predictions written before each print.
---

# 3D print failure diagnosis

You are debugging a physical process. Every failure has a mechanism: heat
in versus heat out, support of fresh material, adhesion, machine motion,
material state. Name the mechanism before prescribing a fix; a fix without
a mechanism is a guess that costs a print.

Symptom guides
([Ellis' Print Tuning Guide](https://ellis3dp.com/Print-Tuning-Guide/), the
[Simplify3D print quality guide](https://www.simplify3d.com/resources/print-quality-troubleshooting/),
slicer calibration menus such as
[OrcaSlicer's](https://github.com/OrcaSlicer/OrcaSlicer/wiki/calibration_guide)) are good catalogs and worth pointing the
user to. This skill adds the method: find which mechanism binds, prove it
with the cheapest test that separates it from its look-alikes, change one
thing, and write down what each outcome will mean before the print starts.

## 1. Interrogate first

Ask only what the photos and context do not show:

1. What changed since the last good print: nozzle, layer height, temps,
   plate, spool, number of copies on the plate, slicer or firmware
   version, a mechanical change. The change usually is the diagnosis.
2. When and where the defect appears. This is the mechanism's
   fingerprint:
   - first layer, mid-print, or top surfaces only
   - everywhere (material, flow, extruder) versus a band of heights
     (thermal regime at that geometry, a mechanical event) versus tied
     to features (overhangs, small islands, seams, travel paths, corners)
3. Nozzle and line width against the smallest features. Walls thinner than
   about one line width either vanish or turn into gap fill; a variable
   width wall generator
   ([Arachne](https://help.prusa3d.com/article/arachne-perimeter-generator_352769), the default in current Prusa, Orca,
   Bambu and Cura) prints narrower walls than the classic one. A 0.6 or
   0.8 nozzle on a part with 0.8 mm walls is a common silent cause. Layer
   height over about half the nozzle diameter makes weak, sausage-like
   lines.
4. Printer and slicer, with versions. They decide which settings exist and
   what they are called. Never prescribe a setting without knowing the
   slicer that hosts it.
5. Material, its dryness, temps, layer height, speeds, cooling.
6. Photos in raking light: lit from the side, close up. Front-lit photos
   of translucent material hide almost everything.

## 2. Tell look-alikes apart cheaply

Before any test print, use the checks that cost a minute:

| Symptom | Look-alikes | Cheap test that separates them |
|---|---|---|
| Thin, gappy or weak walls | under-extrusion, partial clog, wet filament, extruder slipping | extrude 50 mm in mid-air: a sideways or curling strand is a partial clog; popping, steam or bubbles is moisture; a mark on the extruder gear or motor shaft shows whether it turns and the filament still slips |
| Lines shift sideways at one height | layer shift (motion) versus a seam or a model feature | power the motors off and move each axis by hand; a tight spot or a loose pulley shows; shifts in fast moves or corners point to speed or acceleration, worse late in long prints to driver heat |
| Bulge at the bottom edge | elephant foot versus first-layer squish versus warping | measure the base width; elephant foot is bulged but flat, warping lifts corners after the first layers have bonded |
| Repeating ripples on walls | ringing (after corners, fades) versus vertical fine artifacts (constant period, near 2 mm, from belts or pulleys) versus extruder pattern | print a square turned 45 degrees: the axis that shows it is the source |
| Part pops off mid-print | adhesion versus warp stress | look at the underside: a clean, shiny underside never bonded; a bonded underside that peeled at the corners is stored stress |
| Stringing, hairs | travel strings versus wet filament versus oozing at temperature | a mid-air extrude for moisture first; then a temperature tower |
| Blobs and melted small features | heat build-up versus over-extrusion | does it happen only on small or high features? then heat, not flow |

A partial clog mimics a flow error, and wet filament mimics almost
anything. Rule them out before calibrating flow.

## 3. Regime thinking

Find which constraint binds. A fix that works in one regime backfires in
another.

- Cooling-limited (small cross-sections, low glass-transition materials,
  tall thin features): each layer gets too little time to set before the
  next lands. Minimum layer time settings slow the print to compensate,
  so adding path (more copies on the plate, a sacrificial tower) is close
  to free, while raising speed does nothing once that minimum binds.
  Slowing a tiny loop down keeps a hot nozzle dragging over it; laying it
  quickly and then moving away gives each point more time to set. Where
  the slicer has it, lift-head on minimum layer time (Cura's Lift Head)
  moves the nozzle away during the wait.
- Flow-limited (thick lines, high speeds, large parts): the hotend's
  volumetric limit binds. Check the slicer preview's volumetric flow
  against the hotend's real maximum before touching speed or temperature.
  Small single-wall parts rarely reach it.
- Adhesion-limited: first layer squish, bed temperature, surface
  cleanliness and the material and surface pair.
- Motion-limited: acceleration, belt tension,
  [input shaping](https://www.klipper3d.org/Resonance_Compensation.html), loose
  mechanics.

## 4. Mechanism catalog

Mechanisms seen in practice, with what fixed them. Treat each as a
hypothesis to test on this printer, not a rule.

- Fuzz or fur on walls, three species: (a) dwell drag, a very slow nozzle
  smearing tacky surfaces (raise the minimum print speed); (b) travel
  strings snapping into crumbs (avoid crossing walls, wipe on retract,
  tune retraction: small changes on a direct drive, about 0.5 to 2 mm,
  larger on a Bowden, about 3 to 6 mm, z-hop off if it drags strings
  across); (c) overhang curl, line edges lifting and being ground by the
  next pass (finer layers shrink the step-out; overhang slowdown and more
  cooling help too). Partial improvement after a fix means mixed species:
  localize again.
- Blobs or melting at small features (tips, islands): heat per pass times
  how soon the nozzle returns exceeds what the feature can shed. Levers,
  roughly in order: more objects or path on the plate, finer layers there,
  more cooling, minimum layer time with lift-head. Temperature is a minor
  lever.
- Part pops off the plate with energy: a marginal bond released by stored
  curl stress. Fix the bond first (clean the plate; match the surface to
  the material; glue stick on smooth PEI for materials that bond too weakly
  or too strongly), then a brim, then bed temperature below the material's
  softening point.
- Sag on steep flanks: speed has a window bounded on both ends, too fast
  droops, too slow furs. Bracket it with a test; finer layers widen the
  window.
- Feature starting in mid-air: a layer of a feature begins with nothing
  under it and no bridge to anchor it. Fix it in the CAD: every layer must
  be attached to a wall or within about 45 degrees of material below.
  Check in the print frame: twisted or swept parts turn a symmetric design
  into a steep overhang on one side.
- Printed parts breaking in assembly: torsion and peel split the layer
  lines; compression is nearly free. Redesign interfaces to push straight
  rather than twist and lock.

## 5. Experiment discipline

- One variable per print. A two-knob change that works teaches nothing.
- Calibrate in order, since each step assumes the ones before it: extruder
  and flow sanity, first layer,
  [pressure advance](https://www.klipper3d.org/Pressure_Advance.html), flow (extrusion
  multiplier), cooling, retraction. A mechanical change sends you back to
  the start of that list.
- Shrink the test article to the failing feature. Cut the model to the
  failing region (the print-coupons skill does this from the real mesh),
  or use a purpose test (temperature tower, retraction test, a one-layer
  square for first layer). A 10-minute test sustains a ladder; an hour
  print kills it. Failures that only appear at height or scale (heat
  build-up, warp lever arm) need the real article; say so.
- When a cut-down still confounds, make a coupon that sweeps exactly the
  suspect variable: an overhang-angle fan for curl, towers at different
  counts and spacing for return interval. Validate the winning setting on
  the real article afterwards, since coupons cool differently.
- Write predictions down before each run: what each outcome would mean, so
  the result convicts a mechanism instead of just "helping".
- Partial improvement is data: the remainder belongs to a different
  mechanism. Localize again and switch levers rather than turning the same
  knob harder.
- Weigh the bets. A probe with tiny upside next to a known cliff (more
  speed near the sag limit) is a bad bet; a free background test that
  could remove a whole branch (drying the spool overnight) is worth doing
  even when unlikely.
- User observations outrank your model, but check whether they transfer:
  evidence gathered at one speed, flow or nozzle may not hold at another.
- Fix by cost: slicer settings, then plate composition, then geometry. Go
  straight to geometry when the mechanism demands it (mid-air starts,
  torsion interfaces).
- Stop when the symptom stops. A validated recipe is an asset; changes
  chasing a hypothetical improvement risk regressions for no proven gain.
- Keep a log, in memory or a file next to the project: symptom, mechanism,
  each change and its result including the failures, the final recipe and
  the bounds proved on each side. Future sessions inherit the ladder
  instead of climbing it again.
- For long unattended prints, suggest a failure watchdog (the printer's
  built-in detection, or a self-hosted one such as Obico): pausing on
  spaghetti saves the filament that funds the ladder.

## 6. Instrumented setups (optional)

If the user can fix cameras on the printer, consistent images beat
occasional good ones: fixed cameras, fixed raking light, and a photo taken
at the same head and bed position every few layers (a layer-change G-code
that parks the head, with capture triggered from the printer's local
status interface). Diffing identically framed shots shows the layer and
feature where a defect starts, which is the strongest fingerprint there
is. Two low side views about 90 degrees apart and one high oblique view
(45 to 60 degrees, not straight down, which hides slope failures) cover
most of the catalog.
