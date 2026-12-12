# /// script
# requires-python = ">=3.10"
# dependencies = ["trimesh>=4", "manifold3d>=2.4", "numpy", "lxml", "networkx", "pillow"]
# ///
"""Cut print coupons from a real model.

Run with uv (no install step):  uv run coupons.py <command> ...
Or with any Python that has trimesh, manifold3d, lxml, networkx and pillow.

Commands
  info     MODEL                    bounds, size, volume, closed solid or not, bodies
  features MODEL [--axis z]         find what is worth testing: round holes and
                                    pegs (centre, diameter, span), thin walls,
                                    small islands, overhangs and bridges
  section  MODEL --at V [--axis z] [--png OUT.png]
                                    the outline at one height: every loop with its
                                    area and circle fit, and a picture with a mm grid
  box      MODEL... --min X Y Z --max X Y Z -o OUT.stl
                                    keep only what is inside the box
  slab     MODEL... --at V --thickness T [--axis z] [--seat] -o OUT.stl
                                    a slice T thick centred on axis=V
  ladder   COUPON --kind hole|peg --at X Y Z --diameter D --deltas ... -o PREFIX
                                    copies with only that round feature resized
  plate    FILES... -o PLATE.3mf [--width 220 --depth 220 --gap 5]
                                    lay pieces flat on z=0; 3MF keeps each piece a
                                    named object, STL fuses them into one mesh
  convert  MODEL -o OUT.stl         .scad via openscad, .step/.stp via cadquery

Several models given to box or slab are cut with the same box, so mating
parts come out in the same frame; -o is then a prefix and each output is
named after its model. All lengths are in the model's units (normally mm).
"""
import argparse
import hashlib
import math
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

import numpy as np
import trimesh

try:
    import manifold3d as mf
except ImportError:  # pragma: no cover
    sys.exit("coupons.py needs manifold3d: run it with `uv run coupons.py ...`")

AXES = {"x": 0, "y": 1, "z": 2}


def fail(msg):
    sys.exit(f"error: {msg}")


# ---------------------------------------------------------------- loading

def load(path):
    """Load any supported model as a closed trimesh, repairing small defects."""
    p = Path(path)
    if not p.exists():
        fail(f"{p}: no such file")
    ext = p.suffix.lower()
    if ext == ".scad":
        if not shutil.which("openscad"):
            fail("openscad is not on PATH: export an STL from OpenSCAD first")
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / (p.stem + ".stl")
            subprocess.run(["openscad", "-o", str(out), str(p)], check=True)
            return load(out)
    if ext in (".step", ".stp"):
        try:
            import cadquery as cq
        except ImportError:
            fail("STEP needs cadquery (uv run --with cadquery coupons.py ...) "
                 "or export STL from your CAD tool")
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / (p.stem + ".stl")
            # fine tessellation: the default (0.1 mm) is as big as a ladder step
            cq.exporters.export(cq.importers.importStep(str(p)), str(out),
                                tolerance=0.01, angularTolerance=0.05)
            return load(out)
    try:
        m = trimesh.load(str(p), force="mesh")
    except Exception as e:  # noqa: BLE001
        fail(f"{p}: could not read it ({e})")
    if not isinstance(m, trimesh.Trimesh) or len(m.faces) == 0:
        fail(f"{p}: no mesh found")
    if not m.is_watertight:
        print(f"note: {p.name} is not closed; trying a light repair", file=sys.stderr)
        m.merge_vertices()
        m.update_faces(m.nondegenerate_faces())
        m.update_faces(m.unique_faces())
        try:
            trimesh.repair.fill_holes(m)
            trimesh.repair.fix_normals(m)
        except Exception:  # noqa: BLE001
            pass
    return m


def to_manifold(mesh, what="model"):
    try:
        man = mf.Manifold(mf.Mesh(vert_properties=np.asarray(mesh.vertices, np.float32),
                                  tri_verts=np.asarray(mesh.faces, np.uint32)))
    except Exception:  # noqa: BLE001  (manifold3d raises on open meshes)
        man = mf.Manifold()
    if man.is_empty():
        fail(f"the {what} is not a closed solid, even after a light repair, so a "
             "cut would come out open. Repair it first (the slicer's fix-model "
             "command, or re-export from the CAD tool) and run again.")
    return man


