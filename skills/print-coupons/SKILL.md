---
name: print-coupons
description: Cut small test prints (coupons) from a real 3D model so fits, threads, snaps and overhangs are proven in minutes before an hours-long print. Takes STL, 3MF, OBJ and other mesh formats, OpenSCAD, or STEP; finds round holes and pegs, thin walls, small islands and overhangs in the model, cuts them from the real geometry, pairs mating parts, builds clearance ladders that change only the feature under test, lays them on one plate as named objects, and writes down what each coupon tests and what a pass or a fail means. Use when the user is about to print something big or expensive, asks for a test print, a fit test, a slice of a part, a coupon, or "can we test just this bit first".
---

# print-coupons

A full print that fails at hour three teaches one thing. A plate of ten
coupons that takes twenty minutes teaches ten. A coupon is a small piece cut
from the real model, so it carries the real geometry and prints the way the
real part does: same walls, same curvature, same overhang angles.

Slicers can cut a model too, and generic tolerance testers exist. This
skill is for what they do not do: find the risky features in this model,
cut them with numbers rather than by eye, ladder one feature without
touching the rest, and write down before printing what each result will
decide.

Done means: the user has one plate file (or a few), a table of what each
coupon tests with its pass and fail meaning written before printing, and a
place to record results. No coupon is printed whose result would not change
a decision.

## 1. Get a mesh

