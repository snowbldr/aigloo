# /// script
# requires-python = ">=3.10"
# dependencies = ["trimesh>=4", "manifold3d>=2.4", "numpy", "lxml", "networkx", "pillow"]
# ///
"""End-to-end check of coupons.py on a part built here with known features.

    uv run test_coupons.py

The part: a 40 x 30 x 5 base with an 8 mm through hole, a 6 mm peg 8 tall,
a 0.5 mm fin, and a 10 mm shelf sticking out of a post at z 12 (an
overhang). Each command runs as the user would run it, and the output is
checked against the geometry that went in.
"""
import re
import subprocess
import sys
import tempfile
import zipfile
from pathlib import Path

import manifold3d as mf
import numpy as np
import trimesh

HERE = Path(__file__).resolve().parent
TOOL = HERE / "coupons.py"
fails = 0


def check(cond, what):
    global fails
    print(("ok   " if cond else "FAIL ") + what)
    if not cond:
        fails += 1


def run(*args, ok=True):
    r = subprocess.run([sys.executable, str(TOOL), *map(str, args)],
                       capture_output=True, text=True)
    if ok and r.returncode != 0:
        print(r.stdout, r.stderr)
        raise SystemExit(f"coupons.py {args[0]} failed")
    return r


def cyl(r, h, x, y, z):
    return mf.Manifold.cylinder(h, r, r, 256).translate((x, y, z))


def cube(sx, sy, sz, x, y, z):
    return mf.Manifold.cube((sx, sy, sz)).translate((x, y, z))


def mesh(man):
    m = man.to_mesh()
    return trimesh.Trimesh(np.asarray(m.vert_properties)[:, :3], np.asarray(m.tri_verts))


def circles_at(path, z):
    """Diameters of the round loops of a mesh's section at z, (hole, outer)."""
    m = trimesh.load(str(path), force="mesh")
    man = mf.Manifold(mf.Mesh(vert_properties=np.asarray(m.vertices, np.float32),
                              tri_verts=np.asarray(m.faces, np.uint32)))
    holes, outers = [], []
    for r in man.slice(z).to_polygons():
        r = np.asarray(r)
        if len(r) < 12:
            continue
        x, y = r[:, 0], r[:, 1]
        A = np.c_[2 * x, 2 * y, np.ones(len(r))]
        (cx, cy, c), *_ = np.linalg.lstsq(A, x * x + y * y, rcond=None)
        rad = np.sqrt(c + cx * cx + cy * cy)
        if np.std(np.hypot(x - cx, y - cy)) / rad > 0.01:
            continue
        area = 0.5 * np.sum(x * np.roll(y, -1) - np.roll(x, -1) * y)
        (holes if area < 0 else outers).append(round(2 * rad, 3))
    return holes, outers