def to_trimesh(man):
    out = man.to_mesh()
    return trimesh.Trimesh(vertices=np.asarray(out.vert_properties)[:, :3],
                           faces=np.asarray(out.tri_verts), process=True)


def save(mesh, path):
    path = Path(path)
    path.parent.mkdir(parents=True, exist_ok=True)
    mesh.export(str(path))
    size = mesh.extents
    print(f"{path}  {size[0]:.2f} x {size[1]:.2f} x {size[2]:.2f}  "
          f"vol {mesh.volume:.1f}  closed {mesh.is_watertight}")


# ---------------------------------------------------------------- frames
# Sections are taken along an axis. The mesh is turned so that axis is z,
# sliced, and every point found is turned back to model coordinates.

def frame(axis):
    if axis == "z":
        return np.eye(4)
    if axis == "x":
        return trimesh.transformations.rotation_matrix(-np.pi / 2, [0, 1, 0])
    return trimesh.transformations.rotation_matrix(np.pi / 2, [1, 0, 0])


def back(T, u, v, h):
    p = np.linalg.inv(T) @ np.array([u, v, h, 1.0])
    return p[:3]


def turned(mesh, axis):
    T = frame(axis)
    m = mesh.copy()
    m.apply_transform(T)
    return m, T


# ---------------------------------------------------------------- 2D helpers

def ring_area(r):
    x, y = r[:, 0], r[:, 1]
    return 0.5 * float(np.sum(x * np.roll(y, -1) - np.roll(x, -1) * y))


def fit_circle(r):
    """Least-squares circle; returns (cx, cy, radius, relative rms error)."""
    x, y = r[:, 0], r[:, 1]
    A = np.c_[2 * x, 2 * y, np.ones(len(r))]
    b = x * x + y * y
    (cx, cy, c), *_ = np.linalg.lstsq(A, b, rcond=None)
    rad = math.sqrt(max(c + cx * cx + cy * cy, 0.0))
    if rad == 0:
        return cx, cy, 0.0, 1.0
    err = float(np.sqrt(np.mean((np.hypot(x - cx, y - cy) - rad) ** 2))) / rad
    return float(cx), float(cy), rad, err


def loops(cs):
    """Each loop of a cross-section: ring, signed area, circle fit or None."""
    out = []
    for r in cs.to_polygons():
        r = np.asarray(r, float)
        a = ring_area(r)
        circ = None
        if len(r) >= 12:
            cx, cy, rad, err = fit_circle(r)
            if err < 0.01:
                circ = (cx, cy, 2 * rad)
        out.append((r, a, circ))
    return out


def heights(lo, hi, step):
    span = hi - lo
    if step is None:
        step = max(span / 150.0, 0.2)
    n = max(int(span / step), 1)
    return [lo + span * (i + 0.5) / n for i in range(n)], span / n


# ---------------------------------------------------------------- commands

def cmd_info(a):
    m = load(a.model)
    lo, hi = m.bounds
    print(f"file        {a.model}")
    print(f"min         {lo[0]:.3f} {lo[1]:.3f} {lo[2]:.3f}")
    print(f"max         {hi[0]:.3f} {hi[1]:.3f} {hi[2]:.3f}")
    print(f"size        {(hi - lo)[0]:.3f} x {(hi - lo)[1]:.3f} x {(hi - lo)[2]:.3f}")
    print(f"volume      {m.volume:.2f}")
    print(f"closed      {m.is_watertight}")
    print(f"bodies      {len(m.split(only_watertight=False))}")


def cmd_convert(a):
    save(load(a.model), a.out)


def cmd_section(a):
    m, T = turned(load(a.model), a.axis)
    man = to_manifold(m)
    cs = man.slice(a.at)
    if cs.is_empty():
        fail(f"nothing of the model at {a.axis} = {a.at}")
    ls = loops(cs)
    print(f"section at {a.axis} = {a.at}: {len(ls)} loops, area {cs.area():.2f}")
    print("loop  kind    area      circle (centre in model coordinates, diameter)")
    for i, (r, ar, circ) in enumerate(ls, 1):
        kind = "outer" if ar > 0 else "hole"
        c = ""
        if circ:
            p = back(T, circ[0], circ[1], a.at)
            c = f"centre {p[0]:.3f} {p[1]:.3f} {p[2]:.3f}  dia {circ[2]:.3f}"
        print(f"{i:4d}  {kind:6s} {abs(ar):9.2f}  {c}")
    if a.png:
        draw_section(ls, a.png, a.axis, a.at)
        print(f"picture: {a.png}")


