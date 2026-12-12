# /// script
# requires-python = ">=3.10"
# dependencies = ["trimesh>=4", "manifold3d>=2.4", "numpy", "networkx", "lxml"]
# ///
"""Cut print coupons from a real model.

Run with uv (no install step):  uv run coupons.py <command> ...
Or with any Python that has trimesh and manifold3d installed.

Commands
  info    MODEL                         bounds, size, volume, watertight, bodies
  convert MODEL -o OUT.stl              any format trimesh reads, plus .scad via openscad
                                        and .step/.stp via cadquery when installed
  box     MODEL --min X Y Z --max X Y Z -o OUT.stl
                                        keep only what is inside the box (capped, printable)
  slab    MODEL --axis z --at V --thickness T -o OUT.stl [--seat]
                                        a slice T thick centred on axis=V, spanning the part
  ladder  COUPON --center X Y --diameter D --deltas -0.2 -0.1 0 0.1 0.2 -o PREFIX
                                        copies of a round feature scaled in XY so its
                                        diameter changes by each delta (mm)
  plate   A.stl B.stl ... -o PLATE.stl [--gap 5] [--width 220]
                                        lay pieces flat on z=0 in rows, one file

All lengths are in the model's units (normally mm). Output is always STL.
"""
import argparse
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

import numpy as np
import trimesh

AXES = {"x": 0, "y": 1, "z": 2}


def load(path):
    p = Path(path)
    ext = p.suffix.lower()
    if ext == ".scad":
        if not shutil.which("openscad"):
            sys.exit("openscad is not on PATH: export an STL from OpenSCAD first")
        out = Path(tempfile.mkdtemp()) / (p.stem + ".stl")
        subprocess.run(["openscad", "-o", str(out), str(p)], check=True)
        return load(out)
    if ext in (".step", ".stp"):
        try:
            import cadquery as cq
        except ImportError:
            sys.exit("STEP needs cadquery (uv run --with cadquery coupons.py ...) "
                     "or export STL from your CAD tool")
        out = Path(tempfile.mkdtemp()) / (p.stem + ".stl")
        cq.exporters.export(cq.importers.importStep(str(p)), str(out))
        return load(out)
    m = trimesh.load(str(p), force="mesh")
    if not isinstance(m, trimesh.Trimesh) or len(m.faces) == 0:
        sys.exit(f"{p}: no mesh found")
    return m


def save(mesh, path):
    path = Path(path)
    path.parent.mkdir(parents=True, exist_ok=True)
    mesh.export(str(path))
    lo, hi = mesh.bounds
    size = hi - lo
    print(f"{path}  {size[0]:.2f} x {size[1]:.2f} x {size[2]:.2f}  "
          f"vol {mesh.volume:.1f}  watertight {mesh.is_watertight}")


def intersect_box(mesh, lo, hi):
    lo, hi = np.asarray(lo, float), np.asarray(hi, float)
    if np.any(hi <= lo):
        sys.exit("box: every max must be greater than its min")
    box = trimesh.creation.box(extents=hi - lo)
    box.apply_translation((lo + hi) / 2)
    if not mesh.is_watertight:
        print("warning: model is not watertight; the cut may be open. "
              "Repair it (or re-export) if the coupon has holes.", file=sys.stderr)
    out = trimesh.boolean.intersection([mesh, box], engine="manifold")
    if out.is_empty:
        sys.exit("box: nothing of the model is inside that box")
    return out


def cmd_info(a):
    m = load(a.model)
    lo, hi = m.bounds
    print(f"file        {a.model}")
    print(f"min         {lo[0]:.3f} {lo[1]:.3f} {lo[2]:.3f}")
    print(f"max         {hi[0]:.3f} {hi[1]:.3f} {hi[2]:.3f}")
    print(f"size        {(hi - lo)[0]:.3f} x {(hi - lo)[1]:.3f} x {(hi - lo)[2]:.3f}")
    print(f"volume      {m.volume:.2f}")
    print(f"watertight  {m.is_watertight}")
    print(f"bodies      {len(m.split(only_watertight=False))}")


def cmd_convert(a):
    save(load(a.model), a.out)