with tempfile.TemporaryDirectory() as tmp:
    t = Path(tmp)
    part = (cube(40, 30, 5, 0, 0, 0) - cyl(4, 7, 10, 15, -1)
            + cyl(3, 8, 30, 15, 5)
            + cube(0.5, 10, 6, 20, 2, 5)
            + cube(4, 4, 14, 2, 24, 0) + cube(4, 10, 2, 2, 20, 12))
    src = t / "part.stl"
    mesh(part).export(src)

    out = run("info", src).stdout
    check("closed      True" in out, "info: the part is a closed solid")

    out = run("features", src, "--step", "0.5").stdout
    check(re.search(r"hole\s+dia\s+8\.0\d\d\s+at 10\.000 15\.000", out) is not None,
          "features: finds the 8 mm hole at 10, 15")
    check(re.search(r"round outer dia\s+6\.0\d\d\s+at 30\.000 15\.000", out) is not None,
          "features: finds the 6 mm peg at 30, 15")
    thin = out.split("thin walls")[1].split("small islands")[0]
    check("box 20.0" in thin, "features: finds the 0.5 mm fin at x 20")
    over = out.split("overhangs steeper")[1]
    check("bridge or ceiling" in over and "12.0" in over, "features: finds the shelf underside at z 12")

    png = t / "sec.png"
    out = run("section", src, "--at", "2.5", "--png", png).stdout
    check(png.exists() and png.stat().st_size > 1000, "section: writes a picture")
    check("hole" in out and "dia 8.0" in out, "section: lists the hole with its diameter")

    # box around the hole and the peg, then honest ladders
    run("box", src, "--min", 2, 7, 0, "--max", 18, 23, 5, "-o", t / "hole.stl")
    run("ladder", t / "hole.stl", "--kind", "hole", "--at", 10, 15, 0, "--diameter", 8,
        "--deltas", -0.2, 0.2, "-o", t / "hole")
    h_lo, o_lo = circles_at(t / "hole_m0_20.stl", 2.5)
    h_hi, _ = circles_at(t / "hole_p0_20.stl", 2.5)
    check(h_lo and abs(h_lo[0] - 7.8) < 0.02, f"ladder: hole -0.2 is 7.8 ({h_lo})")
    check(h_hi and abs(h_hi[0] - 8.2) < 0.02, f"ladder: hole +0.2 is 8.2 ({h_hi})")
    m_lo = trimesh.load(str(t / "hole_m0_20.stl"))
    check(np.allclose(m_lo.extents, [16, 16, 5], atol=0.01), "ladder: the rest of the coupon keeps its size")

    run("box", src, "--min", 24, 9, 0, "--max", 36, 21, 13, "-o", t / "peg.stl")
    run("ladder", t / "peg.stl", "--kind", "peg", "--at", 30, 15, 0, "--diameter", 6,
        "--span", 5, 13, "--deltas", -0.3, "-o", t / "peg")
    _, outers = circles_at(t / "peg_m0_30.stl", 9)
    check(outers and abs(outers[0] - 5.7) < 0.02, f"ladder: peg -0.3 is 5.7 ({outers})")
    pm = trimesh.load(str(t / "peg_m0_30.stl"))
    check(pm.is_watertight and abs(pm.bounds[1][2] - 13) < 0.01, "ladder: the peg keeps its height and is closed")

    # mating parts cut with one box keep one frame
    run("box", src, t / "hole.stl", "--min", 2, 7, 0, "--max", 18, 23, 5, "-o", t / "pair")
    check((t / "pair_part.stl").exists() and (t / "pair_hole.stl").exists(), "box: several models, one output each")

    # plate twice into the same folder: the second run must not plate the first plate
    plate = t / "plate.3mf"
    files = sorted(t.glob("hole_*.stl")) + [t / "peg_m0_30.stl"]
    run("plate", *files, "-o", plate)
    run("plate", *files, plate, "-o", plate)
    names = re.findall(r'<object[^>]*name="([^"]+)"', zipfile.ZipFile(plate).read("3D/3dmodel.model").decode())
    check(sorted(names) == ["hole_m0_20", "hole_p0_20", "peg_m0_30"], f"plate: three named objects, no repeats ({names})")

    # an open mesh is refused with a message, not a traceback
    tube = trimesh.creation.cylinder(radius=5, height=10, sections=64)
    tube.update_faces(np.abs(tube.face_normals[:, 2]) < 0.5)  # no caps: too big to patch
    bad = t / "open.stl"
    tube.export(bad)
    r = run("box", bad, "--min", 0, 0, 0, "--max", 1, 1, 1, "-o", t / "x.stl", ok=False)
    check(r.returncode != 0 and "Traceback" not in r.stderr, "box: an open mesh gets a message, not a traceback")

    r = run("ladder", t / "hole.stl", "--kind", "hole", "--at", 10, 15, 0, "--diameter", 0,
            "--deltas", 0.1, "-o", t / "z", ok=False)
    check(r.returncode != 0 and "Traceback" not in r.stderr, "ladder: a zero diameter gets a message")

print("all checks passed" if fails == 0 else f"{fails} check(s) failed")
sys.exit(1 if fails else 0)