The tool is `coupons.py` in this skill's folder. Run it with
[uv](https://docs.astral.sh/uv/), which fetches its dependencies on first use:

    uv run <skill folder>/coupons.py info part.stl

Without uv: `pip install trimesh manifold3d numpy lxml networkx pillow`,
then run it with python. The geometry comes from
[trimesh](https://trimesh.org/) for reading and writing meshes and
[Manifold](https://github.com/elalish/manifold) for cuts and slices. `test_coupons.py` next to it checks the tool on a
part with known features (`uv run test_coupons.py`); run it once if the
tool or its dependencies changed.

- STL, 3MF, OBJ, PLY, GLB, OFF: read directly.
- [OpenSCAD](https://openscad.org/) (`.scad`): rendered through `openscad -o` when it is on PATH.
- STEP (`.step`, `.stp`): through cadquery (`uv run --with cadquery ...`),
  tessellated to 0.01 mm so facets do not swamp a 0.05 mm ladder step.
- Code CAD ([CadQuery](https://github.com/CadQuery/cadquery),
  [build123d](https://github.com/build123d/build123d),
  [sdfx](https://github.com/deadsy/sdfx) and the like): export STL, and
  prefer making ladder variants in the code when the feature is not round.
- Anything else: ask the user to export STL or 3MF.

`info` prints bounds, size, volume, whether the mesh is a closed solid,
and how many bodies it holds. The tool tries a light repair on an open
mesh and says so; if the mesh is still open it refuses to cut and says
why. Repair it in the slicer or CAD tool and go on.

## 2. Find what is worth testing

Ask the user what they are worried about. Then let the tool look:

    uv run coupons.py features part.stl

It reports, with coordinates in the model's frame:

- round features: every round hole and round outer edge (pegs, bosses,
  shafts), with diameter, a point on its axis and its span. These are
  ladder candidates. Use `--axis x` or `--axis y` for holes that run
  sideways.
- thin walls: regions narrower than `--min-wall` (default 0.8 mm, about
  two lines of a 0.4 nozzle). Set it from the user's nozzle and line
  width.
- small islands: cross-sections under 4 mm2 that get little time to cool.
- overhangs and bridges steeper than 45 degrees from vertical, with their
  box and worst angle (bed faces excluded).

To see a height before cutting, take a section and look at the picture:

    uv run coupons.py section part.stl --at 12 --png out/z12.png

It lists every loop with its area and circle fit, and draws the outline
on a mm grid with the round features marked. Read the picture; never guess
a coordinate.

Then choose, with the user, from this table:

| Feature | Why it fails | Coupon |
|---|---|---|
| Hole and peg, press or slip fit | holes print small and pegs print large by a few tenths | a box around each, cut in the same frame, plus a ladder |
| Mating curved faces (lids, sleeves) | curvature or diameter off | a thin slab through both parts at the same height |
| Threads | pitch, flank clearance, first-layer squish | two or three turns of each, cut from the real thread |
| Snap fits and clips | too stiff, too weak, or breaks on the first snap | the hook and its catch, full width |
| Overhangs and bridges | droop, curl, failed bridges | the region from `features`, at its real angle and height |
| Thin walls and small islands | gaps in the toolpath, melting, too fragile | a box around the region from `features` |
| Text, small holes, fine detail | lost at this nozzle size | a box around it |
| Anything at height (heat build-up, warping) | only shows at full scale | say so: it needs the real print, or a tall narrow cut |

Skip features the printer has already proven at the same size and
material. Every coupon must answer a question.

## 3. Cut

All cuts are from the real mesh and come out closed and printable.

    # keep only what is inside a box (around one feature)
    uv run coupons.py box part.stl --min 5 10 0 --max 25 30 6 -o out/hole.stl

    # a slab 3 mm thick through z = 12, spanning the whole part
    uv run coupons.py slab part.stl --at 12 --thickness 3 -o out/part_z12.stl

    # mating parts: give both models, one box; outputs are named per model
    uv run coupons.py slab lid.stl body.stl --at 38 --thickness 3 -o out/fit_z38

Rules:

- Cut mating parts in one command so they share a frame and meet the way
  the real parts will.
- Keep the print orientation of the real part. A coupon printed on its side
  tests a different thing. Use `slab --seat` (an x or y slab turned so the
  cut face lies on the bed) only when the real part prints that way or the
  coupon only tests a profile.
- Keep two or three wall thicknesses of material around a feature. Too thin
  a ring around a hole flexes and lies about the fit.
- Keep the coupon as thin as the question allows: a fit needs 2 to 4 mm, a
  thread two or three turns, a snap its full width.

## 4. Ladders: bracket the answer in one print

When the question is "how much clearance", print several at once:

    uv run coupons.py ladder out/hole.stl --kind hole --at 15 20 0 \
        --diameter 8 --deltas 0 0.1 0.2 0.3 0.4 -o out/hole

`--at` is any point on the feature's axis and `--diameter` its size now,
both from `features`. For a peg, give `--kind peg` and its `--span` along
its axis (from `features`), so the base under it is left alone. Only that
feature changes: the hole is filled and re-bored, or the peg cut off and
regrown, at each size. Check one step with `section` before printing.

Pick the deltas around the fit you want. Typical starting points for FDM
at a 0.4 nozzle, total clearance on the diameter, to be confirmed by the
ladder rather than trusted:

| Fit | Clearance on diameter |
|---|---|
| press, needs force | 0 to 0.1 |
| snug, turns by hand with effort | 0.1 to 0.2 |
| slip, slides freely | 0.2 to 0.4 |
| loose, wobbles | 0.5 and up |

A ladder of 0, 0.05, 0.1, 0.2, 0.3, 0.4 (the spacing OrcaSlicer's
[tolerance test](https://github.com/OrcaSlicer/OrcaSlicer/wiki/tolerance_calib)
uses) covers most questions in one plate. Ladder one side of a mating
pair against the real other side; laddering both at once teaches nothing.

For a feature that is not round, change the parameter in the CAD or code
and export each variant: that is the honest ladder.

## 5. Plate

    uv run coupons.py plate out/hole_*.stl out/fit_z38_*.stl -o plates/coupons.3mf

Write plates to a different folder from the pieces. The tool skips the
plate itself and any file with the same content as one already placed,
warns when a piece or the plate is bigger than the bed (`--width`,
`--depth`), and prints where each piece went.

Use [3MF](https://3mf.io/): each piece stays a separate object named after its file
(`hole_p0_20`), so the slicer shows which is which and can give each its
own settings. Ladder steps look alike on the bed, so also write down their
order on the plate from the printed layout.

## 6. Write the predictions down, then print

Before the print, write a short table next to the files (`coupons.md`):
coupon, the question it answers, what a pass looks like, what a fail would
mean and what will change for each outcome. A coupon whose every outcome
leads to the same next step is not worth the plastic.

| Coupon | Question | Pass | If it fails |
|---|---|---|---|
| hole ladder, 0 to +0.4 | which clearance slips by hand | one step slips, the one before it binds | none slip: open the hole another 0.2 and reprint the ladder |
| lid slab z = 38 | does the lid curvature seat | sits flat, no rock | rocks: measure the gap, compare to the CAD radius |

Coupons change the thermal context (small parts cool faster), so validate
the winning setting on the real part afterwards. Say so when handing over.

## 7. After

- Record each result next to its prediction, with the printer, nozzle,
  material and settings. Clearances are per printer and material.
- Carry the winning value into the model or its parameters, so the next
  export has it.
- Delete coupon files whose results are in. A folder of stale coupons gets
  printed by mistake.

If a coupon fails in a way that is about the printing rather than the
geometry (stringing, curl, layer splits), the print-debug skill takes over
from here.