def draw_section(ls, out, axis, at, px=1000):
    from PIL import Image, ImageChops, ImageDraw
    pts = np.vstack([r for r, _, _ in ls])
    lo, hi = pts.min(axis=0), pts.max(axis=0)
    pad = max((hi - lo).max() * 0.08, 2.0)
    lo, hi = lo - pad, hi + pad
    s = px / (hi - lo).max()
    W, H = int((hi - lo)[0] * s) + 1, int((hi - lo)[1] * s) + 1

    def xy(p):
        return [((q[0] - lo[0]) * s, H - (q[1] - lo[1]) * s) for q in p]

    fill = Image.new("1", (W, H), 0)
    for r, _, _ in ls:  # even-odd fill: holes cancel their outline
        mask = Image.new("1", (W, H), 0)
        ImageDraw.Draw(mask).polygon(xy(r), fill=1)
        fill = ImageChops.logical_xor(fill, mask)
    img = Image.new("RGB", (W, H), "white")
    img.paste((200, 200, 200), mask=fill)
    d = ImageDraw.Draw(img)
    grid = 10 ** math.floor(math.log10(max((hi - lo).max() / 4, 1e-6)))
    for gx in np.arange(math.ceil(lo[0] / grid) * grid, hi[0], grid):
        X = (gx - lo[0]) * s
        d.line([(X, 0), (X, H)], fill=(225, 225, 255))
        d.text((X + 2, 2), f"{gx:g}", fill=(80, 80, 200))
    for gy in np.arange(math.ceil(lo[1] / grid) * grid, hi[1], grid):
        Y = H - (gy - lo[1]) * s
        d.line([(0, Y), (W, Y)], fill=(225, 225, 255))
        d.text((2, Y + 2), f"{gy:g}", fill=(80, 80, 200))
    for i, (r, ar, circ) in enumerate(ls, 1):
        d.line(xy(np.vstack([r, r[:1]])), fill=(0, 0, 0), width=2)
        if circ:
            (X, Y), = xy([circ[:2]])
            d.line([(X - 6, Y), (X + 6, Y)], fill=(200, 0, 0), width=2)
            d.line([(X, Y - 6), (X, Y + 6)], fill=(200, 0, 0), width=2)
            d.text((X + 8, Y + 4), f"{i}: d {circ[2]:.2f}", fill=(200, 0, 0))
    d.text((6, H - 14), f"section {axis} = {at:g}, grid {grid:g} (plane coordinates)",
           fill=(0, 0, 0))
    Path(out).parent.mkdir(parents=True, exist_ok=True)
    img.save(out)


def cmd_features(a):
    mesh = load(a.model)
    m, T = turned(mesh, a.axis)
    man = to_manifold(m)
    lo, hi = m.bounds[0][2], m.bounds[1][2]
    hs, dz = heights(lo, hi, a.step)
    w = a.min_wall

    tracks = []   # round features followed from height to height
    thin, small = [], []
    for i, h in enumerate(hs):
        cs = man.slice(h)
        if cs.is_empty():
            continue
        for r, ar, circ in loops(cs):
            if not circ:
                continue
            kind = "hole" if ar < 0 else "round outer"
            for t in tracks:
                if (t["kind"] == kind and t["last"] == i - 1
                        and math.hypot(t["c"][0] - circ[0], t["c"][1] - circ[1]) < 0.1
                        and abs(t["d"] - circ[2]) < 0.05):
                    t["last"], t["h1"] = i, h
                    break
            else:
                tracks.append(dict(kind=kind, c=circ[:2], d=circ[2], first=i,
                                   last=i, h0=h, h1=h))
        # thin walls: what an opening of width w removes
        opened = cs.offset(-w / 2, mf.JoinType.Round).offset(w / 2, mf.JoinType.Round)
        for part in (cs - opened).decompose():
            if part.area() > 0.5 * w * w:
                thin.append((h, part.bounds(), part.area()))
        for part in cs.decompose():
            if part.area() < a.small_area:
                small.append((h, part.bounds(), part.area()))

    print(f"features of {a.model} along {a.axis} "
          f"({len(hs)} sections, {dz:.2f} apart; spans are section heights)")
    print()
    rounds = [t for t in tracks if t["last"] > t["first"] or len(hs) == 1]
    print("round features (ladder candidates)")
    if not rounds:
        print("  none found")
    for n, t in enumerate(rounds, 1):
        p = back(T, t["c"][0], t["c"][1], (t["h0"] + t["h1"]) / 2)
        z0, z1 = t["h0"] - dz / 2, t["h1"] + dz / 2
        print(f"  R{n}  {t['kind']:11s} dia {t['d']:7.3f}  at {p[0]:.3f} {p[1]:.3f} {p[2]:.3f}"
              f"  {a.axis} {z0:.2f} to {z1:.2f}")
    print()
    print(f"thin walls (narrower than {w:g})")
    print_regions(group(thin), T, a.axis, dz)
    print()
    print(f"small islands (cross-section under {a.small_area:g} mm2: little time to cool)")
    print_regions(group(small), T, a.axis, dz)
    print()
    if a.axis != "z":
        print("overhangs: only reported along z, the print direction")
        return
    print(f"overhangs steeper than {a.overhang:g} degrees from vertical (z is up)")
    for n, o in enumerate(overhangs(mesh, a.overhang), 1):
        lo_, hi_ = o["bounds"]
        kind = "bridge or ceiling" if o["flat"] else "overhang"
        print(f"  O{n}  {kind:17s} area {o['area']:7.1f}  worst {o['worst']:4.0f} deg  "
              f"box {lo_[0]:.1f} {lo_[1]:.1f} {lo_[2]:.1f} to {hi_[0]:.1f} {hi_[1]:.1f} {hi_[2]:.1f}")
    if not overhangs(mesh, a.overhang):
        print("  none found")