def cmd_box(a):
    save(intersect_box(load(a.model), a.min, a.max), a.out)


def cmd_slab(a):
    m = load(a.model)
    ax = AXES[a.axis]
    lo, hi = m.bounds.copy()
    pad = 1.0
    lo, hi = lo - pad, hi + pad
    lo[ax] = a.at - a.thickness / 2
    hi[ax] = a.at + a.thickness / 2
    out = intersect_box(m, lo, hi)
    if a.seat:
        # lay the cut face on the bed: the slab's thin axis becomes z
        if ax == 0:
            out.apply_transform(trimesh.transformations.rotation_matrix(np.pi / 2, [0, 1, 0]))
        elif ax == 1:
            out.apply_transform(trimesh.transformations.rotation_matrix(np.pi / 2, [1, 0, 0]))
        out.apply_translation([0, 0, -out.bounds[0][2]])
    save(out, a.out)


def cmd_ladder(a):
    m = load(a.coupon)
    cx, cy = a.center
    deltas = a.deltas
    for d in deltas:
        s = (a.diameter + d) / a.diameter
        c = m.copy()
        c.apply_translation([-cx, -cy, 0])
        c.apply_scale([s, s, 1])
        c.apply_translation([cx, cy, 0])
        tag = f"{d:+.2f}".replace("+", "p").replace("-", "m").replace(".", "_")
        save(c, f"{a.out}_{tag}.stl")
    print("note: XY scaling changes every XY size in the coupon, not only the "
          "feature. Keep the coupon to the feature and a thin wall around it.")


def cmd_plate(a):
    pieces = []
    for f in a.files:
        m = load(f)
        m.apply_translation(-m.bounds[0])  # min corner to origin, sits on z=0
        pieces.append((f, m))
    x = y = row_h = 0.0
    placed = []
    for f, m in pieces:
        w, d = m.extents[0], m.extents[1]
        if x > 0 and x + w > a.width:
            x, y, row_h = 0.0, y + row_h + a.gap, 0.0
        m.apply_translation([x, y, 0])
        placed.append(m)
        print(f"{Path(f).name:40s} at x {x:7.1f}  y {y:7.1f}")
        x += w + a.gap
        row_h = max(row_h, d)
    save(trimesh.util.concatenate(placed), a.out)


def main():
    p = argparse.ArgumentParser(description=__doc__,
                                formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = p.add_subparsers(dest="cmd", required=True)

    s = sub.add_parser("info"); s.add_argument("model"); s.set_defaults(f=cmd_info)
    s = sub.add_parser("convert"); s.add_argument("model"); s.add_argument("-o", "--out", required=True)
    s.set_defaults(f=cmd_convert)
    s = sub.add_parser("box"); s.add_argument("model")
    s.add_argument("--min", nargs=3, type=float, required=True)
    s.add_argument("--max", nargs=3, type=float, required=True)
    s.add_argument("-o", "--out", required=True); s.set_defaults(f=cmd_box)
    s = sub.add_parser("slab"); s.add_argument("model")
    s.add_argument("--axis", choices="xyz", default="z")
    s.add_argument("--at", type=float, required=True)
    s.add_argument("--thickness", type=float, required=True)
    s.add_argument("--seat", action="store_true", help="turn so the cut face lies on the bed")
    s.add_argument("-o", "--out", required=True); s.set_defaults(f=cmd_slab)
    s = sub.add_parser("ladder"); s.add_argument("coupon")
    s.add_argument("--center", nargs=2, type=float, required=True)
    s.add_argument("--diameter", type=float, required=True)
    s.add_argument("--deltas", nargs="+", type=float, required=True)
    s.add_argument("-o", "--out", required=True); s.set_defaults(f=cmd_ladder)
    s = sub.add_parser("plate"); s.add_argument("files", nargs="+")
    s.add_argument("--gap", type=float, default=5.0)
    s.add_argument("--width", type=float, default=220.0)
    s.add_argument("-o", "--out", required=True); s.set_defaults(f=cmd_plate)

    a = p.parse_args()
    a.f(a)


if __name__ == "__main__":
    main()
