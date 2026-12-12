---
name: print-coupons
description: Cut small test prints (coupons) from a real 3D model so fits, threads, snaps and overhangs are proven in minutes before an hours-long print. Takes STL, 3MF, OBJ and other mesh formats, OpenSCAD, or STEP; finds the features worth testing, cuts them from the real geometry, pairs mating parts, builds clearance ladders, lays them on one plate, and writes down what each coupon tests and what a pass or a fail means. Use when the user is about to print something big or expensive, asks for a test print, a fit test, a slice of a part, a coupon, or "can we test just this bit first".
---

# print-coupons

A full print that fails at hour three teaches one thing. A plate of ten
coupons that takes twenty minutes teaches ten. A coupon is a small piece cut
from the real model, so it carries the real geometry and prints the way the
real part does: same walls, same curvature, same overhang angles.

Done means: the user has one plate file (or a few), a table of what each
coupon tests with its pass and fail meaning written before printing, and a
place to record results. No coupon is printed whose result would not change
a decision.

## 1. Get a mesh

The tool is `coupons.py` in this skill's folder. Run it with uv, which
fetches its dependencies on first use:

    uv run <skill folder>/coupons.py info part.stl

Without uv, `pip install trimesh manifold3d numpy networkx lxml` and run it
with python. Formats:

- STL, 3MF, OBJ, PLY, GLB, OFF: read directly.
- OpenSCAD (`.scad`): rendered through `openscad -o` when it is on PATH.
- STEP (`.step`, `.stp`): through cadquery (`uv run --with cadquery ...`).
  Otherwise export STL from the CAD tool.
- Code CAD (CadQuery, build123d, sdfx, OpenSCAD libraries and the like):
  export STL from the code, and prefer cutting the coupon in the code
  itself when the coupon needs a parameter changed (see ladders below).
- Anything else: ask the user to export STL or 3MF from their tool.

Run `info` on every model first. It prints bounds, size, volume, whether
the mesh is watertight and how many bodies it holds. A mesh that is not
watertight gives open cuts: repair it in the slicer or the CAD tool before
going on.

## 2. Find what is worth testing

Ask the user what they are worried about, then look for these yourself.
Read the model's dimensions from `info` and from cuts; never guess them.

| Feature | Why it fails | Coupon |
|---|---|---|
| Hole and peg, press or slip fit | printers shrink holes and grow pegs by a few tenths | a short stub of each, cut on the same plane, plus a ladder |
| Mating curved faces (lids, sleeves, a part that sits on another) | curvature or diameter off | a thin slab through both parts at the same height |
| Threads | pitch, flank clearance, first-layer squish | a few turns of each, cut from the real thread |
| Snap fits and clips | too stiff, too weak, or breaks on the first snap | the hook and its catch, full width |
| Overhangs and bridges | droop, curl, failed bridges | the overhang region alone, at its real angle and height |
| Thin walls and fins | gaps in the toolpath, too fragile | a slab across the wall |
| Text, small holes, fine detail | lost at this nozzle size | a box around it |
| Anything at height (thermal build-up, warping) | only shows at full scale | say so: this one needs the real print, or a tall narrow cut |

Skip features the printer has already proven at the same size and
material. Every coupon must answer a question.

## 3. Cut

All cuts are from the real mesh and come out closed and printable.

    # a slab 3 mm thick through z = 12, spanning the whole part
    uv run coupons.py slab part.stl --axis z --at 12 --thickness 3 -o out/part_z12.stl

    # a slab across x, turned so the cut face lies on the bed
    uv run coupons.py slab part.stl --axis x --at 40 --thickness 2 --seat -o out/part_x40.stl

    # keep only what is inside a box (the region around one feature)
    uv run coupons.py box part.stl --min 5 10 0 --max 25 30 6 -o out/hole.stl

Rules:

- Mating parts are cut on the same plane, in the same frame, so the two
  pieces meet the way the real parts will. Cut both before moving either.
- Keep the print orientation of the real part. A coupon printed on its side
  tests a different thing. Use `--seat` only when the real part also prints
  that way, or when the coupon only tests a profile.
- Keep enough wall around a feature that the coupon behaves like the part
  (two or three times the wall thickness). Too thin a ring around a hole
  flexes and lies about the fit.
- Keep the coupon as thin as the question allows: a fit check needs 2 to 4
  mm, a thread needs two or three turns, a snap needs its full width.

## 4. Ladders: bracket the answer in one print

When the question is "how much clearance", print several at once:

    uv run coupons.py ladder out/hole.stl --center 15 20 --diameter 8 \
        --deltas -0.2 -0.1 0 0.1 0.2 -o out/hole

This scales the coupon in XY about the feature's centre so the round
feature's diameter changes by each delta. It changes every XY size in the
coupon, so keep the coupon to the feature and a thin wall. For anything
that is not round, or for a real offset, change the parameter in the CAD
or code and export each variant: that is the honest ladder.

Name the steps so they can be told apart on the bed. File names carry the
delta (`hole_m0_10.stl`, `hole_p0_10.stl`); write down their order on the
plate. If the slicer can label objects, use that; otherwise add a notch or
a tick count in the CAD.

## 5. Plate

    uv run coupons.py plate out/*.stl -o out/coupon_plate.stl --width 220

Lays every piece flat on z = 0 in rows and prints where each one went. Set
`--width` to the bed size. Separate files are often better for slicers that
assign settings per object: hand over the folder as well as the plate.

## 6. Write the predictions down, then print

Before the print, write a short table next to the files
(`coupons.md`): coupon, the question it answers, what a pass looks like,
what a fail would mean and what will change for each outcome. A coupon
whose every outcome leads to the same next step is not worth the plastic.

Example rows:

| Coupon | Question | Pass | If it fails |
|---|---|---|---|
| hole ladder, -0.2 to +0.2 | which clearance slips by hand | one step slips, the one below binds | none slip: open the hole another 0.2 and reprint the ladder |
| lid slab z = 38 | does the lid curvature seat | sits flat, no rock | rocks: measure the gap, compare to the CAD radius |

Coupons change the thermal context (small parts cool faster), so validate
the winning setting on the real part afterwards. Say so when handing over.

## 7. After

- Record each result next to its prediction, with the printer, material
  and settings.
- Carry the winning value into the model or its parameters, so the next
  export has it.
- Delete coupon files whose results are in. A folder of stale coupons gets
  printed by mistake.

If a coupon fails in a way that is about the printing rather than the
geometry (stringing, curl, layer splits), the print-debug skill takes over
from here.