def group(found):
    """Merge per-height regions whose boxes overlap on neighbouring heights."""
    regions = []
    for h, (x0, y0, x1, y1), area in found:
        for r in regions:
            if (x0 <= r["b"][2] + 0.5 and x1 >= r["b"][0] - 0.5
                    and y0 <= r["b"][3] + 0.5 and y1 >= r["b"][1] - 0.5):
                r["b"] = (min(x0, r["b"][0]), min(y0, r["b"][1]),
                          max(x1, r["b"][2]), max(y1, r["b"][3]))
                r["h0"], r["h1"] = min(r["h0"], h), max(r["h1"], h)
                r["area"] = max(r["area"], area)
                break
        else:
            regions.append(dict(b=(x0, y0, x1, y1), h0=h, h1=h, area=area))
    return regions


def print_regions(regions, T, axis, dz):
    if not regions:
        print("  none found")
    for n, r in enumerate(regions, 1):
        x0, y0, x1, y1 = r["b"]
        p0 = back(T, x0, y0, r["h0"] - dz / 2)
        p1 = back(T, x1, y1, r["h1"] + dz / 2)
        lo, hi = np.minimum(p0, p1), np.maximum(p0, p1)
        print(f"  box {lo[0]:.1f} {lo[1]:.1f} {lo[2]:.1f} to {hi[0]:.1f} {hi[1]:.1f} {hi[2]:.1f}")


def overhangs(mesh, limit):
    n = mesh.face_normals
    sin_lim = math.sin(math.radians(limit))
    bed = mesh.bounds[0][2]
    zmin = mesh.triangles[:, :, 2].min(axis=1)
    sel = np.where((-n[:, 2] > sin_lim) & (zmin > bed + 0.2))[0]
    if len(sel) == 0:
        return []
    keep = set(sel.tolist())
    parent = {f: f for f in sel.tolist()}

    def root(f):
        while parent[f] != f:
            parent[f] = parent[parent[f]]
            f = parent[f]
        return f

    for f0, f1 in mesh.face_adjacency:
        if f0 in keep and f1 in keep:
            parent[root(f0)] = root(f1)
    groups = {}
    for f in sel.tolist():
        groups.setdefault(root(f), []).append(f)
    out = []
    for faces in groups.values():
        faces = np.array(faces)
        area = float(mesh.area_faces[faces].sum())
        if area < 1.0:
            continue
        tri = mesh.triangles[faces].reshape(-1, 3)
        worst = math.degrees(math.asin(min(1.0, float((-n[faces, 2]).max()))))
        out.append(dict(area=area, bounds=(tri.min(axis=0), tri.max(axis=0)),
                        worst=worst, flat=bool((-n[faces, 2]).min() > 0.98)))
    return sorted(out, key=lambda o: -o["area"])


def cut_box(models, lo, hi, out, seat_axis=None):
    lo, hi = np.asarray(lo, float), np.asarray(hi, float)
    if np.any(hi <= lo):
        fail("every max must be greater than its min")
    box = mf.Manifold.cube(tuple(hi - lo)).translate(tuple(lo))
    for path in models:
        man = to_manifold(load(path), path)
        piece = man ^ box
        if piece.is_empty():
            fail(f"{path}: nothing of it is inside that box")
        mesh = to_trimesh(piece)
        if seat_axis == "x":
            mesh.apply_transform(trimesh.transformations.rotation_matrix(np.pi / 2, [0, 1, 0]))
        elif seat_axis == "y":
            mesh.apply_transform(trimesh.transformations.rotation_matrix(np.pi / 2, [1, 0, 0]))
        if seat_axis:
            mesh.apply_translation([0, 0, -mesh.bounds[0][2]])
        target = out if len(models) == 1 else f"{out}_{Path(path).stem}.stl"
        save(mesh, target)


def cmd_box(a):
    cut_box(a.models, a.min, a.max, a.out)


def cmd_slab(a):
    ax = AXES[a.axis]
    los, his = [], []
    for path in a.models:
        b = load(path).bounds
        los.append(b[0])
        his.append(b[1])
    lo, hi = np.min(los, axis=0) - 1.0, np.max(his, axis=0) + 1.0
    lo[ax], hi[ax] = a.at - a.thickness / 2, a.at + a.thickness / 2
    cut_box(a.models, lo, hi, a.out, seat_axis=a.axis if a.seat and a.axis != "z" else None)
    if a.seat and a.axis == "z":
        print("note: a z slab already lies flat; --seat does nothing for it")


def cylinder(axis, at, radius, z0, z1, T):
    """A cylinder along axis through point at, spanning z0..z1 on that axis."""
    seg = max(64, int(2 * math.pi * radius / 0.1))
    c = mf.Manifold.cylinder(z1 - z0, radius, radius, seg)
    p = (T @ np.r_[at, 1.0])[:3]
    c = c.translate((p[0], p[1], z0))
    Ti = np.linalg.inv(T)
    return c.transform(Ti[:3, :].tolist())


def cmd_ladder(a):
    mesh = load(a.coupon)
    man = to_manifold(mesh, "coupon")
    T = frame(a.axis)
    ax = AXES[a.axis]
    if a.diameter <= 0:
        fail("--diameter must be positive")
    lo, hi = mesh.bounds[0][ax], mesh.bounds[1][ax]
    if a.span:
        z0, z1 = a.span
    else:
        z0, z1 = lo, hi
    # positions along the turned axis
    pa = (T @ np.r_[np.where(np.arange(3) == ax, z0, a.at), 1.0])[2]
    pb = (T @ np.r_[np.where(np.arange(3) == ax, z1, a.at), 1.0])[2]
    s0, s1 = min(pa, pb), max(pa, pb)
    r = a.diameter / 2
    for d in a.deltas:
        nr = r + d / 2
        if nr <= 0:
            fail(f"delta {d} leaves no feature")
        if a.kind == "hole":
            # fill the hole with solid, then bore it at the new size
            solid = man + cylinder(a.axis, a.at, r + 0.05, s0, s1, T)
            out = solid - cylinder(a.axis, a.at, nr, s0 - 0.01, s1 + 0.01, T)
        else:
            # remove the peg, then grow a new one at the new size
            bare = man - cylinder(a.axis, a.at, r + 0.05, s0, s1 + 0.01, T)
            out = bare + cylinder(a.axis, a.at, nr, s0 - 0.05, s1, T)
        tag = f"{d:+.2f}".replace("+", "p").replace("-", "m").replace(".", "_")
        save(to_trimesh(out), f"{a.out}_{tag}.stl")
    print(f"only the {a.kind} changes: the rest of the coupon is the real geometry. "
          "Check one step with `section` before printing.")


def cmd_plate(a):
    out = Path(a.out).resolve()
    seen, pieces = {}, []
    for f in a.files:
        fp = Path(f).resolve()
        if fp == out:
            continue  # never plate the previous plate
        digest = hashlib.sha256(fp.read_bytes()).hexdigest()
        if digest in seen:
            print(f"skip {f}: same content as {seen[digest]}")
            continue
        seen[digest] = f
        m = load(f)
        m.apply_translation(-m.bounds[0])
        pieces.append((Path(f).stem, m))
    if not pieces:
        fail("no pieces to plate")
    x = y = row_h = 0.0
    placed = []
    for name, m in pieces:
        w, d = m.extents[0], m.extents[1]
        if w > a.width or d > a.depth:
            print(f"warning: {name} ({w:.0f} x {d:.0f}) is bigger than the bed")
        if x > 0 and x + w > a.width:
            x, y, row_h = 0.0, y + row_h + a.gap, 0.0
        m.apply_translation([x, y, 0])
        placed.append((name, m))
        print(f"{name:40s} at x {x:7.1f}  y {y:7.1f}  ({w:.1f} x {d:.1f})")
        x += w + a.gap
        row_h = max(row_h, d)
    if y + row_h > a.depth:
        print(f"warning: the plate is {y + row_h:.0f} deep, more than the bed's {a.depth:g}: "
              "split it into two plates")
    out.parent.mkdir(parents=True, exist_ok=True)
    if out.suffix.lower() == ".3mf":
        scene = trimesh.Scene()
        for name, m in placed:
            scene.add_geometry(m, node_name=name, geom_name=name)
        scene.export(str(out))
        print(f"{out}  {len(placed)} named objects")
    else:
        save(trimesh.util.concatenate([m for _, m in placed]), out)


def main():
    p = argparse.ArgumentParser(description=__doc__,
                                formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = p.add_subparsers(dest="cmd", required=True)

    s = sub.add_parser("info"); s.add_argument("model"); s.set_defaults(f=cmd_info)
    s = sub.add_parser("convert"); s.add_argument("model")
    s.add_argument("-o", "--out", required=True); s.set_defaults(f=cmd_convert)

    s = sub.add_parser("features"); s.add_argument("model")
    s.add_argument("--axis", choices="xyz", default="z")
    s.add_argument("--step", type=float, help="distance between sections (default: span/150, at least 0.2)")
    s.add_argument("--min-wall", type=float, default=0.8, help="thinnest wall to accept, about two line widths")
    s.add_argument("--small-area", type=float, default=4.0, help="islands smaller than this, mm2")
    s.add_argument("--overhang", type=float, default=45.0, help="degrees from vertical")
    s.set_defaults(f=cmd_features)

    s = sub.add_parser("section"); s.add_argument("model")
    s.add_argument("--axis", choices="xyz", default="z")
    s.add_argument("--at", type=float, required=True)
    s.add_argument("--png", help="write a picture of the section with a mm grid")
    s.set_defaults(f=cmd_section)

    s = sub.add_parser("box"); s.add_argument("models", nargs="+")
    s.add_argument("--min", nargs=3, type=float, required=True)
    s.add_argument("--max", nargs=3, type=float, required=True)
    s.add_argument("-o", "--out", required=True); s.set_defaults(f=cmd_box)

    s = sub.add_parser("slab"); s.add_argument("models", nargs="+")
    s.add_argument("--axis", choices="xyz", default="z")
    s.add_argument("--at", type=float, required=True)
    s.add_argument("--thickness", type=float, required=True)
    s.add_argument("--seat", action="store_true", help="turn an x or y slab so its cut face lies on the bed")
    s.add_argument("-o", "--out", required=True); s.set_defaults(f=cmd_slab)

    s = sub.add_parser("ladder"); s.add_argument("coupon")
    s.add_argument("--kind", choices=["hole", "peg"], required=True)
    s.add_argument("--axis", choices="xyz", default="z", help="the feature's axis")
    s.add_argument("--at", nargs=3, type=float, required=True, help="any point on the feature's axis")
    s.add_argument("--diameter", type=float, required=True, help="the feature's diameter now")
    s.add_argument("--span", nargs=2, type=float, help="where the feature runs along its axis (default: the whole coupon)")
    s.add_argument("--deltas", nargs="+", type=float, required=True, help="diameter changes, mm")
    s.add_argument("-o", "--out", required=True); s.set_defaults(f=cmd_ladder)

    s = sub.add_parser("plate"); s.add_argument("files", nargs="+")
    s.add_argument("--gap", type=float, default=5.0)
    s.add_argument("--width", type=float, default=220.0)
    s.add_argument("--depth", type=float, default=220.0)
    s.add_argument("-o", "--out", required=True); s.set_defaults(f=cmd_plate)

    a = p.parse_args()
    a.f(a)


if __name__ == "__main__":
    main()
